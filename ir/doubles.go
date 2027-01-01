package ir

import (
	"fmt"
	"math"
	"math/big"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE NUMBERS OF F64 AS DOUBLES (ADR 0086, numbers.md §5, §6.2).
//
// F64 ⊂ N is a set, and a value proven in it is held as a double: the
// abstraction function d(x) = the real a finite binary64 x denotes, which is
// onto F64 and identifies −0 with +0, so = and < on doubles are N's (IEEE 754
// §5.11 compares finite values as reals). An operation of N on doubles is
// exact and has no double in general; it is realized only under a rounding.
//
// REALIZATION IS A REWRITE BY THE TARGET'S EQUATIONS. A declaration whose
// `ensure` is `r == round(F64, t)`, t a term over its parameters, is the
// equation round(F64, t) = f(x̄), read right to left: wherever the program's
// round(F64, u) matches t, it is that call. The match is modulo the
// commutativity of + and · (sound, because u is an exact term of N and a ring
// identity preserves its value), and a pattern's variable binds only a value
// that is not an operation of N: a double, an integer (made a double by the
// target's exact conversion, round(F64, n) = n for |n| ≤ 2⁵³), or a constant
// that is a double. So round(F64, round(F64, a·b) + c) is two calls, never a
// fused one: its inner rounding is a leaf (planted fault plantFuseFault).
//
// COMPARISONS ARE EXACT, by a Galois connection. The inclusion ι : F64 ↪ ℚ has
// both adjoints, ⌊·⌋ and ⌈·⌉ onto F64: ι(x) ≤ q ⟺ x ≤ ⌊q⌋ and q ≤ ι(x) ⟺ ⌈q⌉ ≤
// x. So a double compared with any constant q is compared with a double:
// x < q ⟺ x ≤ ⌊q⌋ when q ∉ F64, x = q is false there, and the same for the
// others.
//
// THE OBLIGATIONS ARE DECIDED HERE, on an interval domain over the reals with
// double ends, each operation rounded outward (Moore 1966): each rounding's
// term inside [−MAX, MAX], which makes the nearest rounding finite (IEEE 754
// §7.4: it overflows only from 2¹⁰²⁴ − 2⁹⁷⁰), each ÷'s divisor away from 0, and
// each conversion's integer within ±2⁵³. Every value of F64 lies in [−MAX, MAX],
// by induction over the execution once every obligation is proven, so that is
// a double's ⊤. A loop's accumulator is bounded by its trip count (accumulate).
//
// Not built here (numbers.md §9): a rounding onto F64 of a decimal, a mode but
// 'nearest (IEEE's directed modes are the host's dynamic state), F32, sqrt,
// an exact interior (a term of doubles not rounded), and `-checked` for a
// rounding.

// realization is a declaration whose result is round(F64, term).
type realization struct {
	prim   string
	params []string
	sets   []string // each parameter's canonical set
	term   *core.Term
	onto   core.Grid // the format it rounds onto
}

// realizationsKey names a target's []realization in its Cache.
type realizationsKey struct{}

// realizationsOf is the target's realizations, in name order, so the rewrite
// is a function of its input.
func realizationsOf(tg *emit.Target) []realization {
	if v, ok := tg.Cache().Load(realizationsKey{}); ok {
		return v.([]realization)
	}
	var out []realization
	for name, p := range tg.Prims.All() {
		e := p.Ensures
		if e == nil || e.Kind != core.KApp || len(e.Kids) != 3 || !isNamed(e.Kids[0], "=") || !isNamed(e.Kids[1], "result") {
			continue
		}
		r := e.Kids[2]
		if r.Kind != core.KApp || len(r.Kids) != 4 || !isNamed(r.Kids[0], core.RoundName) || r.Kids[1].Kind != core.KStr ||
			r.Kids[3].Kind != core.KStr || r.Kids[3].Str != core.RoundNearest {
			continue
		}
		onto, isFloat := core.FloatGrid(r.Kids[1].Str)
		if !isFloat || core.FloatType(onto, nil, nil) != r.Kids[1].Str { // a whole format, F64's or one within it (ADR 0291)
			continue
		}
		if len(p.Names) != len(p.Args) || !ringTerm(r.Kids[2], p.Names) {
			continue
		}
		out = append(out, realization{prim: name, params: p.Names, sets: p.Args, term: r.Kids[2], onto: onto})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].prim < out[j].prim })
	tg.Cache().Store(realizationsKey{}, out)
	return out
}

func isNamed(t *core.Term, name string) bool {
	return t != nil && t.Kind == core.KName && t.Name == name
}

// ringTerm reports a term of the ring's operations (and one ÷ at its root)
// over the parameters: what a realization may state. A transcendental is not
// one, so a declaration claiming round(F64, exp(x)) realizes nothing
// (numbers.md §6.2).
func ringTerm(t *core.Term, params []string) bool {
	var walk func(t *core.Term, root bool) bool
	walk = func(t *core.Term, root bool) bool {
		switch t.Kind {
		case core.KName:
			for _, p := range params {
				if p == t.Name {
					return true
				}
			}
			return false
		case core.KApp:
			if len(t.Kids) != 3 || t.Kids[0].Kind != core.KName {
				return false
			}
			switch t.Kids[0].Name {
			case "+", "-", "*":
			case core.QuoName:
				if !root {
					return false
				}
			default:
				return false
			}
			return walk(t.Kids[1], false) && walk(t.Kids[2], false)
		}
		return false
	}
	return walk(t, true)
}

// realized is one rounding made a call: the obligations decide reads.
type realized struct {
	res  V
	r    *realization
	args map[string]V // each parameter's argument, as passed
	what string
	line int32 // the source line it is of
	// exact: it is the inclusion of an integer and no rounding the program wrote, so the integer is owed to be a number of the format (inclusion)
	exact bool
}

type doubles struct {
	line  int32 // the source line of the statement being rewritten, for a refusal
	tg    *emit.Target
	f     *Func
	pats  []realization
	def   map[V]Stmt
	lit   map[V]*big.Rat
	calls map[V]*realized
	// params' and results' declared intervals, read before their types are
	// made the double's: F64 ∩ [lo, hi] (numbers.md §2)
	declared map[V]rv
	results  []rv
	hasRes   []bool
	hoisted  []Stmt
	// each rounding onto F64 ∩ [lo, hi]: its value inside [lo, hi]
	within []inSet
	// the tables that something says are of a format narrower than a double's in memory, and their types there (floattable.go)
	floats   map[V]string
	narrow   map[V]string   // and the numbers
	floatRes map[int]string // and the results
	err      error
}

type inSet struct {
	v    V
	in   rv
	what string
	of   bool // v is an operand of the rounding `what`, which is one rounding of the set's own elements only
	line int32
	end  *End // the claim's
}

func (d *doubles) fail(format string, args ...any) {
	if d.err == nil {
		d.err = fmt.Errorf(format, args...)
	}
}

func (d *doubles) isDouble(v V) bool { return d.f.Types[v] == core.F64Name }

func (d *doubles) isInt(v V) bool {
	ty := d.f.Types[v]
	if ty == "int" {
		return true
	}
	_, _, ok := core.IntRangeBig(ty)
	return ok
}

// realizeDoubles realizes every rounding onto F64 by the target's
// declarations, makes every comparison of a double one of doubles, and makes
// each F64 ∩ [lo, hi] the double it is held in. It returns nil when f has no
// number of F64 to realize.
func realizeDoubles(tg *emit.Target, f *Func) (*doubles, error) {
	if !needsDoubles(f) && !asksFloatTable(tg, f) {
		return nil, nil
	}
	d := &doubles{tg: tg, f: f, pats: realizationsOf(tg), def: map[V]Stmt{}, lit: map[V]*big.Rat{},
		calls: map[V]*realized{}, declared: map[V]rv{}}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := r.Stmts[i]
			for _, v := range s.Res {
				d.def[v] = s
			}
			if s.Op == OConst && len(s.Res) == 1 {
				switch s.Lit.Kind {
				case core.KInt:
					d.lit[s.Res[0]] = new(big.Rat).SetInt64(s.Lit.Int)
				case core.KDec:
					d.lit[s.Res[0]] = s.Lit.Dec.Rat()
				}
			}
		}
	})
	d.declare()
	d.closed()
	d.answers(d.f.Body)
	d.region(f.Body)
	f.Body.Stmts = append(d.hoisted, f.Body.Stmts...)
	d.sweep()
	d.residue()
	d.literals()
	if d.err != nil {
		return nil, d.err
	}
	return d, nil
}

// needsDoubles reports a rounding onto F64, an operation of N with a double
// operand, a comparison of a double with anything but a double, or a set
// F64 ∩ [lo, hi].
func needsDoubles(f *Func) bool {
	found := false
	bounded := func(ty string) bool {
		_, ok := f64Bounds(ty)
		_, okEl := f64Bounds(core.ArrayElem(ty))
		return ok || okEl
	}
	for _, p := range f.Params {
		found = found || bounded(f.Types[p])
	}
	for _, ty := range f.Results {
		found = found || bounded(ty)
	}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			if !pi.Len && pi.Other >= 0 && (f.Types[pi.Of] == core.F64Name) != (f.Types[pi.Other] == core.F64Name) {
				found = true
			}
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OCall && !PlantHostsNumbersPlain {
				for _, v := range s.Res {
					found = found || bounded(f.Types[v])
				}
			}
			switch {
			case s.Op == ORound && core.IsF64Set(s.Type), s.Claim != nil && asksASet(s.Claim.P):
				found = true
			case s.Op.IsCmp() || numberOp(s):
				dbl, other := false, false
				for _, a := range s.Args {
					if f.Types[a] == core.F64Name {
						dbl = true
					} else {
						other = true
					}
				}
				if dbl && (other || s.Op.IsArith()) {
					found = true
				}
			}
		}
	})
	return found
}

// declare reads each parameter's and result's F64 ∩ [lo, hi], and makes the
// type the double's, which is the set's representation.
func (d *doubles) declare() {
	bounds := doubleBounds
	d.floatTables()
	for _, p := range d.f.Params {
		if b, ty, ok := bounds(d.f.Types[p]); ok {
			d.declared[p] = b
			d.f.Types[p] = ty
		}
	}
	d.assumed()
	d.f.Walk(func(r *Region) { // what the host says of its answers, a fact as its `ensure` is
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OCall && !PlantHostsNumbersPlain {
				for _, v := range s.Res {
					if b, _, ok := bounds(d.f.Types[v]); ok {
						d.declared[v] = b
					}
				}
			}
		}
	})
	d.results = make([]rv, len(d.f.Results))
	d.hasRes = make([]bool, len(d.f.Results))
	for j, ty := range d.f.Results {
		if b, nty, ok := bounds(ty); ok {
			d.results[j], d.hasRes[j] = b, true
			d.f.Results[j] = nty
		}
	}
	for v, ty := range d.f.Types {
		if _, nty, ok := bounds(ty); ok {
			d.f.Types[v] = nty
		}
	}
}

