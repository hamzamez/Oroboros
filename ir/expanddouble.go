package ir

import (
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"os"
	"strings"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/emit"
)

// THE DOUBLE WORD EXPANDED INTO ITS THEORY (iota-research §3.1, stage B): on a target whose printer would write E's operations
// out itself (Go's), each value of E becomes its two digits of U, each of E's sums, differences, negations and products the
// theory's instance (emit/double.oro) inlined at its site, each comparison of E the theory's order, a ring operation read back
// into a word the low digits' own, and a loop's variable of E two variables. A word enters E by its sign's extension, (x >> 63, x),
// or a natural by its zero's, (0, x). What is left of E is the theory's kernel, a product of two digits read back by a shift,
// which the printer writes. A function with a use of E the expansion does not take (a quotient, a shift, a mask, a table of E,
// an `if`'s value in E) is left whole to the printer.

// PlantDoubleDigitsSwapped enters a word into E with its digits swapped: TestTheDoubleWordIsItsTheoryOnGo must see a wrong answer.
var PlantDoubleDigitsSwapped bool

// digitType is a digit's type, the unsigned word's range.
const digitType = "int 0 18446744073709551615"

// ExpandDouble expands f's double word into its theory, where the target's printer is Go's: whether it did.
func ExpandDouble(tg *emit.Target, f *Func, leg *Legality) (bool, error) {
	if b, err := tg.ResolveBackend(); err != nil || b != "go" && b != "java" || tg.DoubleWidth != 128 {
		return false, nil
	}
	// NOT THE THEORY'S OWN INSTANCES, inside which E is its kernel, the printer's
	if strings.HasPrefix(f.Name, doublePrefix) {
		return false, nil
	}
	// ONLY A PROGRAM THE DECISION ACCEPTED: each operation proven or, under -checked, trapped or closed on the word (Lemma C);
	// its legality is kept through the expansion (Held, a trap a trap). A refused one is refused, and nothing is printed of it
	if leg == nil || leg.Proven+leg.Trapped+leg.Closed != leg.Ops {
		if os.Getenv("ORO_EXPANDWHY") != "" && len(Doubles(f)) > 0 {
			fmt.Fprintln(os.Stderr, "expanddouble:", f.Name, "left to the printer: not proven whole")
		}
		return false, nil
	}
	dbl := Doubles(f)
	if len(dbl) == 0 {
		return false, nil
	}
	x := &dexp{tg: tg, f: f, dbl: dbl, dig: map[V][2]V{}, ren: map[V]V{}, alias: names{}, def: map[V]*Stmt{}}
	x.fs = analyse(tg, f)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				x.def[v] = &r.Stmts[i]
			}
		}
	})
	if !x.expandable(f.Body) {
		// a measurement (which functions the printer keeps, and at what): ORO_EXPANDWHY=1
		if os.Getenv("ORO_EXPANDWHY") != "" {
			fmt.Fprintln(os.Stderr, "expanddouble:", f.Name, "left to the printer at", x.why)
		}
		return false, nil
	}
	if err := x.region(f.Body); err != nil {
		return false, err
	}
	// A TABLE OF E IS ITS STRIDE OF U, retyped once every statement reading it is rewritten
	for v, ty := range f.Types {
		if DoubleTable(ty) {
			f.Types[v] = "array " + digitType
			if strings.HasPrefix(ty, "buffer ") {
				f.Types[v] = "buffer " + digitType
			}
		}
	}
	// what the expansion wrote is the theory's term; everything else is the program's, as the decision proved it
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			// a closed one (Lemma C) is decided again, as it was: closed by its operands, which the expansion does not change
			if s := &r.Stmts[i]; !s.FromTerm && (s.Mode == MTrap || x.provenAt(s)) {
				s.Held = true
			}
		}
	})
	f.rename(x.ren)
	// A π IS ITS INTERVAL IN ITS SOURCE'S ROW: a guard's π over a value of the double word's interval, its source now that value
	// written into a word's row by a conversion (toRow, inRow), kept the double word's interval, wider than the word its source is,
	// and IR_P did not verify (W6; a random guard's program, seed 350342900, checktrim-2026-12-18). The π is a restriction of its
	// source, so its interval is its own met with its source's. PlantPiRowKept keeps the old one.
	if !PlantPiRowKept {
		f.Walk(func(r *Region) {
			for _, pi := range r.Pis {
				if !pi.Len {
					f.Types[pi.V] = metInRow(x.tg, f.Types[pi.V], f.Types[pi.Of])
				}
			}
		})
	}
	// THE ORDERS OF ℤ/2⁶⁴ on what the theory wrote (thlaws.go): a translated comparison is S's, one with 0 decided
	orderLaws(f)
	Canonicalize(f)
	f.facts = nil
	return true, nil
}

type dexp struct {
	tg    *emit.Target
	f     *Func
	fs    []fact
	dbl   map[V]bool
	dig   map[V][2]V // a value of E's digits, (h, l)
	ren   map[V]V    // a result renamed to an inlined body's value
	alias names      // a π of E, its source
	loops [][]V      // the loops' variables, innermost last
	def   map[V]*Stmt
	err   error
	why   string     // the statement expandable stopped at, for ORO_EXPANDWHY
	made  map[V]Stmt // the statements the expansion wrote, by result: what constOf reads besides def
}

// natural is a value's fact's upper end where the fact is a finite natural one, the digits' facts following from it.
func (x *dexp) natural(v V) (*big.Int, bool) {
	r := x.root(v)
	if int(r) >= len(x.fs) {
		return nil, false
	}
	f := x.fs[r].v
	if !f.finite() || f.lo.lt(ei(0)) {
		return nil, false
	}
	return f.hi.big(), true
}

// pow2 is k where v is the constant 2^k, 1 <= k <= 63.
func (x *dexp) pow2(v V) (int, bool) {
	d := x.def[v]
	if d == nil || d.Op != OConst || d.Lit == nil || d.Lit.Kind != core.KInt || d.Lit.Int <= 1 || d.Lit.Int&(d.Lit.Int-1) != 0 {
		return 0, false
	}
	return bits.TrailingZeros64(uint64(d.Lit.Int)), true
}

// divisor is d where v is a positive constant d <= 2^62 that is no power of two: E's 2-by-1 division by it (divq, remq).
func (x *dexp) divisor(v V) (int64, bool) {
	d := x.def[v]
	if d == nil || d.Op != OConst || d.Lit == nil || d.Lit.Kind != core.KInt || d.Lit.Int < 1 || d.Lit.Int > 1<<62 {
		return 0, false
	}
	if _, p := x.pow2(v); p {
		return 0, false
	}
	return d.Lit.Int, true
}

// magnitude is the largest |x| a value of E takes by its fact, and whether the fact is a natural one's.
func (x *dexp) magnitude(v V) (m *big.Int, nat, ok bool) {
	r := x.root(v)
	if int(r) >= len(x.fs) {
		return nil, false, false
	}
	f := x.fs[r].v
	if !f.finite() {
		return nil, false, false
	}
	lo, hi := f.lo.big(), f.hi.big()
	m = new(big.Int).Abs(hi)
	if a := new(big.Int).Abs(lo); a.Cmp(m) > 0 {
		m = a
	}
	return m, lo.Sign() >= 0, true
}

