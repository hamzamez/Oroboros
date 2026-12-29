package ir

import (
	"fmt"
	"math/big"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE UNSIGNED WORD, CHOSEN ON THE IR (ADR 0033, ADR 0026 (10)).
//
// A target that realizes U = [0, 2⁶⁴) beside its signed word S holds each
// integer value in the least realization containing its interval, S
// preferred:
//
//	ρ(I) = S  if I ⊆ S        ρ(I) = U  if I ⊆ U, I ⊄ S
//
// A declaration fixes a value's realization where it defines one (a U-typed
// parameter, a host primitive's U result). Then, by ADR 0026's theorem (the
// quotient q : ℤ → ℤ/2⁶⁴ is a ring homomorphism, and S and U are systems of
// representatives):
//   - `+ − ·` compute in their result's realization, operands converted by the
//     residue map, and the result is exact because it is proven in it;
//   - `/ %` and the comparisons compute in a realization holding BOTH
//     operands, where the conversions are the identity on the values that
//     occur (q preserves neither order nor truncating division);
//   - every flow into a position of the other realization is converted:
//     `u64-of` into U, `int-of-u64` into S. Into a DECLARED position (a host
//     argument, an index, a length, the function's result) the value must lie
//     in the receiver's realization: an obligation, discharged by its fact or
//     refused naming the interval.
//
// The facts are the decision's, on the unselected function. After the
// rewrite the function is renumbered and its facts are recomputed, since a
// conversion of a value outside S ∩ U changes its integer (by the residue map).

// SelectWords chooses the realization of f's integer values and rewrites f to
// match. It reports whether anything changed, or the first obligation no fact
// discharges.
func SelectWords(tg *emit.Target, f *Func) (bool, error) { return selectWords(tg, f, false) }

// SelectWordsOnImage is the selection on ι's image (ADR 0126): the values the
// first selection typed keep their realization, since the type is the
// representation (ADR 0032), and only a flow into a declared position of the
// other realization is converted: a substituted term's host call, whose
// parameter may be the unsigned word (a SIZE_T on LLP64). Choosing again from
// the facts would re-derive a realization the first selection already fixed,
// on facts the decision recomputed less tightly.
func SelectWordsOnImage(tg *emit.Target, f *Func) (bool, error) { return selectWords(tg, f, true) }

func selectWords(tg *emit.Target, f *Func, keep bool) (bool, error) {
	if !tg.Word.Unsigned {
		return false, nil
	}
	fs := f.facts
	if len(fs) != f.NV() {
		fs = analyse(tg, f)
	}
	w := &words{tg: tg, f: f, fs: fs, at: map[V]int{}, s: ei(tg.Word.Lo), S: ei(tg.Word.Hi), convOf: map[V]V{}, keep: keep}
	w.choose()
	if !w.any {
		return false, nil
	}
	w.classes()
	w.rewrite()
	if w.err != nil {
		return false, w.err
	}
	if len(w.unproven) > 0 {
		return false, &unprovenResidues{w.unproven}
	}
	if w.answered {
		dropUnimplied(tg, f)
	}
	if w.rewrote == 0 && w.retyped == 0 {
		return false, nil
	}
	Canonicalize(f)
	f.facts = nil
	return true, nil
}

// unprovenResidues are the operations owesItsProof wrote down, which the caller refuses as any other unproven (Legality.unprovenIn).
type unprovenResidues struct{ lines []string }

func (e *unprovenResidues) Error() string { return strings.Join(e.lines, "\n") }

// refusedWords is the refusal of a function whose words could not be chosen, leg what the decision before said of it.
func refusedWords(tg *emit.Target, name string, leg *Legality, checked bool, err error) error {
	if u, ok := err.(*unprovenResidues); ok {
		k := leg.unprovenIn(u.lines)
		return k.Of(k.RefusalUnder(name, tg, checked))
	}
	return named(name, err)
}

type words struct {
	classU map[V]bool // the tables whose class is of the unsigned word (classes)
	tg     *emit.Target
	f      *Func
	fs     []fact
	at     map[V]int // each value's row, rowS or rowU (rho-research §6)
	s, S   ep        // the signed word's ends
	any    bool
	err    error
	stmts  []Stmt // the region being rebuilt
	// loopParams is the stack of enclosing loops' parameters, which a
	// continue's arguments are received in; region rebuilds one region.
	loopParams [][]V
	region     func(r *Region, recv []int)
	// answers is the values the region being rebuilt answers to, a choice's or a loop's; none where a declaration receives it
	answers []V
	// convOf is each conversion's source. The residue maps between U and S
	// are mutually inverse bijections, so a conversion of a conversion back is
	// its source: u64-of ∘ int-of-u64 is the identity on U, and the reverse on
	// S.
	convOf map[V]V
	// dbl are the double word's values (ADR 0105), whose operations are left
	// as they are
	dbl map[V]bool
	// answered is whether a comparison became the constant the facts give it (dropUnimplied)
	answered bool
	// keep: the realization of every value is its type's (SelectWordsOnImage)
	keep bool
	// rewrote counts conversions inserted and operations moved into U;
	// retyped, values whose type is set to their chosen realization.
	rewrote, retyped int
	unproven         []string // the operations computed on residues whose integers nothing has proven in the word (owesItsProof)
}

func (w *words) isU(ty string) bool { return w.tg.ValueType(ty) == core.U64Type }

// has reports a primitive this target declares.
func (w *words) has(name string) bool { _, ok := w.tg.Prims.Get(name); return ok }

// integer reports a value of the integer sort, in either realization.
func (w *words) integer(v V) bool {
	ty := w.f.Types[v]
	if ty == "int" || w.isU(ty) || ty == "u64" {
		return true
	}
	_, _, ok := core.IntRangeBig(ty)
	return ok && w.tg.ValueType(ty) == "int"
}

func (w *words) inS(v V) bool { return w.fs[v].v.within(w.s, w.S) }
func (w *words) inU(v V) bool { return w.fs[v].v.within(ep{}, u64Max) }

// choose fixes each value's realization: declared where a definition declares
// one, ρ of its fact otherwise, a π's source's for a π.
func (w *words) choose() {
	f := w.f
	// §8's SUPPLY RULE, the words' one: ρ(v) ≥ U where v's fact lies in U ∖ S or a declaration fixes U (a parameter's type, a
	// host's result), stated into the one system (rho.go) at its level; nothing flows or is demanded here, the rewrite's
	// conversions are the demand
	inU := map[V]bool{} // the words' view of the system, level U
	sys := &rhoSystem{root: func(v V) V { return v }, b: inU, d: map[V]bool{}}
	supply := func(v V) { sys.take(v, func() bool { return true }) }
	for _, p := range f.Params {
		if w.isU(f.Types[p]) || f.Types[p] == "u64" {
			supply(p)
		}
	}
	pis := map[V]V{}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			pis[pi.V] = pi.Of
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OCall {
				p := w.tg.Prims.At(s.Name)
				if s.Name == rowConv[[2]int{rowZ, rowU}] {
					supply(s.Res[0])
				}
				for j, v := range s.Res {
					ty := p.Result
					if len(p.Results) >= 2 && j < len(p.Results) {
						ty = p.Results[j]
					}
					if w.isU(ty) {
						supply(v)
					}
				}
				continue
			}
			for _, v := range s.Res {
				if w.integer(v) && !w.inS(v) && w.inU(v) {
					supply(v)
				}
			}
			if s.Op == OLoop {
				for _, p := range s.Sub[0].Params {
					if w.integer(p) && !w.inS(p) && w.inU(p) {
						supply(p)
					}
				}
			}
		}
	})
	sys.solve()
	for v := range inU {
		w.at[v] = rowU
	}
	for v, of := range pis {
		for {
			if o, ok := pis[of]; ok {
				of = o
				continue
			}
			break
		}
		w.at[v] = w.at[of]
	}
	// ON ι's IMAGE the type already is the representation: kept.
	if w.keep {
		w.at = map[V]int{}
		for v := 0; v < f.NV(); v++ {
			if x := V(v); w.integer(x) && (w.isU(f.Types[x]) || f.Types[x] == "u64") {
				w.at[x] = rowU
			}
		}
	}
	// THE TYPE IS THE REPRESENTATION (ADR 0032): every integer value's type is
	// set to the realization chosen here. Unification typed a value u64 when it
	// flows from a U declaration, and ρ of its fact may be S; the choice is
	// written back in both directions, and a declared range inside S keeps its
	// spelling.
	for v := 0; v < f.NV(); v++ {
		x := V(v)
		if !w.integer(x) {
			continue
		}
		ty := f.Types[x]
		switch isU := w.isU(ty) || ty == "u64"; {
		case (w.at[x] == rowU) && !isU:
			f.Types[x] = "u64"
			w.retyped++
		case !(w.at[x] == rowU) && isU:
			f.Types[x] = "int"
			w.retyped++
		}
	}
	// ON ι's IMAGE a declared position may disagree with a value no selection
	// made U, so the rewrite always runs; it reports whether it converted.
	w.any = len(w.at) > 0 || w.retyped > 0 || w.keep || w.asked()
}

