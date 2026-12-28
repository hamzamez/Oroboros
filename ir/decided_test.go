package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A COMPARISON THE FACTS DECIDE IS ITS VALUE (llvm64-2026-11-06). On a target
// with the unsigned word, x ∈ [0, 2⁶⁴) against a negative constant has no word
// holding both operands, but x < c is false whatever x is, so it needs none:
// it is the constant, and the πs that stated it are dropped. Before, it was
// refused, and render : ℤ → Σ* could not print a 64-bit hash.
func TestAComparisonTheFactsDecideIsItsValue(t *testing.T) {
	const src = "export fn f(n ∈ 0..255) (Int) {\n" +
		"    h = (n * 1099511628211 + 14695981039346656037) mod 2^64\n" +
		"    if h < -5 { 1 } else { if h % 7 == 3 { 2 } else { 3 } }\n}\n"
	entry := func() error { // by the compiler that ships, to IR_P (viagen_test.go)
		t.Helper()
		_, err := compiled(t, "windows", src)
		return err
	}
	if err := entry(); err != nil {
		t.Errorf("a U value against a negative constant is decided by the facts, and the program verifies; got %v", err)
	}

	if !planted.Due(t) {
		return
	}
	// THE PLANTED FAULT: the comparison refused, as the pass did.
	PlantDecidedFault, PlantOrderOfTwoWords = true, true // an order of the two words is built since (ADR 0254)
	defer func() { PlantDecidedFault, PlantOrderOfTwoWords = false, false }()
	if err := entry(); err == nil || !strings.Contains(err.Error(), "no realization holds both") {
		t.Errorf("with the decided comparison refused, want the refusal it was; got %v", err)
	}

	// AND THE πs: a decided comparison inside a disjunction states literals on
	// the arm, which a constant no longer implies (Theorem E). Kept, W6 refuses.
	PlantDecidedFault, PlantOrderOfTwoWords = false, false
	PlantPiFault = true
	defer func() { PlantPiFault = false }()
	if err := entry(); err == nil || !strings.Contains(err.Error(), "Theorem E") {
		t.Errorf("with the decided comparison's πs kept, want W6's refusal; got %v", err)
	}
}
