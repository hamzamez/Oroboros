package eval_test

import (
	"regexp"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TWO BODIES OF ONE TEXT ARE ONE (eval/bodies.go, unite): `process` of examples/win/parent.oro is called where its argument's kind is known and where it is not yet, and is staged at each;
// once the kinds are found the two are one function. examples/files/copy.oro does it to bodies that were decided in a round before, whose texts of then name what is no more.
func TestTwoBodiesOfOneTextAreOne(t *testing.T) {
	process := regexp.MustCompile(`(?m)^\s*\(func gen-process(-\d+)? `)
	parent := func() int {
		text, n := closedOnWindows(t, "parent.oro")
		if n >= 100 {
			t.Error("parent.oro falls back")
		}
		seen := map[string]bool{}
		for _, f := range process.FindAllString(text, -1) {
			seen[f] = true
		}
		return len(seen)
	}
	was := eval.Bodies.United.Get()
	if n := parent(); n != 1 {
		t.Errorf("process is %d functions, want one", n)
	}
	if eval.Bodies.United.Get() == was {
		t.Error("no two bodies were one: the program asks nothing")
	}
	was = eval.Bodies.United.Get()
	if _, n := closedOnWindows(t, "../examples/files/copy.oro"); n >= 100 || eval.Bodies.United.Get() == was {
		t.Errorf("copy.oro: %d bodies back at their calls, 100 a fall, and %d united", n, eval.Bodies.United.Get()-was)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantOneBodyTwice = true
	n := parent()
	eval.PlantOneBodyTwice = false
	if n != 2 {
		t.Errorf("PlantOneBodyTwice: process is %d functions, want two", n)
	}
	ir.PlantEveryRoundBlocked = true
	_, n = closedOnWindows(t, "../examples/files/copy.oro")
	ir.PlantEveryRoundBlocked = false
	if n < 100 {
		t.Errorf("PlantEveryRoundBlocked: copy.oro stands all the same, %d opened", n)
	}
	eval.PlantDroppedStays = true
	_, n = closedOnWindows(t, "../examples/files/copy.oro")
	eval.PlantDroppedStays = false
	if n < 100 {
		t.Errorf("PlantDroppedStays: copy.oro stands all the same, %d opened", n)
	}
}