// PlantHostsNumbersPlain takes a host's answer in a set of decimals for no double, as before (TestAHostsAnswerIsInItsSetOfDecimals).
var PlantHostsNumbersPlain bool

// assumed takes the bounds the header's `where` gives a parameter, `x <= 1000.0`, as those of its set: { x ∈ F64 : φ } and x ∈ F64 where φ are one claim (ADR 0062). It reads what stands before the body's first operation, which holds of every call;
// what is assumed later is of the runs that came so far, and a value has one interval here. PlantDoubleWhereUnread.
func (d *doubles) assumed() {
	if PlantDoubleWhereUnread {
		return
	}
	is := map[V]bool{}
	for _, p := range d.f.Params {
		is[p] = d.isDouble(p)
	}
	for i := range d.f.Body.Stmts {
		s := &d.f.Body.Stmts[i]
		switch {
		case s.Op == OConst || s.Op.IsCmp() || s.Op == ORequire && s.Claim != nil && s.Claim.Assumed:
		case s.Op == OAssume:
			c, ok := d.def[s.Args[0]]
			if !ok || !c.Op.IsCmp() || len(c.Args) != 2 {
				continue
			}
			for k, p := range c.Args {
				q, up := d.lit[c.Args[1-k]], c.Op == OLe || c.Op == OLt // p is below q, or above it
				if !is[p] || q == nil || !up && c.Op != OGe && c.Op != OGt {
					continue
				}
				b, ok := d.declared[p]
				if !ok {
					b = rvF64
				}
				if up == (k == 0) {
					b.hi = math.Min(b.hi, ratUp(q))
				} else {
					b.lo = math.Max(b.lo, ratDown(q))
				}
				d.declared[p] = b
			}
		default:
			return
		}
	}
}

// PlantDoubleWhereUnread reads the sets alone, as before (TestADoublesWhereIsItsSet).
var PlantDoubleWhereUnread bool

// doubleBounds is the interval of F64 ∩ [lo, hi], a value's set or its table's elements', and the type with the double in its place.
func doubleBounds(ty string) (rv, string, bool) {
	if b, ok := f64Bounds(ty); ok {
		return b, core.F64Name, true
	}
	if e := core.ArrayElem(ty); e != "" {
		if b, ok := f64Bounds(e); ok {
			return b, strings.TrimSuffix(ty, e) + core.F64Name, true
		}
	}
	return rv{}, ty, false
}

// f64Bounds is F64 ∩ [lo, hi]'s interval, with outward double ends.
func f64Bounds(ty string) (rv, bool) {
	lo, hi, ok := core.F64Range(ty)
	if !ok {
		return rv{}, false
	}
	g, _ := core.FloatGrid(ty)
	return rv{lo: ratDown(lo.Rat()), hi: ratUp(hi.Rat()), g: formatOf(g)}.meet(rvF64), true
}

// negations makes 0 − x of a double, which is what `-x` is read as, its rounding onto F64, which is exact, F64 being closed under negation: the host's 0 − x, whose zero is F64's one. That is where
// anything reads it but the rounding of it alone, which is that already.
func (d *doubles) negations() {
	if PlantNegationUnheld {
		return
	}
	read := map[V]bool{}
	note := func(vs []V) {
		for _, v := range vs {
			read[v] = true
		}
	}
	d.f.Walk(func(r *Region) {
		note(r.Args)
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op != ORound && (!PlantNegationInItsTerm || s.Op != OQuo && !numberOp(s)) {
				note(s.Args)
			}
		}
	})
	d.f.Walk(func(r *Region) {
		var out []Stmt
		for i, s := range r.Stmts {
			if s.Op == OSub && numberOp(&s) && read[s.Res[0]] && d.isDouble(s.Args[1]) {
				if q, ok := d.lit[s.Args[0]]; ok && q.Sign() == 0 {
					if out == nil {
						out = slices.Clone(r.Stmts[:i])
					}
					t, v := d.fresh(core.NumType), s.Res[0]
					s.Res = []V{t}
					d.def[t], d.f.Types[v] = s, core.F64Name
					out = append(out, s)
					s = Stmt{Op: ORound, Type: core.F64Name, Name: core.RoundNearest, Args: []V{t}, Res: []V{v}, Line: s.Line, Src: s.Src}
					d.def[v] = s
				}
			}
			if out != nil {
				out = append(out, s)
			}
		}
		if out != nil {
			r.Stmts = out
		}
	})
}

// PlantNegationUnheld leaves `-x` of a double a number no representation holds, as before (TestANegationOfADoubleIsOne).
var PlantNegationUnheld bool

// PlantNegationInItsTerm leaves `-x` a part of the sum that reads it, which no target has an operation for (TestAFunctionAnswersANegation).
var PlantNegationInItsTerm bool

// closed retypes a negation of a double as the double it is: F64 is closed
// under negation, so −x needs no rounding.
func (d *doubles) closed() {
	d.negations()
	for changed := true; changed; {
		changed = false
		d.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if s.Op == ONeg && len(s.Res) == 1 && d.f.Types[s.Res[0]] != core.F64Name && d.isDouble(s.Args[0]) {
					d.f.Types[s.Res[0]] = core.F64Name
					d.def[s.Res[0]] = *s
					changed = true
				}
			}
		})
	}
}

// answers types a result by what is answered, where that was a number and is a double now.
func (d *doubles) answers(r *Region) {
	switch r.T {
	case TYield:
		for j, v := range r.Args {
			if j < len(d.f.Results) && d.f.Results[j] == core.NumType && d.isDouble(v) && !PlantNegationUnanswered {
				d.f.Results[j] = core.F64Name
			}
		}
	case TBranch:
		d.answers(r.Then)
		d.answers(r.Else)
	}
}

// PlantNegationUnanswered leaves the function that answers `-x` a function to a number, which no target has (TestAFunctionAnswersANegation).
var PlantNegationUnanswered bool

// region rewrites r's statements in order, then its π-parameters' relations.
func (d *doubles) region(r *Region) {
	d.pis(r)
	old := r.Stmts
	r.Stmts = nil
	for i := range old {
		s := old[i]
		for _, sub := range s.Sub {
			d.region(sub)
		}
		d.line = s.Line
		switch {
		case s.Op == ORound && core.IsF64Set(s.Type):
			d.round(r, s)
		case s.Op.IsCmp() && (d.isDouble(s.Args[0]) || d.isDouble(s.Args[1])):
			d.compare(r, s)
		case s.Op == ORequire && s.Claim != nil && s.Claim.P.K == PSet && s.Claim.P.L.K == EArg &&
			(d.isDouble(s.Args[s.Claim.P.L.I]) || d.isInt(s.Args[s.Claim.P.L.I])) && core.IsF64Set(s.Claim.P.X):
			if !s.Claim.Assumed && d.f.claims > 0 {
				d.f.claims-- // ended here, its obligation the double's own (claimsOwed)
			}
			if b, ok := f64Bounds(s.Claim.P.X); ok && !s.Claim.Assumed {
				d.within = append(d.within, inSet{v: s.Args[s.Claim.P.L.I], in: b, what: core.ShowName(s.Claim.Of), line: s.Line, end: s.Claim.End})
			}
		default:
			r.Stmts = append(r.Stmts, s)
		}
	}
	if r.T == TBranch {
		d.region(r.Then)
		d.region(r.Else)
	}
}

// ---------------------------------------------------------------- roundings

// pterm is the program's term under a rounding: an operation of N (a value
// of sort N defined by +, −, · or a negation) is a node, any other value a
// leaf.
type pterm struct {
	op   string // "+", "-", "*", "÷", "neg"; "" for a leaf
	kids []*pterm
	v    V
	// exact: a leaf that is a number of a narrower format by a power of two, computed on F64 with nothing rounded (scaled)
	exact bool
}

func (d *doubles) termOf(v V) *pterm {
	if s, ok := d.def[v]; ok && plantFuseFault && s.Op == ORound && len(s.Args) == 1 {
		return d.termOf(s.Args[0]) // the planted fault: an inner rounding looked through
	}
	if s, ok := d.def[v]; ok && d.f.Types[v] == core.NumType {
		kids := func() []*pterm {
			var ks []*pterm
			for _, a := range s.Args {
				ks = append(ks, d.termOf(a))
			}
			return ks
		}
		switch s.Op {
		case OAdd:
			return &pterm{op: "+", kids: kids(), v: v}
		case OSub:
			return &pterm{op: "-", kids: kids(), v: v}
		case OMul:
			return &pterm{op: "*", kids: kids(), v: v}
		case ONeg:
			return &pterm{op: "neg", kids: kids(), v: v}
		case OQuo:
			return &pterm{op: "÷", kids: kids(), v: v}
		}
	}
	return &pterm{v: v}
}

// constOf is a term's exact value when every leaf is a constant.
func (d *doubles) constOf(t *pterm) (*big.Rat, bool) {
	if t.op == "" {
		if q, ok := d.lit[t.v]; ok {
			return q, true
		}
		n, ok := d.spined(t.v, 0)
		return n, ok
	}
	var qs []*big.Rat
	for _, k := range t.kids {
		q, ok := d.constOf(k)
		if !ok {
			return nil, false
		}
		qs = append(qs, q)
	}
	z := new(big.Rat)
	switch t.op {
	case "+":
		return z.Add(qs[0], qs[1]), true
	case "-":
		return z.Sub(qs[0], qs[1]), true
	case "*":
		return z.Mul(qs[0], qs[1]), true
	case "neg":
		return z.Neg(qs[0]), true
	case "÷":
		if qs[1].Sign() == 0 {
			return nil, false
		}
		return z.Quo(qs[0], qs[1]), true
	}
	return nil, false
}

// spined is the integer v is where it is a constant past int64, written as Horner's sum of its digits until its representation is chosen (bigconst.go's spine). round(F64, 2^70) was refused as the conversion of an integer not
// known to be within ±2^53, where 1e21 was rounded (the book's finding 357).
func (d *doubles) spined(v V, depth int) (*big.Rat, bool) {
	if q, ok := d.lit[v]; ok {
		return q, q.IsInt()
	}
	s, ok := d.def[v]
	if !ok || PlantLargeUnrounded || depth > 256 || !isZ(d.f.Types[v]) {
		return nil, false
	}
	if s.Op == ONeg {
		x, ok := d.spined(s.Args[0], depth+1)
		if !ok {
			return nil, false
		}
		return new(big.Rat).Neg(x), true
	}
	if len(s.Args) != 2 || s.Op != OAdd && s.Op != OSub && s.Op != OMul {
		return nil, false
	}
	x, ok1 := d.spined(s.Args[0], depth+1)
	y, ok2 := d.spined(s.Args[1], depth+1)
	switch {
	case !ok1 || !ok2:
		return nil, false
	case s.Op == OAdd:
		return new(big.Rat).Add(x, y), true
	case s.Op == OSub:
		return new(big.Rat).Sub(x, y), true
	}
	return new(big.Rat).Mul(x, y), true
}

