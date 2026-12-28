package build

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// checkedProducts stores four products into a table, a sink, so each is a
// word and, unproven, trapped under -checked; the operands are read from a
// table at a loop's counter, so nothing folds. A loop is the dynamic level, which no compiler unrolls; read at literal
// indices, the evaluator folds the product, exact at every size (ADR 0009, 0156), and nothing runs to trap. The counter takes two
// values, so the operands are two entries of the table each and not known: a read at a known index is its entry (intdecimal-2026-12-13).
func checkedProducts(a, b string) string {
	return "use io\n\nexport fn main() {\n    var xs := array { " + a + ", " + b + ", 3, 4, 2, 8589934592, 1, 1 }\n    xs[7] := 1\n" + // written, so its entries are not known (a literal's are, ir/interval.go); the second time round multiplies 2 by 2^33, so the first product is known to be in no word
		"    var t := array { 0, 0, 0, 0 }\n" +
		"    loop k = 0 {\n        k < 2 -> { t[2 * k + 1] := xs[4 * k + 2] * xs[4 * k + 3]; t[2 * k] := xs[4 * k] * xs[4 * k + 1]; again(k + 1) }\n" +
		"        else -> ()\n    }\n" +
		"    io.print_int(t[1])\n    io.print_int(t[0])\n}\n"
}

// A CHECKED FORM FOUND BY SPELLING IS A TERM (templates-research §3, ADR 0089):
// Go's checked operations are terms over its wrapping operations (lang.oro),
// JavaScript's over its rounded results and χ_W (terms.oro, Lemma S),
// inlined where the decision traps, and each agrees with ℤ in the word and
// traps outside it. (−1)·(−2⁶³) is 2⁶³: every target traps, where Go's template
// `t/a != b` printed −2⁶³ (Go's −2⁶³ / −1 is −2⁶³). THE PLANTED FAULT: the term
// left a template, of which there is none: the program is refused.
// (−1)·(−2⁶³) is the witness of the defect the terms found in Go's template.
func TestACheckedFormIsATerm(t *testing.T) {
	wordTables(t)
	cases := []struct {
		name, a, b string
		trap       bool
		wide       bool // operands past JavaScript's word, which refuses them
	}{
		{"(−1)·(−2⁶³), past the word", "-1", "-9223372036854775807 - 1", true, true},
		{"(−2⁶³)·(−1), past the word", "-9223372036854775807 - 1", "-1", true, true},
		{"(−1)·(2⁶³ − 1), inside", "-1", "9223372036854775807", false, true},
		{"2³²·2³¹, past the word", "4294967296", "2147483648", true, false},
		{"2²⁶·2²⁶, inside both words", "67108864", "67108864", false, false},
	}
	for _, c := range cases {
		for _, target := range []string{"go", "js", "java", "windows"} {
			if c.wide && target == "js" {
				continue
			}
			out, trapped, err := runChecked(t, checkedProducts(c.a, c.b), target)
			if err != nil {
				t.Errorf("%s on %s: refused: %v", c.name, target, err)
				continue
			}
			if trapped != c.trap {
				t.Errorf("%s on %s: trapped %v, want %v (printed %q)", c.name, target, trapped, c.trap, out)
			}
		}
	}
	if out, _, err := runChecked(t, checkedProgram("3", "p * p", 5, "p"), "go"); err != nil || out != "1853020188851841" {
		t.Errorf("3^32 on go under -checked: %q, %v; want 1853020188851841", out, err)
	}
	if !planted.Due(t) {
		return
	}
	// on Go and JavaScript, whose checked forms are each a term (lang.oro,
	// terms.oro: on JavaScript over fl(a · b) and χ_W, Lemma S)
	ir.PlantSpelledTermUnread = true
	defer func() { ir.PlantSpelledTermUnread = false }()
	for _, c := range []struct{ target, a, b string }{
		{"go", "-1", "9223372036854775807"}, {"js", "4294967296", "2147483648"}} {
		if _, _, err := runChecked(t, checkedProducts(c.a, c.b), c.target); err == nil {
			t.Errorf("%s: the term left a template: the printer has none, and should refuse the program", c.target)
		}
	}
}
