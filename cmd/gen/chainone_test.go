package gen

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TestAChainIsOneChoice: what each arm of a `case` gives is known past it however many arms there are. They are held as choices one in another, and past four deep nothing was known (chains-2026-12-29). Nested otherwise, a choice of choices is still bounded.
func TestAChainIsOneChoice(t *testing.T) {
	planted.Beside(t)
	chain := func(arms int, last string) string { // in the last arm r is m as in the first
		var b strings.Builder
		b.WriteString("export fn f(n ∈ 0..99, a ∈ 0..999, m ∈ 0..999) (Int) where a <= m {\n    r = case {\n")
		for k := range arms {
			fmt.Fprintf(&b, "        n == %d -> m - a / %d\n", 3*k, k+1)
		}
		b.WriteString("        else -> " + last + "\n    }\n    t = 2 * r + n\n    assert t <= 2 * m + n && t >= 2 * m - 2 * a + n\n    t\n}\n")
		return b.String()
	}
	logicAsk(t, []logicCase{
		{"three arms", chain(3, "m - a"), ""},
		{"nine arms", chain(9, "m - a"), ""},
		{"nine arms, the last one false", chain(9, "m - a - 1"), "an `assert` does not follow at its point"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantChainIsDeep, "with an arm a choice deeper each, nine arms are too many", chain(9, "m - a"), "an `assert` does not follow at its point")
}