// asked is whether the function's own declared result asks for the unsigned word where no value of it is one: `n / 7` answered in 0..2^63 was written `return v0 / 7`, an int, from a Go function of a uint64 (pastrung-2026-12-28 §7). What a call is given
// the printer converts.
func (w *words) asked() bool {
	return !PlantOnlyValuesAsk && slices.ContainsFunc(w.f.Results, w.isU)
}

// PlantOnlyValuesAsk converts nothing where no value is of the unsigned word (TestAWordAnsweredAsTheUnsignedOne).
var PlantOnlyValuesAsk bool

// PlantIndexByInterval asks an index's interval to be inside the signed word, though its obligation says it is (TestAnIndexIsAWordByItsObligation).
var PlantIndexByInterval bool

// fresh is a new value of the given type.
func (w *words) fresh(ty string) V {
	w.rewrote++
	v := V(len(w.f.Types))
	w.f.Types = append(w.f.Types, ty)
	w.fs = append(w.fs, fact{v: ivTop})
	return v
}

// conv returns v in the row to, emitting a conversion into w.stmts when
// v is in the other one. declared says membership is an OBLIGATION: into a
// declaration, and into a join (a result, a loop variable, a stored value),
// whose incoming fact lies in the receiver's, so the conversion is the
// identity unless the receiver itself is unbounded, where a silent residue
// would change the integer. Only an operand of + − · converts freely, by the
// homomorphism.
func (w *words) conv(v V, to int, declared bool, where string) V {
	if v < 0 || !w.integer(v) || w.at[v] == to {
		return v
	}
	if src, ok := w.convOf[v]; ok && w.at[src] == to {
		return src // a conversion back cancels
	}
	if to == rowU {
		if declared && !w.inU(v) && w.err == nil {
			w.err = fmt.Errorf("%s is %s, which is not inside [0, 18446744073709551615], the unsigned word "+
				"it is declared in (ADR 0026, ADR 0033); prove it non-negative and below 2^64", where, termShow(w.fs[v].v))
		}
		out := w.fresh(intRows[rowU].ty)
		w.stmts = append(w.stmts, Stmt{Op: OCall, Name: rowConv[[2]int{rowS, rowU}], Args: []V{v}, Res: []V{out}})
		w.at[out] = rowU
		w.convOf[out] = v
		return out
	}
	if declared && !w.inS(v) && w.err == nil {
		w.err = fmt.Errorf("%s is %s, which is outside target %s's signed word [%d, %d] and inside "+
			"[0, 18446744073709551615], so it is held in the UNSIGNED word, not an `Int` (ADR 0026, ADR 0033).\n"+
			"  The two realizations agree only modulo 2^64: +, − and · convert freely where the result "+
			"is proven in one of them, and nothing else does. Prove the value back inside the signed "+
			"word (narrow it, or divide it down), or declare the destination 0..2^64-1.",
			where, termShow(w.fs[v].v), w.tg.Name, w.tg.Word.Lo, w.tg.Word.Hi)
	}
	out := w.fresh(intRows[rowS].ty)
	w.stmts = append(w.stmts, Stmt{Op: OCall, Name: rowConv[[2]int{rowU, rowS}], Args: []V{v}, Res: []V{out}})
	w.convOf[out] = v
	return out
}

