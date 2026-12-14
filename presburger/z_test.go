package presburger

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"testing"
)

// Z's operations are ℤ's, at the ends of a word as anywhere.
func TestZIsTheIntegers(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	ends := []int64{0, 1, -1, 2, -3, math.MaxInt64, math.MinInt64, math.MaxInt64 - 1, math.MinInt64 + 1, 1 << 62, -(1 << 62), 1 << 32, 3037000500}
	pick := func() *big.Int {
		b := big.NewInt(ends[r.Intn(len(ends))])
		if r.Intn(3) == 0 {
			b.Mul(b, big.NewInt(ends[r.Intn(len(ends))]))
		}
		return b.Add(b, big.NewInt(int64(r.Intn(5)-2)))
	}
	same := func(what string, got Z, want *big.Int) {
		t.Helper()
		if got.Big().Cmp(want) != 0 || got.b != nil && got.b.IsInt64() && got.b.Int64() != math.MinInt64 {
			t.Fatalf("%s: %v, want %v", what, got, want)
		}
	}
	for i := 0; i < 200000; i++ {
		x, y := pick(), pick()
		a, b := ZBig(x), ZBig(y)
		same(fmt.Sprint(x, "+", y), a.Add(b), new(big.Int).Add(x, y))
		same(fmt.Sprint(x, "-", y), a.Sub(b), new(big.Int).Sub(x, y))
		same(fmt.Sprint(x, "*", y), a.Mul(b), new(big.Int).Mul(x, y))
		same("gcd", gcdZ(a, b), new(big.Int).GCD(nil, nil, new(big.Int).Abs(x), new(big.Int).Abs(y)))
		if a.Cmp(b) != x.Cmp(y) || a.Sign() != x.Sign() {
			t.Fatalf("%v against %v", x, y)
		}
		if y.Sign() > 0 {
			same("floor", a.floorBy(b), new(big.Int).Div(x, y))
		}
		p, q := ofBig(big.NewRat(1, 3)).mul(ratOf(a)), ratOf(b)
		want := new(big.Rat).Add(new(big.Rat).SetFrac(x, big.NewInt(3)), new(big.Rat).SetInt(y))
		if s := p.add(q); s.big().Cmp(want) != 0 || s.floor().Big().Cmp(new(big.Int).Div(want.Num(), want.Denom())) != 0 || p.less(q) != (p.big().Cmp(q.big()) < 0) {
			t.Fatalf("%v/3 + %v: %v", x, y, s.big())
		}
	}
}

// THE LAW: x = x' + M·y is a bijection of ℤⁿ, so a system is solvable exactly where what it becomes is, whatever M. Its coefficients pass every word, and the small system's answer is known by search.
func TestABijectionKeepsTheAnswer(t *testing.T) {
	r := rand.New(rand.NewSource(5))
	names := []string{"a", "b", "c"}
	n, unsat, known := 1500, 0, 0
	for i := 0; i < n; i++ {
		var cs []Constraint
		for _, x := range names {
			cs = append(cs, ge(3, map[string]int64{x: 1}), ge(3, map[string]int64{x: -1}))
		}
		for k := 0; k < 2+r.Intn(3); k++ {
			coef := map[string]int64{}
			for _, x := range names {
				if a := int64(r.Intn(9) - 4); a != 0 {
					coef[x] = a
				}
			}
			cs = append(cs, Constraint{Coef: zs(coef), K: big.NewInt(int64(r.Intn(31) - 15)), Eq: r.Intn(4) == 0})
		}
		want := brute(cs, names, 3)
		m := ZBig(new(big.Int).Lsh(big.NewInt(int64(1+r.Intn(5))), uint(60+r.Intn(20))))
		var fs []*Formula
		for k, c := range cs {
			l := Lin{Coef: c.Coef, K: c.K}
			for _, xy := range [][2]string{{"a", "b"}, {"b", "c"}} {
				if a := l.Coef[xy[0]]; !a.Zero() {
					l = l.Plus(Var(xy[1]), a.Mul(m))
				}
			}
			cs[k] = Constraint{Coef: l.Coef, K: l.K, Eq: c.Eq}
			if c.Eq {
				fs = append(fs, EqF(l))
			} else {
				fs = append(fs, Ge(l))
			}
		}
		got := Satisfiable(cs)
		if got != Unknown {
			known++
			if (got == Sat) != want {
				t.Fatalf("system %d: %v, and the small one is solvable: %v\n%v", i, got, want, cs)
			}
		}
		if Quick(fs) == Unsat {
			unsat++
			if want {
				t.Fatalf("system %d is solvable, and the quick decision refutes it\n%v", i, cs)
			}
		}
	}
	t.Logf("%d of %d answered, %d refuted by the quick decision", known, n, unsat)
	if known < n || unsat < 300 {
		t.Errorf("%d of %d answered, %d refuted by the quick decision", known, n, unsat)
	}
}

// A COEFFICIENT IS AN INTEGER (z.go): a digit of a long division. 0 ≤ r < k and 0 ≤ d < 2⁶⁴ give r·2⁶⁴ + d < k·2⁶⁴, which is that the quotient's digit is one. With a coefficient a word it is not known.
func TestACoefficientIsAnInteger(t *testing.T) {
	b := new(big.Int).Lsh(big.NewInt(1), 64)
	r, k, d := Var("r"), Var("k"), Var("d")
	ask := func() (Result, Result) {
		hyps := []*Formula{Ge(r), Ge(k.Add(r, -1).Add(Const(1), -1)), Ge(d), Ge(ConstBig(b).Add(Const(1), -1).Add(d, -1))}
		goal := Ge(Lin{}.Plus(k, ZBig(b)).Plus(r, ZBig(b).Neg()).Add(d, -1).Add(Const(1), -1))
		return Valid(hyps, goal), Quick(append(hyps, Not(goal)))
	}
	if v, q := ask(); v != Unsat || q != Unsat {
		t.Errorf("%v by the Omega test and %v by the quick decision, want it proven by both", v, q)
	}
	PlantCoefficientWord = true
	defer func() { PlantCoefficientWord = false }()
	defer func() {
		if e := recover(); e != nil && !Overflowed(e) {
			panic(e)
		}
	}()
	if v, q := ask(); v == Unsat || q == Unsat {
		t.Errorf("%v and %v with a coefficient a word: want neither proven", v, q)
	}
}

// A COEFFICIENT PAST THE END IS UNKNOWN, and an overflow as any: what builds a term outside a question knows it by Overflowed, as it knew a word's.
func TestACoefficientPastTheEndIsUnknown(t *testing.T) {
	l := Var("x")
	var caught any
	func() {
		defer func() { caught = recover() }()
		for i := 0; i < 20; i++ {
			l = l.Times(ZBig(new(big.Int).Lsh(big.NewInt(1), 400)))
		}
	}()
	if caught == nil || !Overflowed(caught) {
		t.Errorf("2^8000·x: got %v, want an overflow", caught)
	}
}
