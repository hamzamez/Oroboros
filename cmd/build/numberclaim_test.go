package main

import (
	"oroboros/eval"
	"testing"

	"oroboros/ir"
)

// A CLAIM ON A ROUNDING IS DECIDED (numberclaim-2026-11-29): a definition's
// declared result is decided on its body with the numbers of N held as integers,
// as its entry point's are. tax(10^10), 0.08 of it, is 800000000 and not in 0..5.
// PLANTED: the claim decided before the numbers are integers, a rounding's fact
// unset, [0, 0], as it was: the false claim is accepted, and the program prints a
// result its own header denies.
func TestAClaimOnARoundingIsDecided(t *testing.T) {
	program := func(def, call string) string {
		return "use io\n" + def + "\nexport fn main() { io.print_int(" + call + ") }\n"
	}
	const falseClaim = "fn tax(cents ∈ 0..10^12) (0..5) { round(Int, cents * 0.08) }"
	cases := []struct{ name, def, call, want, refused string }{
		{"a false claim", falseClaim, "tax(10^10)", "", "does not establish"},
		{"a false claim under an operation", "fn tax(cents ∈ 0..10^12) (0..5) { round(Int, cents * 0.08) / 3 }", "tax(10^10)", "", "does not establish"},
		{"a false claim past one arm", "fn tax(c ∈ 0..10^12) (0..5) { if c < 3 { 0 } else { round(Int, c * 0.5) } }", "tax(100)", "", "does not establish"},
		{"a true claim", "fn tax(cents ∈ 0..10^12) (0..80000000001) { round(Int, cents * 0.08) }", "tax(10^10)", "800000000", ""},
		{"a clamp", "fn lim(x) (0..255) { round(0..255, x, 'sat) }", "lim(300.5)", "255", ""},
		{"a clamp onto a set past the claim", "fn lim(x) (0..100) { round(0..255, x, 'sat) }", "lim(300.5)", "", "does not establish"},
		{"a rounding its instance owes", "fn r(x) (0..255) { round(0..255, x) }", "r(7.25)", "7", ""},
		{"and a false instance", "fn r(x) (0..255) { round(0..255, x) }", "r(300.5)", "", "inside its set: not proven"},
		// decided per instance, a parameter with no set (ADR 0101): at r(7.25) the claim holds; the old compiler refused it by the
		// rounding's set alone, 0..255 ⊄ 0..100, against its own per-instance rule above
		{"and at one past it", "fn r(x) (0..100) { round(0..255, x) }", "r(200.25)", "", "does not establish|the body's numbers are not"},
	}
	if useEval { // each compiler's verdict while both exist (twopaths_test.go)
		cases = append(cases, struct{ name, def, call, want, refused string }{"a rounding past the claim, at an instance inside it", "fn r(x) (0..100) { round(0..255, x) }", "r(7.25)", "7", ""})
	} else {
		cases = append(cases, struct{ name, def, call, want, refused string }{"a rounding past the claim", "fn r(x) (0..100) { round(0..255, x) }", "r(7.25)", "", "the body's numbers are not"})
	}
	for _, c := range cases {
		out, err := runOn(t, program(c.def, c.call), "go")
		switch {
		case c.refused == "" && (err != nil || out != c.want):
			t.Errorf("%s: %q, %v; want %s", c.name, out, err, c.want)
		case c.refused != "" && !says(err, c.refused):
			t.Errorf("%s: want a refusal saying %q, got %q, %v", c.name, c.refused, out, err)
		}
	}
	func() { // the evaluator's: a parameter with no set decided at an unbounded unknown
		defer newPath()()
		eval.PlantUnstatedAtUnknowns = true
		defer func() { eval.PlantUnstatedAtUnknowns = false }()
		if _, err := runOnMayFail(t, program("fn r(x) (0..255) { round(0..255, x) }", "r(7.25)"), "go"); err == nil {
			t.Error("eval.PlantUnstatedAtUnknowns: r(7.25) still accepted, so this test cannot see it")
		}
	}()
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	ir.PlantClaimBeforeNumbers, ir.PlantRoundingUnset = true, true
	defer func() { ir.PlantClaimBeforeNumbers, ir.PlantRoundingUnset = false, false }()
	if out, err := runOn(t, program(falseClaim, "tax(10^10)"), "go"); err != nil || out != "800000000" {
		t.Errorf("planted, the false claim should be accepted and 800000000 printed, so the test can fail: %q, %v", out, err)
	}
}