// THE INTEGER ROWS (rho-research §6, §9): each row's IR type, its signature, the names of its realizations of the language's
// operations where they are not the IR's own (each target states each name's term over its host), and the conversions between
// rows: the residue maps between the words, and between the signed word and ℤ the inclusion and its retraction on S.
const (
	rowS = 0 // the signed word
	rowU = 1 // the unsigned word
	rowZ = 2 // ℤ, the rung (big.go)
	rowE = 3 // the double word (double.go), read by the walk alone
)

type intRow struct {
	ty   string
	ops  map[Op]string // + − · / % and the comparisons
	bits map[Op]string // ADR 0082's: in the words those that descend to ℤ/2⁶⁴, in ℤ all of them
}

var intRows = []intRow{{ty: "int"}, {ty: "u64", ops: wordOp, bits: wordBit}, {ty: core.BigType, ops: zOp, bits: zBit}}

var rowConv = map[[2]int]string{{rowS, rowU}: "u64-of", {rowU, rowS}: "int-of-u64", {rowS, rowZ}: "big-of", {rowZ, rowS}: "big-word", {rowZ, rowU}: "big-unsigned",
	{rowU, rowZ}: "big-of-u64"}

// zOp is ℤ's ring, its quotient and remainder, and its order; − of one operand is 0 − a. zBit is ℤ's 2-adic and, or, xor and not,
// the shifts a·2ᵏ and ⌊a/2ᵏ⌋ with k a word, and the Euclidean remainder.
var zOp = map[Op]string{OAdd: "big+", OSub: "big-", OMul: "big*", ODiv: "big/", ORem: "big%", ONeg: "big-",
	OEq: "big=", OLt: "big<", OLe: "big<=", OGt: "big>", OGe: "big>="}
var zBit = map[Op]string{OAnd: "big&", OOr: "big|", OXor: "big⊕", ONot: "big~", OShl: "big<<", OShr: "big>>", OMod: "big-mod"}

func rowOf(u bool) int {
	if u {
		return rowU
	}
	return rowS
}

// wordBit are the operations ADR 0082 added that descend to ℤ/2⁶⁴, by their
// name in the unsigned word.
var wordBit = map[Op]string{OAnd: "u64&", OOr: "u64|", OXor: "u64^", OShl: "u64<<"}

var wordOp = map[Op]string{OAdd: "u64+", OSub: "u64-", OMul: "u64*", ODiv: "u64/", ORem: "u64%",
	OEq: "u64=", OLt: "u64<", OLe: "u64<=", OGt: "u64>", OGe: "u64>="}

// THE WORDS AS AN INSTANCE OF THE RULES (rows.go): the chain S < U, a value going up by the residue map (`u64-of`) and down
// by the other (`int-of-u64`), the identity on the values the rules take there.

func (w *words) held(v V) int {
	if w.at[v] == rowU {
		return upper
	}
	return lower
}

func (w *words) setHeld(v V, r int) { w.at[v] = []int{rowS, rowU}[r] }

// admits: S holds a value of S (or no integer); U one of U, an integer
func (w *words) admits(v V, r int, s *Stmt) bool {
	if r == lower {
		return !w.integer(v) || w.inS(v)
	}
	return w.integer(v) && w.inU(v)
}

func (w *words) up(v V, where string) V   { return w.conv(v, rowU, false, where) }
func (w *words) down(v V, where string) V { return w.conv(v, rowS, false, where) }

func (w *words) downInto(q, res V) {
	w.rewrote++
	w.stmts = append(w.stmts, Stmt{Op: OCall, Name: "int-of-u64", Args: []V{q}, Res: []V{res}})
	w.convOf[res] = q
}

func (w *words) upperRow() intRow { return intRows[rowU] }

func (w *words) call(s *Stmt, name string, args []V) {
	w.rewrote++
	s.Args[0], s.Args[1] = args[0], args[1]
	s.Op, s.Mode, s.Name = OCall, MNone, name
	if len(s.Res) == 1 && w.at[s.Res[0]] == rowU && !s.Op.IsCmp() {
		w.f.Types[s.Res[0]] = "u64"
	}
	w.stmts = append(w.stmts, *s)
}

func (w *words) put(s Stmt) { w.stmts = append(w.stmts, s) }

func (w *words) into(v V, r int, where string) V { return w.conv(v, []int{rowS, rowU}[r], true, where) }

// declares: U a 64-bit unsigned type's; S a word's, or a range with a negative end inside the signed word (a C int's), the
// value converted where it is proven there, refused otherwise
func (w *words) declares(ty string) (int, bool) {
	switch {
	case w.isU(ty):
		return upper, true
	case ty == "int" || w.tg.ValueType(ty) == "int" || w.signedRange(ty):
		return lower, true
	}
	return 0, false
}

// owesItsProof writes down s, an operation that descends to the residues and has an operand the residue map changes, where nothing has proven its integer
// in the signed word: what is computed is that integer's residue, which is the integer only where that was proven, and nothing after this can ask it, the
// operands being other integers. It was ascribed the word all the same, "proven by the decision before this one", and that decision had not: `n + 5` of an n
// up to 2^63 answered -9223372036854775803, and a trap that -checked had put was lost with it. PlantResidueTakenForProven.
func (w *words) owesItsProof(s *Stmt) {
	if !s.Held && len(s.Res) == 1 && !w.inS(s.Res[0]) && !PlantResidueTakenForProven {
		w.unproven = append(w.unproven, unprovenLine(w.f, s, w.fs[s.Res[0]].v))
	}
}

// changedByResidue is whether the signed word holds another integer for one of s's operands.
func (w *words) changedByResidue(s *Stmt) bool {
	return slices.ContainsFunc(s.Args, func(a V) bool { return w.integer(a) && w.at[a] == rowU && !w.inS(a) })
}

// unprovenIn is leg with these operations alone unproven, neither trapped nor held elsewhere.
func (l *Legality) unprovenIn(lines []string) *Legality {
	k := *l
	k.Unproven, k.Untrapped, k.Trapped, k.Closed, k.Outside = lines, lines, 0, 0, true
	k.Ops = max(k.Ops, len(lines))
	k.Proven = k.Ops - len(lines)
	return &k
}

// PlantResidueTakenForProven takes an operation whose operand the residue map changed for proven, whether it was or not (TestAnUnprovenResidueIsRefused).
var PlantResidueTakenForProven bool

