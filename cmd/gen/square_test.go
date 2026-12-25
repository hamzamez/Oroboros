package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A SQUARE IS ONE OPERAND TWICE (ADR 0110; ADR 0148). The interval of x·x for
// x ∈ [lo, hi] is [m², M²], M = max(|lo|, |hi|) and m the least |x|, where the
// box of two independent factors gave [−M², M²]. Each claim below is a square's
// exact image and compiles; a claim one past it is refused (0 is attained in
// −5..3, so 1..25 is false), and two different operands are still independent.
// PlantSquareBox takes x·x as two factors again, and the claims are refused.
func TestASquareIsOneOperandTwice(t *testing.T) {
	const exact = "export fn mixed(x ∈ -1000..1000) (0..1000000) { x * x }\n\n" +
		"export fn pos(x ∈ 3..10) (9..100) { x * x }\n\n" +
		"export fn negs(x ∈ -10..-3) (9..100) { x * x }\n\n" +
		"export fn wide(x ∈ -5..3) (0..25) { x * x }\n"
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": exact}); err != nil {
		t.Errorf("each square's exact image should be proven: %v", err)
	}
	for _, src := range []string{
		"export fn wide(x ∈ -5..3) (1..25) { x * x }\n",            // 0·0 = 0
		"export fn prod(x ∈ -5..3, y ∈ -5..3) (0..25) { x * y }\n", // independent: −15
	} {
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err == nil || !strings.Contains(err.Error(), "does not establish") {
			t.Errorf("%q should be refused at its claim: %v", src, err)
		}
	}
	// the evaluator's claims are its prover's too, whose square is x² ≥ |x|: both faults planted there, and its models are not cut by tangents
	ir.PlantSquareBox, ir.PlantSquareAbsUnread, ir.PlantSquareUncut = true, true, true
	_, err := surfaceGen(t, "go", map[string]string{"p.oro": exact})
	ir.PlantSquareBox, ir.PlantSquareAbsUnread, ir.PlantSquareUncut = false, false, false
	if err == nil {
		t.Error("with x·x boxed as two factors the claims should be refused: the witness cannot fail")
	}
}
