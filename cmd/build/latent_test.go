package build

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A λ'S LATENT EFFECT IS ITS CALL'S (Lucassen and Gifford 1988; Talpin and
// Jouvelot 1992): a function value is pure, and applying it has its body's
// effect, so a host that applies f has its own effect joined with f's.
// slices.EqualFunc and JavaScript's every are declared pure, and given a λ
// that writes a cell under their order (ADR 0143) the call writes it: unread,
// the printers dropped it as a pure call, and the cell kept its value from
// before the call, a wrong answer shipped with callbacks-written-2026-11-20.
// Each call is kept: four comparisons, three tests. THE PLANTED FAULT takes a
// call for no more than its host does, and the count is not what was counted.
func TestALatentEffectKeepsTheCall(t *testing.T) {
	gos := countEq("        if k < 1000000 { k := k + 1 }\n", "    io.print_int(k)\n")
	const js = "use io\nuse js/Array\n\nexport fn main() {\n    var k := 0\n" +
		"    all = Array.every(array { 3, 1, 4, 1, 5 }, fn(x) {\n        k := k + 1\n        x <= 3\n    })\n" +
		"    io.print_int(k)\n}\n"
	for _, c := range []struct{ src, target, want string }{{gos, "go", "4"}, {js, "js", "3"}} {
		if out, err := runOn(t, c.src, c.target); err != nil || out != c.want {
			t.Errorf("%s: an unread call whose λ writes a cell: %q, %v; want %s", c.target, out, err, c.want)
		}
		if !planted.Due(t) {
			continue
		}
		ir.PlantLatentEffectUnread = true
		out, err := runOnMayFail(t, c.src, c.target)
		ir.PlantLatentEffectUnread = false
		if err == nil && out == c.want {
			t.Errorf("%s: with every λ pure the call should be dropped, the fault seen, and the count is %q still", c.target, out)
		}
	}
}
