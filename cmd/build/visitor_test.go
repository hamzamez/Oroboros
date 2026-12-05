package main

import (
	"os"
	"strings"
	"testing"

	"oroboros/emit"
)

// A VISITOR'S CALLS ARE ITS ANSWER (ADR 0192): EnumWindows passes each window in
// turn, so its λ counts, keeps and stops as a loop's body does, on both triples.
// What it prints is laws, so it does not depend on which windows there are. A
// law that is false prints 0, or the last test would prove nothing.
func TestAVisitorCountsKeepsAndStops(t *testing.T) {
	b, err := os.ReadFile("../../examples/callbacks/visitor.oro")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	for _, target := range []string{"windows", "windows32"} {
		if out, err := runOn(t, src, target); err != nil || out != "1 1 1 1" {
			t.Errorf("%s: the visitor's laws: %q, %v; want 1 1 1 1", target, out, err)
		}
		// the third law's negation, and a flag kept that is not the one counted
		wrong := strings.Replace(strings.Replace(src, "(k == few))", "(k != few))", 1), "kept[k] := v", "kept[k] := v + 1", 1)
		if out, err := runOn(t, wrong, target); err != nil || out != "1 1 0 0" {
			t.Errorf("%s: the false laws: %q, %v; want 1 1 0 0", target, out, err)
		}
	}
}

// A CELL A λ WRITES STAYS IN ℕ (emit/cellnat.go): the host's calls are a loop the
// program does not see, and the cell's values are its first and what the writes
// wrote, so a store at a counted index owes no clamp. The programs whose cell
// leaves ℕ are refused: a first value below 0, a write that lowers it, a write of
// what the facts do not bound, and a cell a second λ lowers. THE PLANTED FAULT
// says it of every cell, and each of them is then accepted. (The guard -1000 < k
// bounds k - 1 in the word, and proves no store.)
func TestACountedIndexNeedsNoClamp(t *testing.T) {
	prog := func(init, step, more string) string {
		return "use win/print\nuse windows/winuser\n\nexport fn main() {\n" +
			"    var b := array { 0 : _ ∈ 0..2 }\n    var k := " + init + "\n" + more +
			"    ignore(winuser.EnumWindows(fn(h) {\n" +
			"        v = winuser.IsWindowVisible(h)\n" +
			"        if 0 - 1000 < k && k < 3 { b[k] := 7; k := " + step + "; 1 } else { 0 }\n    }))\n" +
			"    print.print_int(b[0] + b[1] + b[2])\n}\n"
	}
	for _, target := range []string{"windows", "windows32"} {
		for _, step := range []string{"k + 1", "if v != 0 { k + 1 } else { 1 + k }", "(k + 1) * 1"} {
			if out, err := runOn(t, prog("0", step, ""), target); err != nil || out != "21" {
				t.Errorf("%s: k := %s: %q, %v; want 21", target, step, out, err)
			}
		}
	}
	lowers := "    ignore(winuser.EnumWindows(fn(h) { if k < 1 { k := 0 - 1; 1 } else { 0 } }))\n"
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for _, c := range []struct{ name, src string }{
		{"a first value below 0", prog("0 - 1", "k + 1", "")},
		{"a write that lowers it", prog("0", "k - 1", "")},
		{"one branch that lowers it", prog("0", "if v != 0 { k + 1 } else { k - 1 }", "")},
		{"a write of a host's integer", prog("0", "v", "")},
		{"a second λ that lowers it", prog("0", "k + 1", lowers)},
	} {
		if _, err := buildAndRunNoExec(t, c.src, "windows"); err == nil || !strings.Contains(err.Error(), "0 <=") || !strings.Contains(err.Error(), "does not follow") {
			t.Errorf("%s: want a refusal at the store's lower end, got %v", c.name, err)
		}
		emit.PlantCellNatUnread = true
		_, err := buildAndRunNoExec(t, c.src, "windows")
		emit.PlantCellNatUnread = false
		if err != nil {
			t.Errorf("%s: with the writes unread the store should be accepted, the fault seen: %v", c.name, err)
		}
	}
}