// lowerRing is the words' ring operation in S (rows.go's ring): its operands by the residue map.
func (w *words) lowerRing(s *Stmt) {
	// AN OPERAND CONVERTED BY r CHANGES ITS INTEGER where it lies outside the row (a value of U past 2^63 into S): r is a
	// ring homomorphism, so the operation computes the residue of its ℤ result, which is that result, proven in the row
	// by the decision before this one. Taken again over ℤ on the residues, the decision would see another integer (r_S(u)
	// − r_S(2^63) for σ's u − 2^63, in [0, 2^64)) and refuse a correct program. So the operation is computed in the
	// row's ring, `wrap`, and its result ascribed what was proven of it, counted where it stood, as ι's are (RealizeOps)
	residue := s.Mode != MWrap && s.Mode != MWrapPair && w.changedByResidue(s) // a fused operation is the ring's already, read through its `mod` (Fuse)
	for j, a := range s.Args {
		s.Args[j] = w.conv(a, rowS, false, "an operand")
	}
	if residue {
		w.owesItsProof(s)
	}
	if residue && !PlantResidueRedecided {
		site := w.fs[s.Res[0]].v
		t := w.fresh(w.f.Types[s.Res[0]])
		// a term's operation (FromTerm) stays the term's, counted only where unproven, which it is not
		w.stmts = append(w.stmts, Stmt{Op: s.Op, Mode: MWrap, Args: s.Args, Res: []V{t}, Src: s.Src, Of: s.Of, FromTerm: s.FromTerm},
			Stmt{Op: OThe, Type: factType(w.tg, site), Args: []V{t}, Res: s.Res, Src: s.Src, Of: s.Of, Mode: MExact,
				Realized: !s.FromTerm, FromTerm: s.FromTerm})
		w.rewrote++
		return
	}
	w.stmts = append(w.stmts, *s)
}

// asConstant: the words write no operation as its constant here.
func (w *words) asConstant(s *Stmt) bool { return false }

// rewrite rebuilds every region, statement by statement.
func (w *words) rewrite() {
	// recv: for a region's yields/breaks, the realization each exit value is received in (nil: decided by the terminator's own
	// receiver); the walk is the one system's (rho.go)
	walk := &rowWalk{stmts: &w.stmts, loops: &w.loopParams, stmt: w.stmt,
		pi: func(v V) {
			if w.at[v] == rowU {
				w.f.Types[v] = "u64"
			}
		},
		exit: func(a V, recv []int, j int, what string) V {
			if j < len(recv) && recv[j] != rowE {
				to := w.answers
				if what == loopVariable {
					to = w.loopParams[len(w.loopParams)-1]
				}
				return w.conv(a, recv[j], j >= len(to) || !w.holds(to[j], recv[j]), what)
			}
			return a
		},
		held: w.rowAt,
	}
	region := walk.region
	w.region = region
	resU := make([]int, len(w.f.Results))
	for j, ty := range w.f.Results {
		resU[j] = rowOf(w.isU(ty) || ty == "u64")
	}
	region(w.f.Body, resU)
	w.wholeWordsIntoTwo()
}

// holds is whether the facts say that every value of the join v is in row r.
//
// What flows into a join lies in its set (big.go, flows), so where that is in the word the join is held in, each conversion into it is the identity, whatever is known of the value alone: `if n - m >= -1 { n } else { n + m }` of two words, their
// difference in the double word, was refused as the rung's was (pastrung-2026-12-28 §4). PlantFlowAskedAlone.
func (w *words) holds(v V, r int) bool {
	if PlantFlowAskedAlone || int(v) >= len(w.fs) {
		return false
	}
	if r == rowU {
		return w.inU(v)
	}
	return r == rowS && w.inS(v)
}

// PlantFlowAskedAlone asks each value that flows into a join of its own set, as before (TestWhatFlowsIntoAChoiceOfWords).
var PlantFlowAskedAlone bool

// wholeWordsIntoTwo widens the type of a variable of two words that an unsigned word flows into, to hold every one: a word's type says no more of it, and −3·10¹⁵..1.4·10¹⁹, the hull of what comes in,
// held not all of them, so the verifier refused a correct program on windows (demand-2026-12-20). PlantNarrowPairKept.
func (w *words) wholeWordsIntoTwo() {
	if PlantNarrowPairKept {
		return
	}
	f := w.f
	into := func(args, recv []V) {
		for j, a := range args {
			if j >= len(recv) || f.Types[a] != core.U64Type || !pastBothWords(f.Types[recv[j]]) {
				continue
			}
			if lo, hi, ok := core.IntRangeBig(f.Types[recv[j]]); ok && (lo.Sign() > 0 || hi.Cmp(u64Hi) < 0) {
				if lo.Sign() > 0 {
					lo = new(big.Int)
				}
				if hi.Cmp(u64Hi) < 0 {
					hi = u64Hi
				}
				f.Types[recv[j]] = fmt.Sprintf("int %v %v", lo, hi)
			}
		}
	}
	for n := 0; n < 2; n++ { // a variable's into a result of two words
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				switch s := &r.Stmts[i]; {
				case s.Op == OLoop && len(s.Sub) == 1:
					into(s.Args, s.Sub[0].Params)
					for _, args := range ownExits(s.Sub[0], TContinue) {
						into(args, s.Sub[0].Params)
					}
					for _, args := range ownExits(s.Sub[0], TBreak) {
						into(args, s.Res)
					}
				case s.Op == OIf:
					for _, sub := range s.Sub {
						for _, args := range ownExits(sub, TYield) {
							into(args, s.Res)
						}
					}
				}
			}
		})
	}
}

// PlantNarrowPairKept leaves that type the hull of what comes in (TestTwoWordsAreAskedOfAGenerator).
var PlantNarrowPairKept bool

// PlantLoopOfTwoWordsPassedOver leaves the body of a loop whose first value two words hold as it is (TestTwoWordsAreAskedOfAGenerator).
var PlantLoopOfTwoWordsPassedOver bool

// PlantModOutsideU leaves a `mod` of a value in U to the signed word, which refuses it (TestAModOfTheUnsignedWordIsItsRemainder).
var PlantModOutsideU bool

// PlantModByItsDividend reads the dividend's word alone for a residue, as before (TestAResidueByAnUnsignedWord).
var PlantModByItsDividend bool