// PlantLargeUnrounded leaves a constant integer past int64 to the conversion of an integer, whose domain is ±2^53 (TestAConstantPastTheWordIsRounded).
var PlantLargeUnrounded bool

// round realizes one rounding onto F64.
func (d *doubles) round(r *Region, s Stmt) {
	onto, _ := core.FloatGrid(s.Type)
	set := core.ShowSet(core.FloatType(onto, nil, nil))
	what := "round(" + set + ", " + showSrc(s) + ")"
	if s.Name == RoundIncluded {
		d.included(r, s)
		return
	}
	if s.Name != core.RoundNearest {
		d.fail("%s: %s, '%s: no target realizes a rounding onto %s but to the nearest: IEEE 754's directed "+
			"modes are the host's dynamic state (ADR 0086, numbers.md §6.2)", d.f.Name, what, strings.ReplaceAll(s.Name, "-", "_"), set)
		return
	}
	var t *pterm
	if len(s.Args) == 2 {
		t = &pterm{op: "÷", kids: []*pterm{d.termOf(s.Args[0]), d.termOf(s.Args[1])}}
	} else {
		t = d.termOf(s.Args[0])
	}
	res := s.Res[0]
	d.f.Types[res] = core.F64Name
	if b, ok := f64Bounds(s.Type); ok && s.Type != core.FloatType(onto, nil, nil) { // between two ends of its own: a whole format's are its overflow's
		d.within = append(d.within, inSet{v: res, in: b, what: "round(" + core.ShowSet(s.Type) + ", " + showSrc(s) + ")", line: s.Line})
	}
	// A CONSTANT TERM IS FOLDED, exactly (numbers.md §4): its rounding is
	// computed by rational arithmetic, and is a literal.
	if q, ok := d.constOf(t); ok {
		x := onto.Round(q, core.RoundNearest)
		if !onto.InRange(x) {
			d.fail("%s: %s overflows %s: its value is past %s (ADR 0086, numbers.md §3)", d.f.Name, what, set, showMax(onto))
			return
		}
		r.Stmts = append(r.Stmts, Stmt{Op: OConst, Lit: core.Decimal(core.DecOfRat(x)), Res: []V{res}, Src: s.Src})
		d.lit[res] = x
		return
	}
	// AND SO IS AN INTEGER'S THAT THE TARGET HOLDS EXACTLY IN A NARROWER FORMAT, where it rounds nothing onto F64: r is the identity on F ∩ ℤ ⊆ F64.
	if c := d.conversion(); t.op == "" && onto == core.GridF64 && d.isInt(t.v) && c != nil && c.onto != core.GridF64 {
		d.include(r, t.v, res, what, s.Src)
		return
	}
	// A DOUBLE'S ROUNDING IS ITSELF: r is a retraction onto F64.
	if t.op == "" && d.isDouble(t.v) && onto == core.GridF64 {
		r.Stmts = append(r.Stmts, Stmt{Op: OThe, Type: core.F64Name, Args: []V{t.v}, Res: []V{res}, Src: s.Src})
		return
	}
	if d.realize(r, t, res, onto, what, s.Src) || onto != core.GridF64 && d.through(r, t, res, onto, what, s.Src) {
		return
	}
	inside := "an exact interior (a term of doubles rounded once) is step 2"
	if onto != core.GridF64 { // one operand by a power of two is realized (scaled)
		inside = "so is each operation in it, but for one operand that is a number by a power of two, `x * 0.5`, which is exact"
	}
	d.fail("%s: %s: no declaration of target %s realizes it (numbers.md §6.2): a target realizes round(%s, t) by "+
		"a declaration whose ensure is r == round(%[4]s, t), each operand a double, an integer or a constant that is "+
		"a double; a rounding inside it is its own operation, and %[5]s", d.f.Name, what, d.tg.Name, set, inside)
}

// through realizes a rounding onto a format within F64 as one onto F64 and then one onto the format, where the two are one (innocuous): of a double the second alone, of an integer its exact double's.
func (d *doubles) through(r *Region, t *pterm, res V, onto core.Grid, what string, src *core.Term) bool {
	if t.op == "" && d.isDouble(t.v) {
		return false // the format's own conversion, which realize did not find
	}
	x, held := t.v, r.Stmts
	if t.op == "" {
		if !d.isInt(t.v) || d.conversion() == nil {
			return false
		}
		x = d.pass(r, core.F64Name, t.v, src, onto)
	} else {
		if !innocuous(onto) && !PlantDoubleRounding {
			return false
		}
		if t = d.scaled(r, t, onto, what, src); t == nil {
			r.Stmts = held
			return false
		}
		x = d.fresh(core.F64Name)
		if !d.realize(r, t, x, core.GridF64, what, src) {
			return false
		}
		for _, k := range t.kids {
			if v := d.calls[x].args; v != nil && !PlantDoubleRounding {
				for _, a := range d.calls[x].r.params {
					if k.exact {
						continue // a number of the format by a power of two, which is owed of that number (scaled)
					}
					if v[a] == k.v || d.lit[k.v] != nil && d.lit[v[a]] != nil && d.lit[v[a]].Cmp(d.lit[k.v]) == 0 {
						d.within = append(d.within, inSet{v: v[a], in: maxOf(onto), what: what, of: true, line: d.line})
						break
					}
				}
			}
		}
	}
	if !d.realize(r, &pterm{v: x}, res, onto, what, src) {
		r.Stmts = held
		return false
	}
	return true
}

// realize matches t against each realization and appends its call, which
// defines res.
func (d *doubles) realize(r *Region, t *pterm, res V, onto core.Grid, what string, src *core.Term) bool {
	for i := range d.pats {
		p := &d.pats[i]
		if p.onto != onto {
			continue
		}
		env := map[string]*pterm{}
		if !match(p.term, t, env) {
			continue
		}
		ok := true
		for j, name := range p.params {
			if b, bound := env[name]; !bound || !d.accepts(p.sets[j], b.v) {
				ok = false
			}
		}
		if !ok {
			continue
		}
		args := make([]V, len(p.params))
		passed := map[string]V{}
		for j, name := range p.params {
			args[j] = d.pass(r, p.sets[j], env[name].v, src, onto)
			passed[name] = args[j]
			if g, isFloat := core.FloatGrid(p.sets[j]); isFloat && g != core.GridF64 { // an operand of a narrower format is owed there: the operation rounds once only of such
				b, _ := f64Bounds(p.sets[j])
				d.within = append(d.within, inSet{v: args[j], in: b, what: what, of: true, line: d.line})
			}
		}
		r.Stmts = append(r.Stmts, Stmt{Op: OCall, Name: p.prim, Args: args, Res: []V{res}, Src: src})
		d.calls[res] = &realized{res: res, r: p, args: passed, what: what, line: d.line}
		return true
	}
	return false
}

// match binds pattern pat to the term t, modulo the commutativity of + and ·.
// A variable binds a leaf only.
func match(pat *core.Term, t *pterm, env map[string]*pterm) bool {
	switch pat.Kind {
	case core.KName:
		if t.op != "" {
			return false
		}
		if b, ok := env[pat.Name]; ok {
			return b.v == t.v
		}
		env[pat.Name] = t
		return true
	case core.KApp:
		op := pat.Kids[0].Name
		args := pat.Kids[1:]
		if t.op != op || len(args) != len(t.kids) {
			return false
		}
		try := func(order []int) bool {
			saved := map[string]*pterm{}
			for k, v := range env {
				saved[k] = v
			}
			for i, a := range args {
				if !match(a, t.kids[order[i]], env) {
					for k := range env {
						delete(env, k)
					}
					for k, v := range saved {
						env[k] = v
					}
					return false
				}
			}
			return true
		}
		if try([]int{0, 1}) {
			return true
		}
		return len(args) == 2 && (op == "+" || op == "*") && try([]int{1, 0})
	}
	return false
}

// accepts reports whether leaf v may stand for a parameter of set ty.
func (d *doubles) accepts(ty string, v V) bool {
	if core.IsF64Set(ty) {
		if d.isDouble(v) {
			return true
		}
		if q, ok := d.lit[v]; ok {
			return inF64(q)
		}
		return d.isInt(v) && d.conversion() != nil
	}
	if _, _, ok := core.IntRangeBig(ty); ok || ty == "int" {
		return d.isInt(v)
	}
	return false
}

// AN INTEGER BESIDE A NUMBER OF A FORMAT IS THAT NUMBER, by an inclusion and no rounding. For G a binary format of p digits let ι_G : ℤ ∩ G ↪ G. Where 1 is a multiple of G's least number, as in F32 and F64, every integer with |n| ≤ 2ᵖ lies in G (it has p digits at most, or is 2ᵖ), and
// 2ᵖ + 1 does not, so [−2ᵖ, 2ᵖ] ∩ [−MAX, MAX] is the largest interval of integers on which ι_G is defined. A target declares no ι: it declares a rounding, r_G(n), and r_G is a retraction onto G, so r_G(n) = ι_G(n) exactly there.
// So the declaration is the conversion under the obligation that the integer's proven interval lies in it (obligations, realized.exact), whatever the declaration's own set is: past it r_G changes the number, and a program that
// means that writes it, round(G, n). The inclusions commute with G ⊆ F64, so where F64's is declared it serves every format, and a target with a narrower format's alone has that.
//
// conversion is the declaration that makes an integer a double: F64's, or the widest narrower format's.
func (d *doubles) conversion() *realization {
	var out *realization
	for i := range d.pats {
		p := &d.pats[i]
		if p.term.Kind != core.KName || len(p.params) != 1 || core.IsF64Set(p.sets[0]) {
			continue
		}
		if p.onto == core.GridF64 {
			return p
		}
		if !PlantConversionF64Alone && (out == nil || p.onto.P > out.onto.P) {
			out = p
		}
	}
	return out
}

// PlantConversionF64Alone looks for a conversion onto F64 alone, as before: an integer beside a number of F32 is refused where the target has floats and no doubles (TestAnIntegerBesideAFloat).
var PlantConversionF64Alone bool

// PlantConversionRounds takes a target's rounding of any integer for its inclusion, so x + n is computed of another integer than n, and nothing says so (TestAnIntegerBesideAFloat).
var PlantConversionRounds bool