// byConst says a quotient or remainder of the value of E x by the constant d is the 2-by-1 division's: a remainder always
// (Horner's rule where the digit is not below d), a quotient where its bounds read (quotient).
func (x *dexp) byConst(s *Stmt, d int64) bool {
	if _, _, ok := x.magnitude(s.Args[0]); !ok {
		return false
	}
	if s.Op != ODiv {
		return true
	}
	_, _, ok := x.quotient(s, big.NewInt(d))
	return ok
}

// quotient is what bounds the 2-by-1 division of x's magnitude M = |x| = h·B + l by the constant d: by x's box, M ≤ m, the high
// digit h ≤ ⌊m / B⌋ and the magnitude's quotient Q = ⌊M / d⌋ ≤ ⌊m / d⌋. The division needs h < d, which is Q < B (the theorem of
// eshapes-research §2); a natural's Q is the quotient, in U; a signed one's sign is put back on Q ≤ 2^63, S's −2^63 included.
// THE QUOTIENT'S OWN FACT IS TIGHTER where a guard has narrowed the dividend, whose digits are its source's, and where the claims' prover was asked whether
// the quotient fits a word (ADR 0239): |Q| ≤ q is M < (q + 1)·d, so h ≤ ⌊((q + 1)·d − 1) / B⌋ < d for q < B. The choice of the double word read that fact;
// bounded by the source's box alone, the quotient was then left to the printer and the function refused, the program being right: one random guard in sixty
// (seed 866618106), their values the integers' of any size before ADR 0252. PlantQuotientOfTheBox.
func (x *dexp) quotient(s *Stmt, d *big.Int) (hmax, qmax *big.Int, ok bool) {
	m, nat, ok := x.magnitude(s.Args[0])
	if !ok {
		return nil, nil, false
	}
	hmax, qmax = new(big.Int).Rsh(m, 64), new(big.Int).Quo(m, d)
	if q := s.Res[0]; int(q) < len(x.fs) && !PlantQuotientOfTheBox {
		if f := x.fs[q].v; f.bot || f.finite() {
			own := new(big.Int) // of a quotient no run comes to, its fact empty, every bound is so
			if !f.bot {
				own.Abs(f.hi.big())
				if lo := new(big.Int).Abs(f.lo.big()); lo.Cmp(own) > 0 {
					own = lo
				}
			}
			if own.Cmp(qmax) < 0 { // M < (Q + 1)·d
				qmax = own
				top := new(big.Int).Add(own, big.NewInt(1))
				hmax = top.Rsh(top.Sub(top.Mul(top, d), big.NewInt(1)), 64)
			}
		}
	}
	if hmax.Cmp(d) >= 0 || !nat && qmax.Cmp(twoTo63) > 0 {
		return nil, nil, false
	}
	return hmax, qmax, true
}

// PlantQuotientOfTheBox bounds a quotient by its dividend's box alone, as before (TestAGuardsFactBoundsADivision).
var PlantQuotientOfTheBox bool

var twoTo63 = new(big.Int).Lsh(big.NewInt(1), 63)

// sign is the theory's operation putting the sign back on a magnitude's quotient below qmax: sgn where it is below 2^63, both
// arms then words; sgnr, −Q's residue read signed, where it may be 2^63 (a quotient −2^63, in S, its magnitude in no S).
func sign(qmax *big.Int) string {
	if qmax.Cmp(big.NewInt(math.MaxInt64)) <= 0 || PlantSignSignedOnly {
		return "sgn"
	}
	return "sgnr"
}

// PlantSignSignedOnly puts the sign back by sgn alone, whose magnitude is below 2^63: a quotient −2^63 is then refused where
// the theory is inlined, its 0 − q decided under the site's facts (TestASignedQuotientReachingTheWordsEndIsTheTheorys).
var PlantSignSignedOnly bool

// uRow says a type is the unsigned word's row: `u64`, or a range the target holds there (an instance's digit, 0..2^64-1).
func (x *dexp) uRow(ty string) bool { return ty == core.U64Type || x.tg.ValueType(ty) == core.U64Type }

// toRow is v in the unsigned word's row or the signed one's, written into `into` where it is a value (renamed there where v is
// already in that row), else into a fresh value: the conversion `u64-of` or `int-of-u64`, its domain decided with the theory's.
func (x *dexp) toRow(out []Stmt, v V, u bool, into V) ([]Stmt, V) {
	if x.uRow(x.f.Types[v]) == u {
		if into >= 0 && into != v {
			x.ren[into] = v
			return out, into
		}
		return out, v
	}
	name, ty := rowConv[[2]int{rowU, rowS}], "int"
	if u {
		name, ty = rowConv[[2]int{rowS, rowU}], core.U64Type
	}
	if into < 0 {
		into = x.fresh(ty)
	}
	conv := Stmt{Op: OCall, Name: name, Args: []V{v}, Res: []V{into}, FromTerm: true}
	x.remember(conv)
	return append(out, conv), into
}

// remember records a statement the expansion wrote, for constOf.
func (x *dexp) remember(s Stmt) {
	if x.made == nil {
		x.made = map[V]Stmt{}
	}
	for _, v := range s.Res {
		x.made[v] = s
	}
}

// constOf is v's value where v is a constant in [0, 2⁶³), through the renames and the rows' conversions (the identity there).
func (x *dexp) constOf(v V) (int64, bool) {
	for i := 0; i < 16; i++ {
		r, ok := x.ren[v]
		if !ok || r == v {
			break
		}
		v = r
	}
	s, ok := x.made[v]
	if !ok {
		if d := x.def[v]; d != nil {
			s, ok = *d, true
		}
	}
	if !ok || len(s.Res) != 1 {
		return 0, false
	}
	switch {
	case s.Op == OConst && s.Lit != nil && s.Lit.Kind == core.KInt && s.Lit.Int >= 0:
		return s.Lit.Int, true
	case s.Op == OCall && (s.Name == "u64-of" || s.Name == "int-of-u64") && len(s.Args) == 1:
		return x.constOf(s.Args[0])
	}
	return 0, false
}

// callTo inlines fn on args, each taken to its parameter's row, and its results into res, each taken to res's row; a result
// of -1 is a fresh value in the instance's own row. It answers the results.
func (x *dexp) callTo(out []Stmt, fn string, args, res []V) ([]Stmt, []V) {
	callee, err := doubleCallee(x.tg, fn)
	if err != nil {
		x.err = fmt.Errorf("the double word's theory: %v", err)
		return out, res
	}
	var as []V
	for j, a := range args {
		out, a = x.toRow(out, a, x.uRow(callee.Types[callee.Params[j]]), -1)
		as = append(as, a)
	}
	exits := ownExits(callee.Body, TYield)
	tmp := make([]V, len(res))
	for j := range res {
		tmp[j] = x.fresh(callee.Types[exits[0][j]])
	}
	out = x.call(out, fn, as, tmp)
	got := make([]V, len(res))
	for j := range res {
		if res[j] < 0 {
			got[j] = tmp[j]
			continue
		}
		out, got[j] = x.toRow(out, tmp[j], x.uRow(x.f.Types[res[j]]), res[j])
	}
	return out, got
}

// ascribe is v with its fact [lo, hi] stated: what the decision proved of the value v's digits come from, before the expansion,
// carried to the digit (by the homomorphism the theory is, read as a fact, as ι's ascriptions are).
func (x *dexp) ascribe(out []Stmt, v V, lo, hi *big.Int) ([]Stmt, V) {
	if PlantDigitFactsDropped || v < 0 { // v < 0: an instance that did not build, its error in x.err
		return out, v
	}
	return x.emit(out, Stmt{Op: OThe, Type: "int " + lo.String() + " " + hi.String(), Args: []V{v}, Res: []V{x.fresh(x.f.Types[v])}})
}

