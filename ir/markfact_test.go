package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A MARK IS NO FACT (prove.go, say): Windows' code says where each definition it opened began, by a statement that is true, and the prover took each for something known, again at every way out of a loop. What it is
// asked is to be the same there as on Go: examples/codec/huffman.oro was proven on Go from 555 facts and refused on Windows with 743. The same two statements with the marks and without are of one list of facts.
func TestAMarkIsNoFact(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	facts := func(marks ...string) int {
		p, err := Read(`(ir 1 (target go) (stage A) (ops const add require yield)
  (func g (params (%0 (int 0 9))) (results int)
    (region
      (do (require (claim assumed (of "g") (cmp ge (arg 0) (const "1"))) %0))
      (val (%1 int) (add exact %0 %0))
      (yield %1))))`)
		if err != nil {
			t.Fatal(err)
		}
		f := p.Funcs[0]
		for _, m := range marks {
			f.Body.Stmts = append([]Stmt{BlockMark(m)}, f.Body.Stmts...)
		}
		x := newProver(tg, f)
		x.say(f.Body)
		return len(x.facts[f.Body])
	}
	plain := facts()
	if plain == 0 {
		t.Fatal("what g requires is no fact")
	}
	if n := facts("", "next/heap.rise"); n != plain {
		t.Errorf("with two marks there are %d facts, without %d", n, plain)
	}
	if !planted.Due(t) {
		return
	}
	PlantMarkIsAFact = true
	defer func() { PlantMarkIsAFact = false }()
	if n := facts("", "next/heap.rise"); n == plain {
		t.Error("with each mark a fact there are no more of them: this test sees nothing")
	}
}
