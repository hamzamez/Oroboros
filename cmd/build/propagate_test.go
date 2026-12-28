package build

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// AN INVARIANT'S TERMS BOUND EACH OTHER (the book's finding 300, ir/propagate.go): binary search's invariant `0 <= lo && lo <= hi
// && hi <= len(a) && m == lo + (hi - lo) / 2` bounds m only through lo and hi, which only the later conjuncts bound. Read one
// comparison at a time, in order, m was ⊤ and the search's `m + 1` refused, unless a first arm tested what the invariant says
// (examples/logic/bsearch.oro's). Propagated to a fixed point, the program with that arm reduced to `lo >= hi` compiles and
// answers 3 0 5 -1. The planted fault reads each comparison once, alone.
func TestAnInvariantsTermsBoundEachOther(t *testing.T) {
	loopsAsCode(t) // its loops over constants are the witness's subject, so code (ADR 0250)
	everyLoopCode(t)
	b, err := os.ReadFile("../../examples/logic/bsearch.oro")
	if err != nil {
		t.Fatal(err)
	}
	src := strings.Replace(string(b), "lo < 0 || lo >= hi || hi > len(a) || m < lo || m >= hi -> -1", "lo >= hi -> -1", 1)
	if src == string(b) {
		t.Fatal("bsearch's first arm changed: the test reads nothing")
	}
	for _, target := range []string{"go", "windows"} {
		if got, err := runOn(t, src, target); err != nil || got != "3 0 5 -1" {
			t.Errorf("%s: %q, %v; want 3 0 5 -1", target, got, err)
		}
	}
	ir.PlantAssumedOneAtATime = true
	ir.PlantFlowForgotten, ir.PlantFlowAskedAlone = true, true // either hides it (pastrung-2026-12-28 §4)
	_, err = runOnMayFail(t, src, "go")
	ir.PlantAssumedOneAtATime = false
	ir.PlantFlowForgotten, ir.PlantFlowAskedAlone = false, false
	if !says(err, "UNSIGNED word|cannot be proven") {
		t.Errorf("PlantAssumedOneAtATime: want m + 1 refused, got %v", err)
	}
}
