package emit

import (
	"math"
	"math/big"
	"math/rand"
	"testing"
)

// A FACT IS COMBINED EXACTLY. Facts true at a point, their constants near int64's ends and some with no variable: a goal the decision proves of
// them is true at the point. A sum that left int64 was read as its residue, and `k <= 2^63 - 1` beside `-32 <= 0` proved `k <= 4`.
func TestAFactIsCombinedExactly(t *testing.T) {
	wrong := func(rounds int) int {
		rng := rand.New(rand.NewSource(3))
		big64 := func() int64 {
			switch rng.Intn(4) {
			case 0:
				return math.MaxInt64 - int64(rng.Intn(40))
			case 1:
				return math.MinInt64 + int64(rng.Intn(40))
			case 2:
				return int64(rng.Intn(80) - 40)
			}
			return rng.Int63() - rng.Int63()
		}
		vars := []string{"x", "y"}
		eval := func(r *linear, pt map[string]int64) *big.Int {
			s := big.NewInt(r.konst)
			for v, c := range r.coef {
				s.Add(s, new(big.Int).Mul(big.NewInt(c), big.NewInt(pt[v])))
			}
			return s
		}
		row := func(pt map[string]int64) *linear {
			r := constant(big64())
			for _, v := range vars {
				if c := int64(rng.Intn(5) - 2); c != 0 && rng.Intn(3) > 0 {
					r.coef[v] = c
				}
			}
			return r
		}
		n := 0
		for i := 0; i < rounds; i++ {
			pt := map[string]int64{"x": big64(), "y": big64()}
			f := newFacts()
			for tries := 0; tries < 12 && len(f.le) < 5; tries++ {
				if r := row(pt); eval(r, pt).Sign() <= 0 {
					f.le = append(f.le, r)
				}
			}
			g := row(pt)
			if f.entailsFM(g) && eval(g, pt).Sign() > 0 {
				n++
			}
		}
		return n
	}
	if n := wrong(20000); n > 0 {
		t.Errorf("%d goals proven are false at a point every fact is true at", n)
	}
	PlantCombinationWraps = true
	n := wrong(20000)
	PlantCombinationWraps = false
	if n == 0 {
		t.Error("with the sums wrapped nothing false is proven: the test cannot fail")
	}
	t.Logf("with the sums wrapped %d false goals are proven", n)
}
