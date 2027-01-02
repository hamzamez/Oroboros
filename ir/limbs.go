package ir

import (
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE FIXED-LIMB RUNG, ON THE IR (ADR 0035).
//
// SelectBig chooses the values held exactly and writes the host's shape:
// `big+ − · / %`, `big%-small`, the comparisons, `big-of` and `decimal`. On the
// fixed-limb rung each of those is an INSTANCE of a lemma of the limb library
// (emit.LimbFunc), checked once per width: this pass replaces each call by its
// instance, inlined. Inlining is substitution into a verified body, so what is
// left to decide at the site is only what depends on the site, the word
// arithmetic under the site's facts, and the decision taken again decides it.
//
// Two shapes are chosen by FACTS:
//   - a product or a quotient by a widened word k with k ∈ [0, 2²⁸) is one pass,
//     `mul-small` or `div-small`, where `limb·k + carry` stays under 2⁵³;
//   - `big-of v` is `of`, whose limbs are v's digits in base 2²⁴, which is a
//     representation of v iff v ≥ 0. Limbs hold a MAGNITUDE (ADR 0029), so a
//     widened value that may be negative is refused, naming its interval.
//
// An operation with no instance (a quotient or remainder by a bignum) returns
// ErrNoLimbForm; a driver then takes the host's bignum for the program where
// the target has one.

// PlantRenderEverywhere renders through the limb library on every target, a
// host bignum or not: a witness that render agrees with each host's numeral.
var PlantRenderEverywhere = false

// PlantSignFault takes the magnitude's `add` for a signed sum, ignoring the
// signs: TestASignedSumIsTheGroupCompletions must see the wrong numeral.
var PlantSignFault bool

// PlantInlineAll inlines every K(ℕ*) instance, as before ADR 0101: a
// measurement's baseline.
var PlantInlineAll bool

// PlantNoInlineFallback refuses a program whose K(ℕ*) instance cannot be a
// function, as ADR 0101 did, instead of inlining it (ADR 0102, P4).
var PlantNoInlineFallback bool

// PlantNatFault takes K(ℕ*)'s sum for its difference:
// TestAnUnboundedDifferenceIsTheNumeralsOfAnyLength must see the wrong numeral.
var PlantNatFault bool

// PlantNoMulAdd keeps a sum and the product by a word it alone reads as two instances, as before (TestAProductIntoItsSum).
var PlantNoMulAdd bool

// PlantNoNatFallback keeps a bounded program the fixed limbs cannot finish on
// them, refused: TestABoundedQuotientMovesToTheNumeralsOfAnyLength must see the
// refusal.
var PlantNoNatFallback bool

// signedLimb is each magnitude instance's form on Z(V_n) (ADR 0098).
var signedLimb = map[string]string{
	"of": "sof", "add": "sadd", "sub": "ssub", "mul": "smul", "mul-small": "smul-small",
	"div-small": "sdiv-small", "rem-small": "srem-small",
	"lt": "slt", "le": "sle", "gt": "sgt", "ge": "sge", "eq": "seq", "render": "srender",
}

// PlantNumeralOnFixedLimbs lets a definition on fixed limbs read a kept
// definition's numeral as its own limbs: the third witness of
// TestAKeptNumeralIsAnIntegerAtItsCallers must not answer.
var PlantNumeralOnFixedLimbs bool

// ErrNoLimbForm says the limb library has no instance for an operation.
var ErrNoLimbForm = errors.New("the limb library has no form for an operation")

// smallWord is the largest one-pass multiplier or divisor, 2²⁸ − 1.
var smallWord = ei(1<<28 - 1)

// PlantBegunOnItsOwnLimbs lets a process read what it is begun with in limbs of a width it chose alone, so the number is another (TestAMessagesNumberIsHeldBySet).
var PlantBegunOnItsOwnLimbs bool

// PlantReceivedDigitsSigned takes the digits of a number received for signed words: one past 2⁶³ is read as another (TestAMessagesNumberIsHeldBySet).
var PlantReceivedDigitsSigned bool

// PlantBegunWithWords reads the digits of what a process is begun with as signed words, so nothing computed of it is proven to fit (TestAMessagesNumberIsHeldBySet).
var PlantBegunWithWords bool

// LowerLimbs replaces f's bignum operations by instances of the limb library at
// the width the program's one set gives (emit.LimbWidth), or, for an unbounded
// set (rung.Var), by instances of K(ℕ*), numerals of any length (ADR 0099),
// which are signed by construction and have no width. It reports how many it
// replaced.
// natBit is each of ADR 0082's operations' definition on K(ℕ*).
var natBit = map[string]string{"big&": "band", "big|": "bor", "big⊕": "bxor", "big~": "bnot",
	"big<<": "bshl", "big>>": "bshr", "big-mod": "bmod"}

func LowerLimbs(tg *emit.Target, f *Func, rung emit.BigPlan) (int, error) {
	bits, signed, nat := rung.Bits, rung.Signed, rung.Var
	n, lim := emit.LimbWidth(bits)
	// a map of numerals first, so what follows reads its values as a table's elements (mapnum.go): a read joined with a
	// constant is a choice among borrows (bigconst.go)
	splitMaps := func() error {
		if split, err := splitNumeralMaps(tg, f); err != nil {
			return err
		} else if split && !nat {
			return fmt.Errorf("%w: a map of integers past the word", ErrNoLimbForm)
		}
		return nil
	}
	if !PlantMapSplitLate {
		if err := splitMaps(); err != nil {
			return 0, err
		}
	}
	// A CONSTANT HELD EXACTLY (ADR 0157): on K(ℕ*) its numeral, in read-only
	// data, a table no birth makes and no death releases; on fixed limbs, whose
	// layout is the instance's own, its spine, as before
	numConsts := map[V]bool{}
	read := map[V]bool{}
	if nat && !PlantConstantSpined {
		read = onlyBorrowed(f)
		f.Walk(func(r *Region) {
			for _, s := range r.Stmts {
				if _, ok := ConstValue(s.Lit); ok && s.Op == OConst && len(s.Res) == 1 && f.Types[s.Res[0]] == core.BigType &&
					(read[s.Res[0]] || PlantStaticNumeralEscapes) {
					numConsts[s.Res[0]] = true
				}
			}
		})
	}
	spineConsts(f, numConsts)
	if PlantMapSplitLate {
		if err := splitMaps(); err != nil {
			return 0, err
		}
	}
	zeros, err := numeralTables(f, nat) // after the spines, which write the statements anew
	if err != nil {
		return 0, err
	}
	fs := analyse(tg, f)
	def := map[V]*Stmt{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
		}
	})
	// widened is k when v = big-of k with k ∈ [0, 2²⁸), the one-pass bound of
	// the fixed limbs' base 2³²; product is the same for a product's operand,
	// which on K(ℕ*), base B = 2^dbits, is any digit: a·k + c ≤ (B − 1)² +
	// (B − 1) is the double word's (ADR 0103, 0124). At 64 bits a digit is
	// any natural word; at 32, a natural below 2³².
	widenedTo := func(v V, bound ep) (V, bool) {
		s := def[v]
		if s == nil || s.Op != OCall || s.Name != "big-of" || len(s.Args) != 1 {
			return -1, false
		}
		k := s.Args[0]
		return k, fs[k].v.within(ep{}, bound)
	}
	widened := func(v V) (V, bool) { return widenedTo(v, smallWord) }
	productBound := smallWord
	if nat {
		productBound = digitMax(tg)
	}
	product := func(v V) (V, bool) { return widenedTo(v, productBound) }
	// THE PLAN: for each call, the instance and its arguments.
	type use struct {
		fn   string
		args []V
	}
	plan := map[*Stmt]use{}
	var widenings []*Stmt
	if f.Process && !nat && !PlantBegunOnItsOwnLimbs {
		for _, p := range f.Params {
			if tg.ValueType(f.Types[p]) == core.BigType { // and what it is begun with was written by who started it
				return 0, fmt.Errorf("%w: a process is begun with a numeral of any length, and not limbs of its own width", ErrNoLimbForm)
			}
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall || err != nil {
				continue
			}
			// A KEPT DEFINITION'S NUMERAL (keep.go's keptNumerals) is K(ℕ*)'s,
			// with no width: fixed limbs would read its digits as theirs
			if !nat && wideMessage(tg, s) {
				err = fmt.Errorf("%w: a message holds a numeral of any length, and not limbs of this function's width", ErrNoLimbForm)
				continue
			}
			if !nat && keptNumeral(tg, s.Name) && !PlantNumeralOnFixedLimbs {
				err = fmt.Errorf("%w: %s's result is a numeral of any length, read on fixed limbs", ErrNoLimbForm, s.Name)
				continue
			}
			switch s.Name {
			case "big-of", "big-of-u64":
				widenings = append(widenings, s)
			case "big-unsigned":
				if nat {
					plan[s] = use{"unsigned", s.Args}
				} else {
					err = fmt.Errorf("%w: a value above the word brought back into it, from fixed limbs", ErrNoLimbForm)
				}
			case "big-word":
				// r onto the word (ADR 0079 item 4): K(ℕ*)'s one digit and its
				// sign; fixed limbs, whose word the instance does not know,
				// have none yet
				if nat {
					plan[s] = use{"word", s.Args}
				} else {
					err = fmt.Errorf("%w: a value above the word brought back into it, from fixed limbs", ErrNoLimbForm)
				}
			case "big*":
				a, b := s.Args[0], s.Args[1]
				if nat && a == b {
					// x·x IS THE SQUARE, q(x) = μ(x, x): one value twice, so the
					// identity of its operands is a fact of the term, and
					// polarization halves its products (karatsuba-research.md §12)
					plan[s] = use{"sqr", []V{a}}
				} else if k, ok := product(b); ok {
					plan[s] = use{"mul-small", []V{a, k}}
				} else if k, ok := product(a); ok {
					plan[s] = use{"mul-small", []V{b, k}}
				} else {
					plan[s] = use{"mul", s.Args}
				}
			case "big/":
				if k, ok := widened(s.Args[1]); ok && (!nat || !fs[k].v.lo.lt(ei(1))) { // the set it is proven for, 1..2²⁸−1
					plan[s] = use{"div-small", []V{s.Args[0], k}}
				} else if nat {
					// Algorithm D, by a numeral (ADR 0099)
					plan[s] = use{"div", s.Args}
				} else {
					err = fmt.Errorf("%w: division by another arbitrary-precision value", ErrNoLimbForm)
				}
			case "big%":
				if nat {
					plan[s] = use{"rem", s.Args}
				} else {
					err = fmt.Errorf("%w: the remainder by another arbitrary-precision value", ErrNoLimbForm)
				}
			case "decimal":
				// THE RENDERING: through the host's bignum where the target has
				// one, whose own numeral is its toString; elsewhere the limb
				// library's render, ι of the digits (ADR 0095).
				if !tg.HasBig() || PlantRenderEverywhere {
					// only a value held as limbs: one the facts kept in the
					// word is rendered by the word's term (RealizeOps)
					if f.Types[s.Args[0]] == core.BigType {
						plan[s] = use{"render", s.Args}
					}
					continue
				}
				plan[s] = use{"to-host", s.Args}
			case "big&", "big|", "big⊕", "big~", "big<<", "big>>", "big-mod":
				// ADR 0082's operations on K(ℕ*); the fixed limbs have none yet
				if nat {
					plan[s] = use{natBit[s.Name], s.Args}
				} else {
					err = fmt.Errorf("%w: %s on fixed limbs", ErrNoLimbForm, s.Name)
				}
			case "big-fit", "big-fit-signed":
				if nat {
					// a bounded program on K(ℕ*): its one set, by sign and bit length
					plan[s] = use{strings.TrimPrefix(s.Name, "big-"), s.Args}
				} else {
					err = fmt.Errorf("internal: a bound check on the fixed-limb rung, whose instances enforce the bound themselves")
				}
			default:
				if fn := emit.LimbShape(s.Name, false); fn != "" && isBigName(s.Name) {
					plan[s] = use{fn, s.Args}
				}
			}
		}
	})
	if err != nil {
		return 0, err
	}
	// THE RING'S MULTIPLY-ACCUMULATE (muladd-2026-12-17): a sum s + a·k whose product by a word k ∈ [0, 2⁶²] nothing else reads
	// is one instance, one pass and one table, where the product and the sum were two of each. The product's statement goes; its
	// operand a is the instance's, its word k too. PlantNoMulAdd keeps the two.
	gone := map[*Stmt]use{}
	if nat && !PlantNoMulAdd {
		uc := useCounts(f)
		for s, u := range plan {
			if u.fn != "add" || len(u.args) != 2 {
				continue
			}
			for j := 0; j < 2; j++ {
				d := def[u.args[j]]
				if d == nil {
					continue
				}
				if pu, ok := plan[d]; ok && pu.fn == "mul-small" && uc[u.args[j]] == 1 && int(pu.args[1]) < len(fs) &&
					fs[pu.args[1]].v.within(ei(0), ei(mulAddWord(tg))) {
					if _, taken := gone[d]; taken {
						continue
					}
					plan[s] = use{"muladd-small", []V{u.args[1-j], pu.args[0], pu.args[1]}}
					gone[d] = pu
					break
				}
			}
		}
		for d := range gone {
			delete(plan, d)
		}
	}
	// A WIDENING IS AN INSTANCE only where something still reads it as limbs:
	// one whose every reader became a one-pass instance, which takes the word
	// itself, is dead.
	uses := useCounts(f)
	// a product folded into its sum reads its operands no more, but for a, which the sum's instance reads
	for d, pu := range gone {
		for _, a := range d.Args {
			if a != pu.args[0] {
				uses[a]--
			}
		}
	}
	// Only the operand the instance replaced by its word is unread: in a·a·a both operands may be big-of(a), and the one
	// the instance keeps, u.args[0], is still read as limbs (PlantBothWideningsDead)
	for p, u := range plan {
		if u.fn == "mul-small" || u.fn == "div-small" {
			for _, a := range p.Args {
				if a == u.args[0] && !PlantBothWideningsDead {
					continue
				}
				if d := def[a]; d != nil && d.Name == "big-of" && d.Args[0] == u.args[1] {
					uses[a]--
					if !PlantBothWideningsDead {
						break
					}
				}
			}
		}
	}
	constants := map[*Stmt]*Stmt{}
	for _, s := range widenings {
		if uses[s.Res[0]] == 0 {
			continue
		}
		// A CONSTANT OF THE WORD WIDENED IS A CONSTANT OF ℤ (ADR 0157): its numeral in read-only data where it is only read
		if k := widenedConst(s, def); k != nil && read[s.Res[0]] && !PlantChoiceOfBorrowsOwned {
			numConsts[s.Res[0]] = true
			constants[s] = k
			continue
		}
		v := s.Args[0]
		if !signed && !nat && !fs[v].v.within(ep{}, u64Max) {
			return 0, fmt.Errorf("a value widened into arbitrary precision is %s, which may be negative, and "+
				"target %s holds arbitrary precision as fixed limbs, which hold a magnitude: they "+
				"realize [0, 2^k) and nothing signed (ADR 0029)", termShow(fs[v].v), tg.Name)
		}
		plan[s] = use{"of", s.Args}
	}
	// THE SIGNED PROGRAM, Z(V_n) (ADR 0098): each magnitude instance is its
	// signed one, the same shape over a table one entry longer.
	if signed && !nat {
		for s, u := range plan {
			sf, ok := signedLimb[u.fn]
			if PlantSignFault && u.fn == "add" {
				sf = "add"
			}
			if !ok {
				return 0, fmt.Errorf("internal: the limb library's %s has no signed form", u.fn)
			}
			plan[s] = use{sf, u.args}
		}
	}
	// a function whose one value held exactly is a constant has no call, and
	// its numeral still takes the numeral's type below
	if len(plan) == 0 && len(numConsts) == 0 && zeros == nil {
		return 0, nil
	}
	callees := map[string]*Func{}
	callee := func(fn string) (*Func, error) {
		if c, ok := callees[fn]; ok {
			return c, nil
		}
		prefix, nf := "limb-", fn
		if nat {
			prefix = "nat-"
			if PlantNatFault && fn == "sub" {
				nf = "add"
			}
		}
		c, err := stagedLibrary(tg, nat, fn, nf, prefix, n, lim)
		if err != nil {
			return nil, err
		}
		callees[fn] = c
		return c, nil
	}
	// A VALUE HELD EXACTLY IS A TABLE OF LIMBS here, which is ρ_T of a range
	// above the word on this rung (spec §4.2).
	given := map[V]bool{} // what a process is begun with is a numeral that another wrote, as what it receives is
	if f.Process && nat && !PlantBegunWithWords {
		for _, p := range f.Params {
			given[p] = tg.ValueType(f.Types[p]) == core.BigType
		}
	}
	if nat && !PlantReceivedDigitsSigned { // and what a message holds: its digits go to 2⁶⁴ − 1, and a table said to be of integers alone has a word's
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == OCall && wideMessage(tg, s) {
					for _, v := range s.Res {
						given[v] = f.Types[v] == core.BigType
					}
				}
			}
		})
	}
	if len(given) > 0 {
		f.Walk(func(r *Region) { // and what an arm knows of it is it: a region is walked after the one it is in
			for _, p := range r.Pis {
				if given[p.Of] {
					given[p.V] = true
				}
			}
		})
	}
	for v, ty := range f.Types {
		if given[V(v)] {
			f.Types[v] = NumeralType(tg)
		} else if ty == core.BigType || len(given) > 0 && tg.ValueType(ty) == core.BigType { // a loop begun with it has its set, and not ℤ's
			f.Types[v] = "array int"
			if numConsts[V(v)] {
				f.Types[v] = NumeralType(tg)
			}
		} else if ExactElems(ty) {
			f.Types[v] = strings.TrimSuffix(ty, core.BigType) + NumeralType(tg)
		}
	}
	// AND ON K(ℕ*) A RESULT HELD EXACTLY IS A NUMERAL'S TABLE, its digits in
	// [0, 2⁶⁴): the type each instance's own result and parameters have
	// (progfunc.go). Declared `array int`, an export's result was a second fixed
	// representation in the class of the tables it joins (Theorem D′, final.go),
	// which W5 reported: gen refused examples/big's fib, pair, fact and power
	// on windows while their code was sound (gauntlet-2026-11-16's harness). It
	// is a claim, proven after the rung's decision by the body's own facts
	// (pipeline.go), as an instance's is.
	for j, ty := range f.Results {
		if ty == core.BigType {
			if f.exactResults == nil {
				f.exactResults = map[int]bool{}
			}
			f.exactResults[j] = nat
			f.Results[j] = "array int"
			if nat && !PlantNumeralResultInt {
				f.Results[j] = NumeralType(tg)
			}
		} else if ExactElems(ty) && !PlantNumeralsAnsweredBare { // a table of them, its entries' type as its values' above
			f.Results[j] = strings.TrimSuffix(ty, core.BigType) + NumeralType(tg)
		}
	}
	ren := map[V]V{}
	count := 0
	var region func(r *Region)
	region = func(r *Region) {
		var out []Stmt
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, sub := range s.Sub {
				region(sub)
			}
			if _, folded := gone[s]; folded {
				continue
			}
			u, ok := plan[s]
			if k := constants[s]; k != nil {
				out = append(out, Stmt{Op: OConst, Lit: k.Lit, Res: s.Res, Src: s.Src})
				continue
			}
			if !ok {
				if zeros[s] {
					out = numeralZeros(tg, f, out, *s)
					continue
				}
				out = append(out, *s)
				continue
			}
			// A LIBRARY INSTANCE IS A FUNCTION OF THE PROGRAM (ADR 0101): the
			// large ones are called, decided once under their parameters' sets.
			// AN INSTANCE ITS CONTRACT DOES NOT PROVE IS INLINED (ADR 0102, P4):
			// which definitions are kept never changes a verdict, so a callee
			// refused under its parameters' sets is decided at its sites, as
			// before ADR 0101, and so is one whose call this program could not
			// make (rung.Inline).
			if nat && isNatCalled(u.fn) && !PlantInlineAll && !rung.Inline[u.fn] {
				name, e := natCallee(tg, u.fn)
				if e == nil {
					count++
					out = append(out, Stmt{Op: OCall, Name: name, Args: u.args, Res: s.Res, Src: s.Src})
					continue
				}
				if PlantNoInlineFallback {
					err = e
					return
				}
			}
			c, e := callee(u.fn)
			if e != nil {
				err = e
				return
			}
			if len(c.assumes) > 0 && !c.holdsAt(tg, f, u.args, fs) {
				c = c.uncarried()
			}
			count++
			if u.fn == "to-host" {
				// the rendering: the instance converts, and decimal renders
				t := V(len(f.Types))
				f.Types = append(f.Types, core.BigType)
				out = inlineInto(f, out, c, u.args, []V{t}, ren)
				s.Args = []V{t}
				out = append(out, *s)
				continue
			}
			out = inlineInto(f, out, c, u.args, s.Res, ren)
		}
		r.Stmts = out
		if r.T == TBranch {
			region(r.Then)
			region(r.Else)
		}
	}
	region(f.Body)
	if err != nil {
		return 0, err
	}
	f.rename(ren)
	dropDeadWidenings(f)
	Canonicalize(f)
	f.facts = nil
	return count, nil
}

