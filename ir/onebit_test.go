package ir

import (
	"math/big"
	"math/rand"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A LAW OF BITS IS A LAW OF ONE BIT (onebit.go): what is said of random ∀ of `&`, `|`, `⊕` and mod 2ᵏ is what every value says. Its constants are below 16, so the values −32..31 have every place there is and
// a sign, and a variable of no end is tried at those.
func TestALawOfBitsIsOfOneBit(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	ops := []string{"&", "|", "⊕"}
	var term func(d int, vs []string) *Expr
	term = func(d int, vs []string) *Expr {
		switch k := r.Intn(8); {
		case d == 0 && k < 6 || k == 0:
			return &Expr{K: EVar, X: vs[r.Intn(len(vs))]}
		case d == 0:
			return Const([]int64{0, -1, 1, 15, int64(r.Intn(32) - 16)}[r.Intn(5)])
		case k == 1:
			return Binary(EMod, term(d-1, vs), Const(1<<r.Intn(5)))
		}
		return &Expr{K: ESym, X: ops[r.Intn(3)], Args: []*Expr{term(d-1, vs), term(d-1, vs)}}
	}
	type draw struct{ said, tried *Prop }
	next := func() draw {
		n := 1 + r.Intn(3)
		vs := []string{"a", "b", "c"}[:n]
		a, b := term(2, vs), term(2, vs)
		if r.Intn(3) == 0 { // the same, turned about: a law that holds
			a = &Expr{K: ESym, X: ops[r.Intn(3)], Args: []*Expr{a, b}}
			b = &Expr{K: ESym, X: a.X, Args: []*Expr{a.Args[1], a.Args[0]}}
		}
		body := Cmp("eq", a, b)
		if r.Intn(3) == 0 {
			body = Cmp([]string{"le", "lt", "ge", "gt"}[r.Intn(4)], a, Const(int64(r.Intn(40)-20)))
		}
		if r.Intn(4) == 0 {
			body = All(body, Cmp("eq", term(1, vs), term(1, vs)))
		}
		said, tried := body, body
		for _, v := range vs {
			x := &Expr{K: EVar, X: v}
			lo, hi, noLo, noHi := int64(0), int64(1)<<r.Intn(4)-1, false, false
			switch r.Intn(6) {
			case 0:
				lo = -hi - 1
			case 1:
				lo = int64(r.Intn(9) - 6)
				hi = lo + int64(r.Intn(8)) - 1 // empty, once in eight
			case 2:
				hi, noHi = 31, true
			case 3:
				lo, hi, noLo, noHi = -32, 31, true, true
			}
			var ends []*Prop
			if !noLo {
				ends = append(ends, Cmp("le", Const(lo), x))
			}
			if !noHi {
				ends = append(ends, Cmp("le", x, Const(hi)))
			}
			said = &Prop{K: PForall, X: v, Subs: []*Prop{All(ends...), said}}
			tried = &Prop{K: PForall, X: v, Subs: []*Prop{All(Cmp("le", Const(lo), x), Cmp("le", x, Const(hi))), tried}}
		}
		return draw{said, tried}
	}
	search := func(n int) (wrong string, yes, no, unsaid int) {
		for i := 0; i < n; i++ {
			p := next()
			got, known := OfOneBit(p.said)
			if !known {
				unsaid++
				continue
			}
			want, ok := (&interp{}).propAt(p.tried, nil, nil)
			if !ok {
				t.Fatalf("%s: the run does not say", p.tried.Show(nil))
			}
			if got != want {
				return p.said.Show(nil), yes, no, unsaid
			}
			if got {
				yes++
			} else {
				no++
			}
		}
		return "", yes, no, unsaid
	}
	if wrong, yes, no, unsaid := search(3000); wrong != "" {
		t.Fatalf("%s: one bit does not say what the values say", wrong)
	} else if yes < 600 || no < 600 || unsaid < 50 {
		t.Errorf("%d held, %d did not, %d were left unsaid: the search shows little", yes, no, unsaid)
	}
	// numbers no machine holds
	a, b := &Expr{K: EVar, X: "a"}, &Expr{K: EVar, X: "b"}
	wide := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 200), big.NewInt(1))
	or := &Expr{K: ESym, X: "|", Args: []*Expr{a, b}}
	of := func(top *big.Int, body *Prop) *Prop {
		for _, x := range []*Expr{b, a} {
			body = &Prop{K: PForall, X: x.X, Subs: []*Prop{All(Cmp("le", Const(0), x), Cmp("le", x, &Expr{K: EConst, N: top})), body}}
		}
		return body
	}
	end := &Expr{K: EConst, N: wide}
	if holds, known := OfOneBit(of(wide, Cmp("le", or, end))); !holds || !known {
		t.Errorf("a | b of numbers below 2^200 is below 2^200, and is said %v, %v", holds, known)
	}
	if holds, known := OfOneBit(of(new(big.Int).Lsh(big.NewInt(1), 200), Cmp("le", or, end))); holds {
		t.Errorf("a | b of numbers up to 2^200 may be 2^200, and is said %v, %v", holds, known)
	}
	if !planted.Due(t) {
		return
	}
	PlantOneBitNoSign = true
	wrong, _, _, _ := search(20000)
	PlantOneBitNoSign = false
	if wrong == "" {
		t.Error("PlantOneBitNoSign: no draw is of a sign, so this test cannot see it")
	}
	PlantOneBitAnyRange = true
	wrong, _, _, _ = search(20000)
	PlantOneBitAnyRange = false
	if wrong == "" {
		t.Error("PlantOneBitAnyRange: no draw is of a range that is no cube, so this test cannot see it")
	}
	PlantOneBitEndless = true
	wrong, _, _, _ = search(20000)
	PlantOneBitEndless = false
	if wrong == "" {
		t.Error("PlantOneBitEndless: no draw is of a number with no end, so this test cannot see it")
	}
}
