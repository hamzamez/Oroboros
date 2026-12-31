package ir

import (
	"cmp"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE NUMBERS OF N = ℚ AS SCALED WORDS (ADR 0086, 0188, numbers.md §5–§6.1).
//
// N is the directed union of the grids G(d) = (1/d)ℤ, with G(d) + G(e) =
// G(lcm(d, e)) and G(d)·G(e) ⊆ G(de). So each value of sort N is given a static
// DENOMINATOR s, a multiple of its least, by the least fixed point of those laws
// over the function in the divisibility lattice (a loop's variable joins its
// entries and its continues, by lcm). The value x is then held as its NUMERATOR
// m = x·s, an integer: the abstraction function d(m) = m/s of ADR 0083, one
// representation per value.
//
// Every operation of N is then a law of arithmetic under d, and is rewritten
// into the integer operations on numerators that compute it:
//
//	a ± b at s:        m_a·(s/sₐ) ± m_b·(s/s_b), s a common multiple
//	a · b:             m_a·m_b, at sₐ·s_b
//	a ÷ (p/q):         m_a·q·sgn(p), at sₐ·|p|, the divisor a constant
//	a < b, a = b:      the numerators aligned to lcm(sₐ, s_b), compared
//	round(G(d) ∩ [lo,hi], a, μ):  r_ℤ,μ(m_a·d ÷ sₐ), at d
//	round(…, a ÷ b, μ):  r_ℤ,μ(m_a·s_b·d ÷ m_b·sₐ), the constants' common factor taken out
//
// and r_ℤ,μ(u ÷ v), integer division with a mode, from the Euclidean remainder
// r = u mod v ∈ [0, v) and the floor f = (u − r)/v, for v > 0 (a divisor of
// unknown sign is made positive first):
//
//	'down f · 'up f + (r + v − 1)/v · 'zero u / v (truncation)
//	'away f, or f + 1 when r > 0 and u ≥ 0
//	'nearest f + 1 when 2r > v; f + (f mod 2) when 2r = v (a tie, to even); else f
//	'half_away f + 1 when 2r > v, or when 2r = v and u ≥ 0; else f
//	'sat 'nearest, clamped to the set's ends
//
// SOUNDNESS IS THE DECISION'S. Every operation written is an integer
// operation, so Decide, run after, proves each inside the target's word or the
// program is refused: an alignment that overflows is a refused multiply, not a
// wrong answer. What only this pass knows, it decides itself on the rewritten
// function's intervals before returning: each rounding's result inside its
// set's ends, a ÷'s divisor not zero, an ascription's value inside its grid.
//
// Not built here (numbers.md §9, §10): a quotient by a value that is no constant,
// nor of a small finite set, outside a rounding (the rational of any size), an N value at a host call or in a
// map, and a denominator past maxDen.
func SelectNumbers(tg *emit.Target, f *Func) (bool, error) {
	_, changed, err := selectNumbers(tg, f)
	if changed && err == nil {
		// in the printer's numbering, as every pass that makes values ends
		// (print.go): a value's id is then the text's (ADR 0038)
		Canonicalize(f)
	}
	return changed, err
}

// selectNumbers is SelectNumbers with the scales it chose, which a decision
// of x ∈ D(k, …) on the rewritten function reads (require.go).
func selectNumbers(tg *emit.Target, f *Func) (*numbers, bool, error) {
	return selectNumbersFor(tg, f, true)
}

// selectNumbersFor is selectNumbers deciding its own obligations or not.
func selectNumbersFor(tg *emit.Target, f *Func, decide bool) (*numbers, bool, error) {
	n, _, changed, err := selectBoth(tg, f, decide)
	return n, changed, err
}

// selectBoth is selectNumbersFor with the doubles' pass, which a decision of
// x ∈ F64 ∩ [lo, hi] reads (require.go).
func selectBoth(tg *emit.Target, f *Func, decide bool) (*numbers, *doubles, bool, error) {
	unscope(f)
	if err := exactDecimals(tg, f); err != nil {
		return nil, nil, false, err
	}
	// THE DOUBLES FIRST (doubles.go): each rounding onto F64 becomes the
	// target's realization, so what is left of N is held in scaled words.
	dbl, err := realizeDoubles(tg, f)
	if err != nil {
		return nil, nil, false, err
	}
	n, changed, err := selectScaled(tg, f, decide)
	if err != nil || !decide {
		return n, dbl, changed || dbl != nil, err
	}
	return n, dbl, changed || dbl != nil, dbl.decide()
}

// unscope makes each rounding the scope wrote of an integer the identity it
// is (numbers.md §3): typing gave its value the operand's type.
func unscope(f *Func) {
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != ORound || !s.Scoped || len(s.Args) != 1 {
				continue
			}
			if ty := f.Types[s.Res[0]]; ty != core.NumType && ty != core.F64Name && !decType(ty) {
				*s = Stmt{Op: OThe, Type: ty, Args: s.Args, Res: s.Res, Src: s.Src}
			}
		}
	})
}

// selectScaled is the scaled word's part of selectNumbersFor.
func selectScaled(tg *emit.Target, f *Func, decide bool) (*numbers, bool, error) {
	n := &numbers{tg: tg, f: f, den: map[V]*big.Int{}, inf: map[V]bool{}, dn: map[V]V{}, konstOf: map[V]int64{}}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OConst && s.Lit.Kind == core.KInt && len(s.Res) == 1 && !n.isNum(s.Res[0]) {
				n.konstOf[s.Res[0]] = s.Lit.Int
			}
		}
	})
	if !n.any() {
		return nil, false, nil
	}
	n.quotients()
	if n.err != nil {
		return nil, false, n.err
	}
	if err := n.scales(); err != nil {
		return nil, false, err
	}
	n.rewrite()
	if n.err != nil {
		return nil, false, n.err
	}
	if !decide {
		return n, true, nil
	}
	return n, true, n.decide()
}

// maxDenBits bounds a static denominator: past 10³⁰, as one growing around a
// loop (x ← x·0.5) goes, a value is a rational of any size (numbers.md §6.4).
const maxDenBits = 100

type numbers struct {
	tg  *emit.Target
	f   *Func
	den map[V]*big.Int
	// inf is the values whose denominator the facts do not bound, and dn each
	// one's denominator, a value beside its numerator (numbers.md §6.4).
	inf map[V]bool
	dn  map[V]V
	// konstOf is each constant's numerator, as the rewrite has made it, at the
	// value's own scale: an integer constant's is itself.
	konstOf map[V]int64
	in      map[V]iv       // and the set, proven on the rewritten function
	over    map[V]*big.Int // a quotient by a value of a finite set: the set's lcm
	lit     map[V]*big.Rat // each constant's exact value, before the rewrite
	// obligations this pass decides, each on a rewritten value
	within   []bound
	divisors []bound // decided last, the roundings' sets facts by then
	nonzero  []nonzero
	err      error
}

type bound struct {
	v      V
	lo, hi *big.Int // the numerator's ends; nil for none
	what   string
	// A ROUNDING'S BOUND is decided by its monotonicity, not on v's interval:
	// r is a monotone retraction onto a grid holding lo and hi, so u ÷ d inside
	// [lo, hi] puts r(u ÷ d) there, while the expansion's branches lose that
	// (2r > d has no interval). d < 0 for none: v is the value itself.
	u, d V
	mode string
	line int32 // the source line of the statement it is of
	by   V     // the divisor as the program has it, of which d is a multiple's size, and < 0 for none
}

// PlantQuotientSign loses the sign of a constant divisor's numerator
// (TestAQuotientIsExact).
var PlantQuotientSign bool

// PlantProductByLcm gives a product the lcm of its operands' denominators
// (TestAQuotientIsExact).
var PlantProductByLcm bool

type nonzero struct {
	v    V
	what string
	line int32
	at   V // what the quotient gives, where v is asked
}

// A TABLE OF NUMBERS IS ONE NUMERATOR A PLACE OVER ONE DENOMINATOR (ADR 0318): the table's entries are given the least grid that holds all that is stored in it, and it is a table of integers there. So a table has a denominator
// as a value has, and two names of one storage have the same, for no numerator in it can be read at two scales: where a value's join raises one side, a table's equates the two.

// leafEntry is what a table's innermost entry is, and whether ty is a table.
func leafEntry(ty string) (string, bool) {
	el := core.ArrayElem(ty)
	if el == "" {
		return "", false
	}
	if in, ok := leafEntry(el); ok {
		return in, true
	}
	return el, true
}

func (n *numbers) isTable(v V) bool { return NumberTable(n.f.Types[v]) }