// wholeNumbers is the interval of integers that are all numbers of g, and its end as a message says it.
func wholeNumbers(g core.Grid) (rv, string) {
	e := math.Ldexp(1, g.P)
	if m := maxOf(g).hi; m < e {
		return rv{lo: -m, hi: m}, fmt.Sprintf("%g", m)
	}
	return rv{lo: -e, hi: e}, fmt.Sprintf("2^%d", g.P)
}

// pass is leaf v as a parameter of set ty: itself, a double constant, or an
// integer's inclusion, in the term src rounded onto a format or compared.
func (d *doubles) pass(r *Region, ty string, v V, src *core.Term, onto core.Grid) V {
	if !core.IsF64Set(ty) || d.isDouble(v) {
		return v
	}
	if q, ok := d.lit[v]; ok {
		if inF64(q) {
			c := d.fresh(core.F64Name)
			r.Stmts = append(r.Stmts, Stmt{Op: OConst, Lit: core.Decimal(core.DecOfRat(q)), Res: []V{c}})
			d.lit[c] = q
			return c
		}
	}
	what := "an integer made a double"
	if src != nil && src.Kind == core.KApp && len(src.Kids) >= 3 {
		if isNamed(src.Kids[0], core.RoundName) {
			what += " in round(" + core.ShowSet(core.FloatType(onto, nil, nil)) + ", " + core.ShowTerm(src.Kids[2]) + ")"
		} else {
			what += " in " + core.ShowTerm(src)
		}
	}
	res := d.fresh(core.F64Name)
	d.include(r, v, res, what, src)
	return res
}

// include makes res the integer v, held as a double, by the target's conversion.
func (d *doubles) include(r *Region, v, res V, what string, src *core.Term) {
	p := d.conversion()
	r.Stmts = append(r.Stmts, Stmt{Op: OCall, Name: p.prim, Args: []V{v}, Res: []V{res}, Src: src})
	d.calls[res] = &realized{res: res, r: p, args: map[string]V{p.params[0]: v}, what: what, line: d.line, exact: true}
}

// included realizes an inclusion the program did not write, an integer where a double is asked (include.go).
func (d *doubles) included(r *Region, s Stmt) {
	v, res := s.Args[0], s.Res[0]
	d.f.Types[res] = core.F64Name
	what := showSrc(s)
	if s.Src != nil && len(s.Src.Kids) >= 3 && s.Src.Kids[2].Kind == core.KName && strings.Contains(s.Src.Kids[2].Name, " ") { // where it stands, no name of the program's
		what = s.Src.Kids[2].Name
	}
	what += ", an integer where a double is asked,"
	if d.isDouble(v) { // a number of the format already, which one place asks for twice: ι is the identity of it
		r.Stmts = append(r.Stmts, Stmt{Op: OThe, Type: core.F64Name, Args: []V{v}, Res: []V{res}, Src: s.Src})
		return
	}
	switch q, constant := d.constOf(d.termOf(v)); {
	case constant && inF64(q):
		r.Stmts = append(r.Stmts, Stmt{Op: OConst, Lit: core.Decimal(core.DecOfRat(q)), Res: []V{res}, Src: s.Src})
		d.lit[res] = q
	case constant:
		d.fail("%s: %s is %s, and no double is: round it, round(F64, …)", d.f.at(&s), what, core.ShowTerm(core.Decimal(core.DecOfRat(q))))
	case d.conversion() == nil:
		d.fail("%s: %s has no conversion on target %s: a declaration whose ensure is r == round(F64, n), n an integer (numbers.md §6.2)", d.f.at(&s), what, d.tg.Name)
	default:
		d.include(r, v, res, what, s.Src)
	}
}

// constant is the double c, hoisted to the function's top.
func (d *doubles) constant(c float64) V {
	cv := d.fresh(core.F64Name)
	d.hoisted = append(d.hoisted, Stmt{Op: OConst, Lit: core.Decimal(core.DecOfFloat64(c)), Res: []V{cv}})
	d.lit[cv] = core.DecOfFloat64(c).Rat()
	return cv
}

// PlantGaloisTwoEnds maps x ≤ q to x ≤ ⌊q⌋ and x > q to x ≥ ⌈q⌉, two constants
// for one q: TestOneDoubleComparedThriceVerifies must catch it.
var PlantGaloisTwoEnds bool

func (d *doubles) fresh(ty string) V {
	d.f.Types = append(d.f.Types, ty)
	return V(len(d.f.Types) - 1)
}

// srcOf is the program's term for s, as J writes it, or, where lowering attached
// none, the operation itself: a refusal must not dereference a term it was not
// given (the book's finding 40, a double compared with a rounded decimal,
// crashed the compiler in its own message).
func srcOf(s Stmt) string {
	if s.Src != nil || PlantSrcUnguarded {
		return core.ShowTerm(s.Src)
	}
	if sym, ok := map[Op]string{OLt: "<", OLe: "<=", OGt: ">", OGe: ">=", OEq: "==", ONe: "!="}[s.Op]; ok {
		return "a comparison by " + sym
	}
	return "a " + opNames[s.Op]
}

// PlantSrcUnguarded shows an absent term, finding 40's crash:
// TestADoubleBesideARoundedDecimalIsRefused must catch it.
var PlantSrcUnguarded bool

func showSrc(s Stmt) string {
	if s.Src != nil && s.Src.Kind == core.KApp && len(s.Src.Kids) >= 3 {
		return core.ShowTerm(s.Src.Kids[2])
	}
	return "…"
}

// ---------------------------------------------------------------- comparisons

// compare makes a comparison with a double one of doubles (the Galois
// connection, above), or refuses one with an exact term.
func (d *doubles) compare(r *Region, s Stmt) {
	a, b := s.Args[0], s.Args[1]
	rel := relOf(s.Op)
	if !d.isDouble(a) { // the double on the left: q rel x is x flip(rel) q
		a, b, rel = b, a, flip(rel)
	}
	switch {
	case d.isDouble(b):
		r.Stmts = append(r.Stmts, s)
		return
	case d.lit[b] != nil:
		nrel, c, k := galois(rel, d.lit[b])
		if k != nil {
			r.Stmts = append(r.Stmts, Stmt{Op: OConst, Lit: core.Bool(*k), Res: s.Res, Src: s.Src})
			return
		}
		cv := d.constant(c)
		op, _ := OpNamed(nrel)
		r.Stmts = append(r.Stmts, Stmt{Op: op, Args: []V{a, cv}, Res: s.Res, Src: s.Src})
		return
	case d.isInt(b) && d.conversion() != nil:
		bv := d.pass(r, core.F64Name, b, s.Src, core.GridF64)
		op, _ := OpNamed(rel)
		r.Stmts = append(r.Stmts, Stmt{Op: op, Args: []V{a, bv}, Res: s.Res, Src: s.Src})
		return
	}
	d.fail("%s: %s compares a double with an exact term of N: not built, a number of N made from doubles and "+
		"not rounded is an exact interior, step 2 (numbers.md §9); round it, round(F64, …)", d.f.Name, srcOf(s))
	r.Stmts = append(r.Stmts, s)
}

// galois is x rel q, for x ∈ F64 and a constant q, as x rel′ c with c a double,
// or as a constant truth k when it holds of every double or of none.
func galois(rel string, q *big.Rat) (string, float64, *bool) {
	t, f := true, false
	lo, okLo := floorF64(q) // the greatest double ≤ q
	hi, okHi := ceilF64(q)  // the least double ≥ q
	exact := okLo && okHi && lo == hi
	switch rel {
	case "eq":
		if exact {
			return "eq", lo, nil
		}
		return "", 0, &f
	case "ne":
		if exact {
			return "ne", lo, nil
		}
		return "", 0, &t
	case "lt", "le":
		if exact {
			return rel, lo, nil
		}
		if !okLo {
			return "", 0, &f // q below every double
		}
		if !okHi {
			return "", 0, &t // q above every double
		}
		if plantGaloisFault && rel == "lt" {
			return "lt", lo, nil // the planted fault: false of x = ⌊q⌋
		}
		// ONE CONSTANT FOR ALL FOUR RELATIONS, ⌈q⌉: no double lies between ⌊q⌋
		// and ⌈q⌉, so x < q ⟺ x ≤ q ⟺ x < ⌈q⌉, and x > q ⟺ x ≥ q ⟺ x ≥ ⌈q⌉
		// (below). Then galois commutes with negation, ¬(x < ⌈q⌉) = x ≥ ⌈q⌉, and
		// a branch's π, rewritten apart from its guard, is the guard's literal or
		// its negation, as W6 asks (Theorem E). Mapping ≤ to x ≤ ⌊q⌋ was true too,
		// but no literal of the guard x ≥ ⌈q⌉ (the book's finding 39).
		if PlantGaloisTwoEnds {
			return "le", lo, nil
		}
		return "lt", hi, nil
	case "gt", "ge":
		if exact {
			return rel, lo, nil
		}
		if !okHi {
			return "", 0, &f
		}
		if !okLo {
			return "", 0, &t
		}
		return "ge", hi, nil
	}
	return rel, 0, nil
}

// inF64 reports q ∈ F64: a fixed point of the rounding onto its grid, inside
// its range (core.Grid).
func inF64(q *big.Rat) bool { return core.GridF64.Contains(q) && core.GridF64.InRange(q) }

// floorF64 is ⌊q⌋ onto F64, the right adjoint of F64 ↪ ℚ, false when q is
// below −MAX and no element of F64 is ≤ q.
func floorF64(q *big.Rat) (float64, bool) {
	m := core.GridF64.Max()
	if q.Cmp(new(big.Rat).Neg(m)) < 0 {
		return 0, false
	}
	x := core.GridF64.Round(q, "down")
	if x.Cmp(m) > 0 {
		x = m
	}
	f, _ := x.Float64() // exact: x ∈ F64, which a double represents
	return f + 0, true
}

// ceilF64 is ⌈q⌉ onto F64, the left adjoint, false when q is above MAX.
func ceilF64(q *big.Rat) (float64, bool) {
	x, ok := floorF64(new(big.Rat).Neg(q))
	return -x + 0, ok
}

