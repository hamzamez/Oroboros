package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/presburger"
)

// A NAME HAS AN INSTANCE WHERE IT IS SHOWN TO (ir/content.go, fixed): what a rule's element is at an index is its term there, and a name the prover knows nothing of was taken for one value at every index. Two false claims were of kinds no one had thought of (rules-2026-12-13); the next kind has no instance.
func TestANameOfNoPlaceHasNoInstance(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Read(`(ir 1 (target go) (stage A) (ops const add tabulate yield)
  (func g (params (%0 (int 0 9))) (results (array int))
    (region
      (val (%1 (array int)) (tabulate %0 (region (params (%2 int)) (val (%3 int) (add %2 %0)) (yield %3))))
      (yield %1))))`)
	if err != nil {
		t.Fatal(err)
	}
	x := newProver(tg, p.Funcs[0])
	body := p.Funcs[0].Body.Stmts[0].Sub[0]
	at := presburger.Const(4)
	if l, ok := x.instance(x.lin(3), body, at); !ok || l.String() != x.lin(0).Add(at, 1).String() {
		t.Errorf("i + n at 4: %v, %v", l, ok)
	}
	unknown, given := x.variable("from nowhere", nil, nil), presburger.Var(x.newVar(nil))
	if l, ok := x.instance(unknown.Add(x.lin(2), 1), body, at); ok {
		t.Errorf("a name of which nothing is known has the instance %v", l)
	}
	if _, ok := x.instance(given, body, at); !ok {
		t.Error("a name the question gives to any value is one value")
	}
	PlantUnknownIsConstant = true
	_, ok := x.instance(unknown, body, at)
	PlantUnknownIsConstant = false
	if !ok {
		t.Error("with an unknown name taken for a constant, it has one")
	}
}