// NumberTable is whether a type is a table whose innermost entries are numbers of N.
func NumberTable(ty string) bool {
	el, ok := leafEntry(ty)
	return ok && (el == core.NumType || decType(el))
}

// entriesAt is a table's type with its entries as numerators: a declared grid's by its ends, any other's an integer.
func entriesAt(ty string) string {
	el, _ := leafEntry(ty)
	to := "int"
	if _, lo, hi, ok := gridOf(el); ok && decType(el) {
		to = "int " + lo.String() + " " + hi.String()
	}
	return strings.TrimSuffix(ty, el) + to
}

// one makes the entries of two names of one storage be of one denominator, reporting a change.
func (n *numbers) one(v, w V) bool {
	if PlantTablesApart {
		return n.join(v, w)
	}
	a := n.join(v, w)
	return n.join(w, v) || a
}

// flow is a value given to another, a join's, a table's or one read of a table: two tables are one storage, and any other value is brought to the scale of where it goes.
func (n *numbers) flow(to, from V) bool {
	if n.isTable(to) && n.isTable(from) {
		return n.one(to, from)
	}
	return n.join(to, from)
}

// PlantOnlyProvenSets: see decide (TestATableOfNumbers).
var PlantOnlyProvenSets bool

// PlantTablesApart raises the one name of a storage and leaves the other, PlantStoredAsItIs stores a numerator at its own scale, and PlantClaimOfEntries reads a table's entries in a claim as the integers
// they are held as (TestATableOfNumbers).
var PlantTablesApart, PlantStoredAsItIs, PlantClaimOfEntries bool

func (n *numbers) isNum(v V) bool { return n.f.Types[v] == core.NumType || decType(n.f.Types[v]) }

func decType(ty string) bool { _, _, _, ok := core.GridRange(ty); return ok }

// PlantRoundOfADouble reads such a rounding as the grid's of a word, as before: the program is refused by
// the verifier (TestADoubleAgainstAnInteger).
var PlantRoundOfADouble bool

func (n *numbers) any() bool {
	found := false
	n.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == ORound {
				found = true
			}
			for _, v := range s.Res {
				if n.isNum(v) || n.isTable(v) {
					found = true
				}
			}
		}
	})
	for _, p := range n.f.Params {
		if n.isNum(p) || n.isTable(p) {
			found = true
		}
	}
	return found
}

func (n *numbers) fail(format string, args ...any) {
	if n.err == nil {
		n.err = fmt.Errorf(format, args...)
	}
}

var bigOne = big.NewInt(1)

// sc is a value's denominator: an integer's is 1.
func (n *numbers) sc(v V) *big.Int {
	if d := n.den[v]; d != nil && (n.isNum(v) || n.isTable(v)) {
		return d
	}
	return bigOne
}

func divides(d, e *big.Int) bool { return new(big.Int).Rem(e, d).Sign() == 0 }

// lcm is the join of the divisibility lattice.
func lcm(d, e *big.Int) *big.Int {
	if PlantLcmAsMax {
		if d.Cmp(e) > 0 {
			return d
		}
		return e
	}
	if divides(e, d) {
		return d
	}
	g := new(big.Int).GCD(nil, nil, d, e)
	return g.Mul(g.Quo(d, g), e)
}

// PlantLcmAsMax joins two denominators by the greater, as powers of ten are:
// 1/2 + 1/3 at 3 (TestAQuotientIsExact).
var PlantLcmAsMax bool

// unbound puts v at the top of the divisibility lattice, reporting a change: a
// rational of any size, two integers.
func (n *numbers) unbound(v V) bool {
	if !n.isNum(v) && !n.isTable(v) || n.inf[v] {
		return false
	}
	n.inf[v] = true
	return true
}

// join raises v to w's denominator.
func (n *numbers) join(v, w V) bool {
	if n.inf[w] {
		return n.unbound(v)
	}
	return n.raise(v, n.sc(w))
}

// raise joins d into v's denominator, reporting a change.
func (n *numbers) raise(v V, d *big.Int) bool {
	if !n.isNum(v) && !n.isTable(v) || n.inf[v] || divides(d, n.sc(v)) && n.den[v] != nil {
		return false
	}
	j := lcm(n.sc(v), d)
	if j.BitLen() > maxDenBits {
		return n.unbound(v)
	}
	if n.den[v] != nil && n.den[v].Cmp(j) == 0 {
		return false
	}
	changed := n.sc(v).Cmp(j) != 0
	n.den[v] = j
	return changed
}

// gridOf is a rounding's or an ascription's target grid: its denominator d, and
// its ends as numerators there (nil for an unbounded `int`).
func gridOf(ty string) (d, lo, hi *big.Int, ok bool) {
	if d, l, h, isDec := core.GridRange(ty); isDec {
		return d, new(big.Int).Mul(l, d), new(big.Int).Mul(h, d), true
	}
	if l, h, isRange := core.IntRangeBig(ty); isRange {
		return bigOne, l, h, true
	}
	if ty == "int" {
		return bigOne, nil, nil, true
	}
	return nil, nil, nil, false
}

// divisor is a constant's exact value, a numeral's or an integer's.
func (n *numbers) divisor(v V) (*big.Rat, bool) {
	q, ok := n.lit[v]
	return q, ok
}

// quotients prepares ÷ (ADR 0188): the constants' values are collected, N's
// operations on constants are folded exactly (numbers.md §4), and a rounding of
// a quotient nothing else reads is the rounding of its two operands, the
// expansion that needs no grid for the quotient.
func (n *numbers) quotients() {
	n.lit = map[V]*big.Rat{}
	def, uses := map[V]*Stmt{}, map[V]int{}
	n.f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			uses[pi.Of] += 2 // a π reads it as a value
			if pi.Other >= 0 {
				uses[pi.Other] += 2
			}
		}
		for _, a := range r.Args {
			uses[a]++
		}
		if r.T == TBranch {
			uses[r.Cond]++
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, a := range s.Args {
				uses[a]++
			}
			if len(s.Res) != 1 {
				continue
			}
			def[s.Res[0]] = s
			if s.Op == OConst {
				switch s.Lit.Kind {
				case core.KInt:
					n.lit[s.Res[0]] = new(big.Rat).SetInt64(s.Lit.Int)
				case core.KDec:
					n.lit[s.Res[0]] = s.Lit.Dec.Rat()
				}
			}
		}
	})
	// A CLOSED TERM OF N's operations is a constant (ADR 0009, 0156): its value
	// is the field's, read through the statements that make it.
	var value func(v V) (*big.Rat, bool)
	value = func(v V) (*big.Rat, bool) {
		if q, ok := n.lit[v]; ok {
			return q, true
		}
		s := def[v]
		if s == nil || !numberOp(s) && s.Op != OQuo {
			return nil, false
		}
		var qs []*big.Rat
		for _, a := range s.Args {
			q, ok := value(a)
			if !ok {
				return nil, false
			}
			qs = append(qs, q)
		}
		z := new(big.Rat)
		switch s.Op {
		case OAdd:
			z.Add(qs[0], qs[1])
		case OSub:
			z.Sub(qs[0], qs[1])
		case OMul:
			z.Mul(qs[0], qs[1])
		case ONeg:
			z.Neg(qs[0])
		default:
			if qs[1].Sign() == 0 {
				return nil, false
			}
			z.Quo(qs[0], qs[1])
		}
		n.lit[v] = z
		return z, true
	}
	n.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OQuo || n.err != nil {
				continue
			}
			b, isConst := value(s.Args[1])
			switch {
			case isConst && b.Sign() == 0:
				n.fail("%s: %s divides by 0 (ADR 0188, numbers.md §3)", n.f.Name, provText(s))
			case isConst:
				if a, both := value(s.Args[0]); both {
					q := new(big.Rat).Quo(a, b)
					n.lit[s.Res[0]] = q
					*s = Stmt{Op: OConst, Lit: core.Decimal(core.DecOfRat(q)), Res: s.Res, Src: s.Src, Of: s.Of}
				}
			}
		}
	})
	var facts []fact
	n.over, n.in = map[V]*big.Int{}, map[V]iv{}
	gone := map[V]bool{}
	n.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != ORound || len(s.Args) != 1 {
				continue
			}
			if q := def[s.Args[0]]; q != nil && q.Op == OQuo && uses[s.Args[0]] == 1 {
				gone[q.Res[0]] = true
				s.Args = append([]V(nil), q.Args...)
			}
		}
	})
	if len(gone) > 0 {
		n.f.Walk(func(r *Region) {
			kept := r.Stmts[:0]
			for _, s := range r.Stmts {
				if s.Op == OQuo && gone[s.Res[0]] {
					continue
				}
				kept = append(kept, s)
			}
			r.Stmts = kept
		})
	}
	n.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OQuo || n.err != nil {
				continue
			}
			if _, isConst := n.lit[s.Args[1]]; isConst {
				continue
			}
			// A DIVISOR OF A FINITE SET (numbers.md §5): an integer proven in
			// [lo, hi] without 0, every one of which divides L = lcm(lo..hi), so
			// a ÷ b = a·(L / b) ÷ L exactly, the integer division exact. The set is
			// a candidate here, where the analysis reads numbers it does not hold,
			// and is PROVEN on the rewritten function (decide).
			if b := s.Args[1]; !n.isNum(b) {
				if facts == nil {
					facts = analyse(n.tg, n.f)
				}
				if l, ok := lcmOf(facts[b].v); ok {
					n.over[s.Res[0]], n.in[s.Res[0]] = l, facts[b].v
					continue
				}
			}
			n.unbound(s.Res[0]) // the denominator is data
		}
	})
}

