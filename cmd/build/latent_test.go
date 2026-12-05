package main

import (
	"oroboros/ir"
	"testing"

	"oroboros/ir/plan"
)

// A λ'S LATENT EFFECT IS ITS CALL'S (Lucassen and Gifford 1988; Talpin and
// Jouvelot 1992): a function value is pure, and applying it has its body's
// effect, so a host that applies f has its own effect joined with f's.
// slices.EqualFunc and JavaScript's every are declared pure, and given a λ
// that writes a cell under their order (ADR 0143) the call writes it: unread,
// the printers dropped it as a pure call, and the cell kept its value from
// before the call, a wrong answer shipped with callbacks-written-2026-11-20.
// Each call is kept: four comparisons, three tests. THE PLANTED FAULT takes
// every λ value for pure again, and the count prints 0.
func TestALatentEffectKeepsTheCall(t *testing.T) {
	gos := countEq("        if k < 1000000 { k := k + 1 }\n", "    io.print_int(k)\n")
	const js = "use io\nuse js/Array\n\nexport fn main() {\n    var k := 0\n" +
		"    all = Array.every(array { 3, 1, 4, 1, 5 }, fn(x) {\n        k := k + 1\n        x <= 3\n    })\n" +
		"    io.print_int(k)\n}\n"
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for _, c := range []struct{ src, target, want string }{{gos, "go", "4"}, {js, "js", "3"}} {
		if out, err := runOn(t, c.src, c.target); err != nil || out != c.want {
			t.Errorf("%s: an unread call whose λ writes a cell: %q, %v; want %s", c.target, out, err, c.want)
		}
		plan.PlantLatentEffectIgnored = true
		out, err := runOn(t, c.src, c.target)
		plan.PlantLatentEffectIgnored = false
		if err != nil || out != "0" {
			t.Errorf("%s: with every λ pure the call should be dropped and the count print 0, the fault seen: %q, %v", c.target, out, err)
		}
	}
	// the evaluator's pruner: the unread call dropped and its λ left with no use (W16)
	defer newPath()()
	ir.PlantLatentCallPruned = true
	defer func() { ir.PlantLatentCallPruned = false }()
	if out, err := runOnMayFail(t, gos, "go"); err == nil && out == "4" {
		t.Error("ir.PlantLatentCallPruned: the count still prints 4, so this test cannot see the call pruned")
	}
}
