package emit_test

import (
	"testing"

	"github.com/hamzamez/Oroboros/presburger"
)

// ¬(a = b) IS a ≠ b (llvm-2026-11-02): a `where b != 0` in the language's own
// words is an obligation the facts decide, as the host's `!=`(b, 0) is.
func TestTheLanguagesNotEqualIsADisequality(t *testing.T) {
	head := "fn d(a ∈ 0..9, b ∈ -9..9) (Int) where b != 0 { a / b }\n"
	ok := head + "export fn g(a ∈ 0..9, b ∈ 1..9) (Int) { d(a, b) }"
	accepts(t, "a divisor proven nonzero", ok)
	// a ≠ b with a ≥ b is a − b ≥ 1, which neither the intervals nor the differences give: decided by the prover, which reads
	// the hypothesis's disequality as a < b ∨ a > b
	byLogic := "fn p(x ∈ 1..9) (Int) { x }\nexport fn g(a ∈ 0..9, b ∈ 0..9) (Int) where a != b && a >= b { p(a - b) }"
	accepts(t, "a difference positive by a disequality", byLogic)
	refuses(t, "a divisor that may be zero", head+"export fn g(a ∈ 0..9, b ∈ 0..9) (Int) { d(a, b) }", "d")

	// every ≠ reaches the Omega test as ¬(a − b = 0), whatever spells it (ir.Neg, the prover's relNot and compare, a join's
	// negated condition), and its negation normal form reads that as a − b > 0 ∨ a − b < 0; the fault reads it as nothing
	// known, and the difference proven positive is refused
	presburger.PlantDisequalityOpaque = true
	defer func() { presburger.PlantDisequalityOpaque = false }()
	if _, err := compileGo(t, byLogic); err == nil {
		t.Errorf("with ¬(a = b) read as nothing the difference was still proven: the test does not reach the rule")
	}
}