func isBigName(name string) bool {
	if name == "big-of" || name == "big-of-u64" || name == "big%-small" || name == "decimal" {
		return true
	}
	for _, x := range intRows[rowZ].ops {
		if x == name {
			return true
		}
	}
	return false
}

// inlineInto appends a copy of callee's body to out, its parameters bound to
// args and its results to res, and returns out. Every other value of the callee
// is a fresh value of f. A body ending in a yield hands its values over by
// renaming (ren); one ending in a branch becomes an `if` whose arms are the
// branch's, since an `if`'s arms are regions whose exits are yields through
// branches (spec §1.3).
func inlineInto(f *Func, out []Stmt, callee *Func, args, res []V, ren map[V]V) []Stmt {
	m := make([]V, callee.NV())
	for i := range m {
		m[i] = -1
	}
	for j, p := range callee.Params {
		m[p] = args[j]
	}
	for v := range m {
		if m[v] < 0 {
			m[v] = V(len(f.Types))
			f.Types = append(f.Types, callee.Types[v])
		}
	}
	mv := func(v V) V {
		if v < 0 {
			return v
		}
		return m[v]
	}
	body := copyRegion(callee.Body, mv)
	if !PlantNumeralsCrashAProcess {
		(&Func{Body: body}).Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == OCall && s.Name == "abandon" {
					s.FromTerm = true
				}
			}
		})
	}
	// THE CALLEE'S VERDICTS STAY WITH THE CALLEE: Held is the program's own operation proven before ρ chose (ADR 0210), and a
	// callee compiled alone was proven under its parameters' sets, which nothing at this site has checked. Its copy is decided
	// under the site's facts, as before ADR 0210 (a theory's sgn took a magnitude 2^63 and its 0 − q went unchecked)
	if !PlantInlinedHeld {
		unhold(body)
	}
	out = append(out, body.Stmts...)
	switch body.T {
	case TYield:
		for j, y := range body.Args {
			ren[res[j]] = y
		}
	case TBranch:
		body.Stmts = nil
		out = append(out, Stmt{Op: OIf, Args: []V{body.Cond}, Res: res, Sub: []*Region{body.Then, body.Else}})
	case TUnreachable:
		// A BODY INTO ∅ (ADR 0090) never returns: its last statement ends the
		// region it is inlined into, which is unreachable from here on.
	}
	return out
}