// scales is the least fixed point of the filtration's laws.
func (n *numbers) scales() error {
	for _, p := range n.f.Params {
		if d, _, _, ok := core.GridRange(n.f.Types[p]); ok {
			n.den[p] = d
		} else if n.f.Types[p] == core.NumType {
			return fmt.Errorf("%s: a parameter of sort N names no grid, so no numerator holds it: "+
				"declare it in D(k, lo..hi) (ADR 0086, numbers.md §2)", n.f.Name)
		} else if n.isTable(p) {
			d, err := n.declared(p, "it is given")
			if err != nil {
				return err
			}
			n.den[p] = d
		}
	}
	for j, ty := range n.f.Results {
		if d, ok := gridOfEntries(ty); ok { // a table goes out on its declared grid, so it is made on it
			for _, y := range exitsOf(n.f.Body, TYield) {
				if j < len(y) {
					n.raise(y[j], d)
				}
			}
		} else if NumberTable(ty) && !PlantNumberReturned {
			return fmt.Errorf("%s: a result is a table of numbers that names no grid, so no numerators a caller reads hold it: declare its entries in D(k, lo..hi) or fixed(d, lo..hi) (ADR 0318)", n.f.Name)
		}
	}
	for iter := 0; ; iter++ {
		changed := false
		n.f.Walk(func(r *Region) {
			for _, pi := range r.Pis {
				changed = n.join(pi.V, pi.Of) || changed
			}
			for i := range r.Stmts {
				changed = n.step(&r.Stmts[i]) || changed
			}
		})
		if n.err != nil {
			return n.err
		}
		if !changed {
			break
		}
		if iter > 4*maxDenBits+8 {
			return fmt.Errorf("%s: the scales did not settle", n.f.Name)
		}
	}
	if err := n.tables(); err != nil {
		return err
	}
	// THE DECLARED RESULT'S GRID is where every exit goes.
	for j, ty := range n.f.Results {
		if ty == core.NumType && !PlantNumberReturned {
			return fmt.Errorf("%s: a result of sort N names no grid, so no numerator a caller reads holds it: "+
				"declare it in D(k, lo..hi) or fixed(d, lo..hi) (ADR 0188, numbers.md §2)", n.f.Name)
		}
		if decType(ty) {
			for _, y := range exitsOf(n.f.Body, TYield) {
				if j < len(y) && n.inf[y[j]] {
					return fmt.Errorf("%s: the result is declared in %s, and its value's denominator is data: "+
						"no grid is proven to hold it; round it there (ADR 0188)", n.f.Name, core.ShowSet(ty))
				}
			}
		}
		if d, _, _, ok := core.GridRange(ty); ok {
			for _, y := range exitsOf(n.f.Body, TYield) {
				if j < len(y) && !divides(n.sc(y[j]), d) {
					return fmt.Errorf("%s: the result is declared in %s, and its value's grid is %s: "+
						"a number off a grid is not in it; round it there (ADR 0188)",
						n.f.Name, core.ShowSet(ty), showDen(n.sc(y[j])))
				}
			}
		}
	}
	return nil
}

// gridOfEntries is the denominator of the grid a table's type declares its entries in.
func gridOfEntries(ty string) (*big.Int, bool) {
	el, ok := leafEntry(ty)
	if !ok {
		return nil, false
	}
	d, _, _, is := core.GridRange(el)
	return d, is
}

func (n *numbers) declared(p V, how string) (*big.Int, error) {
	if d, ok := gridOfEntries(n.f.Types[p]); ok {
		return d, nil
	}
	return nil, fmt.Errorf("%s: a table of numbers %s names no grid, so no numerators hold it: declare its entries in D(k, lo..hi) (ADR 0318)", n.f.Name, how)
}

// meets is the statement where a table meets what its grid was made finer for: the choice that hands v on, or what makes it, or what first reads it; nil where the function does nothing with it.
func (n *numbers) meets(v V) *Stmt {
	var chosen, made, read *Stmt
	first := func(at **Stmt, s *Stmt) {
		if *at == nil && s.Line > 0 {
			*at = s
		}
	}
	n.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, sub := range s.Sub {
				for _, y := range exitsOf(sub, TYield) {
					if slices.Contains(y, v) {
						first(&chosen, s)
					}
				}
			}
			if slices.Contains(s.Res, v) {
				first(&made, s)
			}
			if slices.Contains(s.Args, v) {
				first(&read, s)
			}
		}
	})
	return cmp.Or(chosen, made, read)
}

// tables is what the least grids owe where a table's was declared: the storage is on no finer one, since its numerators are read at the declared.
func (n *numbers) tables() error {
	on := func(v V, ty string) error {
		d, ok := gridOfEntries(ty)
		switch {
		case !ok || PlantTablesApart:
			return nil
		case n.inf[v]:
			return fmt.Errorf("%s: a table of numbers in %s is given one whose denominator is data: no grid is proven to hold it; round it there (ADR 0318)", n.f.at(n.meets(v)), core.ShowSet(strings.TrimPrefix(strings.TrimPrefix(ty, "buffer "), "array ")))
		case n.sc(v).Cmp(d) != 0:
			return fmt.Errorf("%s: a table of numbers is declared on the grid %s, and what is stored in it is on %s: round it there (ADR 0318)", n.f.at(n.meets(v)), showDen(d), showDen(n.sc(v)))
		}
		return nil
	}
	for _, p := range n.f.Params {
		if err := on(p, n.f.Types[p]); err != nil {
			return err
		}
	}
	for j, ty := range n.f.Results {
		for _, y := range exitsOf(n.f.Body, TYield) {
			if j < len(y) {
				if err := on(y[j], ty); err != nil {
					return err
				}
			}
		}
	}
	var err error
	n.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OThe && NumberTable(s.Type) && err == nil {
				err = on(s.Res[0], s.Type)
			}
			for _, v := range s.Res {
				if n.inf[v] && n.isTable(v) && err == nil {
					err = fmt.Errorf("%s: a number whose denominator is data is stored in a table: no grid is proven to hold its entries; round it onto one (ADR 0318)", n.f.at(s))
				}
			}
		}
	})
	return err
}

// PlantNumberReturned lets an entry point return a number on no declared grid,
// its numerator alone, which is another number (TestANumberIsReturnedOnItsGrid).
var PlantNumberReturned bool

// PlantPairUnsigned leaves a quotient's denominator as it comes, negative where
// the divisor is, and PlantPairUncrossed compares two rationals by their
// numerators (TestARationalOfAnySize).
var PlantPairUnsigned, PlantPairUncrossed bool

// showDen is a grid, as a reader of decimals names it where it is one.
func showDen(d *big.Int) string {
	if k, ten := core.PlacesOf(d); ten {
		up := strings.NewReplacer("0", "⁰", "1", "¹", "2", "²", "3", "³", "4", "⁴", "5", "⁵", "6", "⁶", "7", "⁷", "8", "⁸", "9", "⁹")
		return "10⁻" + up.Replace(strconv.Itoa(k)) + "ℤ"
	}
	return fmt.Sprintf("(1/%s)ℤ", d)
}

// maxDivisors bounds a divisor's set: lcm(1..64) is past 10²⁷ and the word.
const maxDivisors = 64

