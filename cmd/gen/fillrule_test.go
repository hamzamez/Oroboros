package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A BUFFER MADE BY A RULE IS THE RULE'S TABLE (fillrule-2026-12-22): b[k] == f(k) at every index, whatever f is, as a table made whole says of itself. Where f is affine the loop's
// rows say it and where it reads a table the compiler stated it, and an f of neither, a choice between constants or a remainder, was known of a frozen table and not of a `var`.
// A false claim beside the true ones is refused. Planted: PlantFillUnstated, PlantConditionUnmentioned.
func TestABufferIsItsRule(t *testing.T) {
	planted.Beside(t)
	const same = "fn same(a ∈ Array(Int), b ∈ Array(Int) inout) (Array(Int)) where len(a) == 8 && len(b) == 8 && (∀ j ∈ 0..7 : b[j] == a[j]) { b[0] := 0; b }\n"
	src := func(rule, other string) string {
		return same + "export fn f(p ∈ Array(0..8)) (Int) where len(p) == 8 {\n    var b := array { " + rule + " : k ∈ 0..7 }\n    n = same(array { " + other + " : k ∈ 0..7 }, b)\n    n[1]\n}\n"
	}
	const no = "same requires"
	var cases []logicCase
	for _, r := range []string{"k + 1", "if k == 7 { 8 } else { k + 1 }", "if k < 3 { 1 } else { 2 }", "if k < 3 { 1 } else if k < 5 { 2 } else { k }", "k % 3", "if k % 2 == 0 { 4 } else { k }",
		"p[k]", "if k < 3 { p[k] } else { 1 }", "if p[k] > 2 { 2 } else { p[k] }"} {
		cases = append(cases, logicCase{r, src(r, r), ""})
	}
	cases = append(cases,
		logicCase{"another choice's bound", src("if k < 3 { 1 } else { 2 }", "if k < 4 { 1 } else { 2 }"), no},
		logicCase{"another choice's value", src("if k < 3 { 1 } else { 2 }", "if k < 3 { 1 } else { 3 }"), no},
		logicCase{"another remainder", src("k % 3", "k % 4"), no},
		logicCase{"another choice of a table's", src("if k < 3 { p[k] } else { 1 }", "if k < 4 { p[k] } else { 1 }"), no},
		logicCase{"a static table copied", same + "export fn main() (Int) {\n    a = array { if k < 3 { 1 } else { 2 } : k ∈ 0..7 }\n    var b := array { a[k] : k ∈ 0..7 }\n    n = same(a, b)\n    n[1]\n}\n", ""},
	)
	logicAsk(t, cases)
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &eval.PlantFillUnstated, "with what the loop leaves unsaid, a remainder is not known", src("k % 3", "k % 3"), no)
	const choice = "if k < 3 { 1 } else { 2 }"
	logicPlanted(t, &ir.PlantConditionUnmentioned, "with a condition no part of a choice, it is a constant and unsaid", src(choice, choice), no)
}
