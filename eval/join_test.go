package eval_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// THE EMPTY JOIN (ADR 0090): after `if n > ml { abandon(…) } else { n }` the program goes on in the open arm alone, so its fact,
// n ≤ ml, is the choice's: m * m is a word, where the evaluator had returned n itself and held m * m exactly
// (step 5(e2), K(ℕ*)'s room and mul). PlantCrashJoinForgets returns the leaf.
func TestACrashLeavesTheOpenArmsFacts(t *testing.T) {
	notes := func() string {
		var b strings.Builder
		if _, err := compileWith("windows", "testdata/join/room.oro", "", "gen", false, func(n string) { b.WriteString(n + "\n") }); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	const exact = "held exactly"
	if n := notes(); strings.Contains(n, exact) || !strings.Contains(n, "1 of 1 integer operations bounded") {
		t.Errorf("m * m is not a word after room:\n%s", n)
	}
	eval.PlantCrashJoinForgets, eval.PlantAfterOneUnknown = true, true // what is known after an arm that ends says n <= ml too (guardname-2026-12-24)
	ir.PlantArmsForgotten = true                                       // and so does what its arms learned (ir/pastarms.go)
	n := notes()
	eval.PlantCrashJoinForgets, eval.PlantAfterOneUnknown = false, false
	ir.PlantArmsForgotten = false
	if !strings.Contains(n, exact) {
		t.Errorf("PlantCrashJoinForgets: m * m is a word still, so this test cannot see the join:\n%s", n)
	}
}