// pis makes each π-parameter relating a double to a constant relate it to a
// double, by the Galois connection, and drops one relating it to an exact term
// (the identity, which narrows nothing).
func (d *doubles) pis(r *Region) {
	kept := r.Pis[:0]
	var drop []Pi
	for _, pi := range r.Pis {
		// A VARIABLE INTEGER IS COMPARED AS ITS DOUBLE, ι : ℤ ∩ F64 ↪ F64 (compare), so the
		// guard relates ι(n) and not n: what a π states of x and n is no literal of it
		// (Theorem E), and it is dropped, as one relating an exact term is
		if !pi.Len && pi.Other >= 0 && !PlantPiOfAnInteger &&
			(d.isDouble(pi.Of) && d.isInt(pi.Other) && d.lit[pi.Other] == nil ||
				d.isInt(pi.Of) && d.lit[pi.Of] == nil && d.isDouble(pi.Other)) {
			drop = append(drop, pi)
			continue
		}
		if pi.Len || pi.Other < 0 || !d.isDouble(pi.Of) || d.isDouble(pi.Other) || d.isInt(pi.Other) {
			kept = append(kept, pi)
			continue
		}
		q := d.lit[pi.Other]
		if q == nil {
			drop = append(drop, pi)
			continue
		}
		nrel, c, k := galois(pi.Rel, q)
		if k != nil {
			drop = append(drop, pi)
			continue
		}
		cv := d.constant(c)
		pi.Rel, pi.Other = nrel, cv
		kept = append(kept, pi)
	}
	r.Pis = kept
	for _, pi := range drop {
		renameIn(r, pi.V, pi.Of)
	}
}

// PlantPiOfAnInteger keeps such a π, as before: a double compared with a variable integer is
// refused by the verifier (TestADoubleAgainstAnInteger).
var PlantPiOfAnInteger bool

// ---------------------------------------------------------------- what is left

// sweep removes the operations of N and the constants the realizations
// consumed: pure, and used by nothing now.
func (d *doubles) sweep() {
	for {
		uses := map[V]int{}
		d.f.Walk(func(r *Region) {
			for _, pi := range r.Pis {
				uses[pi.Of]++
				if pi.Other >= 0 {
					uses[pi.Other]++
				}
			}
			for i := range r.Stmts {
				for _, a := range r.Stmts[i].Args {
					uses[a]++
				}
			}
			for _, a := range r.Args {
				uses[a]++
			}
			if r.T == TBranch {
				uses[r.Cond]++
			}
		})
		removed := false
		d.f.Walk(func(r *Region) {
			kept := r.Stmts[:0]
			for _, s := range r.Stmts {
				dead := len(s.Res) == 1 && uses[s.Res[0]] == 0 && len(s.Sub) == 0 &&
					(s.Op == OConst || ((numberOp(&s) || s.Op == OQuo) && d.f.Types[s.Res[0]] == core.NumType))
				if dead {
					removed = true
					continue
				}
				kept = append(kept, s)
			}
			r.Stmts = kept
		})
		if !removed {
			return
		}
	}
}

// residue refuses an operation of N on a double that no rounding consumed:
// its value is an exact interior, which no representation holds in step 1.
func (d *doubles) residue() {
	d.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if len(s.Res) != 1 || d.f.Types[s.Res[0]] != core.NumType {
				continue
			}
			for _, a := range s.Args {
				if d.isDouble(a) {
					d.fail("%s: %s is a number of N made from doubles and not rounded: no representation holds "+
						"it yet, an exact interior is step 2 (numbers.md §5, §9); round it, round(F64, …), or "+
						"write round(F64) { … }", d.f.Name+", "+core.Where(s.Line, d.f.Name), srcOf(*s))
					return
				}
			}
		}
	})
}

// literals makes each integer literal held as a double the numeral it is, so
// a printer writes a double (Go's `v := 0` is an int), and refuses one that
// is not a double: the literal is exact, and nothing rounds it unasked.
func (d *doubles) literals() {
	d.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OConst || len(s.Res) != 1 || !d.isDouble(s.Res[0]) || s.Lit.Kind != core.KInt {
				continue
			}
			q := new(big.Rat).SetInt64(s.Lit.Int)
			if !inF64(q) {
				d.fail("%s: the integer %d is held as a double and is not one: a literal is exact (ADR 0086); "+
					"round it, round(F64, %d)", d.f.Name, s.Lit.Int, s.Lit.Int)
				return
			}
			s.Lit = core.Decimal(core.NewDec(big.NewInt(s.Lit.Int), 0))
		}
	})
}

// ---------------------------------------------------------------- the domain

// rv is an interval of reals whose ends are doubles, ±∞ for none; lo > hi is
// empty. A double's ⊤ is [−MAX, MAX].
type rv struct {
	lo, hi float64
	g      format // the format it lies in, beside the interval (format.go)
}

var rvF64 = rv{lo: -math.MaxFloat64, hi: math.MaxFloat64}
var rvAll = rv{lo: math.Inf(-1), hi: math.Inf(1)}
var rvBot = rv{lo: math.Inf(1), hi: math.Inf(-1)}

func (a rv) empty() bool { return a.lo > a.hi }

func (a rv) join(b rv) rv {
	if a.empty() {
		return b
	}
	if b.empty() {
		return a
	}
	f, g := a.reduced(), b.reduced() // each by its own interval: an integer of 0..3 beside a `float` of any size is a `float`, and the two's interval no longer says so
	if PlantFormatsJoinedWide {
		f, g = a.g, b.g
	}
	return rv{lo: math.Min(a.lo, b.lo), hi: math.Max(a.hi, b.hi), g: f.join(g)}
}

func (a rv) meet(b rv) rv {
	return rv{lo: math.Max(a.lo, b.lo), hi: math.Min(a.hi, b.hi), g: a.g.meet(b.g)}
}

// mag is sup |x| over the interval.
func (a rv) mag() float64 { return math.Max(math.Abs(a.lo), math.Abs(a.hi)) }

func (a rv) within(b rv) bool { return a.empty() || a.between(b) && a.reduced().within(b.g) }

// between is within, of the ends alone.
func (a rv) between(b rv) bool { return a.empty() || (b.lo <= a.lo && a.hi <= b.hi) }

func (a rv) String() string {
	if a.empty() {
		return "∅"
	}
	return fmt.Sprintf("[%g, %g]", a.lo, a.hi)
}

// dir is x op y rounded toward −∞ (up false) or +∞ (up true): an outward end,
// from the exact result (big.Float's directed rounding, then the double's).
func dir(op byte, x, y float64, up bool) float64 {
	inf := math.Inf(-1)
	if up {
		inf = math.Inf(1)
	}
	if math.IsInf(x, 0) || math.IsInf(y, 0) {
		switch op {
		case '+':
			if math.IsInf(x, 0) && math.IsInf(y, 0) && x != y {
				return inf
			}
			if math.IsInf(x, 0) {
				return x
			}
			return y
		case '-':
			return dir('+', x, -y, up)
		case '*':
			if x == 0 || y == 0 { // an unbounded end times 0: every real times 0
				return 0
			}
			if (x > 0) == (y > 0) {
				return math.Inf(1)
			}
			return math.Inf(-1)
		case '/':
			if math.IsInf(y, 0) && !math.IsInf(x, 0) {
				return 0
			}
			return inf
		}
	}
	X, Y := new(big.Float).SetFloat64(x), new(big.Float).SetFloat64(y)
	z := new(big.Float).SetPrec(53)
	if up {
		z.SetMode(big.ToPositiveInf)
	} else {
		z.SetMode(big.ToNegativeInf)
	}
	switch op {
	case '+':
		z.Add(X, Y)
	case '-':
		z.Sub(X, Y)
	case '*':
		z.Mul(X, Y)
	case '/':
		z.Quo(X, Y)
	}
	f, acc := z.Float64()
	if up && acc == big.Below {
		f = math.Nextafter(f, math.Inf(1))
	}
	if !up && acc == big.Above {
		f = math.Nextafter(f, math.Inf(-1))
	}
	return f
}

func addRV(a, b rv) rv { return rv{lo: dir('+', a.lo, b.lo, false), hi: dir('+', a.hi, b.hi, true)} }
func subRV(a, b rv) rv {
	if a.lo == 0 && a.hi == 0 { // −b, exactly, and in b's format
		return negRV(b)
	}
	return rv{lo: dir('-', a.lo, b.hi, false), hi: dir('-', a.hi, b.lo, true)}
}
func negRV(a rv) rv { return rv{lo: -a.hi, hi: -a.lo, g: a.g} }

func corners(op byte, a, b rv) rv {
	out := rvBot
	for _, x := range []float64{a.lo, a.hi} {
		for _, y := range []float64{b.lo, b.hi} {
			out = out.join(rv{lo: dir(op, x, y, false), hi: dir(op, x, y, true)})
		}
	}
	return out
}

func mulRV(a, b rv) rv { return corners('*', a, b) }

// quoRV is a ÷ b for b of one sign.
func quoRV(a, b rv) (rv, bool) {
	if b.lo <= 0 && b.hi >= 0 {
		return rvAll, false
	}
	return corners('/', a, b), true
}

// ratDown and ratUp are a rational's outward double ends: ⌊q⌋ onto F64, −∞
// below its range, and MAX above it, a sound lower end there.
func ratDown(q *big.Rat) float64 {
	x, ok := floorF64(q)
	if !ok {
		return math.Inf(-1)
	}
	return x
}

func ratUp(q *big.Rat) float64 { return -ratDown(new(big.Rat).Neg(q)) }

// ---------------------------------------------------------------- the decision

// dfacts is the domain's analysis of one function: an interval for each
// double, and for each table of doubles its elements' (array smashing).
type dfacts struct {
	spent int // the rounds worked out of loops so far (fewRounds)
	d     *doubles
	f     *Func
	ints  []fact
	trips map[*Stmt]*big.Int
	x     map[V]rv
	def   map[V]*Stmt
	piOf  map[V]V
	stack []*dframe
}

type dframe struct {
	loop             bool
	yld, cont, brk   []rv
	hasY, hasC, hasB bool
	conts            [][]V // each continue's arguments
}

func (a *dfacts) relevant(v V) bool {
	ty := a.f.Types[v]
	return ty == core.F64Name || core.ArrayElem(ty) == core.F64Name
}

func (a *dfacts) get(v V) rv {
	if x, ok := a.x[v]; ok {
		return x
	}
	if q, ok := a.d.lit[v]; ok {
		return rv{lo: ratDown(q), hi: ratUp(q), g: formatOfRat(q)}
	}
	if a.d.isInt(v) {
		return a.intRV(v)
	}
	return rvF64
}

// intRV is an integer value's interval, from the integer analysis.
func (a *dfacts) intRV(v V) rv {
	if int(v) >= len(a.ints) {
		return rvAll
	}
	x := a.ints[v].v
	if x.bot {
		return rvBot
	}
	out := rvAll
	out.g = intFormat
	if !x.nlo {
		out.lo = ratDown(new(big.Rat).SetInt(x.lo.big()))
	}
	if !x.phi {
		out.hi = ratUp(new(big.Rat).SetInt(x.hi.big()))
	}
	return out
}

