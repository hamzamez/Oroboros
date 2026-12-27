package eval_test

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A BODY IS GIVEN AN ADDRESS BY ITS OWN PROGRAM'S CALLS: an entry point is refused one (ADR 0084), since who calls it is outside and nothing states what it would be the address of, and a body was refused by
// the same rule, so that each text Windows left at an address was read by code of its own at each call (closedwin-2026-12-27).
func TestABodyIsGivenAnAddress(t *testing.T) {
	opened := func() (stood, opened int) {
		t.Helper()
		from, was := eval.Bodies.Entries.Get(), eval.Bodies.Opened.Get()
		if _, err := compileWith("windows", "../examples/win/sessions.oro", "", "gen", false, nil); err != nil {
			t.Fatal(err)
		}
		return eval.Bodies.Entries.Get() - from, eval.Bodies.Opened.Get() - was
	}
	if n, k := opened(); n != 1 || k != 0 {
		t.Errorf("%d entries stand with each body once, and %d bodies were opened: want 1 and none", n, k)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantBodysAddressRefused = true
	_, k := opened()
	eval.PlantBodysAddressRefused = false
	if k == 0 {
		t.Error("PlantBodysAddressRefused: no body was opened, so this test cannot see it")
	}
}
