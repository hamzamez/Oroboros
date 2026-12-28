package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
	"github.com/hamzamez/oroboros/presburger"
)

const fifty = "30414093201713378043612608166064768844377641568960512000000000000" // 50!

func claimProgram(header, body, call string) string {
	return "use io\n\n" + header + " {\n    " + body + "\n}\n\nexport fn main() { io.print_line(decimal(" + call + ")) }\n"
}

// A CLAIM ABOVE THE WORD IS DECIDED LIKE ANY OTHER (ADR 0179). A result's set
// is a claim, so every finite end of it is an obligation at the definition,
// past int64 included, where it had been read as a premise and its far end
// dropped: `(0..2^80)` over n · n, n ∈ Nat, returned 2⁸² at h(2⁴¹), decided by
// nothing. Decided means proven or refused; nothing is left to the run time.
// To decide such claims the decision is exact past the word: an interval's
// end is an integer of any size (c·(c + n) ≈ 2¹⁹³ was ∞ past 2¹⁹⁰, and
// 3¹⁰⁰ << 77 ≈ 2²³⁶; ℤ's bit operators also fold on closed integers, core's
// TestTheBitOperatorsFoldInTheIntegers); and a product along a loop is bounded
// (Theorem 3): acc · i over i = 2 … n is at most n!, exactly, so `fact`'s
// claim 0..50! is proven and 0..50! − 1 refused.
//
// A FALSE CLAIM WAS PROVEN ON THE WAY: a let-bound constant past int64, read by
// the linear facts as its Horner form wrapped in int64, let the logic prove
// −2²⁰⁰ − 2²⁰⁰ ≥ −2²⁰⁰. A linear term whose arithmetic leaves int64 is now no
// linear term (the old layer's emit/linear.go, deleted, readers-2026-12-10).
//
// THE PLANTED FAULTS: the ends saturating at 2¹⁹⁰ (sq refused); no product
// bound (fact refused). Those of a linear term that wraps, of a far end dropped
// and of a claim left to the run time were the old layer's and went with it: the
// false claims below are refused, and nothing plants why.
func TestAClaimAboveTheWordIsDecided(t *testing.T) {
	square := claimProgram("fn h(n ∈ Nat) (0..2^80)", "n * n", "h(2^41)")
	wide := claimProgram("fn wide(n ∈ 0..2^40) (0..2^80)", "n * n", "wide(2^40)")
	sq := claimProgram("fn sq(n ∈ 0..1000) (0..2^400)",
		"123456789012345678901234567890 * (123456789012345678901234567890 + n)", "sq(1000)")
	bits := claimProgram("fn b(n ∈ 0..1) (-2^300..2^300)",
		"if n == 0 { 3^100 & (0 - 5^60) } else { 3^100 << 77 }", "b(1)")
	// A LET-BOUND CONSTANT PAST INT64: p = 2^200 was read by the linear facts
	// as its Horner form wrapped in int64, and the logic proved −p − p ≥ −2²⁰⁰
	letBound := claimProgram("fn calc(n ∈ 0..2) (-2^200..2^200)", "p = 2^200\n    0 - p - p", "calc(1)")
	fact := func(hi string) string {
		return claimProgram("fn fact(n ∈ 0..50) (0.."+hi+")",
			"loop acc = 1, i = 2 { i > n -> acc; else -> again(acc * i, i + 1) }", "fact(50)")
	}

	if _, err := buildAndRunNoExec(t, square, "go"); err == nil || !strings.Contains(err.Error(), "does not establish") {
		t.Errorf("n · n claimed in 0..2^80 for every n ≥ 0 should be refused: %v", err)
	}
	for _, c := range []struct{ name, src, want string }{
		{"wide", wide, "1208925819614629174706176"},
		{"sq past 2^190", sq, "15241578753238836750495351685992987799847584101109586942100"},
		{"the bit operators", bits, "77881648957737792265020640749699809615271533784026488249668117328822272"},
		{"50! exactly", fact(fifty), fifty},
		{"50! under 2^300", fact("2^300"), fifty},
	} {
		out, err := runOn(t, c.src, "go")
		if err != nil || (c.want != "" && out != c.want) {
			t.Errorf("%s: %q, %v; want %s", c.name, out, err, c.want)
		}
	}
	if _, err := buildAndRunNoExec(t, letBound, "go"); err == nil || !strings.Contains(err.Error(), "does not establish") {
		t.Errorf("−2^200 − 2^200 claimed in −2^200..2^200 should be refused: %v", err)
	}
	if _, err := buildAndRunNoExec(t, fact(fifty+" - 1"), "go"); err == nil || !strings.Contains(err.Error(), "does not establish") {
		t.Errorf("fact claimed under 50! should be refused: %v", err)
	}
	if _, err := buildAndRunNoExec(t, fact("2^200"), "go"); err == nil || !strings.Contains(err.Error(), "does not establish") {
		t.Errorf("fact claimed under 2^200 should be refused: %v", err)
	}

	if !planted.Due(t) {
		return
	}
	for _, f := range []struct {
		name   string
		on     *bool
		src    string
		refuse bool // the fault refuses what is proven; else it accepts what is refused
	}{
		{"the ends saturating at 2^190", &ir.PlantEndsSaturate, sq, true},
		{"no product bound", &ir.PlantNoProductBound, fact("2^300"), true},
	} {
		*f.on, ir.PlantFitUnasked, presburger.PlantCoefficientWord = true, true, true // the prover, asked, knows the product itself
		_, err := buildAndRunNoExec(t, f.src, "go")
		*f.on, ir.PlantFitUnasked, presburger.PlantCoefficientWord = false, false, false
		switch {
		case f.refuse && err == nil:
			t.Errorf("%s: the fault should refuse what is proven", f.name)
		case !f.refuse && err != nil:
			t.Errorf("%s: the fault should accept what is refused: %v", f.name, err)
		}
	}
}
