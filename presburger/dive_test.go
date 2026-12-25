package presburger

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A MODEL IS DIVED FOR (the raylib session's wall 8, 2026-12-25). Quotients of quotients, xᵢ₊₁ = ⌊(aᵢ·xᵢ + bᵢ) / mᵢ⌋, have a model for any x₀, and the simplex's first point is whole in none of them: eight
// branches settle few, and what they leave goes to the Omega test, whose work on a system with a model is its worst. A model found is one: the Omega test is asked of each small system too.
func TestAModelIsDivedFor(t *testing.T) {
	r := rand.New(rand.NewSource(4))
	chain := func(n int) []*Formula {
		var fs []*Formula
		x := Var("x0")
		fs = append(fs, Ge(x.Add(Const(1), -1)), Ge(Const(1000).Add(x, -1)))
		for i := 1; i <= n; i++ {
			q, m := Var(fmt.Sprintf("x%d", i)), int64(5+r.Intn(90))
			rest := Const(int64(1+r.Intn(50))).Add(x, int64(3+r.Intn(40))).Add(q, -m) // a·x + b − m·q, in 0 .. m − 1
			fs = append(fs, Ge(rest), Ge(Const(m-1).Add(rest, -1)))
			x = q
		}
		return fs
	}
	var drawn [][]*Formula
	for i := 0; i < 200; i++ {
		drawn = append(drawn, chain(4+r.Intn(12)))
	}
	found := func() (n int) {
		for _, fs := range drawn {
			switch Quick(fs) {
			case Sat:
				n++
			case Unsat:
				t.Fatalf("%v has a model, and is refuted", fs)
			}
		}
		return n
	}
	with := found()
	if with < 180 {
		t.Errorf("of %d systems with a model, %d are found one", len(drawn), with)
	}
	for i := 0; i < 300; i++ { // and one that may have none: what is found is there
		fs := chain(1 + r.Intn(2))
		fs = append(fs, Ge(Var("x1").Add(Const(int64(r.Intn(900))), -1)), Ge(Const(int64(r.Intn(900))).Add(Var("x1"), -1)))
		if a, b := Quick(fs), SatisfiesAll(fs); a == Sat && b == Unsat || a == Unsat && b == Sat {
			t.Fatalf("%v: the quick decision says %v, the Omega test %v", fs, a, b)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantNoDive = true
	defer func() { PlantNoDive = false }()
	without := found()
	t.Logf("of %d systems with a model, %d are found one, and %d without the dive", len(drawn), with, without)
	if without > with/2 {
		t.Errorf("of %d systems with a model, %d are found one, and %d without the dive", len(drawn), with, without)
	}
}
