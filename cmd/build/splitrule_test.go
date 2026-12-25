package build

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A RULE ON A SPLIT DOMAIN IS TWO LOOPS (ADR 0108, ir/splitrule.go), and is the table it was: every form of the test, its end below 0, inside and past the table's, a constant, a
// length, entries that act in their order, and one split in another, against Go, which prints one loop.
func TestARuleOnASplitDomainIsTwoLoops(t *testing.T) {
	planted.Beside(t)
	const digest = `use io
fn digest(t ∈ Array(0..999)) (0..1000002) { loop i = 0, h = 7 { i < len(t) -> again(i + 1, (h * 31 + t[i]) mod 1000003); else -> h } }
fn show(k ∈ 0..99) (0..99) { io.print_int(k); k }
`
	forms := []string{
		"if k < c { k } else { 100 + k }", "if k >= c { k } else { 100 + k }", "if c > k { k } else { 100 + k }", "if c <= k { k } else { 100 + k }",
		"if k < 4 { k } else { 100 + k }", "if k < c { if k < 3 { k } else { 200 + k } } else { 100 + k }",
	}
	var src strings.Builder
	src.WriteString(digest)
	for i, f := range forms {
		fmt.Fprintf(&src, "fn f%d(c ∈ -3..12, n ∈ 0..9) (0..1000002) { digest(array { %s : k ∈ 0..n - 1 }) }\n", i, f)
	}
	src.WriteString("export fn main() {\n")
	for i := range forms {
		fmt.Fprintf(&src, "    io.print_int(loop c = -3, a = 0 { c > 12 -> a; else -> again(c + 1, loop n = 0, b = a { n > 9 -> b; else -> again(n + 1, (b * 17 + f%d(c, n)) mod 1000003) }) })\n", i)
	}
	src.WriteString(`    io.print_int(digest(array { if k < 2 { show(k) } else { show(10 + k) } : k ∈ 0..4 }))
    io.print_line(loop i = 0, s = "" { i == 9 -> s; else -> again(i + 1, s ++ (if i mod 2 == 0 { "" } else { "αb" }) ++ s) })
}
`)
	want := ownedRun(t, "go", src.String(), "")
	if len(strings.Split(want, "\n")) != len(forms)+7 {
		t.Fatalf("on Go: %s", want)
	}
	if got := ownedRun(t, "windows", src.String(), ""); got != want {
		t.Errorf("on windows:\n%.600s\nand Go's:\n%.600s", got, want)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantRuleSidesSwapped = true
	if got := ownedRun(t, "windows", src.String(), ""); got == want {
		t.Error("PlantRuleSidesSwapped: each part is the other's, and it prints the same")
	}
	ir.PlantRuleSidesSwapped = false
}

// And a join of two texts, which windows' target writes by such a rule, is a copy of each, neither asking a length again (concat-2026-12-25).
func TestAJoinIsTwoCopies(t *testing.T) {
	text := func(plants string) (loops, lengths int) {
		t.Helper()
		out := emittedFor(t, "export fn join(a ∈ String, b ∈ String) (String) { a ++ b }\n", "windows", plants)
		return strings.Count(out, "\n.tabbody"), strings.Count(out, "= load i64, ptr %v")
	}
	loops, lengths := text("")
	if loops != 2 {
		t.Errorf("a join is %d loops; want a copy of each text", loops)
	}
	if !planted.Due(t) {
		return
	}
	if one, _ := text("ir.PlantRuleUnsplit"); one != 1 {
		t.Errorf("PlantRuleUnsplit: %d loops", one)
	}
	if _, more := text("ir.PlantSplitLengthAsked"); more <= lengths {
		t.Errorf("PlantSplitLengthAsked: %d lengths read, and %d without it", more, lengths)
	}
}

// A RULE IN TWO PARTS MAKES ITS TABLES: each part's own, where each entry fills a buffer. One part's storage was named by the other's, and windows' text was no text (the clone, ir/decide.go).
func TestARuleInTwoPartsMakesItsTables(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use int
use os
export fn main() () {
  c = len(os.Args()) + 2
  t = array { if k < c { b = { var b := array { 0 : _ ∈ 0..k mod 5 + 3 }; loop i = 0 { i >= 40 -> (); else -> { b[(i * 3 + k) mod len(b)] := (b[i mod len(b)] * 3 + i) mod 1000; again(i + 1) } }; b }; b[k mod len(b)] } else { b = { var b := array { 0 : _ ∈ 0..k mod 5 + 3 }; loop i = 0 { i >= 40 -> (); else -> { b[(i * 7 + k) mod len(b)] := (b[i mod len(b)] * 3 + i) mod 1000; again(i + 1) } }; b }; b[k mod len(b)] } : k ∈ 0..19 }
  ignore(io.print_line(int.decimal(loop i = 0, n = 0 { i >= len(t) || i >= 100 -> n; else -> again(i + 1, (n * 7 + t[i]) mod 100003) })))
}
`
	for _, target := range []string{"go", "windows"} {
		if got, err := runOnMayFail(t, src, target); err != nil || strings.TrimSpace(got) != "32879" {
			t.Errorf("%s: %.300q, %v, want 32879", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantCloneSharesStorage = true
	got, err := runOnMayFail(t, src, "windows")
	ir.PlantCloneSharesStorage = false
	if err == nil {
		t.Errorf("PlantCloneSharesStorage: windows says %q", got)
	}
}