// unhold clears Held on every statement of r.
func unhold(r *Region) {
	if r == nil {
		return
	}
	for i := range r.Stmts {
		r.Stmts[i].Held = false
		for _, sub := range r.Stmts[i].Sub {
			unhold(sub)
		}
	}
	unhold(r.Then)
	unhold(r.Else)
}

// PlantInlinedHeld keeps an inlined callee's Held: its statements keep the verdicts they had under its own parameters' sets,
// and the site decides none of them (TestASignedQuotientReachingTheWordsEndIsTheTheorys).
var PlantInlinedHeld bool

// A CRASH OF THE NUMERALS' OWN IS THE MACHINE'S AND NO PROCESS'S: an integer longer than the largest table is memory that ran out, which ends the program on every target, as Go's and the browser's own integers of any size end it. It is the term's statement (FromTerm), so
// the cut jumps nowhere for it and the target's crash is what it means (realize.go). Read as the process's own, each sum of two of them was a place the process stops at, and one in a rule was refused.
// PlantNumeralsCrashAProcess reads it so (TestAMessageHoldsATableOfNumbersPastTheWord).
var PlantNumeralsCrashAProcess bool

// copyRegion is a deep copy of r with every value mapped by m.
func copyRegion(r *Region, m func(V) V) *Region {
	if r == nil {
		return nil
	}
	c := cloneRegion(r)
	var walk func(x *Region)
	walk = func(x *Region) {
		for i := range x.Params {
			x.Params[i] = m(x.Params[i])
		}
		for i := range x.Pis {
			x.Pis[i].V, x.Pis[i].Of, x.Pis[i].Other = m(x.Pis[i].V), m(x.Pis[i].Of), m(x.Pis[i].Other)
		}
		for i := range x.Stmts {
			s := &x.Stmts[i]
			for j := range s.Args {
				s.Args[j] = m(s.Args[j])
			}
			for j := range s.Res {
				s.Res[j] = m(s.Res[j])
			}
			for j := range s.Store {
				s.Store[j] = m(s.Store[j])
			}
			for _, sub := range s.Sub {
				walk(sub)
			}
		}
		for j := range x.Args {
			x.Args[j] = m(x.Args[j])
		}
		if x.T == TBranch {
			x.Cond = m(x.Cond)
			walk(x.Then)
			walk(x.Else)
		}
	}
	walk(c)
	return c
}

