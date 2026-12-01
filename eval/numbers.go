package eval

import (
	"math/big"

	"oroboros/core"
	"oroboros/ir"
)

// ofNumbers is a set of numbers that says more than its kind: a grid's elements in a range, the doubles in one.
func ofNumbers(ty string) bool {
	_, _, _, grid := core.GridRange(ty)
	return grid || core.IsF64Set(ty) && ty != core.F64Name
}

// inNumbers is membership in a set of numbers: of one written out, known; of any other, the numbers' pass's to decide.
func (e *ev) inNumbers(v Val, ty string) *ir.Prop {
	q := new(big.Rat)
	switch w := v.(type) {
	case lit:
		switch w.t.Kind {
		case core.KInt:
			q.SetInt64(w.t.Int)
		case core.KDec:
			q = w.t.Dec.Rat()
		default:
			return ir.False
		}
	case num:
		q.SetInt(w.n)
	case dyn:
		return &ir.Prop{K: ir.PSet, L: e.termOf(v), X: ty}
	default:
		return ir.True
	}
	in := false
	if d, lo, hi, ok := core.GridRange(ty); ok {
		n := new(big.Rat).Mul(q, new(big.Rat).SetInt(d))
		in = n.IsInt() && q.Cmp(new(big.Rat).SetInt(lo)) >= 0 && q.Cmp(new(big.Rat).SetInt(hi)) <= 0
	} else if lo, hi, ok := core.F64Range(ty); ok {
		in = core.GridF64.Contains(q) && q.Cmp(lo.Rat()) >= 0 && q.Cmp(hi.Rat()) <= 0
	}
	if in {
		return ir.True
	}
	return ir.False
}

// owesNumbers is a parameter's claim in a set of numbers.
func (e *ev) owesNumbers(v Val, ty, def, param string) {
	if def == "" || e.logic != nil || !ofNumbers(ty) {
		return
	}
	p, args, _ := e.formula(func() Val { return prop{e.inNumbers(v, ty)} })
	if p == nil {
		return
	}
	if p.K == ir.PFalse {
		e.refuse("%s's parameter %s is declared in %s, and is given %s", core.ShowName(def), core.ShowName(param), core.ShowSet(ty), kind(v))
	}
	e.require(p, args, def, e.what(p, args)+" at "+core.ShowName(param))
}
