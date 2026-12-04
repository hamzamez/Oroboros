package eval_test

import (
	"strings"
	"testing"

	"oroboros/eval"
	"oroboros/ir"
)

// A CLAIM SAYS ITS KIND (ADR 0049, 0204): a claim not proven is open, and one whose negation is proven under the same
// hypotheses is false, each said as its kind is: a binding's `the claim k ∈ 0..n is false`, its set as written; a call's `g's
// `where` is false`; a result's `the body does not establish`. The evaluator said every one as `X requires φ, which is not
// proven`, and decided no claimed constant nothing read. Each fault brings one back:
//   - PlantClaimUnsaid: the claim said by its formula alone;
//   - ir.PlantRefutationUntried: a false claim said only not proven;
//   - PlantConstantClaimUnread: `half ∈ 0..cap = cap * 2`, unread, compiles.
func TestAClaimSaysItsKind(t *testing.T) {
	const false_ = "the claim k ∈ 0..n is false"
	if _, err := compileWith("go", "testdata/claims/end.oro", "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), false_) {
		t.Errorf("end.oro: %v; want %q", err, false_)
	}
	for name, plant := range map[string]*bool{"PlantClaimUnsaid": &eval.PlantClaimUnsaid, "ir.PlantRefutationUntried": &ir.PlantRefutationUntried} {
		*plant = true
		_, err := compileWith("go", "testdata/claims/end.oro", "", "gen", false, nil)
		*plant = false
		if err != nil && strings.Contains(err.Error(), false_) {
			t.Errorf("%s: end.oro %v, so this test cannot see it", name, err)
		}
	}
	const unread = "the claim half ∈ 0..100 is false"
	if _, err := compileWith("go", "testdata/claims/unread.oro", "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), unread) {
		t.Errorf("unread.oro: %v; want %q", err, unread)
	}
	eval.PlantConstantClaimUnread = true
	_, err := compileWith("go", "testdata/claims/unread.oro", "", "gen", false, nil)
	eval.PlantConstantClaimUnread = false
	if err != nil {
		t.Errorf("PlantConstantClaimUnread: unread.oro %v, so this test cannot see the claim decided where written", err)
	}
}