// dropDeadWidenings removes a `big-of` nothing reads: the widening a one-pass
// instance took its word from instead.
func dropDeadWidenings(f *Func) {
	uses := useCounts(f)
	f.Walk(func(r *Region) {
		out := r.Stmts[:0]
		for _, s := range r.Stmts {
			if s.Op == OCall && s.Name == "big-of" && len(s.Res) == 1 && uses[s.Res[0]] == 0 {
				continue
			}
			out = append(out, s)
		}
		r.Stmts = out
	})
}

// SelectRung chooses the rung above the word for f, a decided function, as the
// program's plan says: the host's bignum, or fixed limbs. On limbs, an
// operation with no instance takes the host's bignum for the program where the
// target has one (it holds it from here: tg.BigRepr), and is refused by name
// where it has none.
func SelectRung(tg *emit.Target, f *Func, sig *core.Sig, plan emit.BigPlan) (int, error) {
	if plan.Host {
		if _, err := SelectBig(tg, f, sig, plan.Bits, plan.Signed); err != nil {
			return 0, err
		}
		return BigOps(f), nil
	}
	keep := f.Clone()
	keep.facts = f.facts
	// FIXED LIMBS HOLD A PROGRAM WITHIN ITS WIDTH (ADR 0152): their instances
	// check the program's one set at every operation, which agrees with the
	// host's fits at the claims only where no finite fact passes the width.
	// An intermediate past it (D_A's, claimed by nothing) leaves the program to
	// a representation that checks where it claims: the host's bignum, or
	// K(ℕ*), as an operation with no instance does.
	beyond, demanded := false, f.exactDemand
	if _, err := selectBigSeen(tg, f, sig, 0, false, plan.Var || PlantClosedTermsOnLimbs, func(v V, x iv) {
		beyond = beyond || beyondWidth(plan, x) && (!PlantLimbsAskedOfDemand || demanded[v])
	}); err != nil {
		return 0, err
	}
	var n int
	var err error
	if beyond {
		err = fmt.Errorf("%w: a value past the declared width", ErrNoLimbForm)
	} else if n, err = LowerLimbs(tg, f, plan); !errors.Is(err, ErrNoLimbForm) {
		return n, err
	}
	// NO HOST BIGNUM: K(ℕ*), the general representation, takes the program
	// whole, as a host's bignum would (ADR 0099). V_n's carrier lies inside
	// K(ℕ*)'s and both are injective into ℤ, so the move changes no answer; the
	// program's one set is enforced there by its sign and bit length.
	if !tg.HasBig() && !PlantNoNatFallback {
		*f = *keep
		if _, err := SelectBig(tg, f, sig, plan.Bits, plan.Signed); err != nil {
			return 0, err
		}
		return LowerLimbs(tg, f, emit.BigPlan{Var: true, Bits: plan.Bits, Signed: plan.Signed, Inline: plan.Inline})
	}
	if !tg.HasBig() {
		return 0, fmt.Errorf("this program needs %s.\n"+
			"  Target %s stores arbitrary precision as fixed limbs (`repr big limbs`) and the built-in\n"+
			"  limb library does not implement that; it declares no bignum of its own to\n"+
			"  fall back to either. What it does have is addition, subtraction,\n"+
			"  multiplication, the comparisons, and division and remainder by a machine\n"+
			"  word (targets/theory/limb.oro)", strings.TrimPrefix(err.Error(), ErrNoLimbForm.Error()+": "), tg.Name)
	}
	*f = *keep
	tg.BigRepr = "host"
	if _, err := SelectBig(tg, f, sig, plan.Bits, plan.Signed); err != nil {
		return 0, err
	}
	return BigOps(f), nil
}

