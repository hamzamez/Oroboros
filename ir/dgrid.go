package ir

import (
	"math/big"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/presburger"
)

// A DOUBLE IN A CLAIM IS AN INTEGER OF A FINER GRID. Every element of F64 is a multiple of 2⁻¹⁰⁷⁴, so φ(x) = x·u, u a multiple of 2¹⁰⁷⁴, is an integer, and φ is an order
// embedding of (F64, +, ≤) in (ℤ, +, ≤): a comparison of sums of doubles is one of integers, and Presburger's procedures decide it. The logic had read a double as the integer
// it stands beside, so from x < 1 it had x ≤ 0, and `f(x ∈ F64) where x < 1 { assert x <= 0; … }` was proven (doubleclaim-2026-12-24, wrong-answers.md). An integer n beside a
// double is φ(n) = n·u, and a constant with a fraction is on the grid where u takes its denominator; what is on no grid, a quotient or a product of doubles, is a proposition
// of its own text. PlantDoubleReadAsInteger.
//
// A number of N is on a grid of its own, its numerator over a constant denominator (numclaim.go), and is an integer before a claim is asked.
var gridUnit = func() *big.Int {
	u := new(big.Int).Exp(big.NewInt(10), big.NewInt(40), nil) // a numeral of forty decimals is on it too
	return u.Lsh(u, 1074)
}()

// PlantDoubleReadAsInteger reads a double in a claim as an integer, as before (TestADoubleInAClaim).
var PlantDoubleReadAsInteger bool

func onGrid(q *big.Rat) *big.Int {
	n := new(big.Rat).Mul(q, new(big.Rat).SetInt(gridUnit))
	if !n.IsInt() {
		return nil
	}
	return new(big.Int).Set(n.Num())
}

// dconst is a constant of the program at φ.
func dconst(t *core.Term) (*big.Int, bool) {
	if t == nil {
		return nil, false
	}
	switch t.Kind {
	case core.KInt:
		return onGrid(new(big.Rat).SetInt64(t.Int)), true
	case core.KDec:
		n := onGrid(t.Dec.Rat())
		return n, n != nil
	}
	return nil, false
}

// A term's sort in a comparison: an integer unless something in it says otherwise.
const (
	sortZ   = iota
	sortF64 // on the grid
	sortOff // a number of ℚ on no grid, or a host's double
)

func (x *prover) sortOfV(v V) int {
	switch x.f.Types[v] {
	case core.F64Name:
		if x.hostMade()[v] {
			return sortOff
		}
		return sortF64
	case core.NumType:
		return sortOff
	}
	return sortZ
}

func (x *prover) sortOf(e *Expr, args []V) int {
	if e == nil {
		return sortZ
	}
	switch e.K {
	case EArg:
		return x.sortOfV(args[e.I])
	case EAt:
		l, n := e.L, 1
		for l.K == EAt {
			l, n = l.L, n+1
		}
		ty := ""
		if l.K == EArg {
			if ty = x.f.Types[args[l.I]]; x.hostMade()[args[l.I]] {
				return sortOff
			}
		} else if l.K == ESym {
			ty = x.tg.Prims.At(l.X).Result
		}
		for ; n > 0; n-- {
			ty = elemOf(ty)
		}
		return sortOfType(ty)
	case ESym:
		if q, ok := numeral(e); ok {
			if onGrid(q) == nil {
				return sortOff
			}
			return sortF64
		}
		if p, ok := x.tg.Prims.Get(e.X); ok {
			if s := sortOfType(p.Result); s != sortZ {
				return sortOff // a host's double, NaN among its values
			}
		}
		return sortZ
	case EAdd, ESub, EMul, EDiv, ERem, EMod:
		a, b := x.sortOf(e.L, args), x.sortOf(e.R, args)
		switch {
		case a == sortZ && b == sortZ:
			return sortZ
		case a == sortOff || b == sortOff || e.K != EAdd && e.K != ESub && !(e.K == EMul && (a == sortZ || b == sortZ)):
			return sortOff
		}
		return sortF64
	case EIte:
		return max(x.sortOf(e.L, args), x.sortOf(e.R, args))
	}
	return sortZ
}

func sortOfType(ty string) int {
	switch ty {
	case core.F64Name:
		return sortF64
	case core.NumType:
		return sortOff
	}
	return sortZ
}

// ofReals reports a definition of the logic given a number that is no integer, or a table of them: its values are integers, and its equation may compare what it is given,
// which is read as an integer's comparison. So its equation is not used there.
func (x *prover) ofReals(e *Expr, args []V) bool {
	if PlantDoubleReadAsInteger {
		return false
	}
	for _, a := range e.Args {
		if x.sortOf(a, args) != sortZ {
			return true
		}
		if a.K == EArg {
			for ty := x.f.Types[args[a.I]]; ty != ""; ty = elemOf(ty) {
				if sortOfType(ty) != sortZ {
					return true
				}
			}
		}
	}
	return false
}