func (w *words) stmt(s *Stmt) {
	// THE DOUBLE WORD'S OPERATIONS are its own (ADR 0105): their operands are
	// naturals or signed words the printer extends, and their results' types
	// are ρ of their facts, set in choose; nothing is converted.
	if w.dbl == nil {
		w.dbl = Doubles(w.f)
	}
	if s.Mode == MDouble {
		w.stmts = append(w.stmts, *s)
		return
	}
	for _, a := range s.Args {
		// A LOOP THAT BEGINS FROM ONE IS NOT ITS: its body is this function's as any, and was passed over whole, so `(a mod 2^128)` at the head of a loop refused the loop's own
		// words (demand-2026-12-20). PlantLoopOfTwoWordsPassedOver.
		if w.dbl[a] && (s.Op != OLoop || PlantLoopOfTwoWordsPassedOver) {
			w.stmts = append(w.stmts, *s)
			return
		}
	}
	// ON ℕ THE TWO REMAINDERS ARE ONE: for a ≥ 0 and m > 0, a mod m = a % m, so the Euclidean remainder of a dividend held in U is
	// U's own, the order rule's. Left to the bit operations, `(a * a) mod m` past 2⁶³ was refused, "held in the unsigned word"
	// (randombits-2026-12-12).
	pastS := func(v V) bool { return w.at[v] == rowU || !w.inS(v) } // either of them: 3 mod w for a w past 2^63 was refused (widequotient-2026-12-28)
	if s.Op == OMod && s.Mode != MWrap && s.Name == "" && len(s.Args) == 2 && len(s.Res) == 1 && !PlantModOutsideU &&
		w.inU(s.Args[0]) && w.inU(s.Args[1]) && (pastS(s.Args[0]) || pastS(s.Args[1]) && !PlantModByItsDividend) && w.has("u64%") {
		s.Op, s.Mode = ORem, MExact
	}
	switch {
	// A PROVEN ASCRIPTION IS A POINT WHERE THE TWO WORDS AGREE: `the T x`
	// reaching the selection is decided (the claim proven, or the program
	// refused), so x lies in T, and where T ⊆ S ∩ U the residue maps between
	// U and S are the identity on it. The operand is converted to the result's
	// realization with no obligation; read as no conversion, eraseThe renamed
	// the result to a u64 operand and W5 refused `s ∈ 0..10 = a + b` under
	// `where a + b <= 10` (templates-2026-11-26's wc).
	case s.Op == OThe && len(s.Args) == 1 && len(s.Res) == 1 && !PlantTheUnconverted &&
		w.integer(s.Args[0]) && w.integer(s.Res[0]) && w.inS(s.Res[0]) && w.inU(s.Res[0]):
		s.Args[0] = w.conv(s.Args[0], rowOf((w.at[s.Res[0]] == rowU)), false, "an ascription")
		w.stmts = append(w.stmts, *s)
		return
	case (s.Op == OAdd || s.Op == OSub || s.Op == OMul) && s.Name == "" && len(s.Res) == 1:
		// §6's RING RULE, once (rows.go): in U the row's operation, in S the residue map (lowerRing)
		ring(w, s)
	case s.Op == OShr && s.Mode != MWrap && len(s.Args) == 2 && len(s.Res) == 1 &&
		((w.at[s.Args[0]] == rowU) || w.inU(s.Args[0]) && !w.inS(s.Args[0])) && w.has("u64>>"):
		// ⌊a/2ᵏ⌋ OF A VALUE IN U is computed there, by the logical shift: on a
		// non-negative a it is the floor, and it does not leave U.
		a := w.conv(s.Args[0], rowU, true, "an operand of shr")
		k := w.conv(s.Args[1], rowS, true, "a shift count")
		res := s.Res[0]
		w.rewrote++
		if w.at[res] == rowU {
			w.f.Types[res] = "u64"
			w.stmts = append(w.stmts, Stmt{Op: OCall, Name: "u64>>", Args: []V{a, k}, Res: []V{res}, Src: s.Src})
			return
		}
		q := w.fresh("u64")
		w.at[q] = rowU
		w.stmts = append(w.stmts, Stmt{Op: OCall, Name: "u64>>", Args: []V{a, k}, Res: []V{q}, Src: s.Src})
		w.stmts = append(w.stmts, Stmt{Op: OCall, Name: "int-of-u64", Args: []V{q}, Res: []V{res}})
		w.convOf[res] = q
	case s.Op.IsBit() && len(s.Res) == 1:
		// ADR 0082'S OPERATIONS. A fused one, and &, |, ⊕, ~ and <<, descend to
		// ℤ/2⁶⁴, so like +, − and · they take their operands by the residue map
		// and compute in S, where their result is proven or, fused, read only
		// through its `mod`. >> and mod do not descend: their operands must be
		// in S. None is built in U, so a result held there is refused.
		descends := s.Mode == MWrap || s.Op == OAnd || s.Op == OOr || s.Op == OXor || s.Op == ONot || s.Op == OShl
		// A RESULT IN U of an operation that descends is computed there, by the
		// target's own operator on the residues (`u64|`, uint64's `|`).
		if name, ok := intRows[rowU].bits[s.Op]; ok && (w.at[s.Res[0]] == rowU) && s.Mode != MWrap && w.has(name) {
			for j, a := range s.Args {
				count := s.Op == OShl && j == 1
				s.Args[j] = w.conv(a, rowOf(!count), count, "an operand of "+s.Op.String())
			}
			s.Op, s.Mode, s.Name = OCall, MNone, name
			w.f.Types[s.Res[0]] = "u64"
			w.rewrote++
			w.stmts = append(w.stmts, *s)
			return
		}
		if descends && s.Mode != MWrap && w.at[s.Res[0]] != rowU && w.changedByResidue(s) {
			w.owesItsProof(s)
		}
		for j, a := range s.Args {
			free := descends && !(s.Op == OShl && j == 1)
			s.Args[j] = w.conv(a, rowS, !free, "an operand of "+s.Op.String())
		}
		if (w.at[s.Res[0]] == rowU) && w.err == nil {
			w.err = fmt.Errorf("the result of %s is %s, in the unsigned word and outside the signed one, where "+
				"%s is not built (ADR 0082); keep it below 2^63, or reduce it with `mod 2^64`",
				s.Op, termShow(w.fs[s.Res[0]].v), s.Op)
		}
		w.stmts = append(w.stmts, *s)
	case s.Op == ONeg && len(s.Res) == 1:
		s.Args[0] = w.conv(s.Args[0], rowS, false, "an operand")
		w.at[s.Res[0]] = rowS
		w.stmts = append(w.stmts, *s)
	case (s.Op == ODiv || s.Op == ORem || s.Op.IsCmp()) && s.Name == "" && len(s.Args) == 2:
		// §6's ORDER RULE, once (rows.go): S where it holds both, else U
		if order(w, s) {
			return
		}
		a, b := s.Args[0], s.Args[1]
		switch {
		case s.Op.IsCmp() && len(s.Res) == 1 && ((w.at[a] == rowU) || (w.at[b] == rowU)) && decided(s.Op, w.fs[a].v, w.fs[b].v) != nil && !PlantDecidedFault:
			// A COMPARISON THE FACTS DECIDE needs no word holding both operands:
			// x ∈ [0, 2⁶⁴) against c < 0 is x < c false whatever x is. It is
			// its truth value, a constant (render's sign test on a U value).
			// Only where a U value is involved, which is where it would be
			// refused: elsewhere the comparison is left for the decision.
			w.rewrote++
			w.answered = true
			w.stmts = append(w.stmts, Stmt{Op: OConst, Lit: core.Bool(*decided(s.Op, w.fs[a].v, w.fs[b].v)), Res: s.Res, Src: s.Src})
		case s.Op.IsCmp() && len(s.Res) == 1 && !PlantOrderOfTwoWords && (w.at[a] == rowU && w.inS(b) || w.at[b] == rowU && w.inS(a)):
			w.orderAcross(s)
		default:
			// NO REALIZATION HOLDS BOTH (a value past 2⁶³ against a possibly
			// negative one): q preserves division in neither, so the quotient
			// has no word-width meaning. Refused by name when a U
			// value is involved; otherwise left for the decision.
			if ((w.at[a] == rowU) || (w.at[b] == rowU)) && w.err == nil {
				w.err = fmt.Errorf("a %s of %s against %s: one is held in the unsigned word and the other "+
					"may be negative, and no realization holds both (ADR 0026, ADR 0033). The two agree only "+
					"modulo 2^64, which preserves neither order nor division; prove both in one word, or compare "+
					"in two parts", s.Op, termShow(w.fs[a].v), termShow(w.fs[b].v))
			}
			w.stmts = append(w.stmts, *s)
		}
	case s.Op == OCall:
		p := w.tg.Prims.At(s.Name)
		for j, a := range s.Args {
			if j >= len(p.Args) {
				continue
			}
			ty := p.Args[j]
			switch {
			case s.Name == rowConv[[2]int{rowS, rowZ}] && w.at[a] == rowU && w.has(rowConv[[2]int{rowU, rowZ}]) && !PlantWidenedFromOneWord:
				// AN INCLUSION IS FROM THE WORD THE VALUE IS HELD IN: the rung widened a value the tests around it put in the signed word, and the tests it computes exactly no longer
				// say so to this pass, which holds it in the unsigned one (guards-2026-12-13)
				s.Name = rowConv[[2]int{rowU, rowZ}]
			case s.Name == "decimal" && w.at[a] == rowU && w.tg.DecimalAtU() != "" && !PlantDecimalOneWord:
				// rendering is ℤ's at every sort (ADR 0095), the unsigned word's its own (ADR 0234)
			case p.Kind == "stmt":
				// a template statement's first argument is its value; a C
				// function's are its arguments, a `void` one's too (ADR 0094),
				// and an unsigned value reaches a C int only converted
				switch {
				case p.CSym != "" && w.isU(ty) && !PlantCStmtUUnconverted:
					s.Args[j] = w.conv(a, rowU, true, fmt.Sprintf("argument %d of %s", j+1, s.Name))
				}
				// a C int's argument needs no conversion here: a value is held as its proven fact's representation where it
				// is made (ADR 0079), and the parameter's range is owed, so a value proven in it is already the word's
			default:
				// §6's DECLARED POSITION, once (rows.go)
				s.Args[j] = declared(w, a, ty, fmt.Sprintf("argument %d of %s", j+1, s.Name))
			}
		}
		for j, v := range s.Res {
			if w.at[v] == rowU {
				w.f.Types[v] = "u64"
			}
			_ = j
		}
		w.stmts = append(w.stmts, *s)
	case s.Op == OIndex || s.Op == OSet:
		// AN INDEX IS IN THE WORD BY ITS OBLIGATION: it is proven in [0, len(t)) where it is asked, or the program was refused, and a length is a word. So the conversion is the identity there,
		// whatever the interval of the sum it is: b[at + 3·p] with at <= len(b) was refused as "held in the UNSIGNED word" (indexword-2026-12-23). PlantIndexByInterval.
		s.Args[1] = w.conv(s.Args[1], rowS, PlantIndexByInterval, "an index")
		if s.Op == OSet {
			// A TABLE'S ELEMENTS ARE ρ OF ITS ELEMENT SET (ADR 0083 item 5,
			// Theorem D′): a set inside U and outside S is held in U, the same
			// i64 read unsigned, as a base-2⁶⁴ digit's is (ADR 0105)
			s.Args[2] = w.conv(s.Args[2], rowOf(w.elemU(s)), true, "a stored value")
		}
		w.stmts = append(w.stmts, *s)
	case s.Op == ONew || s.Op == ONewMap:
		s.Args[0] = w.conv(s.Args[0], rowS, true, "a size")
		w.stmts = append(w.stmts, *s)
	case s.Op == OTabulate:
		s.Args[0] = w.conv(s.Args[0], rowS, true, "a size")
		w.stmts = append(w.stmts, *s)
		recv := w.recvOf(s.Res)
		if s.Op == OTabulate && !PlantRuleElemSigned {
			// A RULE'S BODY IS ITS TABLE'S ELEMENTS, as a store's value is (ADR
			// 0083 item 5, ADR 0106): its yield is received by ρ of the table's
			// element hull, the body's image, not by the table value itself
			recv = []int{rowOf(w.elemU(s))}
		}
		outer := w.answers
		w.answers = nil // a table's elements, which are not its set
		for _, sub := range s.Sub {
			w.region(sub, recv)
		}
		w.answers = outer
	case s.Op == OIf:
		recv := w.recvOf(s.Res)
		for _, v := range s.Res {
			if w.at[v] == rowU {
				w.f.Types[v] = "u64"
			}
		}
		w.stmts = append(w.stmts, *s)
		outer := w.answers
		w.answers = s.Res
		for _, sub := range s.Sub {
			w.region(sub, recv)
		}
		w.answers = outer
	case s.Op == OLoop:
		body := s.Sub[0]
		for j, a := range s.Args {
			if j < len(body.Params) && w.rowAt(body.Params[j]) != rowE {
				s.Args[j] = received(w, a, body.Params[j], "a loop's initial value")
			}
		}
		for _, p := range body.Params {
			if w.at[p] == rowU {
				w.f.Types[p] = "u64"
			}
		}
		for _, v := range s.Res {
			if w.at[v] == rowU {
				w.f.Types[v] = "u64"
			}
		}
		w.stmts = append(w.stmts, *s)
		w.loopParams = append(w.loopParams, body.Params)
		outer := w.answers
		w.answers = s.Res
		w.region(body, w.recvOf(s.Res))
		w.answers = outer
		w.loopParams = w.loopParams[:len(w.loopParams)-1]
	case s.Op == OFn && len(s.Sub) == 1 && !PlantFnRegionUnworded:
		// A λ DURING A CALL IS A REGION OF THE CALL (ADR 0143), its statements the program's: every flow in it into a
		// declared position is converted as anywhere, a host call's SIZE_T included (a release's VirtualFree in a λ had
		// kept its int, W5, since λs at callbacks were built), and its yield is received by the claim's result
		w.stmts = append(w.stmts, *s)
		recv := []int{rowS}
		if d, _, ok := w.tg.CallbackDecl(strings.TrimPrefix(s.Type, core.CallbackPrefix)); ok {
			if ts := emit.AnswerSets(d.Result); len(ts) > 1 && len(s.Args) == 0 {
				recv = make([]int, len(ts))
				for i, t := range ts {
					recv[i] = rowS
					if r, ok := w.declares(t); ok {
						recv[i] = rowOf(r == upper)
					}
				}
			} else if r, ok := w.declares(d.Result); ok {
				recv = []int{rowOf(r == upper)}
			}
		}
		outer, answers := w.loopParams, w.answers
		w.loopParams, w.answers = nil, nil
		w.region(s.Sub[0], recv)
		w.loopParams, w.answers = outer, answers
	default:
		w.stmts = append(w.stmts, *s)
	}
}

