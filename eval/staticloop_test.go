package eval_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
	"github.com/hamzamez/Oroboros/ir"
)

// A LOOP WHOSE STATE STAYS STATIC IS RUN, ITS RUN ITS PROOF (ADR 0217): sum(array { 1, 2, 3 }) compiles to no loop and is
// counted one loop proven to end; a static loop longer than the fuel is staged as code, as before; a static loop's invariant false
// at a state its run reaches is refused. THE PLANTED FAULT stages every loop: the sum is a loop again, which the count shows.
func TestALoopWhoseStateStaysStaticIsRun(t *testing.T) {
	// the evaluator's run alone: a loop it leaves is code, not the IR's closed run (ADR 0250)
	ir.ClosedLoopsRun = false
	defer func() { ir.ClosedLoopsRun = true }()
	loops := func(src string) (string, error) {
		var notes []string
		units, err := compileWith("go", src, "", "s", false, func(s string) { notes = append(notes, s) })
		text := strings.Join(notes, "\n")
		for _, u := range units {
			text += "\n" + u.Code
		}
		return text, err
	}
	out, err := loops("testdata/static/sum.oro")
	if err != nil || strings.Contains(out, "for ") || !strings.Contains(out, "1 of 1 loop(s) proven terminating") {
		t.Errorf("sum.oro: want no loop and the loop counted proven, got %v\n%s", err, out)
	}
	if out, err := loops("testdata/static/long.oro"); err != nil || !strings.Contains(out, "for ") {
		t.Errorf("long.oro: want the loop past the fuel staged as code, got %v\n%s", err, out)
	}
	if _, err := loops("testdata/static/inv.oro"); err == nil || !strings.Contains(err.Error(), "invariant") {
		t.Errorf("inv.oro: want its invariant refused, got %v", err)
	}
	eval.PlantLoopNeverRun = true
	defer func() { eval.PlantLoopNeverRun = false }()
	if out, err := loops("testdata/static/sum.oro"); err != nil || !strings.Contains(out, "for ") {
		t.Errorf("under the planted fault the sum should be a loop again, got %v\n%s", err, out)
	}
}
