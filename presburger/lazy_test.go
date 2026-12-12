package presburger

import (
	"fmt"
	"math/rand"
	"testing"
)

// A REFUTATION BY THE FACTS A COUNTEREXAMPLE BREAKS is a refutation: on random conjunctions, whatever Lazily refutes the Omega test refutes, and it refutes
// nearly all the Omega test does. A model it stops at is one of every fact.
func TestLazilyRefutesNothingTrue(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	atom := func() *Formula {
		l := Const(int64(r.Intn(9) - 4))
		for k := 0; k < 1+r.Intn(3); k++ {
			l = l.Add(Var(fmt.Sprintf("x%d", r.Intn(4))), int64(r.Intn(5)-2))
		}
		if r.Intn(4) == 0 {
			return EqF(l)
		}
		return Ge(l)
	}
	var f func(d int) *Formula
	f = func(d int) *Formula {
		if d == 0 || r.Intn(3) == 0 {
			return atom()
		}
		switch r.Intn(3) {
		case 0:
			return Not(f(d - 1))
		case 1:
			return And(f(d-1), f(d-1))
		}
		return Or(f(d-1), f(d-1))
	}
	refuted, missed := 0, 0
	for i := 0; i < 1500; i++ {
		var fs []*Formula
		for k := 0; k < 2+r.Intn(10); k++ {
			fs = append(fs, f(2))
		}
		lazy, all := NewContext().Lazily(fs, true), SatisfiesAll(fs)
		switch {
		case lazy == Unsat && all == Sat:
			t.Fatalf("refuted, and it has a model: %v", fs)
		case lazy == Unsat:
			refuted++
		case all == Unsat:
			missed++
		}
	}
	if refuted < 200 || missed > refuted/5 {
		t.Errorf("%d refuted and %d missed: the search finds too little", refuted, missed)
	}
	t.Logf("%d refuted, %d missed", refuted, missed)
}

// A CHOICE THE VALUES MEET IS NOT MADE: a hundred disjunctions that hold already are no decisions, and were a hundred.
func TestAChoiceTheValuesMeetIsNotMade(t *testing.T) {
	var fs []*Formula
	for k := 0; k < 100; k++ {
		x := Var(fmt.Sprintf("x%d", k))
		fs = append(fs, Or(Ge(x), Ge(x.Scale(-1).Add(Const(3), -1))))
	}
	a, b := Var("a"), Var("b") // and the contradiction among them: a > b, and a <= b on either side
	fs = append(fs, Ge(a.Add(b, -1).Add(Const(1), -1)), Or(Ge(b.Add(a, -1)), Ge(b.Add(a, -1).Add(Const(1), -1))))
	if NewContext().Quick(fs) != Unsat {
		t.Error("a contradiction beside a hundred choices the values meet is not found")
	}
	PlantEveryChoiceMade = true
	defer func() { PlantEveryChoiceMade = false }()
	var free []*Formula
	for k := 0; k < 300; k++ {
		x, y := Var(fmt.Sprintf("x%d", k)), Var(fmt.Sprintf("x%d", (k+1)%300))
		free = append(free, Or(Ge(x.Add(y, -1)), Ge(y.Add(x, -1))))
	}
	c := NewContext()
	c.want = true
	c.Quick(free)
	if m := c.found; m != nil {
		t.Error("with every choice made the search of three hundred ends within its budget: the witness cannot fail")
	}
	PlantEveryChoiceMade = false
	c = NewContext()
	c.want = true
	if c.Quick(free); c.found == nil {
		t.Error("no values of a hundred choices that any values meet")
	}
}
