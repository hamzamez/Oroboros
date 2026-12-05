package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"oroboros/ir"
)

// THE THEORY'S ORDERS ARE S'S (ir/thlaws.go, reciprocal-2026-12-03): the double word's comparison of a signed value with 0 is
// σ(h) < σ(0), which the reducer leaves as U's order of two translations, u64-of(h + 2⁶³) <ᵤ 2⁶³; the translated order is the
// signed one, so Go reads `v25 < 0`. And the theory's l < 0 at a constant digit 0 is decided by U, 0 being its least element.
// The fault leaves both: the comparison with 2⁶³ and the one with 0.
func TestTheTheorysOrdersAreS(t *testing.T) {
	gen := func() string {
		out := filepath.Join(t.TempDir(), "o.go")
		if err := run("../../targets", filepath.Join("..", "..", "gauntlet", "differential", "cases", "double-word.oro"), "go", out, "gen", "../../lib", false, ""); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		i := strings.Index(text, "func GenCmp")
		return text[i : i+strings.Index(text[i:], "\n}\n")]
	}
	translated, decided := "uint64(9223372036854775808)", "< uint64(0))"
	if useEval {
		// the evaluator reads a − b < 0 as a < b, a law of ℤ's order (ir/difference.go): cmp holds no double word, and no
		// program the evaluator compiles reaches the theory's translated order (owed: one that does, for this witness)
		if cmp := gen(); !regexp.MustCompile(`if \(v0 < v1\)`).MatchString(cmp) {
			t.Errorf("cmp does not compare its operands:\n%s", cmp)
		}
		return
	}
	cmp := gen()
	if strings.Contains(cmp, translated) || strings.Contains(cmp, decided) {
		t.Errorf("cmp keeps U's translated or decided order:\n%s", cmp)
	}
	if !regexp.MustCompile(`if \(v\d+ < 0\)`).MatchString(cmp) { // the high digit read signed, whatever its name
		t.Errorf("cmp does not read the signed order:\n%s", cmp)
	}
	ir.PlantTheoryOrdersKept = true
	defer func() { ir.PlantTheoryOrdersKept = false }()
	if kept := gen(); !strings.Contains(kept, translated) || !strings.Contains(kept, decided) {
		t.Errorf("PlantTheoryOrdersKept: the orders are rewritten still, so this test cannot see the fault:\n%s", kept)
	}
}