// PlantRuleElemSigned receives a rule's body by the table value, the signed
// word, as before karatsuba-2026-11-14: TestARulesElementsAreTheUnsignedWord
// must see the refusal come back.
// PlantResidueRedecided leaves an operation whose operand a residue map changed to be decided again over ℤ on the residues,
// as before: σ written out, (u + 2^63) mod 2^64 - 2^63, is refused (TestTheSignedReadingOfAnUnsignedWordCompiles).
var PlantResidueRedecided bool

var PlantRuleElemSigned bool

// elemU says the table a store or a rule makes has its element set in U and
// not in S, so its elements are held in the unsigned word: the hull of what its
// flow class stores (Theorem D′), the fact of the table after the store, which
// includes the stored value; a rule's, its body's image.
func (w *words) elemU(s *Stmt) bool {
	if len(s.Res) != 1 || int(s.Res[0]) >= len(w.fs) {
		return false
	}
	return w.holdsU(s.Res[0]) || w.classU[s.Res[0]]
}

// holdsU says what is known of t's own entries is in U and not in S.
func (w *words) holdsU(t V) bool {
	x := w.fs[t]
	return !holdsTables(w.tg, w.f, t) && x.hasEl && x.el.within(ep{}, u64Max) && !x.el.within(w.s, w.S)
}

