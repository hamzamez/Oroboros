package ir

import (
	"math/big"
	"slices"

	"github.com/hamzamez/oroboros/core"
)

// A CLAIM OF NUMBERS IS A CLAIM OF THEIR NUMERATORS (ADR 0086): a comparison at the denominators' common multiple, and membership of a
// grid the numerator's range and its divisibility. What is no comparison of linear terms is not proven here.

func (n *numbers) claim(r *Region, s Stmt) {
	c := *s.Claim
	c.P = n.scaled(c.P, s.Args)
	s.Claim = &c
	r.Stmts = append(r.Stmts, s)
}

func (n *numbers) scaled(p *Prop, args []V) *Prop {
	switch p.K {
	case PCmp:
		k := big.NewInt(1)
		if !n.denoms(p.L, args, k) || !n.denoms(p.R, args, k) {
			if !n.reads(p.L, args) && !n.reads(p.R, args) { // of doubles alone: the prover's (dgrid.go)
				return p
			}
			return &Prop{K: PBool, L: &Expr{K: ESym, X: "a claim of numbers"}}
		}
		if k.Cmp(bigOne) == 0 {
			return p
		}
		return Cmp(p.Rel, n.raised(p.L, args, k), n.raised(p.R, args, k))
	case PSet:
		d, lo, hi, ok := gridOf(p.X)
		if !ok || p.L.K == EArg && !n.isNum(args[p.L.I]) && !isZ(n.f.Types[args[p.L.I]]) || p.L.K == EAt && p.L.L.K == EArg && !n.isTable(args[p.L.L.I]) && !isZ(core.ArrayElem(n.f.Types[args[p.L.L.I]])) {
			return p
		}
		k := new(big.Int).Set(d)
		if !n.denoms(p.L, args, k) {
			return p
		}
		m := n.raised(p.L, args, k) // at k, the value is an integer and the grid's elements are the multiples of k/d
		by := new(big.Int).Quo(k, d)
		ps := []*Prop{Cmp("ge", m, ConstBig(new(big.Int).Mul(lo, by))), Cmp("le", m, ConstBig(new(big.Int).Mul(hi, by)))}
		if by.Cmp(bigOne) > 0 {
			ps = append(ps, Cmp("eq", Binary(EMod, m, ConstBig(by)), Const(0)))
		}
		return All(ps...)
	case PAnd, POr, PNot, PForall, PExists:
		q := *p
		q.Subs = nil
		for _, s := range p.Subs {
			q.Subs = append(q.Subs, n.scaled(s, args))
		}
		return &q
	}
	return p
}

// denoms is whether a term is linear in numbers held over constants; k gathers their denominators.
func (n *numbers) denoms(e *Expr, args []V, k *big.Int) bool {
	switch e.K {
	case EConst, EVar, ELen:
		return true
	case EAt:
		if v, ok := n.entryIn(e, args); ok {
			k.Set(lcm(k, n.sc(v)))
			return true
		}
	case EArg:
		v := args[e.I]
		if n.inf[v] || n.f.Types[v] == core.F64Name {
			return false
		}
		if n.isNum(v) {
			k.Set(lcm(k, n.sc(v)))
		}
		return true
	case ESym:
		if q, ok := numeral(e); ok {
			k.Set(lcm(k, q.Denom()))
		}
		return true
	case EAdd, ESub:
		return n.denoms(e.L, args, k) && n.denoms(e.R, args, k)
	case EMul:
		if e.L.K == EConst {
			return n.denoms(e.R, args, k)
		}
		if e.R.K == EConst {
			return n.denoms(e.L, args, k)
		}
	}
	return !n.numeric(e, args)
}

// reads is whether a term reads a number of N.
func (n *numbers) reads(e *Expr, args []V) bool {
	if e == nil {
		return false
	}
	return e.K == EArg && (n.isNum(args[e.I]) || n.isTable(args[e.I])) || n.reads(e.L, args) || n.reads(e.R, args) || slices.ContainsFunc(e.Args, func(a *Expr) bool { return n.reads(a, args) })
}

// numeric is whether a term reads a number.
func (n *numbers) numeric(e *Expr, args []V) bool {
	if e == nil {
		return false
	}
	if e.K == EArg && (n.isNum(args[e.I]) || n.f.Types[args[e.I]] == core.F64Name || n.isTable(args[e.I]) && !PlantClaimOfEntries) {
		return true
	}
	if n.numeric(e.L, args) || n.numeric(e.R, args) {
		return true
	}
	for _, a := range e.Args {
		if n.numeric(a, args) {
			return true
		}
	}
	return false
}

// entryIn is the table of numbers that a term reads an entry of, at a place that is an integer's.
func (n *numbers) entryIn(e *Expr, args []V) (V, bool) {
	if PlantClaimOfEntries || e.L.K != EArg || !n.isTable(args[e.L.I]) || n.inf[args[e.L.I]] || n.numeric(e.R, args) || core.ArrayElem(core.ArrayElem(n.f.Types[args[e.L.I]])) != "" {
		return 0, false
	}
	return args[e.L.I], true
}

// raised is k·e, the numbers in it by their numerators.
func (n *numbers) raised(e *Expr, args []V, k *big.Int) *Expr {
	switch e.K {
	case EConst:
		return ConstBig(new(big.Int).Mul(e.N, k))
	case EAt:
		if v, ok := n.entryIn(e, args); ok {
			return Binary(EMul, ConstBig(new(big.Int).Quo(k, n.sc(v))), e)
		}
	case EArg:
		if n.isNum(args[e.I]) {
			return Binary(EMul, ConstBig(new(big.Int).Quo(k, n.sc(args[e.I]))), e)
		}
	case ESym:
		if q, ok := numeral(e); ok {
			return ConstBig(new(big.Int).Mul(q.Num(), new(big.Int).Quo(k, q.Denom())))
		}
	case EAdd, ESub:
		return Binary(e.K, n.raised(e.L, args, k), n.raised(e.R, args, k))
	case EMul:
		if e.L.K == EConst {
			return Binary(EMul, e.L, n.raised(e.R, args, k))
		}
		if e.R.K == EConst {
			return Binary(EMul, n.raised(e.L, args, k), e.R)
		}
	}
	return Binary(EMul, ConstBig(k), e)
}

// numeral is a term that is a number written out.
func numeral(e *Expr) (*big.Rat, bool) {
	if e.K != ESym || len(e.Args) > 0 {
		return nil, false
	}
	d, err := core.ParseNum(e.X)
	if err != nil {
		return nil, false
	}
	return d.Rat(), true
}
