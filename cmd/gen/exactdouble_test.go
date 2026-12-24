package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A NUMERAL IS EXACT (ADR 0086, 0188, numbers.md §1): `0.1` is one tenth, which no double holds, so at a double it is refused,
// saying why, where a printer would round it silently. Its premise is computed, not assumed: 0.5 is a double and passes the
// same position, and 0.1 is refused only because its denominator has a factor of five. Moved from ir's own tests, which ran
// the old lowering, to the compiler: the evaluator's path had lost the rule and printed `v0 + 0.1` since 5(d)
// (assessment-2026-12-06 §5 item 2). PlantDecimalAtDoubleRounded lets 0.1 stand at the double.
func TestANumeralOutsideF64IsRefused(t *testing.T) {
	planted.Beside(t)
	src := func(lit string) map[string]string {
		return map[string]string{"p.oro": "use go\nexport fn f(x ∈ F64) (go.float64) { go.`f+`(x, " + lit + ") }\n"}
	}
	if _, err := surfaceGen(t, "go", src("0.5")); err != nil {
		t.Fatalf("0.5 is a double, and was refused: %v", err)
	}
	for _, lit := range []string{"0.1", "1e-400", "1e400"} {
		if _, err := surfaceGen(t, "go", src(lit)); err == nil || !strings.Contains(err.Error(), "is not a double") {
			t.Errorf("%s at a double: %v", lit, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantDecimalAtDoubleRounded = true
	code, err := surfaceGen(t, "go", src("0.1"))
	ir.PlantDecimalAtDoubleRounded = false
	if err != nil || !strings.Contains(code, "0.1") {
		t.Errorf("PlantDecimalAtDoubleRounded: 0.1 should stand at the double, rounded by the host's literal: %v", err)
	}
}