// classes finds the tables that are one with another whose entries are held in the unsigned word, by a choice, a loop or a table that holds them both. The types are given to a class at the end (final.go), and what was put in a table was
// left an int where that one alone needs no more: `t = if c { array { 7 } } else { array { b + k : … } }` was Go that Go refuses (wordclass-2026-12-29). The types are asked here of a copy, before anything is rewritten.
func (w *words) classes() {
	if PlantElemWordOfOneTable || w.tg.HostType("u64") == w.tg.HostType("int") { // where both words are one type of the host, either is right
		return
	}
	tables, us := 0, 0
	for v, ty := range w.f.Types {
		if isTableType(ty) && v < len(w.fs) && w.fs[v].hasEl {
			tables++
			if w.holdsU(V(v)) {
				us++
			}
		}
	}
	if us == 0 || us == tables {
		return
	}
	c := w.f.Clone()
	c.facts = w.fs
	if finalTypes(w.tg, c) != nil {
		return // it is refused at the end, in the same words
	}
	w.classU = map[V]bool{}
	for v, ty := range c.Types {
		if isTableType(ty) && w.isU(ElemOf(w.tg, unbuffer(ty))) {
			w.classU[V(v)] = true
		}
	}
}

func isTableType(ty string) bool {
	return strings.HasPrefix(ty, "array ") || strings.HasPrefix(ty, "buffer ")
}

// PlantElemWordOfOneTable asks a table alone, as before (TestTablesThatAreOneAreOfOneWord).
var PlantElemWordOfOneTable bool

func (w *words) recvOf(res []V) []int {
	out := make([]int, len(res))
	for j, v := range res {
		out[j] = w.rowAt(v)
	}
	return out
}

// rowAt is v's row: the unsigned word, the signed one, or the double word, whose join takes a word of either as it is, the printer extending it by its type (ADR 0153): an
// unsigned word yielded beside a signed one into a join E holds was converted to the signed word and refused (guards-2026-12-13). PlantDoubleJoinsWords.
func (w *words) rowAt(v V) int {
	if w.dbl == nil {
		w.dbl = Doubles(w.f)
	}
	if w.dbl[v] && !PlantDoubleJoinsWords {
		return rowE
	}
	return rowOf(w.at[v] == rowU)
}

// PlantWidenedFromOneWord widens a value of the unsigned word as the signed one's, and it is refused (TestGuardsOverTheIntegers).
var PlantWidenedFromOneWord bool

