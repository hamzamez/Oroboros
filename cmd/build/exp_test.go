//go:build go1.27

package build

import (
	"fmt"
	"math/big"
	"strings"
	"testing"
)

// examples/num/exp.oro PRINTS e^X, EVERY DIGIT CERTAIN (golib-math-2026-12-23). Go's Float has no exponential, so what it is asked against is the same series in Go
// at four times the bits, one Float rounded to the nearest, where the program holds two rounded apart.
func TestExpPrintsCertainDigits(t *testing.T) {
	t.Parallel()
	exe := golibEncoding(t, "../../examples/num/exp.oro")
	e := func(x string, digits int) string {
		p := uint(16*digits + 4096)
		a, _ := new(big.Float).SetPrec(p).SetString(x)
		neg := a.Sign() < 0
		a.Abs(a)
		sum, term := new(big.Float).SetPrec(p).SetInt64(1), new(big.Float).SetPrec(p).SetInt64(1)
		for k := int64(1); k < 20000 && (k < 2000 || term.MantExp(nil) > -int(p)); k++ {
			term.Mul(term, a)
			term.Quo(term, new(big.Float).SetInt64(k))
			sum.Add(sum, term)
		}
		if neg {
			sum.Quo(new(big.Float).SetPrec(p).SetInt64(1), sum)
		}
		return sum.Text('f', digits) + "\n"
	}
	for _, c := range []struct {
		x      string
		digits int
	}{{"1", 50}, {"1", 1000}, {"-0.5", 20}, {"2.5", 0}, {"0", 5}, {"1000", 3}, {"-1000", 440}, {"1e-30", 95}, {"0.6931471805599453094", 30}} {
		if got := exe("", c.x, fmt.Sprint(c.digits)); got != e(c.x, c.digits) {
			t.Errorf("exp %s %d:\n%sand Go's\n%s", c.x, c.digits, got, e(c.x, c.digits))
		}
	}
	sameLines(t, exe("", "-3/7"), "exp: X is no number\nexit status 2\n")
	sameLines(t, exe("", "1001"), "exp: X is past 1000\nexit status 2\n")
	sameLines(t, exe("", "1", "-1"), "exp: DIGITS is 0 to 100000\nexit status 2\n")
}

// EVERY NAME OF math/big'S FLOAT, and those of Int and Rat declared with it, CALLED, AND ITS ANSWER GO'S.
func TestBigIsGos(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-math/big.oro")("")
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	fl := func() *big.Float { return new(big.Float) }
	n := func(b, e int64) *big.Int { return new(big.Int).Exp(big.NewInt(b), big.NewInt(e), nil) }
	str := func(b []byte, _ error) string { return string(b) }
	show := func(x *big.Float) { p(x.Text('g', -1), x.Prec(), int(x.Mode()), x.Acc()) }
	for m := big.ToNearestEven; m <= big.ToPositiveInf; m++ {
		p(m)
	}
	p(1, 2, 3, -1, 0, 1, uint32(big.MaxPrec), big.MaxExp, big.MinExp)
	for m := big.ToNearestEven; m <= big.ToPositiveInf; m++ {
		show(fl().SetPrec(10).SetMode(m).Quo(big.NewFloat(1), big.NewFloat(-3)))
	}
	a := fl().SetInt(n(3, 90))
	show(a)
	show(fl().SetInt64(-7))
	show(fl().SetUint64(1<<64 - 1))
	show(fl().SetFloat64(0.1))
	show(fl().SetRat(big.NewRat(22, 7)))
	show(fl().SetInf(true))
	show(fl().SetPrec(8).Set(a))
	show(fl().SetPrec(8).Copy(a))
	x, _ := fl().SetString("0x1.8p3")
	show(x)
	x, b, _ := fl().Parse("1010.1", 2)
	show(x)
	p(b)
	_, _, err := fl().Parse("12z", 10)
	p(err)
	x, b, _ = big.ParseFloat("0.1", 0, 20, big.ToPositiveInf)
	show(x)
	p(b)
	y := big.NewFloat(2)
	show(y.Sqrt(y))
	show(y.Mul(y, y))
	show(y.Abs(y.Sub(y, big.NewFloat(2))))
	show(y.Add(y.Neg(y), big.NewFloat(1.5)))
	p(a.Cmp(y), y.Sign(), fl().Neg(fl()).Signbit(), a.IsInf(), a.IsInt(), a.MinPrec())
	m := fl()
	p(a.MantExp(m), m.String())
	i, ia := a.Int64()
	u, ua := big.NewFloat(-2.5).Uint64()
	d, da := a.Float64()
	f, fa := a.Float32()
	p(i, int(ia), u, int(ua), d, int(da), f, int(fa))
	z, _ := big.NewFloat(-2.5).Int(nil)
	p(z)
	p("none")
	r, _ := big.NewFloat(0.375).Rat(nil)
	p(r)
	p(str(a.MarshalText()))
	w := big.NewFloat(0.5).Append([]byte{61}, 'e', 3)
	p(str(big.NewFloat(0.25).AppendText(w)))
	g, _ := y.GobEncode()
	c := fl()
	p(map[bool]string{true: "taken", false: "failed"}[c.GobDecode(g) == nil])
	show(c)
	c = fl().SetPrec(5)
	c.UnmarshalText([]byte("3.3"))
	p("taken")
	show(c)
	for _, v := range [][2]*big.Int{{big.NewInt(7), big.NewInt(2)}, {big.NewInt(-7), big.NewInt(2)}, {new(big.Int).Neg(n(3, 60)), n(2, 70)}} {
		var s []any
		for _, mode := range []big.RoundingMode{big.Trunc, big.Floor, big.Round, big.Ceil} {
			q, r := new(big.Int).Divide(v[0], v[1], new(big.Int), mode)
			s = append(s, q, r)
		}
		p(s...)
	}
	k := n(3, 60)
	p(k, -5, uint64(1<<64-1))
	kd, ka := k.Float64()
	kg, _ := k.GobEncode()
	p(kd, int(ka), k, new(big.Int).Neg(k), len(kg))
	room := k.FillBytes(make([]byte, 16))
	p(room[3], room[4], room[15])
	p(str(big.NewInt(-7).AppendText(k.Append([]byte{45}, 16))))
	q := big.NewRat(-3, 7)
	rf, re := q.Float32()
	rg, _ := q.GobEncode()
	p(float64(rf), re, q, q, len(rg))
	p(str(q.AppendText([]byte{58})))
	sameLines(t, got, o.String())
}