// remName is the 2-by-1 remainder by a constant: by its reciprocal where the target's division is emulated (Reciprocal), else the
// kernel's.
func remName(tg *emit.Target) string {
	if Reciprocal(tg) {
		return "remqr"
	}
	return "remq"
}

// PlantDivisionByKernel divides by a constant with the kernel's 2-by-1 division where it is emulated too, as before the
// reciprocal (TestTheDivisionByAnInvariantIsItsReciprocal).
var PlantDivisionByKernel bool

// PlantDigitFactsDropped leaves a magnitude's high digit without the fact its value's carries: the 2-by-1 division's precondition
// h < d is then undecided where it is inlined (TestTheDoubleWordIsItsTheoryOnGo).
var PlantDigitFactsDropped bool

// byDivisor is s, x / d, x % d or x mod d of a value of E by a constant d no power of two (byConst): the magnitude's digits,
// |x|'s by the theory's abs where x may be negative; its high digit's fact; the 2-by-1 division, or Horner's two where the digit
// is not below d, ((h mod d)·B + l) mod d; the sign put back by truncation (sgn), or a negative x's remainder lifted (mods).
func (x *dexp) byDivisor(out []Stmt, s *Stmt, d int64) []Stmt {
	m, nat, _ := x.magnitude(s.Args[0])
	var h, l V
	out, h, l = x.digits(out, s.Args[0])
	mh, ml := h, l
	if !nat {
		var ds []V
		out, ds = x.callTo(out, "abs", []V{h, l}, []V{-1, -1})
		mh, ml = ds[0], ds[1]
	}
	zero := new(big.Int)
	D := big.NewInt(d)
	hmax, qmaxM := new(big.Int).Rsh(m, 64), new(big.Int).Quo(m, D)
	if s.Op == ODiv {
		hmax, qmaxM, _ = x.quotient(s, D) // byConst read them
	}
	var r []V
	if hmax.Cmp(D) < 0 {
		out, mh = x.ascribe(out, mh, zero, hmax)
		fn := remName(x.tg)
		if s.Op == ODiv {
			fn = "divq"
			if Reciprocal(x.tg) {
				fn = "divqr"
			}
		}
		out, r = x.callTo(out, fmt.Sprintf("%s~%d", fn, d), []V{mh, ml}, []V{-1})
		if s.Op == ODiv {
			var q V
			out, q = x.ascribe(out, r[0], zero, qmaxM)
			r = []V{q}
		}
	} else {
		var z V
		out, z = x.emit(out, Stmt{Op: OConst, Lit: core.Int(0), Res: []V{x.fresh("int")}})
		out, r = x.callTo(out, fmt.Sprintf("%s~%d", remName(x.tg), d), []V{z, mh}, []V{-1})
		out, r = x.callTo(out, fmt.Sprintf("%s~%d", remName(x.tg), d), []V{r[0], ml}, []V{-1})
	}
	if x.err != nil {
		return out
	}
	switch {
	case nat:
		out, _ = x.toRow(out, r[0], x.uRow(x.f.Types[s.Res[0]]), s.Res[0])
	case s.Op == OMod:
		out, _ = x.callTo(out, fmt.Sprintf("mods~%d", d), []V{h, r[0]}, s.Res)
	default:
		out, _ = x.callTo(out, sign(qmaxM), []V{h, r[0]}, s.Res)
	}
	return out
}

// provenAt says s's result was proven in the word by the decision before the expansion.
func (x *dexp) provenAt(s *Stmt) bool {
	if len(s.Res) != 1 || int(s.Res[0]) >= len(x.fs) {
		return true // a statement the expansion did not count, or wrote: Held is read only of counted ones
	}
	return x.fs[s.Res[0]].v.within(ei(x.tg.Word.Lo), ei(x.tg.Word.Hi)) || x.tg.Word.Unsigned && x.fs[s.Res[0]].v.within(ep{}, u64Max)
}

// etab says v is a table of E (a buffer or a frozen table), whose stride the expansion makes it.
func (x *dexp) etab(v V) bool { return v >= 0 && int(v) < len(x.f.Types) && DoubleTable(x.f.Types[v]) }

// lowDigits says a result of s in a word is its operands' low digits' alone: the ring's operations, and where it is computed modulo the word or is one proven in it, the bit operations and a shift up
// within it. An `&` that is not wrapped has its mask, below.
func (x *dexp) lowDigits(s *Stmt) bool {
	switch s.Op {
	case OAdd, OSub, OMul:
		return true
	case OAnd:
		return s.Mode == MWrap && !PlantReadBackRingOnly
	case OOr, OXor:
		return !PlantReadBackRingOnly
	case OShl:
		k := s.Args[1]
		return !PlantReadBackRingOnly && !x.isE(k) && int(k) < len(x.fs) && x.fs[k].v.within(ei(0), ei(63))
	}
	return false
}

// PlantReadBackRingOnly reads the ring's operations alone back by the low digits, as before (TestWhatIsAskedIsAnswered).
var PlantReadBackRingOnly bool

// runShift says s's count is a word the facts put in [0, 127] and no constant of [1, 127], the instances' own.
func (x *dexp) runShift(s *Stmt) bool {
	if s.Op != OShr || len(s.Args) != 2 || PlantRunShiftUnbuilt {
		return false
	}
	k := s.Args[1]
	if c, ok := x.constInt(k); ok && c >= 1 {
		return false
	}
	return !x.isE(k) && int(k) < len(x.fs) && x.fs[k].v.within(ei(0), ei(127))
}

// PlantRunShiftUnbuilt leaves a shift of two words by a count of the run to the printers of Go and the JVM, which refuse it, as
// before (TestAShiftOfTwoWordsByACountOfTheRun).
var PlantRunShiftUnbuilt bool

// constInt is v's integer where v is a constant.
func (x *dexp) constInt(v V) (int64, bool) {
	d := x.def[v]
	if d == nil || d.Op != OConst || d.Lit == nil || d.Lit.Kind != core.KInt {
		return 0, false
	}
	return d.Lit.Int, true
}

// twice is 2n, a table of E's length in digits.
func (x *dexp) twice(out []Stmt, n V) ([]Stmt, V) {
	return x.emit(out, Stmt{Op: OAdd, Mode: MExact, Args: []V{n, n}, Res: []V{x.fresh("int")}})
}

// stride is position i's two places, 2i and 2i + 1.
func (x *dexp) stride(out []Stmt, i V) ([]Stmt, V, V) {
	var i0, one, i1 V
	out, i0 = x.twice(out, i)
	out, one = x.emit(out, Stmt{Op: OConst, Lit: core.Int(1), Res: []V{x.fresh("int")}})
	out, i1 = x.emit(out, Stmt{Op: OAdd, Mode: MExact, Args: []V{i0, one}, Res: []V{x.fresh("int")}})
	return out, i0, i1
}

// PlantStrideSwapped stores a position's digits the other way round from how they are read, the high one at 2i: the table in
// TestTheDoubleWordIsItsTheoryOnGo then answers wrong.
var PlantStrideSwapped bool