// lcmOf is the least common multiple of a finite set of integers without 0, its
// least upper bound in the divisibility order.
func lcmOf(x iv) (*big.Int, bool) {
	if x.bot || !x.finite() || x.lo.sign() <= 0 && x.hi.sign() >= 0 {
		return nil, false
	}
	lo, hi := x.lo.big(), x.hi.big()
	if new(big.Int).Sub(hi, lo).Cmp(big.NewInt(maxDivisors)) > 0 {
		return nil, false
	}
	l := big.NewInt(1)
	if PlantLcmOneShort {
		hi = new(big.Int).Sub(hi, bigOne)
	}
	for k := new(big.Int).Set(lo); k.Cmp(hi) <= 0; k.Add(k, bigOne) {
		l = lcm(l, new(big.Int).Abs(k))
		if !l.IsInt64() { // the cap: past the word no numerator holds it (numbers.md §5)
			return nil, false
		}
	}
	return l, true
}

// PlantDivisorUnproven takes the candidate set of a divisor as proven.
var PlantDivisorUnproven bool

// PlantLcmOneShort leaves the divisor's greatest value out of its lcm, so the
// division that should be exact truncates (TestAQuotientIsExact).
var PlantLcmOneShort bool

// step applies one statement's law, reporting a change.
func (n *numbers) step(s *Stmt) bool {
	changed := false
	res := func(k *big.Int) {
		if len(s.Res) == 1 {
			changed = n.raise(s.Res[0], k) || changed
		}
	}
	switch s.Op {
	case OConst:
		if s.Lit.Kind == core.KDec {
			res(s.Lit.Dec.Q)
		}
	case OAdd, OSub, ONeg, OMul, OQuo:
		for _, a := range s.Args {
			if n.inf[a] {
				changed = n.unbound(s.Res[0]) || changed
			}
		}
	}
	switch s.Op {
	case OAdd, OSub, ONeg:
		k := bigOne
		for _, a := range s.Args {
			k = lcm(k, n.sc(a))
		}
		res(k)
	case OMul:
		k := bigOne
		for _, a := range s.Args {
			if PlantProductByLcm {
				k = lcm(k, n.sc(a))
				continue
			}
			k = new(big.Int).Mul(k, n.sc(a))
		}
		res(k)
	case OQuo:
		if b, ok := n.divisor(s.Args[1]); ok {
			res(new(big.Int).Mul(n.sc(s.Args[0]), new(big.Int).Abs(b.Num())))
		} else if l := n.over[s.Res[0]]; l != nil {
			res(new(big.Int).Mul(n.sc(s.Args[0]), l))
		}
	case ORound:
		if len(s.Args) == 1 && n.f.Types[s.Args[0]] == core.F64Name && !PlantRoundOfADouble {
			n.fail("%s: a rounding onto %s of a double known at run time is not built: a double in an exact term is an "+
				"exact interior, step 2 (numbers.md §9)", n.f.Name, core.ShowSet(s.Type))
			return false
		}
		if j, _, _, ok := gridOf(s.Type); ok {
			res(j)
		} else {
			n.fail("%s: round onto %s: a rounding's set is a grid restricted to an interval, fixed(d, lo..hi) "+
				"or a range (numbers.md §2)", n.f.Name, core.ShowSet(s.Type))
		}
	case OThe:
		if n.isTable(s.Res[0]) || n.isTable(s.Args[0]) {
			if d, ok := gridOfEntries(s.Type); ok {
				changed = n.raise(s.Res[0], d) || changed
			}
			changed = n.one(s.Res[0], s.Args[0]) || changed
			return changed
		}
		if d, _, _, ok := core.GridRange(s.Type); ok {
			if n.inf[s.Args[0]] {
				n.fail("%s: %s is ascribed a value whose denominator is data: no grid is proven to hold it; "+
					"round it there (ADR 0188)", n.f.Name, core.ShowSet(s.Type))
				return false
			}
			res(lcm(d, n.sc(s.Args[0])))
		} else {
			changed = n.join(s.Res[0], s.Args[0]) || changed
		}
	case OLoop:
		body := s.Sub[0]
		for j, p := range body.Params {
			changed = n.flow(p, s.Args[j]) || changed
		}
		for _, c := range exitsOf(body, TContinue) {
			for j, a := range c {
				if j < len(body.Params) {
					changed = n.flow(body.Params[j], a) || changed
				}
			}
		}
		for _, b := range exitsOf(body, TBreak) {
			for j, a := range b {
				if j < len(s.Res) {
					changed = n.flow(s.Res[j], a) || changed
				}
			}
		}
	case OIf:
		for _, sub := range s.Sub {
			for _, y := range exitsOf(sub, TYield) {
				for j, a := range y {
					if j < len(s.Res) {
						changed = n.flow(s.Res[j], a) || changed
					}
				}
			}
		}
	case OCall:
		for _, v := range append(append([]V{}, s.Args...), s.Res...) {
			if n.isNum(v) || n.isTable(v) {
				n.fail("%s: a number of N reaching %s, a host call: its representation there is not built "+
					"(numbers.md §9, part 4); round it to an integer first", n.f.Name, core.ShowName(s.Name))
			}
		}
	case OIndex:
		if n.isTable(s.Args[0]) {
			changed = n.flow(s.Res[0], s.Args[0]) || changed
		}
	case OSet:
		if n.isTable(s.Args[0]) {
			changed = n.one(s.Res[0], s.Args[0]) || changed
			changed = n.flow(s.Res[0], s.Args[len(s.Args)-1]) || changed
		}
	case OArray:
		if n.isTable(s.Res[0]) {
			for _, a := range s.Args {
				changed = n.flow(s.Res[0], a) || changed
			}
		}
	case OTabulate:
		if n.isTable(s.Res[0]) {
			for _, y := range exitsOf(s.Sub[0], TYield) {
				changed = n.flow(s.Res[0], y[0]) || changed
			}
		}
	case OFreeze, ORestrict:
		if n.isTable(s.Res[0]) {
			changed = n.one(s.Res[0], s.Args[0]) || changed
		}
	case OMap, ORead, OInsert, OCellRef, OCellGet, OCellFresh, OCellSet, ONewMap, OCopyMap:
		for _, v := range append(append([]V{}, s.Args...), s.Res...) {
			if n.isNum(v) || n.isTable(v) {
				n.fail("%s: a number of N in a map, or in a cell a host writes, is not built (numbers.md §9)", n.f.Name)
			}
		}
	}
	return changed
}

// ---------------------------------------------------------------- the rewrite

// rewrite replaces every operation of N by the integer operations on
// numerators that compute it, aligns every value flowing into a join to the
// join's scale, and retypes every value of N as the integer it now is.
func (n *numbers) rewrite() {
	n.region(n.f.Body)
	// THE FUNCTION'S EXITS go to its declared grid.
	for j, ty := range n.f.Results {
		if d, lo, hi, ok := gridOf(ty); ok && decType(ty) {
			n.f.Results[j] = "int " + lo.String() + " " + hi.String()
			n.alignExits(n.f.Body, TYield, j, d)
		}
	}
	n.realign()
	for j, ty := range n.f.Results {
		if NumberTable(ty) {
			n.f.Results[j] = entriesAt(ty)
		}
	}
	for _, p := range n.f.Params {
		if n.isTable(p) {
			n.f.Types[p] = entriesAt(n.f.Types[p])
			continue
		}
		if _, lo, hi, ok := gridOf(n.f.Types[p]); ok && decType(n.f.Types[p]) {
			n.f.Types[p] = "int " + lo.String() + " " + hi.String()
		}
	}
	for v, ty := range n.f.Types {
		if ty == core.NumType || decType(ty) {
			n.f.Types[v] = "int"
		} else if NumberTable(ty) {
			el, _ := leafEntry(ty)
			n.f.Types[v] = strings.TrimSuffix(ty, el) + "int"
		}
	}
}

// alignExits multiplies the j-th value of each exit of kind k in r (and the
// branches below it) up to scale to.
func (n *numbers) alignExits(r *Region, k Term, j int, to *big.Int) {
	if r.T == TBranch {
		n.alignExits(r.Then, k, j, to)
		n.alignExits(r.Else, k, j, to)
		return
	}
	if r.T == k && j < len(r.Args) {
		if n.inf[r.Args[j]] {
			return
		}
		r.Args[j] = n.up(r, r.Args[j], n.sc(r.Args[j]), to)
	}
}

// denOf is the denominator of a value as a value of r: its own where it is a
// rational, and the constant it is held over elsewhere.
func (n *numbers) denOf(r *Region, v V) V {
	if !n.inf[v] {
		return n.konst(r, n.sc(v))
	}
	if d, ok := n.dn[v]; ok {
		return d
	}
	d := n.fresh()
	n.dn[v] = d
	return d
}

