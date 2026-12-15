package presburger

import (
	"fmt"
	"math/rand"
	"testing"
)

// Random conjunctions: what the quick decision calls unsatisfiable the Omega test does too.
func TestQuickAgreesWithOmega(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	term := func() Lin {
		l := Const(int64(r.Intn(21) - 10))
		for i := 0; i < 1+r.Intn(3); i++ {
			l = l.Add(Var(fmt.Sprintf("x%d", r.Intn(4))), int64(r.Intn(7)-3))
		}
		return l
	}
	var f func(d int) *Formula
	f = func(d int) *Formula {
		if d == 0 || r.Intn(3) == 0 {
			switch r.Intn(6) {
			case 0:
				return EqF(term())
			case 1:
				return Div(int64(2+r.Intn(3)), term())
			case 2:
				return Prop(fmt.Sprintf("p%d", r.Intn(2)))
			case 3:
				return Not(f(0))
			}
			return Ge(term())
		}
		if r.Intn(2) == 0 {
			return And(f(d-1), f(d-1))
		}
		return Or(f(d-1), f(d-1))
	}
	unsat, missed, sat, models := 0, 0, 0, 0
	var drawn [][]*Formula
	for i := 0; i < 20000; i++ {
		var fs []*Formula
		for n := 2 + r.Intn(6); n > 0; n-- {
			fs = append(fs, f(2))
		}
		drawn = append(drawn, fs)
		a, b := Quick(fs), SatisfiesAll(fs)
		switch {
		case a == Unsat && b == Sat:
			t.Fatalf("%v is satisfiable, and the quick decision refutes it", fs)
		case a == Sat && b == Unsat:
			t.Fatalf("%v has no model, and the quick decision found one", fs)
		case a == Sat:
			models++
		case a == Unsat:
			unsat++
		case b == Unsat:
			missed++
			if missed < 4 {
				t.Log("missed", fs)
			}
		default:
			sat++
		}
	}
	t.Log(unsat, "refuted,", missed, "missed,", models, "with a model found,", sat, "satisfiable or not known")
	if unsat < 1000 || models < 1000 {
		t.Fatal("the quick decision refutes, or finds models, too little to be a test of it")
	}
	// and a model said where there is none is found: Sat wherever no refutation is, its values integers or not
	PlantQuickModelLoose = true
	defer func() { PlantQuickModelLoose = false }()
	caught := 0
	for _, fs := range drawn[:4000] {
		if Quick(fs) == Sat && SatisfiesAll(fs) == Unsat {
			caught++
		}
	}
	if caught == 0 {
		t.Error("with every search that ends unrefuted called a model, no formula without one is so called: the test sees nothing")
	}
}
