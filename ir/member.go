package ir

import (
	"math/big"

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
