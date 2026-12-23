package build

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A RULE'S EFFECT HAPPENS ONCE AT EACH INDEX, WHERE THE RULE IS WRITTEN (ruleeffect-2026-12-22, effects.md §2). A table by a rule is staged where it is read, as often as it is read or never, so a rule that prints printed twice or
// not at all, and one that writes a `var` was refused, or lost the write. It is filled where it is written, by the loop a `var`'s table is. One program for a target, each table a line of its own.
func TestARulesEffectHappensOnce(t *testing.T) {
	planted.Beside(t)
	const say = "{ io.print_int(k); k }"
	cases := []struct{ body, want string }{
		{"t = array { " + say + " : k ∈ 0..3 }\n    0", "0 1 2 3 0"},
		{"t = array { " + say + " : k ∈ 0..3 }\n    t[1] + t[1]", "0 1 2 3 2"},
		{"t = alloc(array { " + say + " : k ∈ 0..3 })\n    t[1] + t[1]", "0 1 2 3 2"},
		{"g = fn(k) " + say + "\n    t = array { g(k) : k ∈ 0..3 }\n    t[1] + t[1]", "0 1 2 3 2"},
		{"t = array { said(k) : k ∈ 0..n }\n    t[1]", "0 1 1"},
		{"t = array { { io.print_int(k); (k, 2 * k) } : k ∈ 0..n }\n    (a, b) = t[1]\n    a + b", "0 1 3"},
		{"io.print_int(8)\n    t = array { " + say + " : k ∈ 0..1 }\n    io.print_int(9)\n    t[1]", "8 0 1 9 1"},
		{"sum(array { " + say + " : k ∈ 0..3 })", "0 1 2 3 6"},
		{"var x := 0\n    t = array { { x := x + 1; x } : k ∈ 0..3 }\n    t[0] + t[1] + x * 5", "23"},
		{"var x := 0\n    t = array { { x := x + 1; x } : k ∈ 0..3 }\n    x", "4"},
		{"var x := 0\n    t = alloc(array { { x := 5; k } : k ∈ 0..3 })\n    t[0] + x", "5"},
		{"t = alloc(array { " + say + " : k ∈ 0..3 })\n    7", "0 1 2 3 7"},
		{"t = array { io.print_int(k) : k ∈ 0..1 }\n    len(t)", "0 1 2"},
		{"var x := 0\n    t = array { bump(x) : k ∈ 0..2 }\n    t[0] + t[1] + x * 2", "9"},
		{"var x := 0\n    t = array { { io.print_int(k); x := x + 1; x } : k ∈ 0..1 }\n    t[0] + x * 2", "0 1 5"},
		{"var x := 0\n    t = array { { x := x + 1; (k, x) } : k ∈ 0..n }\n    (a, b) = t[1]\n    a * 100 + b * 10 + x", "122"},
	}
	program := func(cs ...struct{ body, want string }) (src, want string) {
		var b strings.Builder
		b.WriteString("use io\nfn bump(x ∈ 0..100 inout) (Int) { if x < 100 { x := x + 1 } else { () }; x }\nfn said(k ∈ 0..9) (0..9) " + say + "\nfn sum(a ∈ Array(0..9)) (Int) where len(a) <= 9 { loop i = 0, s = 0 { i >= len(a) -> s; else -> again(i + 1, s + a[i]) } }\n")
		var calls, wants []string
		for i, c := range cs {
			fmt.Fprintf(&b, "fn f%d(n ∈ 1..1) (Int) {\n    %s\n}\n", i, c.body)
			calls, wants = append(calls, fmt.Sprintf("io.print_int(f%d(k))", i)), append(wants, c.want)
		}
		b.WriteString("export fn main() { t = alloc(array { 1 }); k = t[0]; if k == 1 { " + strings.Join(calls, "; ") + "; 0 } else { 0 } }\n")
		return b.String(), strings.Join(wants, " ")
	}
	src, want := program(cases...)
	for _, target := range []string{"go", "js", "windows"} {
		if out, err := runOnMayFail(t, src, target); err != nil || strings.Join(strings.Fields(out), " ") != want {
			t.Errorf("%s: %v, %v\nwant %s", target, strings.Fields(out), err, want)
		}
	}
	// and a failure the rule's effect gives is one the table holds (ADR 0262)
	const files = "use os\nexport fn main() { t = array { os.WriteFile(\"unwritten\", utf8_encode(\"b\")) : k ∈ 0..3 }; 0 }\n"
	if _, err := runOnMayFail(t, strings.ReplaceAll(files, "export fn main() {", "fn f() (Int) {")+"export fn main() { ignore(f()); 0 }\n", "go"); err == nil || !strings.Contains(err.Error(), "of a relevant type") {
		t.Errorf("four files written and none looked at: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name string
		p    *bool
		i    int
	}{{"PlantRuleEffectAtReads", &eval.PlantRuleEffectAtReads, 0}, {"PlantHeldFunctionPure", &eval.PlantHeldFunctionPure, 3},
		{"PlantRuleWriteLost", &eval.PlantRuleWriteLost, 10}, {"PlantTableActsDropped", &ir.PlantTableActsDropped, 11}, {"PlantLentUnwritten", &eval.PlantLentUnwritten, 13}} {
		src, want := program(cases[c.i])
		*c.p = true
		out, err := runOnMayFail(t, src, "go")
		*c.p = false
		if err == nil && strings.Join(strings.Fields(out), " ") == want {
			t.Errorf("with %s the answer is still right, so the test cannot fail", c.name)
		}
	}
}
