package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A CLAIM FOLDS ITS NUMERALS, AND ITS ARITHMETIC HAS A MODE (the book's findings 339 and 340, logicrat-2026-12-21): the Vancouver
// index of §9.9 kept in its set by an invariant. Its entry, 1000 - 0 * 0.02 <= 1000.0 && 1000.0 <= 1000, is constants of ℚ, folded as
// the computation folds them; 1000.0 was a symbol of the logic's own, of which nothing was proven. And the invariant assumed at the
// loop's head is computed in the scaled word, its product read by the assumption alone, which the decision left with no mode (W9).
// A false invariant is refused for its true reason, and the program answers a = 1000 − 0.006·i. f's argument is dynamic: called at a
// constant, the loop is run by staging (ADR 0217), and no assumption reaches the IR.
func TestAClaimFoldsItsNumerals(t *testing.T) {
	planted.Beside(t)
	loop := func(inv string) string {
		return "use io\nfn f(n ∈ 0..1000) (Int) {\n    loop i = 0, a = 1000.000\n        invariant " + inv + "\n    {\n        i >= n -> round(Int, a)\n" +
			"        else -> again(i + 1, round(D(3, 0..10^4), a - 0.0056, 'down))\n    }\n}\n" +
			"export fn main() () { loop q = 0 { q > 2 -> (); else -> { ignore(io.print_int(f(q * 500))); again(q + 1) } } }\n"
	}
	src := loop("1000 - i * 0.02 <= a && a <= 1000")
	for _, target := range []string{"go", "windows"} {
		if got, err := runOnMayFail(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != "1000 997 994" {
			t.Errorf("%s answers %q (%v), want 1000 997 994", target, got, err)
		}
	}
	for inv, why := range map[string]string{
		"1000 - i * 0.005 <= a":              "not kept by every `again`",
		"1000 - i * 0.02 <= a && a <= 999.9": "does not hold on entry",
	} {
		if _, err := runOnMayFail(t, loop(inv), "go"); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("the false invariant %s is not refused as %q: %v", inv, why, err)
		}
	}
	// a sum and an order of numerals the prover's grid has too (ir/dgrid.go); a product of two is folded or is nothing
	product := "use io\nexport fn main() () { x = round(F64, 0.75); assert x <= 0.5 * 1.5; ignore(io.print_int(1)) }\n"
	if got, err := runOnMayFail(t, product, "go"); err != nil || strings.TrimSpace(got) != "1" {
		t.Errorf("a product of numerals: %q (%v)", got, err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantLogicRationalSymbol = true
	_, err := runOnMayFail(t, product, "go")
	eval.PlantLogicRationalSymbol = false
	if err == nil || !strings.Contains(err.Error(), "does not follow") {
		t.Errorf("with two numerals not multiplied, the claim is still proven (%v): the test cannot see the fault", err)
	}
	ir.PlantClaimArithmeticUnmoded = true
	_, err = runOnMayFail(t, src, "go")
	ir.PlantClaimArithmeticUnmoded = false
	if err == nil || !strings.Contains(err.Error(), "W9") {
		t.Errorf("with a claim's arithmetic left unmoded, IR_P still verifies (%v): the test cannot see the fault", err)
	}
}
