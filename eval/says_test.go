package eval_test

import (
	"strings"
	"testing"

	"oroboros/eval"
	"oroboros/ir"
)

// A REFUSAL SAYS WHAT THE OLD COMPILER SAID, OR MORE (step 5(d)(iii), lenafter-2026-12-04): the book quotes each refusal, so the
// evaluator's words are the language's. Throwing the switch, 179 of the book's refusals changed, and some lost what the old
// said: a condition that is no truth value reached the IR's verifier, a host's string was taken for the language's, a `where`
// was said by the primitive's own parameters, a binding's claim as a parameter's, an assertion and an invariant by their folded
// values, a result's interval not at all. Each is said again, and each fault takes it away.
func TestARefusalSaysWhatTheOldSaid(t *testing.T) {
	for _, c := range []struct {
		src, target, want string
		plant             *bool
	}{
		{"../docs/book/code/choice/no-truthy.oro", "go", "in a condition: n is 0..9, but Bool is required here", &eval.PlantConditionAnyKind},
		{"../docs/book/code/text/no-host.oro", "go", "`go/strings`.Repeat(\"ab\", 3) is go.bytestring, but String is required here", &eval.PlantHostStringTaken},
		{"../docs/book/code/text/no-host.oro", "go", "`go/strings`.Repeat(\"ab\", 3) is", &eval.PlantHostAnswerUnnamed},
		{"../docs/book/code/integers/no-zero.oro", "go", "`/` requires people != 0", &eval.PlantWhereByParameters},
		{"../docs/book/code/claims/no-gap-fact.oro", "go", "the claim d ∈ 0..100 is not proven", &eval.PlantClaimSaidAsParameter},
		{"../docs/book/code/claims/no-entry.oro", "go", "a loop's invariant does not hold on entry: 1 <= 0 && 0 <= 2 * 0", &eval.PlantAssertUnwritten},
		{"../docs/book/code/compile/no-claim.oro", "go", "; its result is [0, 200]", &ir.PlantResultIntervalUnsaid},
	} {
		_, err := compileWith(c.target, c.src, "", "gen", false, nil)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v; want it refused saying %q", c.src, err, c.want)
			continue
		}
		*c.plant = true
		_, err = compileWith(c.target, c.src, "", "gen", false, nil)
		*c.plant = false
		if err != nil && strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: under its fault it still says %q, so this test cannot see it", c.src, c.want)
		}
	}
}
