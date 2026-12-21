package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A WRITE IN A BRANCH'S ARM IS SEEN (p8-2026-11-15): what hosts store into a buffer is gathered over the region tree,
// terminators included, so a buffer an impure call fills inside a `branch` arm is no longer its zero fill. Found where
// windows' repair writes through a kept `put` in every arm of its automaton. The buffer is the evaluator's, `new` and its
// freeze (the IR's `build` scope, written by no compile, deleted). THE PLANTED FAULT walks statements' regions only: the
// elements are then [0, 0].
func TestABranchArmsWriteIsSeen(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/windows")
	if err != nil {
		t.Fatal(err)
	}
	tg.SetPrim("test.fill", emit.Prim{Name: "test.fill", Args: []string{"buffer int 0 255"}, Result: "int", Kind: "expr"})
	defer tg.DeletePrim("test.fill")
	p, err := Read(`(ir 1
  (target windows)
  (stage A)
  (ops const call new freeze branch yield)
  (func g (params (%0 bool)) (results (array int))
    (region
      (val (%1 int) (const 4))
      (val (%2 (buffer int)) (new %1))
      (branch %0
        (region
          (val (%3 int) (call test.fill %2))
          (val (%4 (array int)) (freeze %2))
          (yield %4))
        (region
          (val (%5 (array int)) (freeze %2))
          (yield %5))))))
`)
	if err != nil {
		t.Fatal(err)
	}
	f := p.Funcs[0]
	if el := analyse(tg, f)[2].el; el != rangeIV(0, 255) {
		t.Fatalf("a buffer whose arm calls test.fill: elements %s, want [0, 255]", show(el))
	}
	PlantWritesNoBranch = true
	defer func() { PlantWritesNoBranch = false }()
	if el := analyse(tg, f)[2].el; el != rangeIV(0, 0) {
		t.Errorf("with the arms unwalked: elements %s, want the zero fill [0, 0]", show(el))
	}
}