// times2 is the product of two integers, the factor 1 left out.
func (n *numbers) times2(r *Region, a, b V) V {
	if m, ok := n.konstOf[a]; ok && m == 1 {
		return b
	}
	if m, ok := n.konstOf[b]; ok {
		return n.times(r, a, big.NewInt(m))
	}
	return n.emit(r, Stmt{Op: OMul, Args: []V{a, b}})
}

// exitDens appends to each exit of kind k in r the denominator of its j-th value.
func (n *numbers) exitDens(r *Region, k Term, j int) {
	if r.T == TBranch {
		n.exitDens(r.Then, k, j)
		n.exitDens(r.Else, k, j)
		return
	}
	if r.T == k && j < len(r.Args) {
		r.Args = append(r.Args, n.denOf(r, r.Args[j]))
	}
}

// is names the integer v a rational's numerator or denominator res.
func (n *numbers) is(r *Region, res, v V, s Stmt) {
	r.Stmts = append(r.Stmts, Stmt{Op: OThe, Type: "int", Args: []V{v}, Res: []V{res}, Src: s.Src, Of: s.Of})
}

// rational appends the field's operation on pairs (numbers.md §6.4), q ≥ 1 kept.
func (n *numbers) rational(r *Region, s Stmt) {
	res := s.Res[0]
	dr := n.denOf(r, res)
	switch s.Op {
	case ONeg:
		n.is(r, res, n.neg(r, s.Args[0]), s)
		n.is(r, dr, n.denOf(r, s.Args[0]), s)
		return
	case OThe:
		n.is(r, res, s.Args[0], s)
		n.is(r, dr, n.denOf(r, s.Args[0]), s)
		return
	}
	a, b := s.Args[0], s.Args[1]
	qa, qb := n.denOf(r, a), n.denOf(r, b)
	switch s.Op {
	case OAdd, OSub:
		p := n.emit(r, Stmt{Op: s.Op, Args: []V{n.times2(r, a, qb), n.times2(r, b, qa)}})
		n.is(r, res, p, s)
		n.is(r, dr, n.times2(r, qa, qb), s)
	case OMul:
		n.is(r, res, n.times2(r, a, b), s)
		n.is(r, dr, n.times2(r, qa, qb), s)
	case OQuo:
		n.nonzero = append(n.nonzero, nonzero{b, "the divisor of " + provText(&s), s.Line, res})
		p, q := n.times2(r, a, qb), n.times2(r, qa, b)
		if !PlantPairUnsigned {
			p, q = n.positive(r, p, q)
		}
		n.is(r, res, p, s)
		n.is(r, dr, q, s)
	}
}

// stored is v as t's entries are held.
func (n *numbers) stored(r *Region, v, t V) V {
	if PlantStoredAsItIs || n.isTable(v) {
		return v
	}
	return n.up(r, v, n.sc(v), n.sc(t))
}

// up appends to r the multiplication taking v's numerator from denominator
// from to its multiple to, and returns the result: v itself when they agree.
func (n *numbers) up(r *Region, v V, from, to *big.Int) V {
	if !divides(from, to) {
		n.fail("%s: a numerator at %s has no place at %s: an alignment this compiler got wrong",
			n.f.Name, from, to)
		return v
	}
	return n.times(r, v, new(big.Int).Quo(to, from))
}

// times appends the multiplication of v by the constant c: v itself for 1.
func (n *numbers) times(r *Region, v V, by *big.Int) V {
	if by.Cmp(bigOne) == 0 {
		return v
	}
	// A CONSTANT'S NUMERATOR AT ANOTHER SCALE is a constant: folded, so a guard
	// compares with it (and its thresholds read it, interval.go) rather than
	// with a product computed at run time.
	if m, ok := n.konstOf[v]; ok {
		p := new(big.Int).Mul(big.NewInt(m), by)
		if p.IsInt64() {
			return n.konst(r, p)
		}
	}
	c := n.konst(r, by)
	return n.emit(r, Stmt{Op: OMul, Args: []V{v, c}})
}

func (n *numbers) fresh() V {
	n.f.Types = append(n.f.Types, "int")
	return V(len(n.f.Types) - 1)
}

func (n *numbers) emit(r *Region, s Stmt) V {
	v := n.fresh()
	switch {
	case s.Op.IsCmp():
		n.f.Types[v] = "bool"
	case s.Op == ODiv:
		s.Mode = MExact // truncation; its divisor is a positive constant, or decided (decide)
	}
	s.Res = []V{v}
	r.Stmts = append(r.Stmts, s)
	return v
}

func (n *numbers) konst(r *Region, c *big.Int) V {
	if !c.IsInt64() {
		n.fail("%s: a numerator's factor, %s, is past the word: the grids are too far apart", n.f.Name, c)
		return n.emit(r, Stmt{Op: OConst, Lit: core.Int(0)})
	}
	v := n.emit(r, Stmt{Op: OConst, Lit: core.Int(c.Int64())})
	n.konstOf[v] = c.Int64()
	return v
}

// region rewrites r's statements in order, then aligns its terminator's values.
func (n *numbers) region(r *Region) {
	old := r.Stmts
	r.Stmts = nil
	for i := range old {
		s := old[i]
		for _, sub := range s.Sub {
			n.region(sub)
		}
		at := len(r.Stmts)
		n.stmt(r, s)
		inheritSrc(r.Stmts[at:], provenance(&s))
	}
	if r.T == TBranch {
		n.region(r.Then)
		n.region(r.Else)
	}
}

// inheritSrc gives each statement a rewrite made, and each statement of the
// regions it made, the provenance of the statement it rewrote (Of), where it
// has none of its own. PROVENANCE IS PRESERVED BY REWRITING: a statement a
// pass derives from s computes part of the same source operation, so a
// diagnostic naming it names s. Without it the exactness report named a
// scaled decimal's subtraction and division by their kinds, `sub; div`, and a
// refusal said `mul … in mul` (chapter 8's ring on JavaScript). Of and not
// Src: Src also says which name a statement lowers, and set to a rounding's
// application it made the derived division a host's (langOp), out of ℤ.
func inheritSrc(stmts []Stmt, src *core.Term) {
	if src == nil || PlantSrcNotInherited {
		return
	}
	var region func(r *Region)
	region = func(r *Region) {
		inheritSrc(r.Stmts, src)
		if r.T == TBranch {
			region(r.Then)
			region(r.Else)
		}
	}
	for i := range stmts {
		if stmts[i].Src == nil && stmts[i].Of == nil {
			stmts[i].Of = src
		}
		for _, sub := range stmts[i].Sub {
			region(sub)
		}
	}
}

// PlantSrcNotInherited leaves a rewritten statement's provenance empty: the
// report names a scaled decimal's division `div` again
// (TestTheReportNamesEveryOperation).
var PlantSrcNotInherited bool

