package ir

import (
	"fmt"
	"math/big"

	"oroboros/core"
	"oroboros/emit"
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
	w := &words{tg: tg, f: f, fs: fs, u: map[V]bool{}, s: ei(tg.Word.Lo), S: ei(tg.Word.Hi), convOf: map[V]V{}, keep: keep}
	w.choose()
	if !w.any {
		return false, nil
	}
	w.rewrite()
	if w.err != nil {
		return false, w.err
	}
	dropDecidedPis(f, w.decidedGuards, w.decidedPairs)
	if w.rewrote == 0 && w.retyped == 0 {
		return false, nil
	}
	Canonicalize(f)
	f.facts = nil
	return true, nil
}

type words struct {
	tg    *emit.Target
	f     *Func
	fs    []fact
	u     map[V]bool // the values realized in U
	s, S  ep         // the signed word's ends
	any   bool
	err   error
	stmts []Stmt // the region being rebuilt
	// loopParams is the stack of enclosing loops' parameters, which a
	// continue's arguments are received in; region rebuilds one region.
	loopParams [][]V
	region     func(r *Region, recv []bool)
	// convOf is each conversion's source. The residue maps between U and S
	// are mutually inverse bijections, so a conversion of a conversion back is
	// its source: u64-of ∘ int-of-u64 is the identity on U, and the reverse on
	// S.
	convOf map[V]V
	// dbl are the double word's values (ADR 0105), whose operations are left
	// as they are
	dbl map[V]bool
	// decidedGuards are the comparisons the facts decided, now constants, and
	// decidedPairs their operands, the literal a π may have stated.
	decidedGuards map[V]bool
	decidedPairs  [][2]V
	// keep: the realization of every value is its type's (SelectWordsOnImage)
	keep bool
	// rewrote counts conversions inserted and operations moved into U;
	// retyped, values whose type is set to their chosen realization.
	rewrote, retyped int
}

func (w *words) isU(ty string) bool { return w.tg.ValueType(ty) == core.U64Type }

// has reports a primitive this target declares.
func (w *words) has(name string) bool { _, ok := w.tg.Prims[name]; return ok }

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
	for _, p := range f.Params {
		if w.isU(f.Types[p]) || f.Types[p] == "u64" {
			w.u[p] = true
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
				p := w.tg.Prims[s.Name]
				for j, v := range s.Res {
					ty := p.Result
					if len(p.Results) >= 2 && j < len(p.Results) {
						ty = p.Results[j]
					}
					if w.isU(ty) {
						w.u[v] = true
					}
				}
				continue
			}
			for _, v := range s.Res {
				if w.integer(v) && !w.inS(v) && w.inU(v) {
					w.u[v] = true
				}
			}
			if s.Op == OLoop {
				for _, p := range s.Sub[0].Params {
					if w.integer(p) && !w.inS(p) && w.inU(p) {
						w.u[p] = true
					}
				}
			}
		}
	})
	for v, of := range pis {
		for {
			if o, ok := pis[of]; ok {
				of = o
				continue
			}
			break
		}
		w.u[v] = w.u[of]
	}
	// ON ι's IMAGE the type already is the representation: kept.
	if w.keep {
		w.u = map[V]bool{}
		for v := 0; v < f.NV(); v++ {
			if x := V(v); w.integer(x) && (w.isU(f.Types[x]) || f.Types[x] == "u64") {
				w.u[x] = true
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
		case w.u[x] && !isU:
			f.Types[x] = "u64"
			w.retyped++
		case !w.u[x] && isU:
			f.Types[x] = "int"
			w.retyped++
		}
	}
	// ON ι's IMAGE a declared position may disagree with a value no selection
	// made U, so the rewrite always runs; it reports whether it converted.
	w.any = len(w.u) > 0 || w.retyped > 0 || w.keep
}

// fresh is a new value of the given type.
func (w *words) fresh(ty string) V {
	w.rewrote++
	v := V(len(w.f.Types))
	w.f.Types = append(w.f.Types, ty)
	w.fs = append(w.fs, fact{v: ivTop})
	return v
}

