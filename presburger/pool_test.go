package presburger

import (
	"fmt"
	"testing"
)

// A DECISION'S WORK IS BOUNDED BY ONE POOL: the search asks the Omega test at each leaf, and every leaf draws on the decision's
// pool, so the work is the pool's and not the leaves' count times a leaf's budget (golibcbc-2026-12-09: a closed ∀ of two
// remainders did not end, Budget² steps). Ten disjunctions under one sum make a search of many leaves, each a few steps: under a
// pool of 300 steps the decision runs out and answers Unknown. THE PLANTED FAULT: each leaf a full budget of its own, under which
// the same decision ends Sat, past the pool.
func TestADecisionsWorkIsBounded(t *testing.T) {
	var fs []*Formula
	sum := Const(-1)
	for i := 0; i < 10; i++ {
		x := Var(fmt.Sprintf("x%d", i))
		fs = append(fs, Or(Ge(x.Add(Const(-5), 1)), Ge(Const(-5).Add(x, -1))))
		sum = sum.Add(x, 1)
	}
	fs = append(fs, EqF(sum))
	f := And(fs...)
	if r := Satisfies(f); r != Sat {
		t.Fatalf("under the default pool the decision is %v; want Sat (a witness needs it to end)", r)
	}
	saved := DecisionBudget
	DecisionBudget = 300
	defer func() { DecisionBudget = saved }()
	if r := Satisfies(f); r != Unknown {
		t.Errorf("under a pool of 300 steps the decision is %v; want Unknown, its leaves' work drawn on one pool", r)
	}
	PlantLeafBudgetFresh = true
	defer func() { PlantLeafBudgetFresh = false }()
	if r := Satisfies(f); r == Unknown {
		t.Errorf("planted (a leaf's own budget): the decision is Unknown, so this test cannot see the pool")
	}
}

// A CLOSED FACTOR IS DECIDED ONCE: a sentence's verdict is a function of its text, so SatisfiesAll memoizes it (closedVerdict),
// where a closed hypothesis every claim of a program carries was decided again at each. THE PLANTED FAULT: no memo.
func TestAClosedFactorIsDecidedOnce(t *testing.T) {
	x := Var("y")
	closed := Forall("y", Or(Ge(x.Scale(-1).Add(Const(-1), 1)), Ge(x)))
	goal := Not(Ge(Var("z")))
	key := Not(And(closed)).String()
	closedMemo.Delete(key)
	if r := SatisfiesAll([]*Formula{closed, goal}); r != Sat {
		t.Fatalf("SatisfiesAll = %v; want Sat", r)
	}
	if _, ok := closedMemo.Load(key); !ok {
		t.Errorf("the closed factor's verdict is not memoized")
	}
	closedMemo.Delete(key)
	PlantClosedUnmemoized = true
	defer func() { PlantClosedUnmemoized = false }()
	SatisfiesAll([]*Formula{closed, goal})
	if _, ok := closedMemo.Load(key); ok {
		t.Errorf("planted (no memo): the verdict was memoized, so this test cannot see it")
	}
}