// byWord says s, x / w, x % w or x mod w of a value of E by a run-time word w, is the 2-by-1 division by a word
// (eshapes-research §2): w a positive word, not E's; a quotient's fact a word's, which is the division's precondition by the
// theorem ⌊x / w⌋ < B ⇔ h < w (and for a signed one, its magnitude below 2^63, the sign put back in the word); a remainder
// always, by Horner's rule, each step's high digit below w by construction.
func (x *dexp) byWord(s *Stmt) bool {
	w := s.Args[1]
	if PlantWordDivisorPrinted || x.isE(w) || int(w) >= len(x.fs) {
		return false
	}
	fw := x.fs[w].v
	m, nat, ok := x.magnitude(s.Args[0])
	if !ok || !fw.finite() || fw.lo.lt(ei(1)) || u64Max.lt(fw.hi) || m == nil {
		return false
	}
	if !nat && !fw.within(ei(1), wordTop) {
		return false // a signed dividend's remainder and quotient go back into S beside w
	}
	if s.Op != ODiv {
		return true
	}
	q := x.fs[s.Res[0]].v
	if nat {
		return q.within(ep{}, u64Max)
	}
	return q.within(ei(-1<<63), wordTop)
}

// PlantKernelWordsExpanded writes a sum, difference or product of two words into E as the theory's four-digit term, as
// before: the answers are the same and only the host's code differs (a measurement's switch: jvmtheory §3).
var PlantKernelWordsExpanded bool

// PlantDoubleShiftsPrinted leaves a shift or an or kept in E to the printer, as before: a function holding one is not expanded
// (TestTheSelectionsOperationsAreTheTheorysOnGo).
var PlantDoubleShiftsPrinted bool

// PlantWordDivisorPrinted leaves a division of E by a run-time word to the printer, as before: the Go printer's bits.Div64
// stays (TestTheDoubleWordIsItsTheoryOnGo reads the theory's).
var PlantWordDivisorPrinted bool

// byWordDivisor is s by a run-time word w (byWord): the magnitude's digits, |x|'s by abs where x may be negative; a quotient by
// the theory's divw, its precondition the theorem's; a remainder by Horner's rule, remw(remw(0, h, w), l, w), each step's
// high digit below w by construction; the remainder's fact its definition's, [0, w − 1]; the sign put back (sgn, modw).
func (x *dexp) byWordDivisor(out []Stmt, s *Stmt) []Stmt {
	w := s.Args[1]
	_, nat, _ := x.magnitude(s.Args[0])
	var h, l V
	out, h, l = x.digits(out, s.Args[0])
	mh, ml := h, l
	if !nat {
		var ds []V
		out, ds = x.callTo(out, "abs", []V{h, l}, []V{-1, -1})
		mh, ml = ds[0], ds[1]
	}
	zero := new(big.Int)
	qmax := big.NewInt(math.MaxInt64)
	var r []V
	if s.Op == ODiv {
		out, r = x.callTo(out, "divw", []V{mh, ml, w}, []V{-1})
		if !nat {
			// the magnitude's quotient is |q|, at most 2^63 by the site's fact
			var q V
			qmax, _ = x.quotientMax(s)
			out, q = x.ascribe(out, r[0], zero, qmax)
			r = []V{q}
		}
	} else {
		var z V
		out, z = x.emit(out, Stmt{Op: OConst, Lit: core.Int(0), Res: []V{x.fresh("int")}})
		out, r = x.callTo(out, "remw", []V{z, mh, w}, []V{-1})
		out, r = x.callTo(out, "remw", []V{r[0], ml, w}, []V{-1})
		// a remainder by w is below w: its definition
		var q V
		out, q = x.ascribe(out, r[0], zero, new(big.Int).Sub(x.fs[w].v.hi.big(), big.NewInt(1)))
		r = []V{q}
	}
	if x.err != nil {
		return out
	}
	switch {
	case nat:
		out, _ = x.toRow(out, r[0], x.uRow(x.f.Types[s.Res[0]]), s.Res[0])
	case s.Op == OMod:
		out, _ = x.callTo(out, "modw", []V{h, r[0], w}, s.Res)
	default:
		out, _ = x.callTo(out, sign(qmax), []V{h, r[0]}, s.Res)
	}
	return out
}

// quotientMax is |q|'s largest value by the quotient's own fact.
func (x *dexp) quotientMax(s *Stmt) (*big.Int, bool) {
	q := x.fs[s.Res[0]].v
	if !q.finite() {
		return nil, false
	}
	qm := new(big.Int).Abs(q.hi.big())
	if a := new(big.Int).Abs(q.lo.big()); a.Cmp(qm) > 0 {
		qm = a
	}
	return qm, true
}

// split gives a value of E its digits. (Its fact carried to the high digit, ⌊hi / 2⁶⁴⌋, waits for the quotient by a general
// divisor, whose precondition h < d needs it; a quotient by 2^k is total and needs none.)
func (x *dexp) split(out []Stmt, v V, h, l V) []Stmt {
	x.dig[v] = [2]V{h, l}
	return out
}

func (x *dexp) root(v V) V { return x.alias.root(v) }

func (x *dexp) isE(v V) bool { return v >= 0 && x.dbl[x.root(v)] }

var dexpOps = map[Op]string{OAdd: "add", OSub: "sub", OMul: "mul", ONeg: "neg", OOr: "eor"}

// expandable says every use of E in r is one the expansion takes.
func (x *dexp) expandable(r *Region) bool {
	if r == nil {
		return true
	}
	for _, pi := range r.Pis {
		if x.dbl[pi.V] {
			x.alias[pi.V] = pi.Of
		}
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		readsE := false
		for _, a := range s.Args {
			readsE = readsE || x.isE(a)
		}
		x.why = fmt.Sprintf("(%s %s %s)", s.Op, s.Mode, s.Name)
		touchesTable := false
		for _, v := range append(append([]V(nil), s.Args...), s.Res...) {
			touchesTable = touchesTable || x.etab(v)
		}
		for _, sub := range s.Sub {
			for _, v := range sub.Params {
				touchesTable = touchesTable || x.etab(v)
			}
		}
		switch {
		case touchesTable:
			// A TABLE OF E is its stride (stride): its stores, reads, length, storage and restriction, and its versions
			// through loops, joins and πs; a call given one, or anything else, is the printer's
			switch s.Op {
			case OSet, OIndex, OLen, ONew, OArray, ORestrict, OFreeze, OLoop, OIf:
			default:
				return false
			}
		case s.Mode == MDouble && (s.Op == OShl || s.Op == OShr) && len(s.Args) == 2 && !PlantDoubleShiftsPrinted:
			// a shift by a constant kept in E (eshapes-research §3), or a shift right by a count of the run
			if k, ok := x.constInt(s.Args[1]); (!ok || k < 1 || k > 127) && !x.runShift(s) || s.Name != "" || len(s.Res) != 1 {
				return false
			}
		case s.Mode == MDouble:
			if _, ok := dexpOps[s.Op]; !ok || s.Name != "" || len(s.Res) != 1 || s.Op == OOr && PlantDoubleShiftsPrinted {
				return false
			}
		case s.Op == OLoop && len(s.Sub) == 1:
			// a loop's variables in E take words or E's values (ADR 0153)
		case s.Op == OIf:
			// an `if`'s result of E is a join (eshapes-research §1), two digits, each arm's yield its value's
			if len(s.Sub) != 2 {
				for _, v := range s.Res {
					if x.dbl[v] {
						return false
					}
				}
			}
		case readsE && s.Name == "" && len(s.Res) == 1 && x.lowDigits(s) && !x.dbl[s.Res[0]]:
			// read back into a word by the low digits
		case readsE && s.Name == "" && len(s.Res) == 1 && s.Op.IsCmp():
		case readsE && s.Name == "" && len(s.Res) == 1 && s.Op == OShr && x.isE(s.Args[0]) && !x.dbl[s.Res[0]]:
			// read back into a word by a constant count, or by one of the run
			if k, ok := x.constInt(s.Args[1]); (!ok || k < 1 || k > 127) && !x.runShift(s) {
				return false
			}
		case readsE && s.Name == "" && len(s.Res) == 1 && s.Op == OAnd && !x.dbl[s.Res[0]]:
			// by a natural mask, a word: the low digit's
			m := s.Args[1]
			if x.isE(m) {
				m = s.Args[0]
			}
			if x.isE(m) || int(m) >= len(x.fs) || x.fs[m].v.nlo || x.fs[m].v.lo.lt(ei(0)) {
				return false
			}
		case readsE && s.Name == "" && len(s.Res) == 1 && (s.Op == ODiv || s.Op == ORem || s.Op == OMod) && x.isE(s.Args[0]) &&
			!x.isE(s.Args[1]) && !x.dbl[s.Res[0]]:
			if k, ok := x.pow2(s.Args[1]); ok {
				if _, nat := x.natural(s.Args[0]); !nat && s.Op == ORem && k > 62 {
					return false // 2^63 is no word: a signed truncated remainder by it is no word's
				}
			} else if d, ok := x.divisor(s.Args[1]); ok {
				if !x.byConst(s, d) {
					return false // a quotient whose digit the facts do not put below d: the printer's
				}
			} else if !x.byWord(s) {
				return false // by a divisor the facts do not make a positive word, or a quotient not proven one
			}
		case readsE:
			return false
		}
		for _, sub := range s.Sub {
			if !x.expandable(sub) {
				return false
			}
		}
	}
	if r.T == TBranch {
		return x.expandable(r.Then) && x.expandable(r.Else)
	}
	return true
}

