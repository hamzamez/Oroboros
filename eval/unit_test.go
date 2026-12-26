package eval_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// A `()` RESULT IS A CLAIM, AND THE UNIT NO COMPONENT (ADR 0072, 0198; the book's findings 10 and 19). 1 = {()} holds one
// value, the empty product: a body yielding it yields no component, and a body yielding n is refused. The evaluator refused the
// first at the builder's arity, which read `()` as one result (PlantUnitOneComponent), and compiled the second, reading no claim
// in `()` (PlantUnitClaimUnread).
func TestAUnitResultIsAClaim(t *testing.T) {
	if _, err := compileWith("go", "testdata/unit/unit.oro", "", "gen", false, nil); err != nil {
		t.Errorf("unit.oro: %v; want it compiled", err)
	}
	ir.PlantUnitOneComponent = true
	_, err := compileWith("go", "testdata/unit/unit.oro", "", "gen", false, nil)
	ir.PlantUnitOneComponent = false
	if err == nil {
		t.Error("PlantUnitOneComponent: unit.oro compiled, so this test cannot see the arity")
	}
	const reason = "but () is required here"
	if _, err := compileWith("go", "testdata/unit/value.oro", "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("value.oro: %v; want it refused, %q", err, reason)
	}
	// a number no one knows while compiling, by its sort, its line and what to write (the book's finding 389)
	_, err = compileWith("go", "testdata/unit/ends.oro", "", "gen", false, nil)
	if want := "line 7: the value it ends in is Int, but () is required here: `ignore(…)`"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("ends.oro: %v; want %q", err, want)
	}
	eval.PlantUnitClaimUnread = true
	_, err = compileWith("go", "testdata/unit/value.oro", "", "gen", false, nil)
	eval.PlantUnitClaimUnread = false
	if err != nil && strings.Contains(err.Error(), reason) {
		t.Errorf("PlantUnitClaimUnread: value.oro %v, so this test cannot see the claim", err)
	}
}
