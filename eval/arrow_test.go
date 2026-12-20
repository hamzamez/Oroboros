package eval_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
)

// A PURE ARROW'S ARGUMENT IS A FUNCTION, AND AN IMPURE ARROW A SYMBOL OF NO LAW (ADR 0178). Each found with the evaluator by
// default (TestAComparatorIsAPureArrow), each fault bringing one back:
//   - PlantArgPurityUnowed: a λ counting its calls is taken at max3's pure arrow, of which its claim was proven as a function;
//   - PlantImpureArrowUndecided: an impure arrow is no symbol, so a claim resting on its value is decided at each call's own λ
//     and accepted, where at the definition it does not follow (two applications are two unknowns);
//   - PlantOpenEndUnbound: ℕ's open end, `+inf`, is unbound, so the codomain sentence ∀ u ∈ ℕ : f(u) ∈ 0..9 is dropped and
//     twice's result 0..18 does not follow.
func TestAPureArrowsArgumentIsAFunction(t *testing.T) {
	cases := []struct {
		src, why string
		plant    *bool
		name     string
		accepted bool // the fault accepts what is refused
	}{
		{"testdata/arrow/writes.oro", "at its pure arrow c, writes k", &eval.PlantArgPurityUnowed, "PlantArgPurityUnowed", true},
		{"testdata/arrow/impure.oro", "does not establish its `ensure`", &eval.PlantImpureArrowUndecided, "PlantImpureArrowUndecided", true},
		{"testdata/arrow/codomain.oro", "", &eval.PlantOpenEndUnbound, "PlantOpenEndUnbound", false},
	}
	for _, c := range cases {
		_, err := compileWith("go", c.src, "", "gen", false, nil)
		if c.why == "" && err != nil || c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s: %v; want %q", c.src, err, c.why)
		}
		*c.plant = true
		_, err = compileWith("go", c.src, "", "gen", false, nil)
		*c.plant = false
		if c.accepted && err != nil || !c.accepted && err == nil {
			t.Errorf("%s: %s, and %v, so this test cannot see it", c.src, c.name, err)
		}
	}
}
