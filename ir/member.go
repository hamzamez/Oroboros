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
		return core.IsF64Set(p.X)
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
		if b, ok := f64Bounds(p.X); ok && a.member(p.L, args, b) {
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

// member is whether a term's value is within b: a value's, an element's of a table of the doubles', each arm's of a choice, a constant's.
func (a *dfacts) member(e *Expr, args []V, b rv) bool {
	switch e.K {
	case EArg:
		v := args[e.I]
		return (a.f.Types[v] == core.F64Name || a.d.isInt(v)) && a.get(v).within(b)
	case EAt:
		return e.L.K == EArg && core.ArrayElem(a.f.Types[args[e.L.I]]) == core.F64Name && a.get(args[e.L.I]).within(b)
	case EIte:
		return a.member(e.L, args, b) && a.member(e.R, args, b)
	case EConst, ESym:
		q, ok := numeral(e)
		if e.K == EConst {
			q, ok = new(big.Rat).SetInt(e.N), true
		}
		return ok && rv{lo: ratDown(q), hi: ratUp(q), g: formatOfRat(q)}.within(b)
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
