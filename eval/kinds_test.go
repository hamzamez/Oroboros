package eval_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// A VALUE OF ANOTHER KIND IS REFUSED BY ITS KIND, WHERE IT IS MET, AT ITS CALL (ADR 0084 item 3, 0195). The evaluator let three
// through to the IR's verifier (W5), each found with the evaluator by default: an integer at an address, a string at +'s
// operand, and its message placed nowhere. Each fault brings one back:
//   - PlantAddressNoKind: an address has no kind, and 'some(1234567) reaches SetFilePointerEx's ptr;
//   - PlantArithAnyKind: an operand of + − · may be anything, and `2 + "x"` reaches the IR;
//   - PlantArgumentUnplaced: the error is not named by g, the innermost call whose argument it is in;
//   - PlantFunctionStatementDropped: `io.print_line` as a statement is dropped (ADR 0116);
//   - ir.PlantConjunctUnnamed: an index's domain named whole, `0 <= x + 200 && x + 200 < 3`, the conjunct that fails unnamed;
//   - PlantStringIndexed: `s[0]` of a String reaches the decision (state.md §3);
//   - PlantTailSortsUnchecked: a loop's tails giving a String and an Int joined as the first's, `v3 = 3` into a Go string;
//   - PlantTwoSortsEqual: `k == word` reaches the IR as (eq string int) (ADR 0186);
//   - PlantFalseUnsaid: a `where` its arguments break is said only not to hold, its formula and their values unnamed.
func TestAValueOfAnotherKindIsRefusedAtItsCall(t *testing.T) {
	cases := []struct {
		target, src, why string
		plant            *bool
		name             string
	}{
		{"windows", "testdata/kinds/addr.oro", "an integer literal is Int, but ptr is required here", &eval.PlantAddressNoKind, "PlantAddressNoKind"},
		{"go", "testdata/kinds/plus.oro", "in argument 2 of `+`: a string literal is String, but Int is required here", &eval.PlantArithAnyKind, "PlantArithAnyKind"},
		{"go", "testdata/kinds/plus.oro", "in argument 1 of g: in argument 2 of `+`", &eval.PlantArgumentUnplaced, "PlantArgumentUnplaced"},
		{"go", "testdata/kinds/stmt.oro", "a statement's value is a function, io.print_line", &eval.PlantFunctionStatementDropped, "PlantFunctionStatementDropped"},
		{"go", "testdata/kinds/conjunct.oro", ", and x + 200 < 3 is false here", &ir.PlantConjunctUnnamed, "ir.PlantConjunctUnnamed"},
		{"go", "testdata/kinds/strindex.oro", "an index is a table's, and a String is text", &eval.PlantStringIndexed, "PlantStringIndexed"},
		{"go", "testdata/kinds/tails.oro", "one arm of a choice gives String and another Int: no set holds both", &eval.PlantTailSortsUnchecked, "PlantTailSortsUnchecked"},
		{"go", "testdata/kinds/sorts.oro", "these are an integer and a String", &eval.PlantTwoSortsEqual, "PlantTwoSortsEqual"},
		{"go", "testdata/kinds/where.oro", "g's `where` is false at a call: g requires n <= 2, which is false, with n = 3", &eval.PlantFalseUnsaid, "PlantFalseUnsaid"},
	}
	for _, c := range cases {
		if _, err := compileWith(c.target, c.src, "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: %v; want it refused, %q", c.src, err, c.why)
		}
		*c.plant = true
		eval.PlantTwoKindsTogether = c.plant == &eval.PlantTailSortsUnchecked // the relation of two sets refuses the tails too
		_, err := compileWith(c.target, c.src, "", "gen", false, nil)
		*c.plant, eval.PlantTwoKindsTogether = false, false
		if err != nil && strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: %s, and %v, so this test cannot see it", c.src, c.name, err)
		}
	}
}
