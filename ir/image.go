package ir

import (
	"math/big"
	"slices"
)

// A CLAIM OF WHAT A FEW SMALL SETS GIVE IS DECIDED BY GIVING IT EACH OF THEIR ELEMENTS (f64text-2026-12-23). Where a value is a term over values v₁ … vₙ with finite sets S₁ … Sₙ, a claim φ of it holds
// if it holds at every point of S₁ × … × Sₙ: the image of a finite set is computed, not approximated. It is complete for the sets given, whatever the term's operations, where the Omega test's
// cost grows with the coefficients under a floor: `q + ⌊−⌊q·1262611 / 2²²⌋·1741647 / 2¹⁹⌋ + 1` is from 1 to 4 for each of 2,046 q, by how the floors fall, and it did not end on it.
// The interpreter of the language's own operations gives each value (run.go). What is known beside the sets is not used, so a point at which φ fails says nothing, and the prover is asked.

// imagePoints is how many points are given at most.
const imagePoints = 1 << 13

// PlantImageOfHalf gives half the points alone, which is no proof: `⌊⌊77q / 128⌋ / 5⌋ ≤ 10` is false from q = 92 on (TestAFloorsClaimIsItsImage).
var PlantImageOfHalf bool

// byImage is whether p holds at every point of the sets its values are computed from, and whether it fails at one of f's own parameters' sets.
func (x *prover) byImage(p *Prop, args []V) (holds, fails bool) {
	if p.K != PCmp {
		return false, false
	}
	var vs []V
	if !closedTerm(p.L, args, &vs) || !closedTerm(p.R, args, &vs) {
		return false, false
	}
	var chain []*Stmt // what is computed, each after what it is of
	var from []V
	seen, floors := map[V]bool{}, 0
	var walk func(v V) bool
	walk = func(v V) bool {
		if seen[v] {
			return true
		}
		seen[v] = true
		if len(seen) > 60 || !isZ(x.f.Types[v]) {
			return false
		}
		s := x.def[v]
		if s != nil && len(s.Res) == 1 {
			switch s.Op {
			case ODiv, ORem, OMod, OShr:
				floors++
				fallthrough
			case OConst, OAdd, OSub, OMul, ONeg, OAnd, OOr, OXor, ONot, OShl, OThe: // `the` is the identity, on a set it was proven in
				for _, a := range s.Args {
					if !walk(a) {
						return false
					}
				}
				chain = append(chain, s)
				return true
			}
		}
		from = append(from, v)
		return true
	}
	for _, v := range vs {
		if !walk(v) {
			return false, false
		}
	}
	if floors < 2 || len(from) == 0 { // one floor is a line's, which the simplex and the Omega test decide
		return false, false
	}
	lo, n, points := make([]*big.Int, len(from)), make([]int64, len(from)), int64(1)
	for i, v := range from {
		f := x.fact(v).v
		if f.bot || f.nlo || f.phi {
			return false, false
		}
		lo[i] = f.lo.big()
		w := new(big.Int).Sub(f.hi.big(), lo[i])
		if !w.IsInt64() || w.Int64() >= imagePoints {
			return false, false
		}
		n[i] = w.Int64() + 1
		if points *= n[i]; points > imagePoints {
			return false, false
		}
	}
	if PlantImageOfHalf {
		points /= 2
	}
	in := &interp{f: x.f, env: make([]cval, x.f.NV()), quiet: true, budget: 1}
	ok, ran := true, true
	func() {
		defer func() {
			if r := recover(); r != nil { // a point where an operation has no value
				ok, ran = false, false
			}
		}()
		for k := int64(0); k < points && ok; k++ {
			at := k
			for i, v := range from {
				in.env[v] = cval{i: new(big.Int).Add(lo[i], big.NewInt(at%n[i]))}
				at /= n[i]
			}
			for _, s := range chain {
				in.stmt(s)
			}
			ok = holdsAs(p.Rel, valueAt(p.L, args, in.env).Cmp(valueAt(p.R, args, in.env)))
		}
	}()
	if ok || !ran {
		return ok, false
	}
	for _, v := range from {
		if !slices.Contains(x.f.Params, v) {
			return false, false
		}
	}
	return false, true
}

// onlySets is whether nothing is known on the way but the parameters' sets: no guard, and nothing required or promised before.
func (x *prover) onlySets(way []step) bool {
	if len(way) != 1 || len(way[0].r.Pis) > 0 {
		return false
	}
	for i := range way[0].r.Stmts[:way[0].at] {
		if s := &way[0].r.Stmts[i]; s.Op == ORequire || s.Op == OAssume || s.Op == OCall {
			return false
		}
	}
	return true
}

// closedTerm is whether e is arithmetic over the claim's operands, which it gathers.
func closedTerm(e *Expr, args []V, vs *[]V) bool {
	switch e.K {
	case EConst:
		return true
	case EArg:
		if !slices.Contains(*vs, args[e.I]) {
			*vs = append(*vs, args[e.I])
		}
		return true
	case EAdd, ESub, EMul:
		return closedTerm(e.L, args, vs) && closedTerm(e.R, args, vs)
	}
	return false
}

func valueAt(e *Expr, args []V, env []cval) *big.Int {
	switch e.K {
	case EConst:
		return e.N
	case EArg:
		return env[args[e.I]].i
	}
	l, r := valueAt(e.L, args, env), valueAt(e.R, args, env)
	switch e.K {
	case EAdd:
		return new(big.Int).Add(l, r)
	case ESub:
		return new(big.Int).Sub(l, r)
	}
	return new(big.Int).Mul(l, r)
}

func holdsAs(rel string, c int) bool {
	switch rel {
	case "eq":
		return c == 0
	case "ne":
		return c != 0
	case "lt":
		return c < 0
	case "le":
		return c <= 0
	case "gt":
		return c > 0
	case "ge":
		return c >= 0
	}
	return false
}
