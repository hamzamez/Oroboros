package eval_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// A CALLBACK OVER A TABLE IS CALLED ON ITS ELEMENTS (ADR 0172, 0175): forEach's λ takes x ∈ elems(t), ∃ j : x = t(j), and the
// `where` bounding t's elements bounds x through j. The evaluator gave x its declared set alone, and h[x] was refused.
// PlantElemsUnassumed refuses it again.
func TestACallbacksParameterIsAnElementOfItsTable(t *testing.T) {
	const reason = "is an indexing"
	if _, err := compileWith("browser", "testdata/callback/histogram.oro", "", "gen", false, nil); err != nil {
		t.Errorf("histogram.oro: %v; want it compiled", err)
	}
	eval.PlantElemsUnassumed = true
	_, err := compileWith("browser", "testdata/callback/histogram.oro", "", "gen", false, nil)
	eval.PlantElemsUnassumed = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("PlantElemsUnassumed: histogram.oro %v, so this test cannot see it", err)
	}
}