// stmt appends to r the rewrite of s.
func (n *numbers) stmt(r *Region, s Stmt) {
	switch {
	case s.Op == ORequire && s.Claim != nil:
		n.claim(r, s)
	case len(s.Res) == 1 && n.inf[s.Res[0]] && (numberOp(&s) || s.Op == OQuo || s.Op == OThe):
		n.rational(r, s)
	case s.Op.IsCmp() && (n.inf[s.Args[0]] || n.inf[s.Args[1]]):
		// p_a/q_a < p_b/q_b is p_a·q_b < p_b·q_a, each q ≥ 1
		a, b := s.Args[0], s.Args[1]
		if !PlantPairUncrossed {
			a, b = n.times2(r, a, n.denOf(r, b)), n.times2(r, b, n.denOf(r, a))
		}
		s.Args = []V{a, b}
		r.Stmts = append(r.Stmts, s)
	case s.Op == OConst && len(s.Res) == 1 && n.isNum(s.Res[0]):
		k := n.sc(s.Res[0])
		var m *big.Int
		switch s.Lit.Kind {
		case core.KDec:
			m = new(big.Int).Mul(s.Lit.Dec.P, new(big.Int).Quo(k, s.Lit.Dec.Q))
		case core.KInt:
			m = new(big.Int).Mul(big.NewInt(s.Lit.Int), k)
		}
		if m == nil || !m.IsInt64() {
			n.fail("%s: the numeral %s on the grid %s has a numerator past the word", n.f.Name, core.ShowTerm(s.Lit), showDen(k))
			return
		}
		s.Lit = core.Int(m.Int64())
		n.konstOf[s.Res[0]] = m.Int64()
		r.Stmts = append(r.Stmts, s)
	case (s.Op == OAdd || s.Op == OSub || s.Op == ONeg) && n.isNum(s.Res[0]):
		k := n.sc(s.Res[0])
		for j, a := range s.Args {
			s.Args[j] = n.up(r, a, n.sc(a), k)
		}
		r.Stmts = append(r.Stmts, s)
	case s.Op == OMul && n.isNum(s.Res[0]):
		k := n.sc(s.Res[0])
		have := new(big.Int).Mul(n.sc(s.Args[0]), n.sc(s.Args[1]))
		if have.Cmp(k) == 0 || PlantProductByLcm {
			r.Stmts = append(r.Stmts, s)
			return
		}
		res := s.Res[0]
		prod := n.emit(r, Stmt{Op: OMul, Args: s.Args})
		c := n.konst(r, new(big.Int).Quo(k, have))
		r.Stmts = append(r.Stmts, Stmt{Op: OMul, Args: []V{prod, c}, Res: []V{res}})
	case s.Op == OQuo:
		// m_a·q·sgn(p) at sₐ·|p|, then up to the value's own denominator
		k := n.sc(s.Res[0])
		if l := n.over[s.Res[0]]; l != nil {
			// m_a·(L / b) at sₐ·L, the division exact, then up to the value's own
			in := n.in[s.Res[0]]
			if !PlantDivisorUnproven {
				n.divisors = append(n.divisors, bound{v: s.Args[1], lo: in.lo.big(), hi: in.hi.big(), d: -1,
					what: "the divisor of " + provText(&s) + " inside the set its denominator is chosen for", line: s.Line})
			}
			q := n.emit(r, Stmt{Op: ODiv, Args: []V{n.konst(r, l), s.Args[1]}})
			a := n.emit(r, Stmt{Op: OMul, Args: []V{s.Args[0], q}})
			a = n.up(r, a, new(big.Int).Mul(n.sc(s.Args[0]), l), k)
			r.Stmts = append(r.Stmts, Stmt{Op: OThe, Type: "int", Args: []V{a}, Res: s.Res, Src: s.Src})
			return
		}
		b, _ := n.divisor(s.Args[1])
		at := new(big.Int).Mul(n.sc(s.Args[0]), new(big.Int).Abs(b.Num()))
		by := new(big.Int).Mul(b.Denom(), new(big.Int).Quo(k, at))
		if b.Sign() < 0 && !PlantQuotientSign {
			by.Neg(by)
		}
		a := n.times(r, s.Args[0], by)
		r.Stmts = append(r.Stmts, Stmt{Op: OThe, Type: "int", Args: []V{a}, Res: s.Res, Src: s.Src})
	case s.Op.IsCmp() && (n.isNum(s.Args[0]) || n.isNum(s.Args[1])):
		k := lcm(n.sc(s.Args[0]), n.sc(s.Args[1]))
		for j, a := range s.Args {
			s.Args[j] = n.up(r, a, n.sc(a), k)
		}
		r.Stmts = append(r.Stmts, s)
	case s.Op == ORound:
		n.round(r, s)
	case s.Op == OThe && n.isNum(s.Res[0]):
		k := n.sc(s.Res[0])
		a := n.up(r, s.Args[0], n.sc(s.Args[0]), k)
		if _, lo, hi, ok := gridOf(s.Type); ok && lo != nil {
			n.within = append(n.within, bound{v: a, lo: lo, hi: hi, what: "the ascription to " + core.ShowSet(s.Type), d: -1, line: s.Line})
		}
		r.Stmts = append(r.Stmts, Stmt{Op: OThe, Type: "int", Args: []V{a}, Res: s.Res, Src: s.Src})
	case s.Op == OThe && n.isTable(s.Res[0]):
		s.Type = entriesAt(s.Type)
		r.Stmts = append(r.Stmts, s)
	case s.Op == ONew && NumberTable(s.Type):
		s.Type = entriesAt(s.Type)
		r.Stmts = append(r.Stmts, s)
	case s.Op == OSet && n.isTable(s.Args[0]):
		j := len(s.Args) - 1
		s.Args[j] = n.stored(r, s.Args[j], s.Res[0])
		r.Stmts = append(r.Stmts, s)
	case s.Op == OArray && n.isTable(s.Res[0]):
		for j, a := range s.Args {
			s.Args[j] = n.stored(r, a, s.Res[0])
		}
		r.Stmts = append(r.Stmts, s)
	case s.Op == OTabulate && n.isTable(s.Res[0]):
		if !PlantStoredAsItIs {
			n.alignExits(s.Sub[0], TYield, 0, n.sc(s.Res[0]))
		}
		r.Stmts = append(r.Stmts, s)
	case s.Op == OLoop:
		body := s.Sub[0]
		for j, p := range body.Params {
			if n.inf[p] {
				continue
			}
			s.Args[j] = n.up(r, s.Args[j], n.sc(s.Args[j]), n.sc(p))
			n.alignExits(body, TContinue, j, n.sc(p))
		}
		for j, v := range s.Res {
			if !n.inf[v] {
				n.alignExits(body, TBreak, j, n.sc(v))
			}
		}
		// A RATIONAL IS TWO VARIABLES: its denominator is carried after the rest
		for j, p := range body.Params[:len(body.Params):len(body.Params)] {
			if n.inf[p] {
				s.Args = append(s.Args, n.denOf(r, s.Args[j]))
				body.Params = append(body.Params, n.denOf(r, p))
				n.exitDens(body, TContinue, j)
			}
		}
		for j, v := range s.Res[:len(s.Res):len(s.Res)] {
			if n.inf[v] {
				s.Res = append(s.Res, n.denOf(r, v))
				n.exitDens(body, TBreak, j)
			}
		}
		r.Stmts = append(r.Stmts, s)
	case s.Op == OIf:
		for j, v := range s.Res {
			for _, sub := range s.Sub {
				if !n.inf[v] {
					n.alignExits(sub, TYield, j, n.sc(v))
				}
			}
		}
		for j, v := range s.Res[:len(s.Res):len(s.Res)] {
			if n.inf[v] {
				s.Res = append(s.Res, n.denOf(r, v))
				for _, sub := range s.Sub {
					n.exitDens(sub, TYield, j)
				}
			}
		}
		r.Stmts = append(r.Stmts, s)
	default:
		r.Stmts = append(r.Stmts, s)
	}
}

// round appends the integer operations realizing a rounding (numbers.md §6.1).
func (n *numbers) round(r *Region, s Stmt) {
	j, lo, hi, _ := gridOf(s.Type)
	what := "round(" + core.ShowSet(s.Type) + ", …)"
	var u, v V
	by := V(-1)
	unit := false // the divisor is 1: nothing to round
	if len(s.Args) == 1 && n.inf[s.Args[0]] || len(s.Args) == 2 && (n.inf[s.Args[0]] || n.inf[s.Args[1]]) {
		// p·j ÷ q of a rational, or p_a·q_b·j ÷ q_a·p_b of two
		a := s.Args[0]
		u, v = n.times(r, a, j), n.denOf(r, a)
		if len(s.Args) == 2 {
			b := s.Args[1]
			by = b
			n.nonzero = append(n.nonzero, nonzero{b, "the divisor of " + what, s.Line, s.Res[0]})
			u, v = n.positive(r, n.times2(r, u, n.denOf(r, b)), n.times2(r, v, b))
		}
	} else if len(s.Args) == 1 {
		x := s.Args[0]
		kx := n.sc(x)
		if divides(kx, j) {
			u, unit = n.up(r, x, kx, j), true
		} else {
			g := new(big.Int).GCD(nil, nil, kx, j)
			u, v = n.times(r, x, new(big.Int).Quo(j, g)), n.konst(r, new(big.Int).Quo(kx, g))
		}
	} else {
		a, b := s.Args[0], s.Args[1]
		by = b
		top, bot := new(big.Int).Mul(n.sc(b), j), n.sc(a)
		g := new(big.Int).GCD(nil, nil, top, bot)
		u, v = n.times(r, a, new(big.Int).Quo(top, g)), n.times(r, b, new(big.Int).Quo(bot, g))
		n.nonzero = append(n.nonzero, nonzero{b, "the divisor of " + what, s.Line, s.Res[0]})
		// A divisor of unknown sign is made positive: (u, v) ↦ (−u, −v) when v < 0.
		u, v = n.positive(r, u, v)
	}
	q := u
	d := V(-1)
	if !unit {
		q, d = n.divMode(r, u, v, s.Name), v
	}
	if s.Name == "sat" && lo != nil {
		q = n.clamp(r, q, lo, hi)
	} else if lo != nil {
		n.within = append(n.within, bound{v: q, lo: lo, hi: hi, what: what + "'s value inside its set",
			u: u, d: d, mode: s.Name, line: s.Line, by: by})
	}
	k := j
	if len(s.Res) == 1 && n.isNum(s.Res[0]) {
		k = n.sc(s.Res[0])
	}
	q = n.up(r, q, j, k)
	r.Stmts = append(r.Stmts, Stmt{Op: OThe, Type: "int", Args: []V{q}, Res: s.Res, Src: s.Src})
}