func (x *dexp) fresh(ty string) V {
	v := V(len(x.f.Types))
	x.f.Types = append(x.f.Types, ty)
	return v
}

func (x *dexp) emit(out []Stmt, s Stmt) ([]Stmt, V) {
	if len(s.Res) == 0 {
		s.Res = []V{x.fresh("int")}
	}
	s.FromTerm = true
	x.remember(s)
	return append(out, s), s.Res[0]
}

// digits are a value's two digits: its own where it is E's, a word's by its extension.
func (x *dexp) digits(out []Stmt, a V) ([]Stmt, V, V) {
	if x.isE(a) {
		d := x.dig[x.root(a)]
		return out, d[0], d[1]
	}
	u := func(out []Stmt, v V) ([]Stmt, V) {
		if x.uRow(x.f.Types[v]) && !PlantDigitRowBySpelling || x.f.Types[v] == core.U64Type {
			return out, v
		}
		return x.emit(out, Stmt{Op: OCall, Name: rowConv[[2]int{rowS, rowU}], Args: []V{v}, Res: []V{x.fresh(core.U64Type)}})
	}
	out, l := u(out, a)
	nat := PlantSignedReadNatural || x.uRow(x.f.Types[a]) || int(a) < len(x.fs) && !x.fs[a].v.lo.lt(ei(0)) && !x.fs[a].v.nlo
	var h V
	if nat {
		var z V
		out, z = x.emit(out, Stmt{Op: OConst, Lit: core.Int(0), Res: []V{x.fresh("int")}})
		out, h = u(out, z)
	} else {
		var k, s V
		out, k = x.emit(out, Stmt{Op: OConst, Lit: core.Int(63), Res: []V{x.fresh("int")}})
		out, s = x.emit(out, Stmt{Op: OShr, Args: []V{a, k}, Res: []V{x.fresh("int")}})
		out, h = u(out, s)
	}
	if PlantDoubleDigitsSwapped {
		return out, l, h
	}
	return out, h, l
}

// PlantDigitRowBySpelling reads a value's row by its type's spelling, `u64`, as before: a parameter typed by its range
// 0..2^64-1, the unsigned word's row on Go, then goes through the signed row's conversion and IR_P does not verify
// (TestAnUnsignedParameterIsItsOwnLowDigit).
var PlantDigitRowBySpelling bool

// call inlines the theory's fn on args, its results res.
func (x *dexp) call(out []Stmt, fn string, args, res []V) []Stmt {
	// A CONSTANT DIGIT IS STATIC: the instance at it, fn partially evaluated (fn@x_x_0_0, emit.DoubleFunc), its free digits
	// the arguments; where none is constant, or that instance does not build, fn itself
	if !PlantDoubleUnspecialized {
		mask, free, any := make([]string, len(args)), []V(nil), false
		for j, a := range args {
			if c, ok := x.constOf(a); ok {
				mask[j], any = fmt.Sprint(c), true
				continue
			}
			mask[j], free = "x", append(free, a)
		}
		if any {
			if callee, err := doubleCallee(x.tg, fn+"@"+strings.Join(mask, "_")); err == nil {
				return x.inline(out, callee, free, res)
			}
		}
	}
	callee, err := doubleCallee(x.tg, fn)
	if err != nil {
		x.err = fmt.Errorf("the double word's theory: %v", err)
		return out
	}
	return x.inline(out, callee, args, res)
}

// PlantAnswerRowLost binds an instance's answer to the site's result whatever its row, as before (TestAConstantDigitIsInItsRow).
var PlantAnswerRowLost bool

// inRow is v in the row want: the unsigned word's conversion where v is an integer of the language's and want the unsigned word, or back; v itself where the two agree, or neither is a word's.
func inRow(f *Func, out []Stmt, v V, want string) ([]Stmt, V) {
	have := f.Types[v]
	conv := ""
	switch {
	case have == want:
	case want == "u64" && isIntegerType(have):
		conv = "u64-of"
	case have == "u64" && isIntegerType(want):
		conv = "int-of-u64"
	}
	if conv == "" {
		return out, v
	}
	w := V(len(f.Types))
	f.Types = append(f.Types, want)
	return append(out, Stmt{Op: OCall, Name: conv, Args: []V{v}, Res: []V{w}, FromTerm: true}), w
}

// PlantDoubleUnspecialized inlines the theory's general instance at constant digits too: the answers are the same and only
// the code's size differs (a measurement's switch, as PlantDoubleDivByShiftOff was).
var PlantDoubleUnspecialized bool

// inline inlines the instance callee on args, its results res.
func (x *dexp) inline(out []Stmt, callee *Func, args, res []V) []Stmt {
	n := len(out)
	out = inlineInto(x.f, out, callee, args, res, x.ren)
	// AN ANSWER IN ITS RESULT'S ROW: an instance at constant digits answers constants, which are no row's (`int`, its results spelled 0..2^64-1), and the site's result is the unsigned word's. Renamed
	// to the constant as it was, a loop's digit was given an `int` where its parameter is `u64`, and IR_P did not verify (ringrow-2026-12-15). PlantAnswerRowLost.
	for _, r := range res {
		if y, ok := x.ren[r]; ok && !PlantAnswerRowLost {
			out, x.ren[r] = inRow(x.f, out, y, x.f.Types[r])
		}
	}
	// the theory's statements are its term's (FromTerm), decided under the site's facts and counted only if unproven
	var mark func(ss []Stmt)
	mark = func(ss []Stmt) {
		for i := range ss {
			ss[i].FromTerm = true
			for _, sub := range ss[i].Sub {
				mark(sub.Stmts)
			}
		}
	}
	mark(out[n:])
	for i := n; i < len(out); i++ {
		x.remember(out[i])
	}
	return out
}