// decide discharges every realized rounding's obligations on the function as
// it now is, or refuses the program saying which.
func (d *doubles) decide() error {
	if d == nil {
		return nil
	}
	a := d.facts()
	d.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Claim != nil && (asksASet(s.Claim.P) || a.asksOfADouble(s.Claim.P, s.Args)) {
				c := *s.Claim
				c.P = a.membersOf(c.P, s.Args)
				s.Claim = &c
			}
		}
	})
	var bad []failed
	calls := make([]*realized, 0, len(d.calls))
	for _, c := range d.calls {
		calls = append(calls, c)
	}
	sort.Slice(calls, func(i, j int) bool { return calls[i].res < calls[j].res })
	for _, c := range calls {
		for _, t := range a.obligations(c) {
			bad = append(bad, failed{c.line, t})
		}
	}
	for _, w := range d.within {
		w.end.done() // here or refused below
		if x := a.get(w.v); !x.within(w.in) {
			f := failed{w.line, fmt.Sprintf("%s's value inside its set: not proven (it is in %s)", w.what, x)}
			if x.between(w.in) {
				f.text = fmt.Sprintf("%s's value inside its set: not proven (it is in %s, a double of any digits, and the set's have fewer: round it onto the set)", w.what, x)
			}
			if w.of {
				f.text = w.what + " is one rounding only where both its operands are in the set it rounds onto, which is not known of them: round each onto it first, or say the two roundings, the operation's onto F64 and then this one (ADR 0291)"
			}
			if !slices.Contains(bad, f) { // both operands, one refusal
				bad = append(bad, f)
			}
		}
	}
	// A DECLARED RESULT F64 ∩ [lo, hi] is a claim decided at its definition
	// (ADR 0072).
	for _, y := range exitsOf(d.f.Body, TYield) {
		for j, v := range y {
			if j < len(d.hasRes) && d.hasRes[j] && !a.get(v).within(d.results[j]) {
				bad = append(bad, failed{0, fmt.Sprintf("the result is declared in [%g, %g], and its value is in %s: not proven",
					d.results[j].lo, d.results[j].hi, a.get(v))})
			}
		}
	}
	if len(bad) > 0 {
		return refusedAt(d.f, bad, " (ADR 0086, numbers.md §3, §5)")
	}
	return d.storeFloats(a)
}

// facts is the domain's analysis of the function as it now is: the interval
// of each double, and of each table of doubles' elements. A function with no
// double to realize has none, and every double is F64's ⊤.
func (d *doubles) facts() *dfacts {
	if d == nil {
		return nil
	}
	ints, trips := analyseTrips(d.tg, d.f)
	a := &dfacts{d: d, f: d.f, ints: ints, trips: trips, x: map[V]rv{}, def: map[V]*Stmt{}, piOf: map[V]V{}}
	d.f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			a.piOf[pi.V] = pi.Of
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				a.def[v] = &r.Stmts[i]
			}
		}
	})
	for _, p := range d.f.Params {
		if b, ok := d.declared[p]; ok {
			a.x[p] = b
		} else if a.relevant(p) {
			a.x[p] = rvF64
		}
	}
	top := &dframe{}
	a.stack = []*dframe{top}
	a.region(d.f.Body)
	return a
}

// term is the interval of a realization's exact term over its arguments'.
func (a *dfacts) term(c *realized) (rv, []string) {
	var why []string
	var walk func(t *core.Term) rv
	walk = func(t *core.Term) rv {
		if t.Kind == core.KName {
			return a.get(c.args[t.Name])
		}
		x, y := walk(t.Kids[1]), walk(t.Kids[2])
		switch t.Kids[0].Name {
		case "+":
			return addRV(x, y)
		case "-":
			return subRV(x, y)
		case "*":
			// A SQUARE IS 0 OR MORE: x·x is of one x, and [lo, hi]·[lo, hi] of any two. Rounding keeps the order and 0 is of every format, so what it is rounded to is 0 or more too.
			if l, r := t.Kids[1], t.Kids[2]; l.Kind == core.KName && r.Kind == core.KName && c.args[l.Name] == c.args[r.Name] && !PlantSquareOfTwo {
				return mulRV(x, y).meet(rv{lo: 0, hi: math.Inf(1)})
			}
			return mulRV(x, y)
		case core.QuoName:
			q, ok := quoRV(x, y)
			if !ok {
				why = append(why, fmt.Sprintf("the divisor of %s may be 0: not proven (it is in %s)", c.what, y))
			}
			return q
		}
		return rvAll
	}
	return walk(c.r.term), why
}

// obligations are one realized call's unproven obligations.
func (a *dfacts) obligations(c *realized) []string {
	t, bad := a.term(c)
	if c.r.term.Kind == core.KName && !core.IsF64Set(c.r.sets[0]) { // the conversion: its integer within ±2⁵³
		lo, hi, _ := core.IntRangeBig(c.r.sets[0])
		n := a.get(c.args[c.r.params[0]])
		if whole, end := wholeNumbers(c.r.onto); c.exact && !(n.between(whole) && n.within(maxOf(c.r.onto))) && !PlantConversionRounds {
			said := fmt.Sprintf("%s must be within ±%s, where it is one: not proven (it is in %s)", c.what, end, n)
			if c.r.onto != core.GridF64 {
				said += fmt.Sprintf("; where the nearest number will do, round it by itself, round(%s, …)", core.ShowSet(core.FloatType(c.r.onto, nil, nil)))
			}
			return append(bad, said)
		}
		if c.r.onto != core.GridF64 { // rounded there, whatever its size: its set is all that is asked
			if lo == nil && c.r.sets[0] != "int" {
				bad = append(bad, c.what+": the conversion's set is no range")
			} else if lo != nil && !n.between(rv{lo: ratDown(new(big.Rat).SetInt(lo)), hi: ratUp(new(big.Rat).SetInt(hi))}) {
				bad = append(bad, fmt.Sprintf("%s: its integer is not proven in %s (it is in %s)", c.what, core.ShowSet(c.r.sets[0]), n))
			}
			return bad
		}
		if lo == nil || !n.between(rv{lo: ratDown(new(big.Rat).SetInt(lo)), hi: ratUp(new(big.Rat).SetInt(hi))}) {
			bad = append(bad, fmt.Sprintf("%s must be within ±2^53, where it is one: not proven (it is in %s)",
				c.what, n))
		}
		return bad
	}
	if m := maxOf(c.r.onto); !t.between(m) && a.roundsInside(c) {
	} else if c.r.onto != core.GridF64 && !t.between(m) {
		bad = append(bad, fmt.Sprintf("%s may overflow %s: its term within ±(%s) is not proven (it is in %s); narrow the operands' sets, set { x ∈ %[2]s : lo <= x && x <= hi }", c.what,
			core.ShowSet(core.FloatType(c.r.onto, nil, nil)), showMax(c.r.onto), t))
	} else if !t.between(rvF64) {
		bad = append(bad, fmt.Sprintf("%s may overflow F64: its term within ±(2^1024 - 2^970) is not proven "+
			"(it is in %s); narrow the operands' sets, F64 ∩ [lo, hi] as set { x ∈ F64 : lo <= x && x <= hi }, "+
			"or bound a loop's trip count", c.what, t))
	}
	return bad
}

// roundsInside decides on ℚ what the term's double ends cannot say: whether it lies strictly inside ±(2^(emax+1) − 2^(emax−p)), where rounding answers a number of the format. An end past MAX is +∞ as a double, and MAX + 1
// is no overflow, being nearer MAX than what comes after. PlantTermEndRounded.
func (a *dfacts) roundsInside(c *realized) bool {
	type interval struct{ lo, hi *big.Rat }
	var walk func(t *core.Term) *interval
	walk = func(t *core.Term) *interval {
		if t.Kind == core.KName {
			x := a.get(c.args[t.Name])
			lo, hi := new(big.Rat).SetFloat64(x.lo), new(big.Rat).SetFloat64(x.hi)
			if lo == nil || hi == nil || x.empty() {
				return nil
			}
			return &interval{lo, hi}
		}
		x, y := walk(t.Kids[1]), walk(t.Kids[2])
		if x == nil || y == nil {
			return nil
		}
		var of func(z, x, y *big.Rat) *big.Rat
		switch t.Kids[0].Name {
		case "+":
			of = (*big.Rat).Add
		case "-":
			of = (*big.Rat).Sub
		case "*":
			of = (*big.Rat).Mul
		case core.QuoName:
			if y.lo.Sign() <= 0 && y.hi.Sign() >= 0 {
				return nil
			}
			of = (*big.Rat).Quo
		default:
			return nil
		}
		var out *interval // each is monotone in each operand, or is so on either side of 0: its ends are at the corners
		for _, p := range []*big.Rat{x.lo, x.hi} {
			for _, q := range []*big.Rat{y.lo, y.hi} {
				z := of(new(big.Rat), p, q)
				if out == nil {
					out = &interval{z, z}
				}
				if z.Cmp(out.lo) < 0 {
					out.lo = z
				}
				if z.Cmp(out.hi) > 0 {
					out.hi = z
				}
			}
		}
		return out
	}
	t := walk(c.r.term)
	if t == nil || PlantTermEndRounded {
		return false
	}
	g := c.r.onto
	end := new(big.Int).Lsh(big.NewInt(1), uint(g.Emax+1))
	end.Sub(end, new(big.Int).Lsh(big.NewInt(1), uint(g.Emax-g.P)))
	m := new(big.Rat).SetInt(end)
	return t.hi.Cmp(m) < 0 && t.lo.Cmp(new(big.Rat).Neg(m)) > 0
}

// PlantTermEndRounded reads the term's end as the double above it alone, as before (TestTheLargestDoublePlusOneRounds).
var PlantTermEndRounded bool

func (a *dfacts) set(v V, x rv) {
	if a.relevant(v) {
		a.x[v] = x
	}
}

func (a *dfacts) region(r *Region) {
	for _, pi := range r.Pis {
		if !a.relevant(pi.V) {
			continue
		}
		x := a.get(pi.Of)
		if !pi.Len && pi.Other >= 0 && a.d.isDouble(pi.Of) {
			x = narrowRV(x, pi.Rel, a.get(pi.Other))
		}
		a.x[pi.V] = x
	}
	for i := range r.Stmts {
		a.stmt(&r.Stmts[i])
	}
	switch r.T {
	case TBranch:
		a.region(r.Then)
		a.region(r.Else)
	case TYield, TContinue, TBreak:
		fr := a.frame(r.T != TYield)
		if fr == nil {
			return
		}
		xs := make([]rv, len(r.Args))
		for i, v := range r.Args {
			xs[i] = a.get(v)
		}
		switch r.T {
		case TYield:
			fr.yld, fr.hasY = joinAllRV(fr.yld, fr.hasY, xs), true
		case TContinue:
			fr.cont, fr.hasC = joinAllRV(fr.cont, fr.hasC, xs), true
			fr.conts = append(fr.conts, r.Args)
		case TBreak:
			fr.brk, fr.hasB = joinAllRV(fr.brk, fr.hasB, xs), true
		}
	}
}