// neg is −x, the additive inverse 0 − x, as J's unary minus is: a target need
// spell no other (the book's finding 37).
func (n *numbers) neg(r *Region, x V) V {
	if m, ok := n.konstOf[x]; ok {
		return n.konst(r, new(big.Int).Neg(big.NewInt(m)))
	}
	if PlantNegationUnspelled {
		return n.emit(r, Stmt{Op: ONeg, Args: []V{x}})
	}
	zero := n.konst(r, big.NewInt(0))
	return n.emit(r, Stmt{Op: OSub, Args: []V{zero, x}})
}

// PlantNegationUnspelled writes a negation as an operation of its own, which Go
// and the LLVM layer do not spell (TestARoundedQuotientIsEveryTargets).
var PlantNegationUnspelled bool

// positive is (u, v), or (−u, −v) when v < 0, decided here for a constant v.
func (n *numbers) positive(r *Region, u, v V) (V, V) {
	if m, ok := n.konstOf[v]; ok && m != 0 {
		if m > 0 {
			return u, v
		}
		return n.neg(r, u), n.neg(r, v)
	}
	zero := n.konst(r, big.NewInt(0))
	neg := n.emit(r, Stmt{Op: OLt, Args: []V{v, zero}})
	th, el := &Region{}, &Region{}
	nu, nv := n.neg(th, u), n.neg(th, v)
	th.T, th.Args = TYield, []V{nu, nv}
	el.T, el.Args = TYield, []V{u, v}
	ru, rv := n.fresh(), n.fresh()
	r.Stmts = append(r.Stmts, Stmt{Op: OIf, Args: []V{neg}, Res: []V{ru, rv}, Sub: []*Region{th, el}})
	return ru, rv
}

// divMode is r_ℤ,μ(u ÷ v) for v > 0, from the Euclidean remainder.
func (n *numbers) divMode(r *Region, u, v V, mode string) V {
	if mode == "zero" {
		return n.emit(r, Stmt{Op: ODiv, Args: []V{u, v}})
	}
	rem := n.emit(r, Stmt{Op: OMod, Args: []V{u, v}})
	d := n.emit(r, Stmt{Op: OSub, Args: []V{u, rem}})
	f := n.emit(r, Stmt{Op: ODiv, Args: []V{d, v}}) // exact: v divides u − r
	one := n.konst(r, big.NewInt(1))
	switch mode {
	case "down":
		return f
	case "up":
		vm1 := n.emit(r, Stmt{Op: OSub, Args: []V{v, one}})
		t := n.emit(r, Stmt{Op: OAdd, Args: []V{rem, vm1}})
		c := n.emit(r, Stmt{Op: ODiv, Args: []V{t, v}}) // 1 when r > 0, else 0
		return n.emit(r, Stmt{Op: OAdd, Args: []V{f, c}})
	case "away":
		zero := n.konst(r, big.NewInt(0))
		frac := n.emit(r, Stmt{Op: OGt, Args: []V{rem, zero}})
		nonneg := n.emit(r, Stmt{Op: OGe, Args: []V{u, zero}})
		return n.choose(r, frac, func(th *Region) V {
			return n.choose(th, nonneg, func(a *Region) V { return n.emit(a, Stmt{Op: OAdd, Args: []V{f, one}}) },
				func(*Region) V { return f })
		}, func(*Region) V { return f })
	}
	// 'nearest, 'half_away and 'sat compare twice the remainder with the divisor.
	two := n.konst(r, big.NewInt(2))
	tr := n.emit(r, Stmt{Op: OMul, Args: []V{rem, two}})
	above := n.emit(r, Stmt{Op: OGt, Args: []V{tr, v}})
	tie := n.emit(r, Stmt{Op: OEq, Args: []V{tr, v}})
	return n.choose(r, above, func(th *Region) V { return n.emit(th, Stmt{Op: OAdd, Args: []V{f, one}}) },
		func(el *Region) V {
			return n.choose(el, tie, func(t *Region) V {
				if mode == "half-away" {
					zero := n.konst(t, big.NewInt(0))
					nonneg := n.emit(t, Stmt{Op: OGe, Args: []V{u, zero}})
					return n.choose(t, nonneg, func(a *Region) V { return n.emit(a, Stmt{Op: OAdd, Args: []V{f, one}}) },
						func(*Region) V { return f })
				}
				// a tie to the even neighbour: f + (f mod 2)
				two2 := n.konst(t, big.NewInt(2))
				odd := n.emit(t, Stmt{Op: OMod, Args: []V{f, two2}})
				return n.emit(t, Stmt{Op: OAdd, Args: []V{f, odd}})
			}, func(*Region) V { return f })
		})
}

// choose appends `if c { th } else { el }` with one result.
func (n *numbers) choose(r *Region, c V, th, el func(*Region) V) V {
	a, b := &Region{}, &Region{}
	ya := th(a)
	yb := el(b)
	a.T, a.Args = TYield, []V{ya}
	b.T, b.Args = TYield, []V{yb}
	res := n.fresh()
	r.Stmts = append(r.Stmts, Stmt{Op: OIf, Args: []V{c}, Res: []V{res}, Sub: []*Region{a, b}})
	return res
}

// clamp is min(max(q, lo), hi), 'sat's total rounding.
func (n *numbers) clamp(r *Region, q V, lo, hi *big.Int) V {
	l := n.konst(r, lo)
	h := n.konst(r, hi)
	below := n.emit(r, Stmt{Op: OLt, Args: []V{q, l}})
	q1 := n.choose(r, below, func(*Region) V { return l }, func(*Region) V { return q })
	above := n.emit(r, Stmt{Op: OGt, Args: []V{q1, h}})
	return n.choose(r, above, func(*Region) V { return h }, func(*Region) V { return q1 })
}

// ---------------------------------------------------------------- obligations

// decide discharges this pass's obligations on the rewritten function's
// intervals, or refuses the program saying which (ADR 0037's procedure, the
// intervals' route).
func (n *numbers) decide() error {
	// A ROUNDING IS TAKEN TO BE IN ITS SET WHILE ALL OF THEM ARE DECIDED: each owes it where it is made, of operands made before it, so the first to fail would fail of what no failure had touched (induction on the run). Without it, one
	// whose operand is what it stored in a table a turn before could not be decided. Where one is not proven the program is refused, and nothing is left of what was taken. PlantOnlyProvenSets.
	proven := map[V]string{}
	n.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OThe && len(s.Args) == 1 && !PlantOnlyProvenSets {
				for _, b := range n.within {
					if b.v == s.Args[0] && b.lo != nil && b.hi != nil {
						s.Type = "int " + b.lo.String() + " " + b.hi.String()
					}
				}
			}
		}
	})
	fs := analyse(n.tg, n.f)
	var bad []failed
	// A DIVISOR IS NOT 0 BY WHAT IS KNOWN, and not by its interval alone, which has no hole: `where b != 0` of a b in -20..20 (numbersets-2026-12-25). Asked only where the interval has 0 in it.
	never, asked := map[V]bool{}, map[V]bool{}
	apart := func(z nonzero) bool {
		x := fs[z.v].v
		if x.bot || !x.nlo && x.lo.sign() > 0 || !x.phi && x.hi.sign() < 0 {
			return true
		}
		if !asked[z.at] {
			asked[z.at], never[z.at] = true, !PlantDivisorByItsInterval && n.neverZero(z)
		}
		return never[z.at]
	}
	of := map[V]nonzero{}
	for _, z := range n.nonzero {
		of[z.v] = z
	}
	for _, b := range n.within {
		x := fs[b.v].v
		l, okl := fromBig(b.lo)
		h, okh := fromBig(b.hi)
		ok := okl && okh && x.within(l, h)
		if !ok && b.d >= 0 {
			d := fs[b.d].v
			if z, is := of[b.by]; is && b.by >= 0 && !d.nlo && d.lo.sign() == 0 && apart(z) { // and its multiple's size is 1 or more
				d.lo = ei(1)
			}
			if rl, rh, known := roundedHull(fs[b.u].v, d, b.mode); known {
				ok = rl.Cmp(b.lo) >= 0 && rh.Cmp(b.hi) <= 0
				x = rangeE(mustEnd(rl), mustEnd(rh))
			}
		}
		if !ok {
			bad = append(bad, failed{b.line, fmt.Sprintf("%s: not proven (the numerator is %s, its set's ends %s..%s)",
				b.what, show(x), b.lo, b.hi)})
			continue
		}
		proven[b.v] = "int " + b.lo.String() + " " + b.hi.String()
	}
	// WHAT IS PROVEN IS A FACT: the result's ascription carries its set's ends,
	// so the decision after reads them, as it reads a declared range.
	n.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OThe && len(s.Args) == 1 {
				if ty, ok := proven[s.Args[0]]; ok {
					s.Type = ty
				}
			}
		}
	})
	for _, z := range n.nonzero {
		if !apart(z) {
			bad = append(bad, failed{z.line, fmt.Sprintf("%s may be 0: not proven (it is %s)", z.what, show(fs[z.v].v))})
		}
	}
	if len(n.divisors) > 0 {
		// the sets a denominator was chosen for, on the function that says what
		// the roundings were proven in
		fs = analyse(n.tg, n.f)
	}
	for _, b := range n.divisors {
		l, okl := fromBig(b.lo)
		h, okh := fromBig(b.hi)
		if x := fs[b.v].v; !x.bot && !(okl && okh && x.within(l, h)) {
			bad = append(bad, failed{b.line, fmt.Sprintf("%s: not proven (it is %s, the set %s..%s)", b.what, show(x), b.lo, b.hi)})
		}
	}
	if len(bad) > 0 {
		return refusedAt(n.f, bad, " (ADR 0086, numbers.md §3)")
	}
	return nil
}

