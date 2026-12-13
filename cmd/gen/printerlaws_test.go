package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oroboros/ir/golang"
	"oroboros/ir/plan"
)

// THE GO PRINTER'S LAWS ARE ITS ALGEBRAS' (the book session's B11, assessment-2026-12-03 §5 item 2): a shift by zero is the
// identity action of (ℕ, +) on a word, and a closed value is a constant wherever it is read, an arm's expression included. The
// book's two listings that showed each: chapter 13's wide sum read its high digit back as `(v17 >> 0)`, and chapter 7's
// `near_half` compared with `(50 + 5)` in the arm the && spells. Go's machine code for both is the same before and after
// (printerlaws-2026-12-03), so each is a change of text alone. Each fault puts its form back.
func TestAPrintersLawsAreItsAlgebras(t *testing.T) {
	gen := func(src, name string) string {
		out := filepath.Join(t.TempDir(), "o.go")
		if err := run("../../targets", filepath.Join("..", "..", "docs", "book", "code", src), "go", out, name, "../../lib", false, ""); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for _, c := range []struct {
		src, name, law, form string
		plant                *bool
	}{
		{"loop/wide-sum.oro", "loop", "a shift by zero", ">> 0)", &golang.PlantShiftByZeroKept},
		// the evaluator folds a closed value in an arm before the printer: limit.oro's `(50 + 5)` meets no fault there (5(e1))
		{"integers/limit.oro", "integers", "a closed value in an arm", "(50 + 5)", nil},
	} {
		if text := gen(c.src, c.name); strings.Contains(text, c.form) {
			t.Errorf("%s: %s still prints %q", c.src, c.law, c.form)
		}
		if c.plant == nil {
			continue
		}
		*c.plant = true
		text := gen(c.src, c.name)
		*c.plant = false
		if !strings.Contains(text, c.form) {
			t.Errorf("%s: with the fault, %q is not printed, so this test cannot see it", c.src, c.form)
		}
	}
}

// AND THE UNSIGNED WORD'S (u128lang-2026-12-13): x & (2^64 − 1) is x where x is a uint64, 0 + x and 0 | x too, and ⌊x / 2^64⌋ is 0.
func TestAnUnsignedWordsLaws(t *testing.T) {
	const src = "export fn f(h ∈ 0..2^64-1, a ∈ 0..2^64-1, y ∈ 1..2^64-1) (0..2^64-1 × 0..2^64-1) { s = a + h; d = (h % y << 64) + a; (s & (2^64 - 1), d % y) }\n"
	ask := func() string {
		out, err := genGo(t, src)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	for _, c := range []struct {
		form  string
		plant *bool
	}{{"uint64(18446744073709551615)", &golang.PlantUnsignedNoLaw}, {">> 64)", &plan.PlantNoAbsorbing}} {
		if out := ask(); strings.Contains(out, c.form) {
			t.Errorf("still prints %q:\n%s", c.form, out)
		}
		*c.plant = true
		out := ask()
		*c.plant = false
		if !strings.Contains(out, c.form) {
			t.Errorf("with the fault, %q is not printed, so this test cannot see it:\n%s", c.form, out)
		}
	}
}