func (x *dexp) region(r *Region) error {
	if r == nil {
		return nil
	}
	var pis []Pi
	for _, pi := range r.Pis {
		if x.isE(pi.V) || x.isE(pi.Of) || x.isE(pi.Other) {
			continue // a π of E is its source, and a guard against E's value is the theory's order now
		}
		if pi.Len && x.etab(pi.Of) {
			// a table of E's length against a guard: its stride's length is twice the guard's, so the π states what the
			// guard no longer implies (W6); the table is its source, its reads' domain decided before the IR
			x.ren[pi.V] = pi.Of
			continue
		}
		pis = append(pis, pi)
	}
	r.Pis = pis
	var out []Stmt
	for i := range r.Stmts {
		out = x.stmt(out, r.Stmts[i])
		if x.err != nil {
			return x.err
		}
	}
	// AN EXIT INTO A LOOP'S VARIABLES OF E gives each its digits
	if r.T == TContinue && len(x.loops) > 0 {
		ps := x.loops[len(x.loops)-1]
		var args []V
		for j, a := range r.Args {
			if j < len(ps) && x.dbl[ps[j]] {
				var h, l V
				out, h, l = x.digits(out, a)
				args = append(args, h, l)
				continue
			}
			args = append(args, a)
		}
		r.Args = args
	}
	r.Stmts = out
	if r.T == TBranch {
		if err := x.region(r.Then); err != nil {
			return err
		}
		return x.region(r.Else)
	}
	return nil
}

// breakArgs gives a loop's results of E their digits at its breaks.
func (x *dexp) breakArgs(r *Region, res []V) {
	if r == nil {
		return
	}
	if r.T == TBreak {
		var args []V
		out := r.Stmts
		for j, a := range r.Args {
			if j < len(res) && x.dbl[res[j]] {
				var h, l V
				out, h, l = x.digits(out, a)
				args = append(args, h, l)
				continue
			}
			args = append(args, a)
		}
		r.Stmts, r.Args = out, args
	}
	for i := range r.Stmts {
		if r.Stmts[i].Op != OLoop { // an inner loop's breaks are its own
			for _, sub := range r.Stmts[i].Sub {
				x.breakArgs(sub, res)
			}
		}
	}
	if r.T == TBranch {
		x.breakArgs(r.Then, res)
		x.breakArgs(r.Else, res)
	}
}

// anyDbl says some value of vs is E's.
func (x *dexp) anyDbl(vs []V) bool {
	for _, v := range vs {
		if x.dbl[v] {
			return true
		}
	}
	return false
}

// yieldArgs gives each of r's own yields into an `if`'s result of E its value's digits, as breakArgs does a loop's breaks.
func (x *dexp) yieldArgs(r *Region, res []V) {
	if r == nil {
		return
	}
	switch r.T {
	case TYield:
		var args []V
		out := r.Stmts
		for j, a := range r.Args {
			if j < len(res) && x.dbl[res[j]] {
				var h, l V
				out, h, l = x.digits(out, a)
				args = append(args, h, l)
				continue
			}
			args = append(args, a)
		}
		r.Stmts, r.Args = out, args
	case TBranch:
		x.yieldArgs(r.Then, res)
		x.yieldArgs(r.Else, res)
	}
}