// conv returns v in realization toU, emitting a conversion into w.stmts when
// v is in the other one. declared says membership is an OBLIGATION: into a
// declaration, and into a join (a result, a loop variable, a stored value),
// whose incoming fact lies in the receiver's, so the conversion is the
// identity unless the receiver itself is unbounded, where a silent residue
// would change the integer. Only an operand of + − · converts freely, by the
// homomorphism.
func (w *words) conv(v V, toU bool, declared bool, where string) V {
	if v < 0 || !w.integer(v) || w.u[v] == toU {
		return v
	}
	if src, ok := w.convOf[v]; ok && w.u[src] == toU {
		return src // a conversion back cancels
	}
	if toU {
		if declared && !w.inU(v) && w.err == nil {
			w.err = fmt.Errorf("%s is %s, which is not inside [0, 18446744073709551615], the unsigned word "+
				"it is declared in (ADR 0026, ADR 0033); prove it non-negative and below 2^64", where, termShow(w.fs[v].v))
		}
		out := w.fresh("u64")
		w.stmts = append(w.stmts, Stmt{Op: OCall, Name: "u64-of", Args: []V{v}, Res: []V{out}})
		w.u[out] = true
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
	out := w.fresh("int")
	w.stmts = append(w.stmts, Stmt{Op: OCall, Name: "int-of-u64", Args: []V{v}, Res: []V{out}})
	w.convOf[out] = v
	return out
}

// wordBit are the operations ADR 0082 added that descend to ℤ/2⁶⁴, by their
// name in the unsigned word.
var wordBit = map[Op]string{OAnd: "u64&", OOr: "u64|", OXor: "u64^", OShl: "u64<<"}

var wordOp = map[Op]string{OAdd: "u64+", OSub: "u64-", OMul: "u64*", ODiv: "u64/", ORem: "u64%",
	OEq: "u64=", OLt: "u64<", OLe: "u64<=", OGt: "u64>", OGe: "u64>="}

// rewrite rebuilds every region, statement by statement.
func (w *words) rewrite() {
	var region func(r *Region, recv []bool)
	// recv: for a region's yields/breaks, the realization each exit value is
	// received in (nil: decided by the terminator's own receiver below).
	region = func(r *Region, recv []bool) {
		for _, pi := range r.Pis {
			if w.u[pi.V] {
				w.f.Types[pi.V] = "u64"
			}
		}
		outer := w.stmts
		w.stmts = nil
		for i := range r.Stmts {
			s := r.Stmts[i]
			w.stmt(&s)
		}
		// terminators
		switch r.T {
		case TYield, TBreak:
			for j, a := range r.Args {
				if j < len(recv) {
					r.Args[j] = w.conv(a, recv[j], true, "a result")
				}
			}
		case TContinue:
			if len(w.loopParams) > 0 {
				ps := w.loopParams[len(w.loopParams)-1]
				for j, a := range r.Args {
					if j < len(ps) {
						r.Args[j] = w.conv(a, w.u[ps[j]], true, "a loop variable")
					}
				}
			}
		}
		r.Stmts = w.stmts
		w.stmts = outer
		if r.T == TBranch {
			region(r.Then, recv)
			region(r.Else, recv)
		}
	}
	w.region = region
	resU := make([]bool, len(w.f.Results))
	for j, ty := range w.f.Results {
		resU[j] = w.isU(ty) || ty == "u64"
	}
	region(w.f.Body, resU)
}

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
		if w.dbl[a] {
			w.stmts = append(w.stmts, *s)
			return
		}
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
		s.Args[0] = w.conv(s.Args[0], w.u[s.Res[0]], false, "an ascription")
		w.stmts = append(w.stmts, *s)
		return
	case (s.Op == OAdd || s.Op == OSub || s.Op == OMul) && s.Name == "" && len(s.Res) == 1:
		toU := w.u[s.Res[0]]
		for j, a := range s.Args {
			s.Args[j] = w.conv(a, toU, false, "an operand")
		}
		if toU {
			s.Op, s.Mode, s.Name = OCall, MNone, wordOp[s.Op]
			w.f.Types[s.Res[0]] = "u64"
			w.rewrote++
		}
		w.stmts = append(w.stmts, *s)
	case s.Op == OShr && s.Mode != MWrap && len(s.Args) == 2 && len(s.Res) == 1 &&
		(w.u[s.Args[0]] || w.inU(s.Args[0]) && !w.inS(s.Args[0])) && w.has("u64>>"):
		// ⌊a/2ᵏ⌋ OF A VALUE IN U is computed there, by the logical shift: on a
		// non-negative a it is the floor, and it does not leave U.
		a := w.conv(s.Args[0], true, true, "an operand of shr")
		k := w.conv(s.Args[1], false, true, "a shift count")
		res := s.Res[0]
		w.rewrote++
		if w.u[res] {
			w.f.Types[res] = "u64"
			w.stmts = append(w.stmts, Stmt{Op: OCall, Name: "u64>>", Args: []V{a, k}, Res: []V{res}, Src: s.Src})
			return
		}
		q := w.fresh("u64")
		w.u[q] = true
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
		if name, ok := wordBit[s.Op]; ok && w.u[s.Res[0]] && s.Mode != MWrap && w.has(name) {
			for j, a := range s.Args {
				count := s.Op == OShl && j == 1
				s.Args[j] = w.conv(a, !count, count, "an operand of "+s.Op.String())
			}
			s.Op, s.Mode, s.Name = OCall, MNone, name
			w.f.Types[s.Res[0]] = "u64"
			w.rewrote++
			w.stmts = append(w.stmts, *s)
			return
		}
		for j, a := range s.Args {
			free := descends && !(s.Op == OShl && j == 1)
			s.Args[j] = w.conv(a, false, !free, "an operand of "+s.Op.String())
		}
		if w.u[s.Res[0]] && w.err == nil {
			w.err = fmt.Errorf("the result of %s is %s, in the unsigned word and outside the signed one, where "+
				"%s is not built (ADR 0082); keep it below 2^63, or reduce it with `mod 2^64`",
				s.Op, termShow(w.fs[s.Res[0]].v), s.Op)
		}
		w.stmts = append(w.stmts, *s)
	case s.Op == ONeg && len(s.Res) == 1:
		s.Args[0] = w.conv(s.Args[0], false, false, "an operand")
		w.u[s.Res[0]] = false
		w.stmts = append(w.stmts, *s)
	case (s.Op == ODiv || s.Op == ORem || s.Op.IsCmp()) && s.Name == "" && len(s.Args) == 2:
		a, b := s.Args[0], s.Args[1]
		bothS := (!w.integer(a) || w.inS(a)) && (!w.integer(b) || w.inS(b))
		bothU := w.integer(a) && w.integer(b) && w.inU(a) && w.inU(b)
		switch {
		case bothS && !w.u[a] && !w.u[b]:
			w.stmts = append(w.stmts, *s)
		case bothS:
			s.Args[0], s.Args[1] = w.conv(a, false, false, "an operand"), w.conv(b, false, false, "an operand")
			w.stmts = append(w.stmts, *s)
		case bothU && s.Op != ONe:
			s.Args[0], s.Args[1] = w.conv(a, true, false, "an operand"), w.conv(b, true, false, "an operand")
			name := wordOp[s.Op]
			w.rewrote++
			if s.Op.IsCmp() {
				s.Op, s.Mode, s.Name = OCall, MNone, name
				w.stmts = append(w.stmts, *s)
				return
			}
			// the quotient or remainder is in U; converted back where its own
			// value is realized in S
			res := s.Res[0]
			if w.u[res] {
				s.Op, s.Mode, s.Name = OCall, MNone, name
				w.f.Types[res] = "u64"
				w.stmts = append(w.stmts, *s)
				return
			}
			q := w.fresh("u64")
			w.u[q] = true
			w.stmts = append(w.stmts, Stmt{Op: OCall, Name: name, Args: s.Args, Res: []V{q}})
			w.stmts = append(w.stmts, Stmt{Op: OCall, Name: "int-of-u64", Args: []V{q}, Res: []V{res}})
			w.convOf[res] = q
		case s.Op.IsCmp() && len(s.Res) == 1 && (w.u[a] || w.u[b]) && decided(s.Op, w.fs[a].v, w.fs[b].v) != nil && !PlantDecidedFault:
			// A COMPARISON THE FACTS DECIDE needs no word holding both operands:
			// x ∈ [0, 2⁶⁴) against c < 0 is x < c false whatever x is. It is
			// its truth value, a constant (render's sign test on a U value).
			// Only where a U value is involved, which is where it would be
			// refused: elsewhere the comparison is left for the decision.
			w.rewrote++
			if w.decidedGuards == nil {
				w.decidedGuards = map[V]bool{}
			}
			w.decidedGuards[s.Res[0]] = true
			w.decidedPairs = append(w.decidedPairs, [2]V{a, b})
			w.stmts = append(w.stmts, Stmt{Op: OConst, Lit: core.Bool(*decided(s.Op, w.fs[a].v, w.fs[b].v)), Res: s.Res, Src: s.Src})
		default:
			// NO REALIZATION HOLDS BOTH (a value past 2⁶³ against a possibly
			// negative one): q preserves order and division in neither, so the
			// operation has no word-width meaning. Refused by name when a U
			// value is involved; otherwise left for the decision.
			if (w.u[a] || w.u[b]) && w.err == nil {
				w.err = fmt.Errorf("a %s of %s against %s: one is held in the unsigned word and the other "+
					"may be negative, and no realization holds both (ADR 0026, ADR 0033). The two agree only "+
					"modulo 2^64, which preserves neither order nor division; prove both in one word, or compare "+
					"in two parts", s.Op, termShow(w.fs[a].v), termShow(w.fs[b].v))
			}
			w.stmts = append(w.stmts, *s)
		}
	case s.Op == OCall:
		p := w.tg.Prims[s.Name]
		for j, a := range s.Args {
			if j >= len(p.Args) {
				continue
			}
			ty := p.Args[j]
			switch {
			case p.Kind == "stmt":
				// a template statement's first argument is its value; a C
				// function's are its arguments, a `void` one's too (ADR 0094),
				// and an unsigned value reaches a C int only converted
				switch {
				case p.CSym != "" && w.isU(ty) && !PlantCStmtUUnconverted:
					s.Args[j] = w.conv(a, true, true, fmt.Sprintf("argument %d of %s", j+1, s.Name))
				case p.CSym != "" && w.signedRange(ty) && !PlantCStmtUnconverted:
					s.Args[j] = w.conv(a, false, true, fmt.Sprintf("argument %d of %s", j+1, s.Name))
				}
			case w.isU(ty):
				s.Args[j] = w.conv(a, true, true, fmt.Sprintf("argument %d of %s", j+1, s.Name))
			case ty == "int" || w.tg.ValueType(ty) == "int" || w.signedRange(ty) && !PlantCStmtUnconverted:
				// a range with a negative end inside the signed word, a C
				// int's: the value converted where it is proven there,
				// refused otherwise
				s.Args[j] = w.conv(a, false, true, fmt.Sprintf("argument %d of %s", j+1, s.Name))
			}
		}
		for j, v := range s.Res {
			if w.u[v] {
				w.f.Types[v] = "u64"
			}
			_ = j
		}
		w.stmts = append(w.stmts, *s)
	case s.Op == OIndex || s.Op == OSet:
		s.Args[1] = w.conv(s.Args[1], false, true, "an index")
		if s.Op == OSet {
			// A TABLE'S ELEMENTS ARE ρ OF ITS ELEMENT SET (ADR 0083 item 5,
			// Theorem D′): a set inside U and outside S is held in U, the same
			// i64 read unsigned, as a base-2⁶⁴ digit's is (ADR 0105)
			s.Args[2] = w.conv(s.Args[2], w.elemU(s), true, "a stored value")
		}
		w.stmts = append(w.stmts, *s)
	case s.Op == ONew || s.Op == ONewMap:
		s.Args[0] = w.conv(s.Args[0], false, true, "a size")
		w.stmts = append(w.stmts, *s)
	case s.Op == OBuild || s.Op == OTabulate || s.Op == OBuildMap:
		s.Args[0] = w.conv(s.Args[0], false, true, "a size")
		w.stmts = append(w.stmts, *s)
		recv := w.recvOf(s.Res)
		if s.Op == OTabulate && !PlantRuleElemSigned {
			// A RULE'S BODY IS ITS TABLE'S ELEMENTS, as a store's value is (ADR
			// 0083 item 5, ADR 0106): its yield is received by ρ of the table's
			// element hull, the body's image, not by the table value itself
			recv = []bool{w.elemU(s)}
		}
		for _, sub := range s.Sub {
			w.region(sub, recv)
		}
	case s.Op == OIf:
		recv := w.recvOf(s.Res)
		for _, v := range s.Res {
			if w.u[v] {
				w.f.Types[v] = "u64"
			}
		}
		w.stmts = append(w.stmts, *s)
		for _, sub := range s.Sub {
			w.region(sub, recv)
		}
	case s.Op == OLoop:
		body := s.Sub[0]
		for j, a := range s.Args {
			if j < len(body.Params) {
				s.Args[j] = w.conv(a, w.u[body.Params[j]], true, "a loop's initial value")
			}
		}
		for _, p := range body.Params {
			if w.u[p] {
				w.f.Types[p] = "u64"
			}
		}
		for _, v := range s.Res {
			if w.u[v] {
				w.f.Types[v] = "u64"
			}
		}
		w.stmts = append(w.stmts, *s)
		w.loopParams = append(w.loopParams, body.Params)
		w.region(body, w.recvOf(s.Res))
		w.loopParams = w.loopParams[:len(w.loopParams)-1]
	default:
		w.stmts = append(w.stmts, *s)
	}
}

