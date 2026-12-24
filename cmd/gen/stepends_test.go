package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A PROCESS'S STEP ENDS (spec/processes.md §9; the book's finding 361): a loop inside a round, or in a function the round calls, with no proof of its end is refused, for it holds every
// other process; with a bound it is taken, and a loop that takes a message in each round owes no end.
func TestAProgramWhoseStepMayNotEndIsRefused(t *testing.T) {
	planted.Beside(t)
	src := func(loop string) string {
		return "use io\nset Job = 'spin(0..100) ∪ 'stop\nfn spin(k ∈ 0..100) (Int) { " + loop + " }\nfn worker(to ∈ Address(Int)) () receive Job {\n    loop {\n        receive {\n" +
			"            'spin(k) -> { send(to, spin(k)); again() }\n            'stop -> ()\n        }\n    }\n}\n" +
			"export fn main() () receive Int { w = start(worker(self)); send(w, 'spin(4)); receive { n -> ignore(io.print_int(n)) } }\n"
	}
	const never, ends = "loop i = k { i == 50 -> i; else -> again(i + 2) }", "loop i = k { i >= 50 -> i; else -> again(i + 2) }"
	if _, err := genGo(t, src(ends)); err != nil {
		t.Errorf("a step that ends: %v", err)
	}
	if _, err := genGo(t, src(never)); err == nil || !strings.Contains(err.Error(), "worker, line 3: a process has a step that is not proven to end") {
		t.Errorf("a step that may not end: %v, want it refused at its line", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantStepWithoutEnd = true
	defer func() { ir.PlantStepWithoutEnd = false }()
	if _, err := genGo(t, src(never)); err != nil {
		t.Errorf("planted: %v, want it taken", err)
	}
}