// gridded is e at φ, e of sort F64 or an integer beside one.
func (x *prover) gridded(e *Expr, args []V) *Expr {
	if x.sortOf(e, args) == sortZ {
		if e.K == EConst {
			return ConstBig(new(big.Int).Mul(e.N, gridUnit))
		}
		return Binary(EMul, ConstBig(gridUnit), e)
	}
	switch e.K {
	case ESym:
		q, _ := numeral(e)
		return ConstBig(onGrid(q))
	case EAdd, ESub:
		return Binary(e.K, x.gridded(e.L, args), x.gridded(e.R, args))
	case EMul:
		if x.sortOf(e.L, args) == sortZ {
			return Binary(EMul, e.L, x.gridded(e.R, args))
		}
		return Binary(EMul, x.gridded(e.L, args), e.R)
	case EIte:
		return &Expr{K: EIte, Cond: e.Cond, L: x.gridded(e.L, args), R: x.gridded(e.R, args)}
	}
	return e
}

// realAtom is a comparison one of whose sides is no integer, no its negation wanted: on the grid where both sides are, else a proposition by its text. A host's double has NaN,
// for which neither a < b nor b ≤ a holds, so off the grid one comparison says nothing of another.
func (x *prover) realAtom(rel string, l, r *Expr, no bool, args []V, env map[string]presburger.Lin) (*presburger.Formula, bool) {
	if PlantDoubleReadAsInteger {
		return nil, false
	}
	a, b := x.sortOf(l, args), x.sortOf(r, args)
	if a == sortZ && b == sortZ {
		return nil, false
	}
	if a == sortOff || b == sortOff {
		switch rel {
		case "gt":
			rel, l, r = "lt", r, l
		case "ge":
			rel, l, r = "le", r, l
		case "ne":
			rel, no = "eq", !no
		}
		f := presburger.Prop("ℚ" + rel + "(" + x.exprName(l, args, env) + "," + x.exprName(r, args, env) + ")")
		if no {
			f = presburger.Not(f)
		}
		return f, true
	}
	if no {
		rel = relNot(rel)
	}
	return x.linear(rel, x.gridded(l, args), x.gridded(r, args), args, env), true
}

// onLine is a value as a linear term beside a double: φ of it.
func (x *prover) onLine(v V) presburger.Lin {
	if x.f.Types[v] == core.F64Name {
		return x.lin(v)
	}
	return x.lin(v).Times(presburger.ZBig(gridUnit))
}

// bothReal says a comparison of the program's is of two values on the grid.
func (x *prover) bothReal(a, b V) bool {
	s, t := x.sortOfV(a), x.sortOfV(b)
	return !PlantDoubleReadAsInteger && s != sortOff && t != sortOff && s+t > 0 && (isZ(x.f.Types[a]) || s == sortF64) && (isZ(x.f.Types[b]) || t == sortF64)
}

// hostMade are the doubles a host computed, and the tables that hold one: IEEE's, NaN and ±∞ among their values.
func (x *prover) hostMade() map[V]bool {
	if x.ieee == nil {
		made := map[string]bool{}
		for _, r := range realizationsOf(x.tg) {
			made[r.prim] = true
		}
		x.ieee = hostDoublesOf(x.f, func(s *Stmt, _ V) bool { return s.Op == OCall && made[s.Name] })
	}
	return x.ieee
}

// ofReal reports a term one of whose variables is a double.
func (x *prover) ofReal(l presburger.Lin) bool {
	for _, xc := range l.Terms() {
		if p := x.vars[xc.X]; p != nil && int(p.v) >= 0 && int(p.v) < len(x.f.Types) && x.f.Types[p.v] == core.F64Name {
			return !PlantDoubleReadAsInteger
		}
	}
	return false
}

// offGrid is a fact of doubles divided by the grid's unit, and whether its inequality is strict; ok is false where a constant is left with a fraction.
func offGrid(f *presburger.Formula) (g *presburger.Formula, strict, ok bool) {
	over := func(n *big.Int) (*big.Int, bool) {
		q, r := new(big.Int).QuoRem(n, gridUnit, new(big.Int))
		return q, r.Sign() == 0
	}
	l := presburger.Const(0)
	for _, xc := range f.T.Terms() {
		c := xc.C.Big()
		if q, ok := over(c); ok { // an integer beside a double
			c = q
		}
		l = l.Plus(presburger.Var(xc.X), presburger.ZBig(c))
	}
	k := presburger.KOf(f.T)
	q, ok := over(k)
	if !ok && f.Kind == presburger.FGe {
		q, ok = over(new(big.Int).Add(k, big.NewInt(1)))
		strict = true
	}
	return &presburger.Formula{Kind: f.Kind, T: l.Plus(presburger.ConstBig(q), presburger.ZOf(1))}, strict, ok
}
