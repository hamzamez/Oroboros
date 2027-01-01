package ir

import (
	"math/big"
	"math/rand"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// AN OPERATION ON A NUMBER BY A POWER OF TWO IS ROUNDED ONCE (innocuousScaled): r_G(r_F64(z)) = r_G(z) for z = a ∘ b, a and b of F32 and one of them by 2^k, or both where ∘ is × or ÷, asked in exact fractions. A random pair
// comes near no midpoint, so half of them are made to: one operand small, or the other chosen beside a midpoint. With both of a sum scaled it is false, and the draw finds that.
func TestAScaledOperandIsRoundedOnce(t *testing.T) {
	planted.Beside(t)
	g, isFloat := core.FloatGrid("float 24 -126 127")
	if !isFloat {
		t.Fatal("F32 is no format")
	}
	for _, op := range []string{"+", "-", "*", "÷"} {
		if !innocuousScaled(g, op, 1) || innocuousScaled(g, op, 2) != (op == "*" || op == "÷") {
			t.Errorf("%s: one operand scaled is %v, both %v", op, innocuousScaled(g, op, 1), innocuousScaled(g, op, 2))
		}
	}
	if half, _ := core.FloatGrid("float 53 -1022 1023"); innocuousScaled(half, "+", 1) {
		t.Error("a sum onto F64 is one rounding of two")
	}
	r := rand.New(rand.NewSource(planted.Seed(t)))
	pow := func(k int) *big.Rat {
		q := new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(max(k, -k))))
		if k < 0 {
			q.Inv(q)
		}
		return q
	}
	// a number of F32: digits full, few, or one, of a place small, middling or any
	draw := func(near int) *big.Rat {
		m := int64(1)<<23 + r.Int63n(1<<23)
		switch r.Intn(3) {
		case 0:
			m = 1
		case 1:
			m = r.Int63n(8) + 1
		}
		if r.Intn(2) == 0 {
			m = -m
		}
		e := near + r.Intn(60) - 30
		e = min(max(e, -149), 127-23)
		return new(big.Rat).Mul(new(big.Rat).SetInt64(m), pow(e))
	}
	twice := func(z *big.Rat) bool {
		return g.Round(core.GridF64.Round(z, core.RoundNearest), core.RoundNearest).Cmp(g.Round(z, core.RoundNearest)) != 0
	}
	// asked gives how many of n draws are rounded twice, of a sum with both scaled where both says so
	asked := func(n int, both bool) (wrong int) {
		for range n {
			near := []int{-149, -140, -20, 0, 60}[r.Intn(5)]
			a, b := draw(near), draw(near)
			k := r.Intn(2*mostScale+1) - mostScale
			y := new(big.Rat).Mul(b, pow(k))
			if r.Intn(2) == 0 { // y beside a midpoint of F32 less a: the digits of m − a, cut to 24
				m := g.Round(new(big.Rat).Add(a, y), core.RoundNearest)
				m.Add(m, pow(max(-150, new(big.Int).Quo(new(big.Int).Abs(m.Num()), m.Denom()).BitLen()-25)))
				if d := new(big.Rat).Sub(m, a); d.Sign() != 0 {
					if x := g.Round(new(big.Rat).Mul(d, pow(-k)), core.RoundNearest); x.Sign() != 0 && g.InRange(x) {
						y = new(big.Rat).Mul(x, pow(k))
					}
				}
			}
			if both {
				a = new(big.Rat).Mul(a, pow(r.Intn(2*mostScale+1)-mostScale))
			}
			zs := []*big.Rat{new(big.Rat).Add(a, y), new(big.Rat).Sub(a, y)}
			if !both {
				j := pow(r.Intn(2*mostScale+1) - mostScale)
				zs = append(zs, new(big.Rat).Mul(a, new(big.Rat).Mul(y, j)), new(big.Rat).Quo(a, y), new(big.Rat).Quo(new(big.Rat).Mul(a, j), y))
			}
			for _, z := range zs {
				if g.InRange(g.Round(z, core.RoundNearest)) && twice(z) {
					wrong++
					if !both {
						t.Errorf("a = %s, y = %s: %s is rounded twice", a.RatString(), y.RatString(), z.RatString())
					}
				}
			}
			if wrong > 3 {
				return
			}
		}
		return
	}
	asked(planted.Sample(20000), false)
	seen := 0
	for i := 0; i < 50 && seen == 0; i++ { // a draw of a quarter's size may have none (2027-01-01): until there is one
		seen = asked(planted.Sample(20000), true)
	}
	if seen == 0 {
		t.Error("no sum of two scaled operands was rounded twice, so the draw comes near no midpoint and the rest says nothing")
	}
	// the counterexample of the rule's comment
	if !twice(new(big.Rat).Add(pow(-150), pow(-210))) {
		t.Error("2^-150 + 2^-210 is one rounding")
	}
}
