package ir

import (
	"math"
	"math/big"
	"testing"

	"oroboros/core"
	"oroboros/emit"
)

// calls is every call's primitive in fs, in order.
func calls(fs []*Func) []string {
	var out []string
	for _, f := range fs {
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if r.Stmts[i].Op == OCall {
					out = append(out, r.Stmts[i].Name)
				}
			}
		})
	}
	return out
}

// fma is a realization of round(F64, a · b + c), which no target declares: a
// test's own, so the fused rounding can be told from two.
func withFMA(tg *emit.Target) func() {
	p := tg.Prims["go.fadd"]
	p.Name = "go.fma"
	p.Names = []string{"a", "b", "c"}
	p.Args = []string{core.F64Name, core.F64Name, core.F64Name}
	ts, err := core.ReadRaw("(= result (round \"f64\" (+ (* a b) c) \"nearest\"))")
	if err != nil || len(ts) != 1 {
		panic(err)
	}
	p.Ensures = ts[0]
	tg.SetPrim("go.fma", p)
	tg.Cache().Delete(realizationsKey{})
	return func() {
		tg.DeletePrim("go.fma")
		tg.Cache().Delete(realizationsKey{})
	}
}

// A COMPARISON WITH A CONSTANT IS EXACT (doubles.go, the Galois connection):
// for x ∈ F64 and any rational q, x rel q holds exactly when galois's
// comparison with a double does, checked on the doubles next to q, where it
// matters. Planted fault: a strict bound kept strict against ⌊q⌋, which is
// false of x = ⌊q⌋.
func TestAComparisonWithAConstantIsExact(t *testing.T) {
	check := func() []string {
		var bad []string
		qs := []*big.Rat{
			big.NewRat(1, 10), big.NewRat(3, 10), big.NewRat(-1, 10), big.NewRat(1, 3), big.NewRat(5, 1),
			new(big.Rat).SetFloat64(0.5), new(big.Rat).SetFloat64(math.MaxFloat64),
			new(big.Rat).Mul(new(big.Rat).SetFloat64(math.MaxFloat64), big.NewRat(2, 1)),
			new(big.Rat).Neg(new(big.Rat).Mul(new(big.Rat).SetFloat64(math.MaxFloat64), big.NewRat(2, 1))),
			new(big.Rat).SetFrac(big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), 1080)), // below every subnormal
		}
		for _, q := range qs {
			x0, _ := q.Float64()
			var xs []float64
			for _, x := range []float64{x0, math.Nextafter(x0, math.Inf(1)), math.Nextafter(x0, math.Inf(-1)), 0,
				math.MaxFloat64, -math.MaxFloat64, 5e-324} {
				if !math.IsInf(x, 0) {
					xs = append(xs, x)
				}
			}
			for _, rel := range []string{"lt", "le", "gt", "ge", "eq", "ne"} {
				nrel, c, k := galois(rel, q)
				for _, x := range xs {
					cmp := new(big.Rat).SetFloat64(x).Cmp(q)
					want := map[string]bool{"lt": cmp < 0, "le": cmp <= 0, "gt": cmp > 0, "ge": cmp >= 0,
						"eq": cmp == 0, "ne": cmp != 0}[rel]
					var got bool
					if k != nil {
						got = *k
					} else {
						got = map[string]bool{"lt": x < c, "le": x <= c, "gt": x > c, "ge": x >= c, "eq": x == c,
							"ne": x != c}[nrel]
					}
					if got != want {
						bad = append(bad, rel+" "+q.RatString())
					}
				}
			}
		}
		return bad
	}
	if bad := check(); len(bad) > 0 {
		t.Fatalf("a comparison with a constant is not exact: %v", bad)
	}
	plantGaloisFault = true
	defer func() { plantGaloisFault = false }()
	if bad := check(); len(bad) == 0 {
		t.Errorf("the planted fault (x < q as x < ⌊q⌋) went unseen")
	}
}
