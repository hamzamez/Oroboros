package eval_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// A PRODUCT OF UNKNOWNS IS A FUNCTION OF THEM (sorted-research §3.1): no linear procedure interprets i · i, but at equal arguments
// it is one value, a symbol of the logic's congruence. The squares' invariant owes, at its back edge, set(b, i, i·i)(j) = j·j:
// McCarthy's read over write gives j < i, and j = i needs i·i = j·j. Keyed by its text, the product was two atoms and the
// invariant was refused (TestABuffersInvariantIsItsVersionAtTheHead, the evaluator by default). ir.PlantProductOpaque.
func TestAProductOfUnknownsIsAFunction(t *testing.T) {
	const reason = "a loop's invariant does not hold at every iteration"
	if _, err := compileWith("go", "testdata/logic/squares.oro", "", "gen", false, nil); err != nil {
		t.Errorf("squares.oro: %v; want it compiled", err)
	}
	ir.PlantProductOpaque = true
	_, err := compileWith("go", "testdata/logic/squares.oro", "", "gen", false, nil)
	ir.PlantProductOpaque = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("ir.PlantProductOpaque: squares.oro %v, so this test cannot see it", err)
	}
}

// A DISCARD IN A CLAIM IS THE UNIT (ignore is !_A): a formula reads values, and what ignore discards is no value of it; its effect
// is the program's, made where the program runs it. rep's codomain, ∀ w ∈ 0..9 : f(w) ∈ 0..9, owed at a call of a λ that prints
// and answers w, was undecided for the print. eval.PlantDiscardInClaim evaluates the discard there again.
func TestADiscardInAClaimIsTheUnit(t *testing.T) {
	const reason = "has an effect, and a claim has none"
	for _, src := range []string{"discard.oro", "statement.oro"} {
		if _, err := compileWith("go", "testdata/logic/"+src, "", "gen", false, nil); err != nil {
			t.Errorf("%s: %v; want it compiled", src, err)
		}
		eval.PlantDiscardInClaim = true
		_, err := compileWith("go", "testdata/logic/"+src, "", "gen", false, nil)
		eval.PlantDiscardInClaim = false
		if err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("eval.PlantDiscardInClaim: %s %v, so this test cannot see it", src, err)
		}
	}
	// a call that calls a function of the program is not known by its set: c is 0 after it, and 1..9 is claimed
	if _, err := compileWith("go", "testdata/logic/written.oro", "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("written.oro: %v; want it refused, %q", err, reason)
	}
	eval.PlantWritingCallIsUnit = true
	_, err := compileWith("go", "testdata/logic/written.oro", "", "gen", false, nil)
	eval.PlantWritingCallIsUnit = false
	if err != nil {
		t.Errorf("eval.PlantWritingCallIsUnit: written.oro %v; want the false claim taken, so this test cannot see it", err)
	}
}
