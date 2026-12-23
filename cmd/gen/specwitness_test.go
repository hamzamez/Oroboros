package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// A SPEC IS THE LOGIC'S (ADR 0200 item 1): a symbol with no body, which only a `where`, an `ensure` or an `assert` may name,
// so a computation using one is refused saying so. Planted: eval.PlantSpecComputed lets it reach the lowering, which refuses it
// for a template it has none of, the reason lost (owedsweep-2026-12-10: its witness had been deleted).
func TestASpecInAComputationIsRefusedAsTheLogics(t *testing.T) {
	const src = "use windows/winuser\nuse win/print\n\nexport fn main() { print.print_int(winuser.code(1, 2, 3)) }\n"
	_, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
	if err == nil || !strings.Contains(err.Error(), "is the logic's: a function with no body is computed by nothing") {
		t.Fatalf("a spec used as a value: want it refused as the logic's, got %v", err)
	}
	eval.PlantSpecComputed = true
	_, err = surfaceGen(t, "windows", map[string]string{"p.oro": src})
	eval.PlantSpecComputed = false
	if err != nil && strings.Contains(err.Error(), "is the logic's") {
		t.Errorf("eval.PlantSpecComputed: still refused as the logic's, so this test cannot see the rule: %v", err)
	}
}