// beyondWidth is whether a value held exactly with the fact x may lie past the plan's width, or below 0 under an unsigned plan: fixed
// limbs of that width cannot hold it, and would stop the program where the host's integer answers.
//
// ASKED OF WHAT IS HELD, and not of what was demanded before the rung chose: `d = a - b; d + b` in 0..2^200 with a and b of two words has
// its d in two words too, so demanded by nothing, and taken to the limbs by the sum that reads it. −10³⁰ on unsigned limbs stopped the
// export at n = 6, "the declared range is too small", its answer in the range (limbheld-2026-12-19). PlantLimbsAskedOfDemand.
func beyondWidth(plan emit.BigPlan, x iv) bool {
	if PlantLimbsBeyondWidth || plan.Bits == 0 || x.bot || !x.finite() {
		return false
	}
	lo, hi := x.lo.big(), x.hi.big()
	return lo.Sign() < 0 && !plan.Signed || new(big.Int).Abs(lo).BitLen() > plan.Bits || new(big.Int).Abs(hi).BitLen() > plan.Bits
}

// PlantLimbsAskedOfDemand asks the values demanded exactly alone, as before (TestAnIntermediateOnLimbsIsTheIntegers).
var PlantLimbsAskedOfDemand bool

// PlantLimbsBeyondWidth keeps a program on fixed limbs whose intermediate passes
// their width: x·3 under a declared S₆₄ then stops on JavaScript's limbs
// (TestTheOneSetIsCheckedWhereItClaims).
var PlantLimbsBeyondWidth bool