func (a *dfacts) frame(loop bool) *dframe {
	for i := len(a.stack) - 1; i >= 0; i-- {
		if a.stack[i].loop == loop {
			return a.stack[i]
		}
	}
	return nil
}

func joinAllRV(acc []rv, has bool, xs []rv) []rv {
	if !has {
		return append([]rv(nil), xs...)
	}
	for i := range acc {
		if i < len(xs) {
			acc[i] = acc[i].join(xs[i])
		}
	}
	return acc
}

// narrowRV is x where x rel o holds, closed: over the reals x < c gives x ≤ c,
// and never c − 1.
func narrowRV(x rv, rel string, o rv) rv {
	switch rel {
	case "lt", "le":
		return x.meet(rv{lo: math.Inf(-1), hi: o.hi})
	case "gt", "ge":
		return x.meet(rv{lo: o.lo, hi: math.Inf(1)})
	case "eq":
		return x.meet(o)
	}
	return x
}

func (a *dfacts) stmt(s *Stmt) {
	res := V(-1)
	if len(s.Res) == 1 {
		res = s.Res[0]
	}
	switch s.Op {
	case OConst:
		// a double's literal: get reads it
	case OCall:
		if c := a.d.calls[res]; c != nil && res >= 0 {
			t, _ := a.term(c)
			// r is monotone and a retraction onto F64, and these ends are
			// doubles: r(t) ∈ [r(lo), r(hi)] = [lo, hi], inside F64 when the
			// obligation holds.
			a.set(res, t.roundedOnto(c.r.onto))
			return
		}
		for _, v := range s.Res {
			b, said := a.d.declared[v]
			if !said {
				b = rvF64
			}
			a.set(v, b)
		}
		if q := a.d.tg.Prims.At(s.Name); res >= 0 && q.Kind == "stmt" && q.Value < len(s.Args) && q.Value < len(q.Names) && !PlantGivenTableForgotten {
			// THE TABLE IT WAS GIVEN, AS IT STANDS AFTER: of what it held, where the declaration says that is all it holds
			if core.ArrayElem(unbuffer(a.d.f.Types[res])) != "" && (q.Unwritten[q.Names[q.Value]] || emit.KeepsElements(q, q.Value)) {
				a.set(res, a.get(s.Args[q.Value]))
			}
		}
		if !PlantHostDoubleUnbounded {
			a.stated(s)
		}
	case ONeg:
		if res >= 0 {
			a.set(res, negRV(a.get(s.Args[0])))
		}
	case OThe:
		if res >= 0 {
			a.set(res, a.get(s.Args[0]))
		}
	case OIndex:
		if res >= 0 && len(s.Args) > 0 {
			a.set(res, a.get(s.Args[0]))
		}
	case ORestrict, OFreeze:
		if res >= 0 {
			a.set(res, a.get(s.Args[0]))
		}
	case ONew: // zeros
		a.set(res, rv{g: format{true, 0, noQ}})
	case OZero: // a slot no constructor selected: a table of no elements, a number 0
		switch ty := a.f.Types[res]; {
		case PlantAbsentAnyDouble:
			a.set(res, rvF64)
		case core.ArrayElem(unbuffer(ty)) != "":
			a.set(res, rvBot)
		default:
			a.set(res, rv{g: format{true, 0, noQ}})
		}
	case OSet:
		if res >= 0 && len(s.Args) == 3 {
			a.set(res, a.get(s.Args[0]).join(a.get(s.Args[2])))
		}
	case OArray:
		if res >= 0 {
			x := rvBot
			for _, v := range s.Args {
				x = x.join(a.get(v))
			}
			a.set(res, x)
		}
	case OIf:
		fr := &dframe{}
		a.stack = append(a.stack, fr)
		for _, sub := range s.Sub {
			a.region(sub)
		}
		a.stack = a.stack[:len(a.stack)-1]
		for j, v := range s.Res {
			if fr.hasY && j < len(fr.yld) {
				a.set(v, fr.yld[j])
			} else {
				a.set(v, rvF64)
			}
		}
	case OLoop:
		a.loop(s)
	default:
		if len(s.Sub) > 0 {
			fr := &dframe{}
			a.stack = append(a.stack, fr)
			for _, sub := range s.Sub {
				for _, p := range sub.Params {
					a.set(p, rvF64)
				}
				a.region(sub)
			}
			a.stack = a.stack[:len(a.stack)-1]
			// A TABLE A RULE BUILDS holds what its region yields.
			if s.Op == OTabulate && res >= 0 && fr.hasY && len(fr.yld) > 0 {
				a.set(res, fr.yld[len(fr.yld)-1])
				return
			}
		}
		for _, v := range s.Res {
			a.set(v, rvF64)
		}
	}
}

// PlantGivenTableForgotten knows nothing of a table a call without an answer was given, though it wrote nothing in it, as before (TestWholeNumbersInATableAreFloatsToC).
var PlantGivenTableForgotten bool

// stated narrows what a call answers to what its declaration says of it: its set's ends, and each end its `ensure` gives a result, `lo <= r`, `r < x`, by constants and by what it was given. It is a fact as an integer's
// is (componentEnsures), the call's `where` having been proven.
func (a *dfacts) stated(s *Stmt) {
	p := a.d.tg.Prims.At(s.Name)
	for j, v := range s.Res {
		ty := p.Result
		if j < len(p.Results) {
			ty = p.Results[j]
		}
		if b, _, ok := doubleBounds(ty); ok && a.relevant(v) {
			a.set(v, a.get(v).meet(b))
		}
	}
	answer := func(t *core.Term) (V, bool) {
		if t.Kind == core.KName {
			for j, v := range s.Res {
				if t.Name == core.ResultComponent(j) || t.Name == core.ResultName && len(s.Res) == 1 {
					return v, a.d.isDouble(v)
				}
			}
		}
		return 0, false
	}
	var side func(t *core.Term) (rv, bool)
	side = func(t *core.Term) (rv, bool) {
		if q, ok := ratOfLit(t); ok {
			return rv{lo: ratDown(q), hi: ratUp(q), g: formatOfRat(q)}, true
		}
		if v, ok := answer(t); ok {
			return a.get(v), true
		}
		for i, n := range p.Names {
			if t.Kind == core.KName && t.Name == n && i < len(s.Args) && (a.d.isDouble(s.Args[i]) || a.d.isInt(s.Args[i])) {
				return a.get(s.Args[i]), true
			}
		}
		if t.Kind == core.KApp && t.Op().Kind == core.KName && len(t.Args()) == 2 { // an end computed, `r <= 2 * x`
			x, ok1 := side(t.Args()[0])
			y, ok2 := side(t.Args()[1])
			if ok1 && ok2 {
				switch t.Op().Name {
				case "+":
					return addRV(x, y), true
				case "-":
					return subRV(x, y), true
				case "*":
					return mulRV(x, y), true
				case core.QuoName:
					return quoRV(x, y)
				}
			}
		}
		return rv{}, false
	}
	var walk func(t *core.Term)
	walk = func(t *core.Term) {
		if t == nil || t.Kind != core.KApp || t.Op().Kind != core.KName {
			return
		}
		xs := t.Args()
		if t.Op().Name == "if" && len(xs) == 3 && xs[2].Kind == core.KBool && !xs[2].IsTrue() { // φ and ψ
			walk(xs[0])
			walk(xs[1])
			return
		}
		// φ or ψ: what holds of the answer under one of the two, `r == x || r == y` saying it is one of them, the hull of what each says. PlantEitherUnread.
		if t.Op().Name == "if" && len(xs) == 3 && xs[1].Kind == core.KBool && xs[1].IsTrue() && !PlantEitherUnread {
			under := func(t *core.Term) []rv {
				had := make([]rv, len(s.Res))
				for j, v := range s.Res {
					had[j] = a.get(v)
				}
				walk(t)
				for j, v := range s.Res {
					x := a.get(v)
					a.set(v, had[j])
					had[j] = x
				}
				return had
			}
			l, r := under(xs[0]), under(xs[2])
			for j, v := range s.Res {
				a.set(v, l[j].join(r[j]))
			}
			return
		}
		rels := map[string][2]string{"<": {"lt", "gt"}, "<=": {"le", "ge"}, ">": {"gt", "lt"}, ">=": {"ge", "le"}, "=": {"eq", "eq"}}
		rel, ok := rels[t.Op().Name]
		if !ok || len(xs) != 2 {
			return
		}
		for k := range xs {
			if v, ok := answer(xs[k]); ok {
				if t := xs[1-k]; rel[k] == "eq" && t.Kind == core.KName {
					if i := slices.Index(p.Names, t.Name); i >= 0 && i < len(s.Args) {
						// WHAT IS A NUMBER AND EQUAL TO A HOST'S DOUBLE is one that set holds: of C's `float`, whose numbers are F32's, one of those (ADR 0322)
						if g, ok := core.FloatGrid(a.d.tg.OwedAt(a.d.f.Types[s.Args[i]])); ok && !PlantFloatsNumberAny {
							a.set(v, a.get(v).meet(maxOf(g)))
							continue
						}
					}
				}
				if o, ok := side(xs[1-k]); ok {
					a.set(v, narrowRV(a.get(v), rel[k], o))
				}
			}
		}
	}
	walk(p.Ensures)
}

// PlantSquareOfTwo bounds x·x as a product of any two numbers of x's interval, as before (TestASquareIsNoLessThanZero).
var PlantSquareOfTwo bool

// PlantFormatsJoinedWide joins two formats before what each one's interval says of it, as before (TestATableOfRecordsIsCsArrayOfStructs).
var PlantFormatsJoinedWide bool

// PlantAbsentAnyDouble takes what a slot no constructor selected holds for any double, as before (TestATableOfFloatsComesInByOneDoor).
var PlantAbsentAnyDouble bool

// PlantFloatsNumberAny takes the number a C `float` is for any double (TestATableOfFloatsComesInByOneDoor).
var PlantFloatsNumberAny bool

// PlantEitherUnread reads nothing of a declaration's `φ || ψ` of a double, as before (TestADeclarationMaySayOneOfTwo).
var PlantEitherUnread bool

// PlantHostDoubleUnbounded takes a double a host answers for any, whatever is declared of it, as before (TestWhatAHostSaysOfADoubleIsKnown).
var PlantHostDoubleUnbounded bool