// neverZero asks the claims' prover whether z's divisor is other than 0 where the quotient stands: a question, put there as a statement and taken out again (fit.go).
func (n *numbers) neverZero(z nonzero) bool {
	var at *Region
	i := -1
	n.f.Walk(func(r *Region) {
		for k := range r.Stmts {
			if i < 0 && slices.Contains(r.Stmts[k].Res, z.at) {
				at, i = r, k
			}
		}
	})
	if i < 0 {
		return false
	}
	was := at.Stmts
	defer func() { at.Stmts = was }()
	c := &Claim{Of: "a divisor", What: "a divisor", Asked: true, Unsought: true, P: Cmp("ne", &Expr{K: EArg}, Const(0))}
	at.Stmts = slices.Insert(slices.Clone(was), i, Stmt{Op: ORequire, Claim: c, Args: []V{z.v}})
	_, open := proveWith(n.tg, n.f, &at.Stmts[i], true, nil)
	return len(open) == 0
}

// PlantDivisorByItsInterval takes a divisor for 0 where its interval has 0 in it, whatever is known of it, as before (TestADivisorKnownNotToBeZero).
var PlantDivisorByItsInterval bool

// failed is one obligation of a function not proven, and the source line it is of.
type failed struct {
	line int32
	text string
}

// refusedAt refuses f for what of it is not proven, each said once: it opens with the first's line, and one of another line says its own.
func refusedAt(f *Func, bad []failed, note string) error {
	var out []string
	seen := map[failed]bool{}
	for _, b := range bad {
		if seen[b] {
			continue
		}
		seen[b] = true
		if b.line != bad[0].line && b.line > 0 && !PlantStatementLineUnsaid {
			b.text = core.Where(b.line, f.Name) + ": " + b.text
		}
		out = append(out, b.text)
	}
	return fmt.Errorf("%s: %s%s", f.at(&Stmt{Line: bad[0].line}), strings.Join(out, "; "), note)
}

// roundedHull is [r(min u ÷ d), r(max u ÷ d)] over the box of u's and d's
// intervals, d of one sign: u ÷ d is monotone in each, so its extremes are
// corners, and r is monotone (numbers.md §3).
func roundedHull(u, d iv, mode string) (lo, hi *big.Int, ok bool) {
	if !u.finite() || !d.finite() || (d.lo.sign() <= 0 && d.hi.sign() >= 0) {
		return nil, nil, false
	}
	var qs []*big.Rat
	for _, a := range []ep{u.lo, u.hi} {
		for _, b := range []ep{d.lo, d.hi} {
			qs = append(qs, new(big.Rat).SetFrac(a.big(), b.big()))
		}
	}
	mn, mx := qs[0], qs[0]
	for _, q := range qs[1:] {
		if q.Cmp(mn) < 0 {
			mn = q
		}
		if q.Cmp(mx) > 0 {
			mx = q
		}
	}
	if mode == "sat" {
		mode = "nearest"
	}
	return roundRat(mn, mode), roundRat(mx, mode), true
}

// roundRat is r_ℤ,μ on a rational (numbers.md §3), the one procedure.
func roundRat(x *big.Rat, mode string) *big.Int { return core.RoundInt(x, mode) }

func mustEnd(x *big.Int) ep {
	e, _ := fromBig(x)
	return e
}

// realign makes each π-parameter on a number of N state its relation between
// numerators at one scale (spec §6, Theorem E). Lowering wrote `Of Rel Other`
// between the values; their numerators are at the scales kOf and kOther, so
// the relation holds of the numerators only when the scales agree. A constant
// at the lower scale is replaced by its numerator at Of's, hoisted to the
// function's entry, which dominates every arm. Any other π on a number is
// removed and its value renamed back to Of: the identity, which narrows
// nothing and is sound. Left as written, `sum < 10^10` on a sum held in cents
// said m_sum < 10¹⁰, a hundredth of the truth.
func (n *numbers) realign() {
	consts := map[V]*core.Term{}
	n.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OConst && len(s.Res) == 1 {
				consts[s.Res[0]] = s.Lit
			}
		}
	})
	var hoisted []Stmt
	var walk func(r *Region)
	walk = func(r *Region) {
		kept := r.Pis[:0]
		var drop []Pi
		for _, pi := range r.Pis {
			if pi.Len || (!n.isNum(pi.Of) && (pi.Other < 0 || !n.isNum(pi.Other))) {
				kept = append(kept, pi)
				continue
			}
			if n.inf[pi.Of] || pi.Other >= 0 && n.inf[pi.Other] {
				drop = append(drop, pi)
				continue
			}
			kOf, kOt := n.sc(pi.Of), bigOne
			if pi.Other >= 0 {
				kOt = n.sc(pi.Other)
			}
			switch {
			case kOf.Cmp(kOt) == 0:
				kept = append(kept, pi)
			case divides(kOt, kOf) && pi.Other >= 0 && consts[pi.Other] != nil && consts[pi.Other].Kind == core.KInt:
				m := new(big.Int).Mul(big.NewInt(consts[pi.Other].Int), new(big.Int).Quo(kOf, kOt))
				if !m.IsInt64() {
					drop = append(drop, pi)
					continue
				}
				c := n.fresh()
				hoisted = append(hoisted, Stmt{Op: OConst, Lit: core.Int(m.Int64()), Res: []V{c}})
				pi.Other = c
				kept = append(kept, pi)
			default:
				drop = append(drop, pi)
			}
		}
		r.Pis = kept
		for _, pi := range drop {
			renameIn(r, pi.V, pi.Of)
		}
		for i := range r.Stmts {
			for _, sub := range r.Stmts[i].Sub {
				walk(sub)
			}
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(n.f.Body)
	n.f.Body.Stmts = append(hoisted, n.f.Body.Stmts...)
}

// renameIn replaces every use of from by to in r and the regions below it.
func renameIn(r *Region, from, to V) {
	sub := func(vs []V) {
		for i, v := range vs {
			if v == from {
				vs[i] = to
			}
		}
	}
	for i := range r.Pis {
		if r.Pis[i].Of == from {
			r.Pis[i].Of = to
		}
		if r.Pis[i].Other == from {
			r.Pis[i].Other = to
		}
	}
	for i := range r.Stmts {
		sub(r.Stmts[i].Args)
		for _, s := range r.Stmts[i].Sub {
			renameIn(s, from, to)
		}
	}
	sub(r.Args)
	if r.Cond == from {
		r.Cond = to
	}
	if r.T == TBranch {
		renameIn(r.Then, from, to)
		renameIn(r.Else, from, to)
	}
}

// provText is a statement's source term in J, or "a quotient" where it has none: a function read back from its text, whose
// source terms memory alone held (viagen-2026-12-06).
func provText(s *Stmt) string {
	if t := provenance(s); t != nil {
		return core.ShowTerm(t)
	}
	return "a quotient"
}