// PlantBothWideningsDead takes every operand widened from the word a one-pass instance takes as unread, as before: a·a·a on
// windows left big-of in IR_P, no primitive of windows (TestACubeIsPrintedOnWindows).
var PlantBothWideningsDead bool

// stagedLibrary is a fixed-limb or K(ℕ*) library operation as an instance: its theory module's entry point (step 5(e2)), staged
// by the evaluator, as buildNatCallee's and the double word's are, and its lines' claims decided under its parameters' sets.
func stagedLibrary(tg *emit.Target, nat bool, fn, nf, prefix string, n int, lim int64) (*Func, error) {
	if StageEntry == nil {
		return nil, fmt.Errorf("the library's %s is staged by the evaluator, and none is linked (ir.StageEntry)", fn)
	}
	var r *core.Resolved
	var t *core.Term
	var sig *core.Sig
	var err error
	if nat {
		r, t, sig, err = emit.NatEntry(tg, nf)
	} else {
		r, t, sig, err = emit.LimbEntry(tg, fn, n, lim)
	}
	if err != nil {
		return nil, err
	}
	r.Defs[theoryEntry], r.Sigs[theoryEntry] = t, sig
	c, err := StageEntry(tg, r, theoryEntry, prefix+fn)
	if err != nil {
		return nil, fmt.Errorf("staging the library's %s: %v", fn, err)
	}
	if err := decideClaims(tg, c, false); err != nil {
		return nil, fmt.Errorf("the library's %s does not check: %v", fn, err)
	}
	if nat {
		var sets []string
		for _, p := range numeralSets(tg, nf, sig).Params {
			sets = append(sets, p.Type)
		}
		c.carry(tg, sets)
	}
	return c, nil
}

// LimbInstance is the fixed limbs' operation fn at n limbs, the top one below lim, as a program's call stages it: the theory
// checked once at a width (ADR 0035), by the evaluator's tests.
func LimbInstance(tg *emit.Target, fn string, n int, lim int64) (*Func, error) {
	return stagedLibrary(tg, false, fn, fn, "limb-", n, lim)
}

// NatCalled are K(ℕ*)'s operations a program's plan calls, each decided on every target the theory serves (ADR 0035, 0101).
func NatCalled() []string {
	var out []string
	for fn := range natCalled {
		out = append(out, fn)
	}
	sort.Strings(out)
	return out
}