// loop is a loop's facts: a post-fixpoint by Kleene iteration, widened to
// F64's ⊤ after three rounds, then each accumulator bounded by the loop's trip
// count (accumulate) and the body evaluated again under the bound.
func (a *dfacts) loop(s *Stmt) {
	body := s.Sub[0]
	init := make([]rv, len(s.Args))
	for i, v := range s.Args {
		init[i] = a.get(v)
	}
	cur := append([]rv(nil), init...)
	var fr *dframe
	eval := func() {
		for i, p := range body.Params {
			if i < len(cur) {
				a.set(p, cur[i])
			}
		}
		fr = &dframe{loop: true}
		a.stack = append(a.stack, fr)
		a.region(body)
		a.stack = a.stack[:len(a.stack)-1]
	}
	grew := make([]bool, len(cur)) // what was widened: no more than its set's largest is known of it
	for it := 0; it < 12; it++ {
		eval()
		next := append([]rv(nil), init...)
		if fr.hasC {
			next = joinAllRV(next, true, fr.cont)
		}
		same := true
		for i := range next {
			if it >= 3 && !next[i].within(cur[i]) {
				w := cur[i].join(next[i])
				grew[i] = grew[i] || w.lo < cur[i].lo || w.hi > cur[i].hi
				if w.lo < cur[i].lo {
					w.lo = math.Min(w.lo, -math.MaxFloat64)
				}
				if w.hi > cur[i].hi {
					w.hi = math.Max(w.hi, math.MaxFloat64)
				}
				if w.g != cur[i].g {
					w.g = format{} // a format that still grows is any
				}
				next[i] = w
			}
			if next[i] != cur[i] {
				same = false
			}
		}
		cur = next
		if same {
			break
		}
	}
	if rounds := a.fewRounds(s, cur, grew); rounds > 0 {
		wide := slices.Clone(cur)
		cur = slices.Clone(init)
		for range rounds {
			eval()
			next := slices.Clone(init)
			if fr.hasC {
				next = joinAllRV(next, true, fr.cont)
			}
			if slices.Equal(next, cur) {
				break
			}
			cur = next
		}
		for i := range cur {
			cur[i] = cur[i].meet(wide[i])
		}
		eval()
	}
	for k := 0; k < 3 && a.accumulate(s, body, init, cur, fr); k++ {
		eval()
	}
	eval()
	for j, v := range s.Res {
		if fr.hasB && j < len(fr.brk) {
			a.set(v, fr.brk[j])
		} else {
			a.set(v, rvF64)
		}
	}
}

// fewRounds is how many rounds of a loop bound what its widened facts do not, or 0.
//
// THEOREM. Let F take the facts at a loop's head to those its continues pass, and X₀ be the initial values', Xₖ₊₁ = X₀ ⊔ F(Xₖ). A loop of at most T back edges has at its head only what X_T holds: after k of them the state is in Xₖ, by
// induction, F over-approximating one round and being monotone, and X_k ⊆ X_{k+1}. ∎ Nothing is asked of the step: a place doubled and a strength halved, which are no sum (Theorem A). It is worked out, so it is for a T of at most
// roundsWorked, and for a loop in loops as long as roundsSpent lasts. PlantRoundTooFew works one round out too few; PlantRoundsNotWorked none, as before.
func (a *dfacts) fewRounds(s *Stmt, cur []rv, grew []bool) int {
	T := a.trips[s]
	if PlantRoundsNotWorked || T == nil || !T.IsInt64() || T.Int64() > roundsWorked {
		return 0
	}
	open := false
	for i, p := range s.Sub[0].Params {
		open = open || i < len(cur) && a.d.isDouble(p) && (cur[i].mag() >= math.MaxFloat64 || grew[i] && !PlantRoundsOfDoublesAlone)
	}
	n := int(T.Int64())
	if !open || a.spent+n > roundsSpent {
		return 0
	}
	a.spent += n
	if PlantRoundTooFew {
		return n - 1
	}
	return n
}

const roundsWorked, roundsSpent = 64, 2048

// PlantRoundsOfDoublesAlone works none out for a number of 32 bits or fewer, which is widened to the largest of its own set and not of F64's, as before (TestALoopOfFewRoundsIsWorkedOut).
var PlantRoundsOfDoublesAlone bool

// PlantRoundTooFew and PlantRoundsNotWorked: fewRounds (TestALoopOfFewRoundsIsWorkedOut).
var PlantRoundTooFew, PlantRoundsNotWorked bool

// accumulate bounds each double loop parameter whose every continue passes it
// through roundings onto F64 of additions and of contractions:
//
// LEMMA. For q ∈ F64 and r the nearest rounding onto F64,
//
//	(i)  |r(q ± y) − q| ≤ 2|y|, and
//	(ii) |r(q · y)| ≤ |q| when |y| ≤ 1.
//
// Proof: (i) r(v) is an element of F64 nearest v, and q is one, so
// |r(q ± y) − (q ± y)| ≤ |y|; add |y|. (ii) |q·y| ≤ |q| ∈ F64, and r is monotone,
// odd and fixes F64. ∎ No relative error is used, so it holds of subnormals and
// of every magnitude.
//
// THEOREM A. Let a loop take at most T back edges, and let every continue pass
// for p a value built from p by a chain of such roundings, the additions'
// operands y bounded by sup|y| at every iteration, and set β = 2·Σ sup|y| over
// the chain (the most over the continues). Then |p| ≤ |p₀| + T·β at every
// iteration. Proof: each link of the chain is a rounding of a value of F64 (p,
// or the link before it), so by the lemma one iteration moves |p| by at most
// β; induct on the back edges taken. ∎
//
// It is Theorem 1 (trip.go) for a step the rounding perturbs, and like it needs
// only a sound invariant for each y: the facts read are the loop's.
func (a *dfacts) accumulate(s *Stmt, body *Region, init, cur []rv, fr *dframe) bool {
	T := a.trips[s]
	if T == nil || fr == nil || !fr.hasC {
		return false
	}
	tf, _ := new(big.Float).SetInt(T).Float64()
	tighter := false
	for j, p := range body.Params {
		if !a.d.isDouble(p) || j >= len(cur) {
			continue
		}
		beta := 0.0
		ok := true
		for _, c := range fr.conts {
			if j >= len(c) {
				ok = false
				break
			}
			be, okc := a.chain(c[j], p, 0)
			if !okc {
				ok = false
				break
			}
			beta = math.Max(beta, be)
		}
		if !ok {
			continue
		}
		b := dir('+', init[j].mag(), dir('*', tf, beta, true), true)
		nb := cur[j].meet(rv{lo: -b, hi: b})
		if nb != cur[j] {
			cur[j] = nb
			tighter = true
		}
	}
	return tighter
}

// chain is β for the value v built from p by Theorem A's chain, or false.
func (a *dfacts) chain(v, p V, depth int) (beta float64, ok bool) {
	if depth > 64 {
		return 0, false
	}
	if v == p {
		return 0, true
	}
	if src, isPi := a.piOf[v]; isPi {
		return a.chain(src, p, depth+1)
	}
	s := a.def[v]
	if s == nil {
		return 0, false
	}
	switch s.Op {
	case OThe:
		return a.chain(s.Args[0], p, depth+1)
	case OCall:
		c := a.d.calls[v]
		if c == nil || c.r.term.Kind != core.KApp {
			return 0, false
		}
		t := c.r.term
		x, y := t.Kids[1], t.Kids[2]
		if x.Kind != core.KName || y.Kind != core.KName {
			return 0, false
		}
		for _, side := range [][2]*core.Term{{x, y}, {y, x}} {
			// y − q is −q + y, and −q ∈ F64: the lemma holds of either order.
			be, okc := a.chain(c.args[side[0].Name], p, depth+1)
			if !okc || !a.get(c.args[side[0].Name]).reduced().within(formatOf(c.r.onto)) { // the lemma's q is an element of what is rounded onto
				continue
			}
			q := a.get(c.args[side[1].Name]).mag()
			switch t.Kids[0].Name {
			case "+", "-":
				return dir('+', be, dir('*', 2, q, true), true), true
			case "*":
				if q <= 1 || plantChainFault {
					return be, true
				}
			}
			return 0, false
		}
	}
	return 0, false
}

// The planted faults of doubles_test.go: an inner rounding looked through by
// the matcher (two roundings fused into one), and a strict comparison kept strict
// against ⌊q⌋.
var plantFuseFault, plantGaloisFault = false, false

// plantChainFault, for the planted fault: a product taken as a link whatever
// its other factor, so x ← round(F64, x · 2) is bounded by nothing true.
var plantChainFault = false

// PlantDecimalAtDoubleRounded lets a decimal numeral that is no double stand at one, rounded by the host's literal
// (TestANumeralOutsideF64IsRefused).
var PlantDecimalAtDoubleRounded bool

// exactDecimals refuses a decimal numeral held as a double that is no double (ADR 0086, 0188): `0.1` is one tenth, which no
// double holds, and a printer writing Go's `0.1` rounds it to the nearest behind the program's back, where a rounding is the
// one lossy operation and is written. It holds whether or not anything rounds onto F64, so it is no part of the doubles' pass,
// which runs only then. The old lowering refused it; the evaluator's path, which builds no lowering, printed `v0 + 0.1`, a
// wrong answer since 5(d).
// givesFloats is the host's set of 4-byte floats that a call of f reads a table of, "" where none does: a numeral stored there is rounded to those (the book's finding 420).
func givesFloats(tg *emit.Target, f *Func) (set string) {
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OCall {
				for _, a := range tg.Prims.At(s.Name).Args {
					if e := core.ArrayElem(unbuffer(a)); tg.IsHostDouble(e) {
						if _, bytes := tg.CElem(e); bytes == 4 {
							set = core.ShowSet(e)
						}
					}
				}
			}
		}
	})
	return set
}

// PlantTenthToldOneWay advises F64's rounding alone, which a table for C's floats refuses (TestWhatATableForCIsToldToWrite).
var PlantTenthToldOneWay bool

func exactDecimals(tg *emit.Target, f *Func) error {
	if PlantDecimalAtDoubleRounded {
		return nil
	}
	var err error
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if err != nil || s.Op != OConst || len(s.Res) != 1 || f.Types[s.Res[0]] != core.F64Name || s.Lit.Kind != core.KDec {
				continue
			}
			if _, exact := s.Lit.Dec.Float64(); !exact {
				d := s.Lit.Dec.String()
				at := f.at(s)
				if strings.Contains(at, " of module ") { // given to the library's, whose line is nobody's here
					at = f.Name
				}
				how := fmt.Sprintf("round it, `round(F64, %s)`", d)
				if h := givesFloats(tg, f); h != "" && !PlantTenthToldOneWay {
					how += fmt.Sprintf(", or `round(num.F32, %s)` in a table given where the host reads %s", d, h)
				}
				err = fmt.Errorf("%s: %s is not a double, and a numeral is exact (ADR 0086): no representation holds it at a double; %s", at, d, how)
			}
		}
	})
	return err
}

// ForgetRealizations drops tg's realizations' cache, after a test declares a realization of its own on tg.
func ForgetRealizations(tg *emit.Target) { tg.Cache().Delete(realizationsKey{}) }
