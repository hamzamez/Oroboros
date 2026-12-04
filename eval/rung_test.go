package eval_test

import (
	"strings"
	"testing"

	"oroboros/ir"
)

// A DEAD ARM ASKS FOR NO RUNG (ADR 0090): a statement the decision proves never runs, its result ⊥, asks nothing of the
// representations. The evaluator inlines windows' print_int, whose arm above the words calls `decimal`; that call took the
// program to the rung, and the rung took 2⁶⁴ − 1, which U holds, and the digit sum's loop with it to K(ℕ*), where the sum's
// bound was lost (the differential's u64-digits, the evaluator by default). ir.PlantDeadArmAsks reads the dead arm again.
func TestADeadArmAsksForNoRung(t *testing.T) {
	const reason = "cannot be proven to stay inside the word"
	if _, err := compileWith("windows", "testdata/rung/digits.oro", "", "gen", false, nil); err != nil {
		t.Errorf("digits.oro: %v; want it compiled, every operation in the words", err)
	}
	ir.PlantDeadArmAsks = true
	_, err := compileWith("windows", "testdata/rung/digits.oro", "", "gen", false, nil)
	ir.PlantDeadArmAsks = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("ir.PlantDeadArmAsks: digits.oro %v, so this test cannot see the dead arm read", err)
	}
}