// PlantDoubleJoinsWords converts what a join of the double word's takes to the signed word (TestAJoinOfTwoWordsIsTheIntegers).
var PlantDoubleJoinsWords bool

// WordOps counts the unsigned word's operations and conversions in f, as the
// note reports them: what the selection left.
func WordOps(f *Func) int {
	n := 0
	f.Walk(func(r *Region) {
		for _, s := range r.Stmts {
			if s.Op == OCall && (s.Name == "u64-of" || s.Name == "int-of-u64" || isWordName(s.Name)) {
				n++
			}
		}
	})
	return n
}

func isWordName(name string) bool {
	for _, w := range wordOp {
		if w == name {
			return true
		}
	}
	return false
}

// PlantPiFault keeps the πs a decided comparison stated, which its constant no
// longer implies: TestAComparisonTheFactsDecideIsItsValue must see W6 refuse.
var PlantPiFault bool

// PlantDecidedFault refuses a comparison the facts decide, as the pass did:
// TestAComparisonTheFactsDecideIsItsValue must then see the refusal.
var PlantDecidedFault bool

// decided is x op y's truth value when the intervals decide it, whatever the
// operands are inside them: x < y is true when x's greatest is below y's
// least, and false when x's least is at or above y's greatest. nil otherwise.
func decided(op Op, x, y iv) *bool {
	if x.bot || y.bot {
		return nil
	}
	t, f := true, false
	below := func(a, b iv) bool { return !a.phi && !b.nlo && a.hi.lt(b.lo) }  // every a < every b
	atMost := func(a, b iv) bool { return !a.phi && !b.nlo && a.hi.le(b.lo) } // every a ≤ every b
	switch op {
	case OLt:
		switch {
		case below(x, y):
			return &t
		case atMost(y, x):
			return &f
		}
	case OLe:
		switch {
		case atMost(x, y):
			return &t
		case below(y, x):
			return &f
		}
	case OGt:
		return decided(OLt, y, x)
	case OGe:
		return decided(OLe, y, x)
	case OEq:
		if below(x, y) || below(y, x) {
			return &f
		}
	case ONe:
		if below(x, y) || below(y, x) {
			return &t
		}
	}
	return nil
}

// orderAcross is an order between u of the unsigned word and k of the signed one that may be negative (ADR 0254). No word holds both, and the
// order needs none that does: ℤ is its negatives below its naturals, and u is a natural, so
//
//	u < k  ⟺  0 ≤ k ∧ u <ᵤ k        (and ≤, =, whose value is false at k < 0)
//	u > k  ⟺  k < 0 ∨ u >ᵤ k        (and ≥, ≠, true there)
//
// where k ≥ 0 is in both words, and q(k), its residue, is k. The guard is the comparison's value as a decided one's is a constant, so a π that states
// the comparison is dropped the same way (dropUnimplied), what it proved having been read.
func (w *words) orderAcross(s *Stmt) {
	u, k, op := s.Args[0], s.Args[1], s.Op
	if w.at[k] == rowU {
		u, k, op = k, u, map[Op]Op{OLt: OGt, OGt: OLt, OLe: OGe, OGe: OLe, OEq: OEq, ONe: ONe}[op]
	}
	w.rewrote++
	w.answered = true
	dual, sign := op == OGt || op == OGe || op == ONe, OGe
	if dual {
		sign = OLt
	}
	zero, test := w.fresh("int"), w.fresh("bool")
	w.stmts = append(w.stmts, Stmt{Op: OConst, Lit: core.Int(0), Res: []V{zero}}, Stmt{Op: sign, Args: []V{k, zero}, Res: []V{test}})
	outer := w.stmts
	w.stmts = nil
	among, below := w.fresh("bool"), w.fresh("bool")
	k = w.conv(k, rowU, false, "an operand")
	w.call(&Stmt{Op: op, Args: []V{u, k}, Res: []V{among}, Src: s.Src}, w.upperRow().ops[op], []V{u, k})
	nat := &Region{Stmts: w.stmts, T: TYield, Args: []V{among}}
	neg := &Region{Stmts: []Stmt{{Op: OConst, Lit: core.Bool(dual != PlantOrderSignUnread), Res: []V{below}}}, T: TYield, Args: []V{below}}
	arms := []*Region{nat, neg}
	if dual {
		arms = []*Region{neg, nat}
	}
	w.stmts = append(outer, Stmt{Op: OIf, Args: []V{test}, Sub: arms, Res: s.Res, Src: s.Src})
}

// PlantOrderOfTwoWords refuses an order between the two words, as before ADR 0254 (TestAnOrderAcrossTheWords).
var PlantOrderOfTwoWords bool

// PlantOrderSignUnread answers for a negative k as for its residue, 2⁶⁴ + k, above every u: u < −1 is then true (TestAnOrderAcrossTheWords).
var PlantOrderSignUnread bool

// signedRange says ty is a range inside the target's signed word with a
// negative end, so not inside the unsigned word's: a parameter an unsigned
// value reaches only converted (a C int's). A range of naturals inside the
// signed word, a DWORD's, is inside both words, and the value flows as it is.
func (w *words) signedRange(ty string) bool {
	lo, hi, ok := core.IntRangeBig(ty)
	return ok && lo != nil && hi != nil && lo.Sign() < 0 && lo.Cmp(big.NewInt(w.tg.Word.Lo)) >= 0 && hi.Cmp(big.NewInt(w.tg.Word.Hi)) <= 0
}

// PlantCStmtUUnconverted leaves a value unconverted at a `void` C function's
// unsigned parameter, as before: ι_S was stated there and ι_U was not, and W5
// refused RtlZeroMemory's SIZE_T where the argument's interval was not in both
// words (TestAVoidCallsUnsignedArgumentIsConverted).
var PlantCStmtUUnconverted bool

// PlantTheUnconverted leaves a proven ascription's operand in its own
// realization, as before: `s ∈ 0..10 = a + b` with a + b held in U reaches the
// result through eraseThe as a u64, and W5 refuses the function
// (TestAProvenAscriptionConvertsItsOperand).
var PlantTheUnconverted bool

// PlantFnRegionUnworded leaves a λ's region unwalked by the words pass, as before: a release in a λ handed VirtualFree an
// int where its size is SIZE_T, W5 (TestATableACallbackReadsLivesToItsCall).
var PlantFnRegionUnworded bool
