package eval_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// P3 IS OF PLACES (ADR 0205): a buffer's version is not read once it is written over. stale.oro binds x to b's value and then
// writes b in a loop, so x's read is refused by its reason. kept.oro rebinds a table value to a loop variable and replaces it,
// which writes nothing over, so its read after the loop stands; PlantLoopWritesValues marks every value a loop's back edge
// changes as written over, as the evaluator did, and refuses it (K(ℕ*)'s render1, found staging the theories, step 5(e2)).
func TestAPlacesVersionIsNotReadOnceWrittenOver(t *testing.T) {
	const reason = "as they were before the loop"
	if _, err := compileWith("go", "testdata/p3/stale.oro", "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("stale.oro: %v; want refused, %q", err, reason)
	}
	if _, err := compileWith("go", "testdata/p3/kept.oro", "", "gen", false, nil); err != nil {
		t.Errorf("kept.oro: %v; want it compiled, its table a value", err)
	}
	eval.PlantLoopWritesValues = true
	_, err := compileWith("go", "testdata/p3/kept.oro", "", "gen", false, nil)
	eval.PlantLoopWritesValues = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("PlantLoopWritesValues: kept.oro %v, so this test cannot see a value taken for a place", err)
	}
}
