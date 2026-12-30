package ir

import (
	"math/big"
	"slices"

	"github.com/hamzamez/oroboros/core"
)

// A MEMBERSHIP IS DECIDED WHEREVER IT STANDS IN A CLAIM (ADR 0291 item 3, the book's finding 376). Of one value it is the doubles' own obligation (doubles.go); under a tag, of every element of a table or of
// a part of a record it stands among other formulas, which are the prover's, and there the doubles' domain answers for the value at it: a fact of every value the name has, so a membership it proves is true
// whatever stands around it, under a negation too. One it does not prove is left, and the prover knows nothing of it.

// asksASet is whether a formula says of a value that it is a double of some set.
func asksASet(p *Prop) bool {
	if p == nil {
		return false
	}
	if p.K == PSet {
		_, _, _, grid := core.GridRange(p.X)
		return core.IsF64Set(p.X) || grid && !PlantDecimalOfADoubleUnasked
	}
	for _, q := range p.Subs {
		if asksASet(q) {
			return true
		}
	}
	return false
}

// membersOf is a formula with each membership the domain proves made true.
func (a *dfacts) membersOf(p *Prop, args []V) *Prop {
	switch p.K {
	case PSet:
		if b, ok := f64Bounds(p.X); ok && a.member(p.L, args, b.holds) {
			return True
		}
		if d, lo, hi, ok := core.GridRange(p.X); ok && !PlantDecimalOfADoubleUnasked && a.member(p.L, args, func(x rv) bool { return x.onGridOf(d, lo, hi) }) {
			return True
		}
	case PCmp: // and a comparison of a double that its interval settles, one way or the other
		if a.settles(p.Rel, p.L, p.R, args) {
			return True
		}
		if a.settles(negate(p.Rel), p.L, p.R, args) {
			return False
		}
	case PAnd, POr, PNot, PForall, PExists:
		q := *p
		q.Subs = nil
		for _, s := range p.Subs {
			q.Subs = append(q.Subs, a.membersOf(s, args))
		}
		return &q
	}
	return p
}

// holds is within, turned round.
func (b rv) holds(a rv) bool { return a.within(b) }

// onGridOf is whether every x of a is one of the k/d between lo and hi. A DOUBLE KNOWN TO BE m·2^q IS A DECIMAL OF k PLACES WHERE 10^k·2^q IS WHOLE: 3.25 is, of two, being thirteen quarters. A column of decimals that are all doubles is held as doubles, and the
// numbers' pass asked of it knew of none that they are decimals (comparing-2026-12-30). PlantDecimalOfADoubleUnasked, PlantDecimalByItsEnds.
func (a rv) onGridOf(d, lo, hi *big.Int) bool {
	if a.empty() {
		return true
	}
	x, y := new(big.Rat).SetFloat64(a.lo), new(big.Rat).SetFloat64(a.hi) // nil at ∞
	if x == nil || y == nil || lo == nil || hi == nil || x.Cmp(new(big.Rat).SetInt(lo)) < 0 || y.Cmp(new(big.Rat).SetInt(hi)) > 0 {
		return false
	}
	g := a.reduced()
	return PlantDecimalByItsEnds || g.known && (g.q >= 0 || int(d.TrailingZeroBits()) >= -g.q)
}

// PlantDecimalOfADoubleUnasked knows of no double that it is a decimal, as before (TestATableOfPricesIsSorted).
var PlantDecimalOfADoubleUnasked bool

// PlantDecimalByItsEnds takes any double between two for a decimal (TestATableOfPricesIsSorted).
var PlantDecimalByItsEnds bool

// member is whether a term's value is one of `in`: a value's, an element's of a table of the doubles', each arm's of a choice, a constant's.
func (a *dfacts) member(e *Expr, args []V, in func(rv) bool) bool {
	switch e.K {
	case EArg:
		v := args[e.I]
		return (a.f.Types[v] == core.F64Name || a.d.isInt(v)) && in(a.get(v))
	case EAt:
		return e.L.K == EArg && core.ArrayElem(a.f.Types[args[e.L.I]]) == core.F64Name && in(a.get(args[e.L.I]))
	case EIte:
		return a.member(e.L, args, in) && a.member(e.R, args, in)
	case EConst, ESym:
		q, ok := numeral(e)
		if e.K == EConst {
			q, ok = new(big.Rat).SetInt(e.N), true
		}
		return ok && in(rv{lo: ratDown(q), hi: ratUp(q), g: formatOfRat(q)})
	}
	return false
}

// asksOfADouble is whether a formula compares one of f's doubles.
func (a *dfacts) asksOfADouble(p *Prop, args []V) bool {
	if p == nil || PlantDoubleComparedByTheGrid {
		return false
	}
	if p.K == PCmp {
		return a.doubleAt(p.L, args) || a.doubleAt(p.R, args)
	}
	return slices.ContainsFunc(p.Subs, func(q *Prop) bool { return a.asksOfADouble(q, args) })
}

func (a *dfacts) doubleAt(e *Expr, args []V) bool {
	return e != nil && e.K == EArg && a.d.isDouble(args[e.I])
}

// settles is whether l rel r holds of every pair of values the two have, one of them a double and the other a double, an integer or a constant: the ends of the intervals say so. The prover reads a double as a point of a grid (dgrid.go), of which it knows no
// interval, so a rounded square of -8..8 was not known to be 0 or more where a claim asked it. PlantDoubleComparedByTheGrid.
func (a *dfacts) settles(rel string, l, r *Expr, args []V) bool {
	if PlantDoubleComparedByTheGrid || !a.doubleAt(l, args) && !a.doubleAt(r, args) {
		return false
	}
	x, ok1 := a.span(l, args)
	y, ok2 := a.span(r, args)
	if !ok1 || !ok2 || x.empty() || y.empty() {
		return false
	}
	switch rel {
	case "le":
		return x.hi <= y.lo
	case "lt":
		return x.hi < y.lo
	case "ge":
		return x.lo >= y.hi
	case "gt":
		return x.lo > y.hi
	}
	return false
}

func (a *dfacts) span(e *Expr, args []V) (rv, bool) {
	switch e.K {
	case EArg:
		return a.get(args[e.I]), a.doubleAt(e, args) || a.d.isInt(args[e.I])
	case EConst:
		q := new(big.Rat).SetInt(e.N)
		return rv{lo: ratDown(q), hi: ratUp(q)}, true
	case ESym:
		if q, ok := numeral(e); ok {
			return rv{lo: ratDown(q), hi: ratUp(q)}, true
		}
	}
	return rv{}, false
}

// PlantDoubleComparedByTheGrid leaves a claim's comparison of a double to the prover, as before (TestAClaimKnowsADoublesSet, TestASquareIsNoLessThanZero).
var PlantDoubleComparedByTheGrid bool
