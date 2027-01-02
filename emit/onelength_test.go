package emit_test

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE HAS ONE LENGTH (ir/trip.go, oneValue; samelen-2026-12-20), wherever it is asked: under `lo < len(b)` an arm that answers `len(b)` answers more than lo, though the two are written apart. Of another table's length it says nothing.
func TestATableHasOneLength(t *testing.T) {
	planted.Beside(t)
	ends := func(end string) bool {
		t.Helper()
		rep := reportGo(t, "export fn f(b ∈ Array(0..255), c ∈ Array(0..255), at ∈ -1..9) (Nat) where len(b) < 2^30 && len(c) < 2^30 {\n"+
			"    loop lo = 0 { lo >= len(b) -> lo; else -> { hi = if at < 0 { "+end+" } else { lo + at }; again(hi + 1) } }\n}")
		return rep.Loops > 0 && rep.Terminates == rep.Loops
	}
	if !ends("len(b)") {
		t.Error("a line's end, the file's or past its start, is at least its start: want the loop proven to end")
	}
	if ends("len(c)") {
		t.Error("another table's length may be 0, and the loop goes on for ever: want it unproven")
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantEndsUnasked = true // by the size-change theorem alone: the prover, asked where it fails, knows a length for what it is (ADR 0329)
	if !ends("len(b)") {
		t.Error("the theorem alone does not prove it")
	}
	ir.PlantComputedAgainApart = true
	defer func() {
		ir.PlantComputedAgainApart = false
		ir.PlantEndsUnasked = false
	}()
	if ends("len(b)") {
		t.Error("with each length another value the loop is still proven: the test sees nothing")
	}
}
