package ir

import (
	"math/rand"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A FORMULA OF FINITE RANGES IS ITS CASES (finite.go): what Closed answers is what the formula says over ℤ, asked of the run's own evaluator, which has every integer; and where a case leaves the machine
// integer it answers nothing.
func TestAFormulaOfFiniteRangesIsItsCases(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	var term func(d int, vs []string) *Expr
	var prop func(d int, vs []string) *Prop
	term = func(d int, vs []string) *Expr {
		if d == 0 || r.Intn(4) == 0 {
			if len(vs) > 0 && r.Intn(3) > 0 {
				return &Expr{K: EVar, X: vs[r.Intn(len(vs))]}
			}
			n := int64(r.Intn(9) - 4)
			if r.Intn(12) == 0 {
				n <<= 60
			}
			return Const(n)
		}
		if r.Intn(6) == 0 {
			return &Expr{K: EIte, Cond: prop(0, vs), L: term(d-1, vs), R: term(d-1, vs)}
		}
		if r.Intn(6) == 0 {
			return &Expr{K: ESym, X: []string{"&", "|", "⊕"}[r.Intn(3)], Args: []*Expr{term(d-1, vs), term(d-1, vs)}}
		}
		return Binary([]ExprKind{EAdd, ESub, EMul, EDiv, ERem, EMod}[r.Intn(6)], term(d-1, vs), term(d-1, vs))
	}
	prop = func(d int, vs []string) *Prop {
		switch k := r.Intn(6); {
		case d > 0 && k < 2:
			x := string(rune('a' + len(vs)))
			lo := int64(r.Intn(7) - 4)
			dom := All(Cmp("le", Const(lo), &Expr{K: EVar, X: x}), Cmp("lt", &Expr{K: EVar, X: x}, Const(lo+int64(r.Intn(6)))))
			return &Prop{K: []PropKind{PForall, PExists}[k], X: x, Subs: []*Prop{dom, prop(d-1, append(vs[:len(vs):len(vs)], x))}}
		case d > 0 && k == 2:
			return Neg(prop(d-1, vs))
		case d > 0 && k == 3:
			return All(prop(d-1, vs), prop(d-1, vs))
		case d > 0 && k == 4:
			return Any(prop(d-1, vs), prop(d-1, vs))
		}
		return Cmp([]string{"eq", "ne", "lt", "le", "gt", "ge"}[r.Intn(6)], term(2, vs), term(2, vs))
	}
	said, no := 0, 0
	for i := 0; i < 20000; i++ {
		p := prop(4, nil)
		got, known := Closed(p)
		if !known {
			no++
			continue
		}
		in := &interp{}
		want, ok := in.propAt(p, nil, nil)
		if !ok {
			continue
		}
		said++
		if got != want {
			t.Fatalf("%s: its cases say %v and the run %v", p.Show(nil), got, want)
		}
	}
	if said < 5000 || no < 100 {
		t.Errorf("%d formulas were compared and %d left unsaid: the search shows little", said, no)
	}
	x := &Expr{K: EVar, X: "x"}
	past := &Prop{K: PForall, X: "x", Subs: []*Prop{All(Cmp("le", Const(1), x), Cmp("le", x, Const(2))), Cmp("gt", Binary(EMul, x, Const(1<<62)), Const(9))}}
	if holds, known := Closed(past); known {
		t.Errorf("∀ x ∈ 1..2 : x * 2^62 > 9 has a case past the machine integer, and is said %v", holds)
	}
	// a remainder and its modulus, each of a machine integer, whose sum is of none (found by this search's seed 5, 2026-12-28)
	near := &Prop{K: PForall, X: "x", Subs: []*Prop{All(Cmp("le", Const(0), x), Cmp("le", x, Const(9))), Cmp("lt", Binary(EMod, Binary(EAdd, x, Const(1<<62)), Const(1<<62+10000)), Const(10))}}
	if holds, known := Closed(near); holds || !known {
		t.Errorf("x + 2^62 leaves itself of 2^62 + 10000, which is not below 10, and is said %v, %v", holds, known)
	}
	if !planted.Due(t) {
		return
	}
	PlantFiniteModWraps = true
	if holds, _ := Closed(near); !holds {
		t.Error("PlantFiniteModWraps: the law is not said true, so this test cannot see it")
	}
	PlantFiniteModWraps = false
	PlantFiniteWraps = true
	defer func() { PlantFiniteWraps = false }()
	if holds, known := Closed(&Prop{K: PForall, X: "x", Subs: []*Prop{All(Cmp("le", Const(2), x), Cmp("le", x, Const(2))), past.Subs[1]}}); !known || holds {
		t.Errorf("PlantFiniteWraps: x * 2^62 > 9 at 2 is said %v, %v: the fault is not what wraps", holds, known)
	}
}