func (x *dexp) stmt(out []Stmt, s Stmt) []Stmt {
	// a table of E's storage and restriction are twice its length (stride)
	if s.Op == ONew && len(s.Res) == 1 && x.etab(s.Res[0]) && len(s.Args) > 0 {
		out, s.Args[0] = x.twice(out, s.Args[0])
	}
	if s.Op == ORestrict && len(s.Args) == 2 && x.etab(s.Args[0]) {
		out, s.Args[1] = x.twice(out, s.Args[1])
	}
	switch {
	case s.Op == OShr && s.Name == "" && len(s.Res) == 1 && (x.isE(s.Args[0]) || x.dbl[s.Res[0]]) && x.runShift(&s):
		// ⌊x / 2^k⌋, k KNOWN AT RUN TIME: the theory's vshru, or vshrs where x may be negative, its cases branches on k; a result
		// in E its two digits, one proven in a word its low digit, read signed where x may be negative
		var h, l V
		out, h, l = x.digits(out, s.Args[0])
		fn := "vshrs"
		_, nat := x.natural(s.Args[0])
		if nat {
			fn = "vshru"
		}
		if x.dbl[s.Res[0]] {
			d := [2]V{x.fresh(core.U64Type), x.fresh(core.U64Type)}
			out, _ = x.callTo(out, fn, []V{h, l, s.Args[1]}, d[:])
			return x.split(out, s.Res[0], d[0], d[1])
		}
		var d []V
		out, d = x.callTo(out, fn, []V{h, l, s.Args[1]}, []V{-1, -1})
		if x.err != nil {
			return out
		}
		if res := x.uRow(x.f.Types[s.Res[0]]); nat || res {
			out, _ = x.toRow(out, d[1], res, s.Res[0])
			return out
		}
		out, _ = x.callTo(out, "sread", d[1:], s.Res)
		return out
	case s.Op == OSet && len(s.Args) == 3 && x.etab(s.Args[0]):
		// A TABLE OF E IS ITS STRIDE (products.md §4, ADR 0189): [0, n) → U × U ≅ [0, 2n) → U, position i's digits at 2i and
		// 2i + 1, the low one first, as every target has held it
		var i0, i1, h, l V
		out, i0, i1 = x.stride(out, s.Args[1])
		out, h, l = x.digits(out, s.Args[2])
		if PlantStrideSwapped {
			h, l = l, h
		}
		t := x.fresh(x.f.Types[s.Args[0]])
		out = append(out, Stmt{Op: OSet, Args: []V{s.Args[0], i0, l}, Res: []V{t}, Src: s.Src, FromTerm: true})
		return append(out, Stmt{Op: OSet, Args: []V{t, i1, h}, Res: s.Res, Src: s.Src, FromTerm: true})
	case s.Op == OIndex && len(s.Args) == 2 && x.etab(s.Args[0]):
		var i0, i1 V
		out, i0, i1 = x.stride(out, s.Args[1])
		l, h := x.fresh(core.U64Type), x.fresh(core.U64Type)
		out = append(out, Stmt{Op: OIndex, Args: []V{s.Args[0], i0}, Res: []V{l}, Src: s.Src, FromTerm: true},
			Stmt{Op: OIndex, Args: []V{s.Args[0], i1}, Res: []V{h}, Src: s.Src, FromTerm: true})
		return x.split(out, s.Res[0], h, l)
	case s.Op == OLen && len(s.Args) == 1 && x.etab(s.Args[0]):
		n2 := x.fresh("int")
		out = append(out, Stmt{Op: OLen, Args: s.Args, Res: []V{n2}, Src: s.Src, FromTerm: true})
		var two V
		out, two = x.emit(out, Stmt{Op: OConst, Lit: core.Int(2), Res: []V{x.fresh("int")}})
		return append(out, Stmt{Op: ODiv, Mode: MExact, Args: []V{n2, two}, Res: s.Res, Src: s.Src, FromTerm: true})
	case s.Op == OArray && len(s.Res) == 1 && x.etab(s.Res[0]):
		var ds []V
		for _, a := range s.Args {
			var h, l V
			out, h, l = x.digits(out, a)
			ds = append(ds, l, h)
		}
		s.Args, s.FromTerm = ds, true
		return append(out, s)
	case s.Name == "" && len(s.Res) == 1 && s.Op == OShr && x.isE(s.Args[0]) && !x.dbl[s.Res[0]]:
		// x >> k READ BACK INTO A WORD, ⌊x / 2^k⌋: below 64 the 128-bit shift's low digit (shrq, the same bits for either
		// reading), from 64 on the high digit's own shift; a signed result its digit read signed (sread), then shifted by S's >>
		k, _ := x.constInt(s.Args[1])
		var h, l V
		out, h, l = x.digits(out, s.Args[0])
		_, nat := x.natural(s.Args[0])
		res := x.uRow(x.f.Types[s.Res[0]])
		var u []V
		switch {
		case k <= 63:
			out, u = x.callTo(out, fmt.Sprintf("shrq~%d", k), []V{h, l}, []V{-1})
			if nat {
				out, _ = x.toRow(out, u[0], res, s.Res[0])
				return out
			}
			out, _ = x.callTo(out, "sread", u, s.Res)
			return out
		case nat:
			var j, q V
			out, j = x.emit(out, Stmt{Op: OConst, Lit: core.Int(k - 64), Res: []V{x.fresh("int")}})
			out, q = x.emit(out, Stmt{Op: OCall, Name: "u64>>", Args: []V{h, j}, Res: []V{x.fresh(core.U64Type)}})
			out, _ = x.toRow(out, q, res, s.Res[0])
			return out
		case k == 64:
			out, _ = x.callTo(out, "sread", []V{h}, s.Res)
			return out
		default:
			out, u = x.callTo(out, "sread", []V{h}, []V{-1})
			var j V
			out, j = x.emit(out, Stmt{Op: OConst, Lit: core.Int(k - 64), Res: []V{x.fresh("int")}})
			return append(out, Stmt{Op: OShr, Mode: MExact, Args: []V{u[0], j}, Res: s.Res, Src: s.Src, FromTerm: true})
		}
	case s.Name == "" && len(s.Res) == 1 && s.Op == OAnd && (x.isE(s.Args[0]) || x.isE(s.Args[1])) && !x.dbl[s.Res[0]]:
		// x & m FOR A NATURAL MASK m, a word: the low digit's, ℤ's & being 2-adic and m's high digit 0
		e, m := s.Args[0], s.Args[1]
		if x.isE(m) {
			e, m = m, e
		}
		var l, q V
		out, _, l = x.digits(out, e)
		out, m = x.toRow(out, m, true, -1)
		out, q = x.emit(out, Stmt{Op: OCall, Name: "u64&", Args: []V{l, m}, Res: []V{x.fresh(core.U64Type)}})
		out, _ = x.toRow(out, q, x.uRow(x.f.Types[s.Res[0]]), s.Res[0])
		return out
	case s.Op == OConst && len(s.Res) == 1 && x.dbl[s.Res[0]]:
		// E's literal is its two digits, U's literals: c's residue mod 2¹²⁸ (ADR 0252)
		c, _ := ConstValue(s.Lit)
		m := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))
		digit := func(d *big.Int) V {
			var v V
			out, v = x.emit(out, Stmt{Op: OConst, Lit: intLit(d), Res: []V{x.fresh(core.U64Type)}})
			return v
		}
		h := digit(new(big.Int).And(new(big.Int).Rsh(c, 64), m))
		l := digit(new(big.Int).And(c, m))
		return x.split(out, s.Res[0], h, l)
	case s.Mode == MDouble && (s.Op == OShl || s.Op == OShr):
		// x·2^k, or ⌊x / 2^k⌋ by x's reading, kept in E: the theory's digit-wise shift at k
		k, _ := x.constInt(s.Args[1])
		var h, l V
		out, h, l = x.digits(out, s.Args[0])
		fn := "eshl"
		if s.Op == OShr {
			fn = "eshrs"
			if _, nat := x.natural(s.Args[0]); nat {
				fn = "eshru"
			}
		}
		d := [2]V{x.fresh(core.U64Type), x.fresh(core.U64Type)}
		out = x.call(out, fmt.Sprintf("%s~%d", fn, k), []V{h, l}, d[:])
		return x.split(out, s.Res[0], d[0], d[1])
	case s.Mode == MDouble && (s.Op == OAdd || s.Op == OSub || s.Op == OMul) && len(s.Args) == 2 && len(s.Res) == 1 &&
		!x.isE(s.Args[0]) && !x.isE(s.Args[1]) && !PlantKernelWordsExpanded:
		// A SUM, DIFFERENCE OR PRODUCT OF TWO WORDS INTO E IS THE KERNEL ITSELF (jvmtheory §3): ι(a) ∘ ι(b), ι each row's
		// inclusion into E, whatever the rows; the theory's four-digit term for it is only that kernel at the digits of U, which
		// hides a signed product from a host whose own is signed (the JVM's Math.multiplyHigh). Kept as it stands, the program's
		// own statement, its digits read back as the theory reads its own kernel: h = x >> 64 (in its reading's row, then U's
		// residue), l = x & (2⁶⁴ − 1), the mask the theory's own (ones)
		out = append(out, s)
		_, nat := x.natural(s.Res[0])
		var k, h, l V
		out, k = x.emit(out, Stmt{Op: OConst, Lit: core.Int(64), Res: []V{x.fresh("int")}})
		hty := "int"
		if nat {
			hty = core.U64Type
		}
		out, h = x.emit(out, Stmt{Op: OShr, Mode: MExact, Args: []V{s.Res[0], k}, Res: []V{x.fresh(hty)}})
		out, h = x.toRow(out, h, true, -1)
		var m []V
		out, m = x.callTo(out, "ones", nil, []V{-1})
		out, l = x.emit(out, Stmt{Op: OAnd, Mode: MExact, Args: []V{s.Res[0], m[0]}, Res: []V{x.fresh(core.U64Type)}})
		return x.split(out, s.Res[0], h, l)
	case s.Mode == MDouble:
		var args []V
		for _, a := range s.Args {
			var h, l V
			out, h, l = x.digits(out, a)
			args = append(args, h, l)
		}
		d := [2]V{x.fresh(core.U64Type), x.fresh(core.U64Type)}
		out = x.call(out, dexpOps[s.Op], args, d[:])
		return x.split(out, s.Res[0], d[0], d[1])
	case s.Op == OIf && len(s.Sub) == 2 && x.anyDbl(s.Res):
		// AN `if`'S RESULT OF E IS A JOIN (eshapes-research §1): its two digits, each arm's yield giving its value's
		var res []V
		var after []Stmt
		for _, v := range s.Res {
			if x.dbl[v] {
				d := [2]V{x.fresh(core.U64Type), x.fresh(core.U64Type)}
				after = x.split(after, v, d[0], d[1])
				res = append(res, d[0], d[1])
				continue
			}
			res = append(res, v)
		}
		for _, sub := range s.Sub {
			if err := x.region(sub); err != nil {
				x.err = err
			}
			x.yieldArgs(sub, s.Res)
		}
		s.Res = res
		return append(append(out, s), after...)
	case s.Op == OLoop && len(s.Sub) == 1:
		body := s.Sub[0]
		var params, inits []V
		for j, p := range body.Params {
			if x.dbl[p] {
				d := [2]V{x.fresh(core.U64Type), x.fresh(core.U64Type)}
				body.Stmts = x.split(body.Stmts, p, d[0], d[1])
				params = append(params, d[0], d[1])
				if j < len(s.Args) {
					var h, l V
					out, h, l = x.digits(out, s.Args[j])
					inits = append(inits, h, l)
				}
				continue
			}
			params = append(params, p)
			if j < len(s.Args) {
				inits = append(inits, s.Args[j])
			}
		}
		old := append([]V(nil), body.Params...)
		body.Params, s.Args = params, inits
		var res []V
		var after []Stmt
		for _, v := range s.Res {
			if x.dbl[v] {
				d := [2]V{x.fresh(core.U64Type), x.fresh(core.U64Type)}
				after = x.split(after, v, d[0], d[1])
				res = append(res, d[0], d[1])
				continue
			}
			res = append(res, v)
		}
		x.loops = append(x.loops, old)
		x.err = x.region(body)
		x.loops = x.loops[:len(x.loops)-1]
		// the breaks after the body, whose values' digits it made
		x.breakArgs(body, s.Res)
		s.Res = res
		return append(append(out, s), after...)
	case s.Name == "" && len(s.Res) == 1 && x.lowDigits(&s) && (x.isE(s.Args[0]) || x.isE(s.Args[1])):
		// READ BACK INTO A WORD: ℤ → ℤ/2⁶⁴ is a ring homomorphism, and the bit operations' 2-adic one, so the result is the low digits' own operation
		row := intRows[rowU].ops[s.Op]
		if s.Op.IsBit() {
			row = intRows[rowU].bits[s.Op]
		}
		var ls []V
		for j, a := range s.Args {
			var l V
			if s.Op == OShl && j == 1 { // a count is a word
				ls = append(ls, a)
				continue
			}
			out, _, l = x.digits(out, a)
			ls = append(ls, l)
		}
		if x.f.Types[s.Res[0]] == core.U64Type {
			return append(out, Stmt{Op: OCall, Name: row, Args: ls, Res: s.Res, Src: s.Src, FromTerm: true})
		}
		var u V
		out, u = x.emit(out, Stmt{Op: OCall, Name: row, Args: ls, Res: []V{x.fresh(core.U64Type)}})
		return append(out, Stmt{Op: OCall, Name: rowConv[[2]int{rowU, rowS}], Args: []V{u}, Res: s.Res, Src: s.Src, FromTerm: true})
	case s.Name == "" && len(s.Res) == 1 && (s.Op == ODiv || s.Op == ORem || s.Op == OMod) && x.isE(s.Args[0]):
		// A QUOTIENT OR REMAINDER BY 2^k: its low digit, the theory's shift or mask at k; a signed dividend's quotient raised
		// first (shrs), its truncated remainder signed (rems), and `mod` the low bits whatever the sign
		if d, ok := x.divisor(s.Args[1]); ok {
			return x.byDivisor(out, &s, d)
		}
		if _, ok := x.pow2(s.Args[1]); !ok {
			return x.byWordDivisor(out, &s)
		}
		k, _ := x.pow2(s.Args[1])
		var h, l V
		out, h, l = x.digits(out, s.Args[0])
		_, nat := x.natural(s.Args[0])
		var fn string
		switch {
		case s.Op == ODiv && nat:
			fn = fmt.Sprintf("shrq~%d", k)
		case s.Op == ODiv:
			fn = fmt.Sprintf("shrs~%d", k)
		case s.Op == ORem && !nat:
			// a word read signed, the result's own
			return x.call(out, fmt.Sprintf("rems~%d", k), []V{h, l}, s.Res)
		default:
			fn = fmt.Sprintf("remp~%d", k)
		}
		if x.f.Types[s.Res[0]] == core.U64Type {
			return x.call(out, fn, []V{h, l}, s.Res)
		}
		u := x.fresh(core.U64Type)
		out = x.call(out, fn, []V{h, l}, []V{u})
		return append(out, Stmt{Op: OCall, Name: rowConv[[2]int{rowU, rowS}], Args: []V{u}, Res: s.Res, Src: s.Src, FromTerm: true})
	case s.Name == "" && len(s.Res) == 1 && s.Op.IsCmp() && (x.isE(s.Args[0]) || x.isE(s.Args[1])):
		a, b := s.Args[0], s.Args[1]
		out, ah, al := x.digits(out, a)
		out, bh, bl := x.digits(out, b)
		nat := func(v V) bool { r := x.root(v); return int(r) < len(x.fs) && !x.fs[r].v.nlo && !x.fs[r].v.lo.lt(ei(0)) }
		lt := "lts"
		if nat(a) && nat(b) {
			lt = "ltu"
		}
		// each relation by the theory's two: a < b, b < a, ¬(b < a), ¬(a < b), a = b, ¬(a = b)
		fn, args, neg := lt, []V{ah, al, bh, bl}, false
		switch s.Op {
		case OGt:
			args = []V{bh, bl, ah, al}
		case OLe:
			args, neg = []V{bh, bl, ah, al}, true
		case OGe:
			neg = true
		case OEq:
			fn = "eq"
		case ONe:
			fn, neg = "eq", true
		}
		if !neg {
			return x.call(out, fn, args, s.Res)
		}
		t := x.fresh("bool")
		out = x.call(out, fn, args, []V{t})
		yes, no := x.fresh("bool"), x.fresh("bool")
		then := &Region{Stmts: []Stmt{{Op: OConst, Lit: core.Bool(false), Res: []V{yes}, FromTerm: true}}, T: TYield, Args: []V{yes}}
		els := &Region{Stmts: []Stmt{{Op: OConst, Lit: core.Bool(true), Res: []V{no}, FromTerm: true}}, T: TYield, Args: []V{no}}
		return append(out, Stmt{Op: OIf, Args: []V{t}, Res: s.Res, Sub: []*Region{then, els}, Src: s.Src})
	}
	for _, sub := range s.Sub {
		if err := x.region(sub); err != nil {
			x.err = err
		}
	}
	return append(out, s)
}

// PlantPiRowKept leaves a π its interval when its source moved into a word's row (TestAGuardOverADoubleWordValueIsInItsRow).
var PlantPiRowKept bool

// metInRow is a π's type pi met with its source's src, where both are integer ranges (the word's `int`, the unsigned word's `u64`) and
// pi is not already within src; pi itself otherwise, and src where the two do not meet (a path no value reaches).
func metInRow(tg *emit.Target, pi, src string) string {
	if subtype(tg, pi, src) {
		return pi
	}
	rng := func(t string) (lo, hi *big.Int, ok bool) {
		switch t {
		case "int":
			return big.NewInt(tg.Word.Lo), big.NewInt(tg.Word.Hi), true
		case core.U64Type:
			return new(big.Int), new(big.Int).SetUint64(^uint64(0)), true
		}
		return core.IntRangeBig(t)
	}
	lp, hp, ok1 := rng(pi)
	ls, hs, ok2 := rng(src)
	if !ok1 || !ok2 {
		return pi
	}
	if lp.Cmp(ls) < 0 {
		lp = ls
	}
	if hp.Cmp(hs) > 0 {
		hp = hs
	}
	if lp.Cmp(hp) > 0 {
		return src
	}
	return "int " + lp.String() + " " + hp.String()
}
