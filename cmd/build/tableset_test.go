package main

import (
	"strings"
	"testing"

	"oroboros/core"
)

// THE HISTOGRAM RUNS (callbacks-buffer-research §2): a store indexed by an
// element of a table, h[t[i]] := h[t[i]] + 1, proven by the table's set as a
// formula (TestATablesSetIsAFormula, emit) and run on Go and windows.
func TestTheHistogramRuns(t *testing.T) {
	const src = "use io\n\n" +
		"fn histogram(t ∈ Array(0..15)) {\n" +
		"    var h := array { 0 : _ ∈ 0..15 }\n" +
		"    loop i = 0 {\n" +
		"        i >= len(t) -> h\n" +
		"        else -> { h[t[i]] := h[t[i]] + 1; again(i + 1) }\n" +
		"    }\n}\n\n" +
		"export fn main() {\n" +
		"    h = histogram(array { 3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5 })\n" +
		"    io.print_int(h[1])\n    io.print_int(h[5])\n    io.print_int(h[7])\n}\n"
	for _, target := range []string{"go", "windows"} {
		out, err := buildAndRun(t, src, target, "")
		if err != nil || strings.Join(strings.Fields(out), " ") != "2 3 0" {
			t.Errorf("%s: the histogram: %q, %v; want 2 3 0", target, out, err)
		}
	}
}

// DROPPING A VALUE NEVER DROPS A MARK IT CARRIES: β's weakening of an unread
// argument removes its computation and keeps its obligation marks, which are
// logic (ADR 0049, the IR's L7). A definition's parameter range on a parameter
// its body never reads, `fn g(x ∈ 0..15) { 0 }` at g(i) with i up to 20, and a
// rule's index range on a binder its rule never reads, `array { 0 : k ∈ 0..15 }`
// read at i up to 20, each rode its argument and went with it: a false claim
// accepted, and a read past the table compiled to 0. And A FILL IS THE CONSTANT
// RULE: `array { 7 : _ ∈ 0..15 }` read at an index the program computes was
// (7 i), which no target lowered. THE PLANTED FAULTS restore each.
func TestADroppedArgumentKeepsItsMarks(t *testing.T) {
	const main = "\nexport fn main() {\n    loop k = 0 {\n        k <= 20 -> { io.print_int(f(k)); again(k + 1) }\n        else -> ()\n    }\n}\n"
	const claim = "use io\n\nfn g(x ∈ 0..15) { 0 }\n\nfn f(i ∈ 0..20) (Int) {\n    g(i)\n}\n" + main
	const rule = "use io\n\nfn f(i ∈ 0..20) (Int) {\n    h = array { 0 : k ∈ 0..15 }\n    h[i]\n}\n" + main
	const fill = "use io\n\nfn f(i ∈ 0..20) (Int) {\n    h = array { 0 : _ ∈ 0..15 }\n    h[i]\n}\n" + main
	const fills = "use io\n\nexport fn main() {\n    t = array { 3, 14, 1 }\n    h = array { 7 : _ ∈ 0..15 }\n" +
		"    loop i = 0, s = 0 {\n        i >= len(t) -> io.print_int(s)\n        else -> again(i + 1, s + h[t[i]])\n    }\n}\n"
	for src, why := range map[string]string{claim: "g's parameter x, declared in 0..15", rule: "an index into a table given by a rule",
		fill: "an index into a table given by a rule"} {
		for _, target := range []string{"go", "windows"} {
			// the old's words, or the evaluator's: the parameter's set, the read and what does not follow of it
			if _, err := buildAndRunNoExec(t, src, target); !says(err, why+"|g's parameter x is in 0..15, which is not proven here|[i] is an indexing, and i < 16 does not follow") {
				t.Errorf("%s: an unread argument's mark: %v, want a refusal saying %q", target, err, why)
			}
		}
	}
	for _, target := range []string{"go", "windows"} {
		if out, err := buildAndRun(t, fills, target, ""); err != nil || strings.TrimSpace(out) != "21" {
			t.Errorf("%s: a fill read at an element: %q, %v; want 21", target, out, err)
		}
	}
	defer oldPath()() // the old reducer's marks and fills, which the evaluator does not make: they go at step 5(e1)
	core.PlantDeadMarkDropped = true
	for _, src := range []string{claim, rule} {
		if _, err := buildAndRunNoExec(t, src, "go"); err != nil {
			t.Errorf("with a dropped argument's marks dropped the false program should build: %v", err)
		}
	}
	core.PlantDeadMarkDropped = false
	core.PlantFillApplied = true
	if _, err := buildAndRunNoExec(t, fills, "go"); err == nil || !strings.Contains(err.Error(), "an application of 7") {
		t.Errorf("with a fill read as a rule the lowering should fail again: %v", err)
	}
	core.PlantFillApplied = false
}
