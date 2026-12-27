package eval_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// closedOnWindows compiles a program of the corpus for Windows, and is its IR and how many of its bodies went back to their calls.
func closedOnWindows(t *testing.T, program string) (text string, opened int) {
	t.Helper()
	was, fell := eval.Bodies.Opened.Get(), eval.Bodies.Fell.Get()
	units, err := compileWith("windows", "../examples/win/"+program, "", "gen", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	p := &ir.Program{Target: "windows", Stage: ir.StageA}
	for _, u := range units {
		p.Funcs = append(p.Funcs, u.Func)
	}
	return ir.Print(p), eval.Bodies.Opened.Get() - was + 100*(eval.Bodies.Fell.Get()-fell)
}

// WHAT A BODY ANSWERS IS ENDED BY ITS CALLER, a kind the compiler ends too (ADR 0292): a shortcut holds its thread's apartment, and both are made in bodies of their own; where the shortcut was not made its slot
// is none, and is ended by nobody.
func TestWhatABodyAnswersIsEnded(t *testing.T) {
	for _, p := range []string{"lnk.oro", "outline.oro"} {
		if _, n := closedOnWindows(t, p); n != 0 {
			t.Errorf("%s: %d bodies went back to their calls", p, n)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantEmptySlotUnknown = true
	_, n := closedOnWindows(t, "outline.oro")
	ir.PlantEmptySlotUnknown = false
	if n == 0 {
		t.Error("PlantEmptySlotUnknown: no body was opened")
	}
}

// A BODY ANSWERS NO TABLE OF DIGITS FOR A NUMBER. How often a loop goes round is said by what it calls, which finds the next place: that is opened, and the count is a word again.
func TestABodyAnswersNoDigits(t *testing.T) {
	const adds = "(array (int 0 18446744073709551615))"
	if text, n := closedOnWindows(t, "vouched.oro"); n != 1 || strings.Contains(text, adds) {
		t.Errorf("%d bodies went back to their calls, and the count is held in digits: %v; want one, and a word", n, strings.Contains(text, adds))
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantLoopsCallsKept = true
	text, _ := closedOnWindows(t, "vouched.oro")
	eval.PlantLoopsCallsKept = false
	if !strings.Contains(text, adds) {
		t.Error("PlantLoopsCallsKept: the count is a word all the same")
	}
	eval.PlantDigitsAnswered = true
	_, n := closedOnWindows(t, "serves.oro")
	eval.PlantDigitsAnswered = false
	if n < 100 {
		t.Errorf("PlantDigitsAnswered: %d opened, and the program stands", n)
	}
}

// standsUnless is that a program's bodies stand, none opened, and that one is with the fault.
func standsUnless(t *testing.T, program, fault string, p *bool) {
	t.Helper()
	if _, n := closedOnWindows(t, program); n != 0 {
		t.Errorf("%s: %d bodies went back to their calls", program, n)
	}
	if !planted.Due(t) {
		return
	}
	*p = true
	defer func() { *p = false }()
	if _, n := closedOnWindows(t, program); n == 0 {
		t.Errorf("%s: no body of %s was opened", fault, program)
	}
}

// A FUNCTION WRITES NO TABLE IT READS: what Windows restored is bytes, and a body that compares it with another table is given bytes, one the call that restored it is known to have written alone.
func TestAFunctionWritesNoTableItReads(t *testing.T) {
	standsUnless(t, "squeeze.oro", "PlantBodyWritesWhatItReads", &ir.PlantBodyWritesWhatItReads)
}

// AN EMPTY CELL HOLDS NOTHING, in a function as where it is called: the events of a log are asked of the query one at a time, each put in a cell made for it, and the query's own name is not written by that.
func TestAnEmptyCellHoldsNothing(t *testing.T) {
	standsUnless(t, "events.oro", "PlantBodysZeroHolds", &ir.PlantBodysZeroHolds)
}