// PlantRuleElemSigned receives a rule's body by the table value, the signed
// word, as before karatsuba-2026-11-14: TestARulesElementsAreTheUnsignedWord
// must see the refusal come back.
var PlantRuleElemSigned bool

// elemU says the table a store or a rule makes has its element set in U and
// not in S, so its elements are held in the unsigned word: the hull of what its
// flow class stores (Theorem D′), the fact of the table after the store, which
// includes the stored value; a rule's, its body's image.
func (w *words) elemU(s *Stmt) bool {
	if len(s.Res) != 1 || int(s.Res[0]) >= len(w.fs) {
		return false
	}
	x := w.fs[s.Res[0]]
	return x.hasEl && x.el.within(ep{}, u64Max) && !x.el.within(w.s, w.S)
}

func (w *words) recvOf(res []V) []bool {
	out := make([]bool, len(res))
	for j, v := range res {
		out[j] = w.u[v]
	}
	return out
}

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

// dropDecidedPis drops the π-parameters whose literal is a comparison the facts
// decided (Theorem E): a π states a literal its arm's guard implies, and a
// guard that is, or is a connective over, a constant no longer implies it,
// though the facts make it true. So every π of a branch on a decided guard, and
// every π stating a decided comparison's operands (x rel c, either order), as
// one of a disjunction's literals does. A π is a renaming with a fact, so its
// uses become the value it renamed; dropping a fact only weakens, never unsounds.
func dropDecidedPis(f *Func, guards map[V]bool, pairs [][2]V) {
	if len(guards) == 0 || PlantPiFault {
		return
	}
	ren := map[V]V{}
	drop := func(r *Region) {
		if r == nil {
			return
		}
		for _, pi := range r.Pis {
			ren[pi.V] = pi.Of
		}
		r.Pis = nil
	}
	stated := func(pi Pi) bool {
		for _, p := range pairs {
			if pi.Of == p[0] && pi.Other == p[1] || pi.Of == p[1] && pi.Other == p[0] {
				return true
			}
		}
		return false
	}
	f.Walk(func(r *Region) {
		var keep []Pi
		for _, pi := range r.Pis {
			if stated(pi) {
				ren[pi.V] = pi.Of
				continue
			}
			keep = append(keep, pi)
		}
		r.Pis = keep
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OIf && len(s.Args) == 1 && guards[s.Args[0]] {
				for _, sub := range s.Sub {
					drop(sub)
				}
			}
		}
		if r.T == TBranch && guards[r.Cond] {
			drop(r.Then)
			drop(r.Else)
		}
	})
	renameAway(f, ren)
}

// signedRange says ty is a range inside the target's signed word with a
// negative end, so not inside the unsigned word's: a parameter an unsigned
// value reaches only converted (a C int's). A range of naturals inside the
// signed word, a DWORD's, is inside both words, and the value flows as it is.
func (w *words) signedRange(ty string) bool {
	lo, hi, ok := core.IntRangeBig(ty)
	return ok && lo != nil && hi != nil && lo.Sign() < 0 && lo.Cmp(big.NewInt(w.tg.Word.Lo)) >= 0 && hi.Cmp(big.NewInt(w.tg.Word.Hi)) <= 0
}

// PlantCStmtUnconverted leaves an unsigned value unconverted at a C
// function's narrow signed parameter, a `void` one's included, as before: W5
// then refuses PostQuitMessage(w) with w proven in 0..99
// (TestAWindowRunsItsMessageLoop).
var PlantCStmtUnconverted bool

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
