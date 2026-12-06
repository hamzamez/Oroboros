package core

import (
	"math"
	"math/big"
	"math/rand"
	"testing"
)

// F64 = F(53, −1022, 1023) IS THE HOST'S BINARY64 (IEEE 754): the procedure's
// nearest rounding equals Go's correctly rounded conversion, its floor and
// ceiling the doubles either side, at ties, below the normal range, at the
// largest finite value, where the nearest rounding overflows, and at random
// rationals. Two implementations, one written from the cell's algebra and one
// the host's, agree.
func TestF64IsBinary64(t *testing.T) {
	g := GridF64
	half := pow2(-53)
	sub := pow2(-1074)
	m := g.Max()
	qs := []*big.Rat{
		new(big.Rat).Add(big.NewRat(1, 1), half),                                            // a tie, to 1
		new(big.Rat).Add(big.NewRat(1, 1), new(big.Rat).Mul(big.NewRat(3, 1), half)),        // a tie, to 1 + 2⁻⁵¹
		new(big.Rat).Quo(sub, big.NewRat(2, 1)),                                             // half the least subnormal: to 0
		new(big.Rat).Mul(sub, big.NewRat(3, 2)),                                             // a subnormal tie, to 2·2⁻¹⁰⁷⁴
		pow2(-1022), new(big.Rat).Sub(pow2(-1022), new(big.Rat).Quo(sub, big.NewRat(2, 1))), // the normal range's bottom
		m, new(big.Rat).Add(m, pow2(969)), new(big.Rat).Neg(new(big.Rat).Add(m, pow2(969))), // the largest, and below the overflow tie
		big.NewRat(1, 10), big.NewRat(-1, 3), big.NewRat(2, 3),
	}
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 2000; i++ {
		num := new(big.Int).Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(1+r.Intn(200))))
		den := new(big.Int).Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(1+r.Intn(200))))
		if den.Sign() == 0 {
			continue
		}
		q := new(big.Rat).SetFrac(num, den)
		if r.Intn(2) == 0 {
			q.Neg(q)
		}
		qs = append(qs, q)
	}
	for _, q := range qs {
		host, _ := q.Float64()
		got := g.Round(q, "nearest")
		if math.IsInf(host, 0) {
			if g.InRange(got) {
				t.Errorf("nearest %s: the host overflows and the procedure gives %s", q.RatString(), got.RatString())
			}
			continue
		}
		if got.Cmp(new(big.Rat).SetFloat64(host)) != 0 {
			t.Errorf("nearest %s: %s, the host %v", q.RatString(), got.RatString(), host)
		}
		lo, hi := host, host
		if new(big.Rat).SetFloat64(host).Cmp(q) > 0 {
			lo = math.Nextafter(host, math.Inf(-1))
		}
		if new(big.Rat).SetFloat64(host).Cmp(q) < 0 {
			hi = math.Nextafter(host, math.Inf(1))
		}
		if d := g.Round(q, "down"); !math.IsInf(lo, 0) && d.Cmp(new(big.Rat).SetFloat64(lo)) != 0 {
			t.Errorf("down %s: %s, the host %v", q.RatString(), d.RatString(), lo)
		}
		if u := g.Round(q, "up"); !math.IsInf(hi, 0) && u.Cmp(new(big.Rat).SetFloat64(hi)) != 0 {
			t.Errorf("up %s: %s, the host %v", q.RatString(), u.RatString(), hi)
		}
	}
	if f, _ := m.Float64(); f != math.MaxFloat64 {
		t.Errorf("F64's max is %s, not the host's", m.RatString())
	}
}
