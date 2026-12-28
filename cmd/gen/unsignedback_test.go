package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// AN EXACT VALUE COMES BACK INTO THE UNSIGNED WORD (integers.md §1a, u128lang-2026-12-13): ℤ ⇀ U where the value is proven in it, as ℤ ⇀ S since 2026-11-15; and what no word holds
// divided by an unsigned word is such a value, where two words do not hold it either (widequotient-2026-12-28).
func TestAnExactValueComesBackIntoTheUnsignedWord(t *testing.T) {
	const back = "export fn f(a ∈ 0..2^200-1) (0..2^64-1) { a / 2^136 }\n"
	const rem = "export fn f(a ∈ 0..2^64-1, b ∈ 0..2^64-1, y ∈ 1..2^64-1) (0..2^64-1) { (a * 2^100 + b) % y }\n"
	for _, c := range []struct {
		what, src string
		plant     *bool
	}{{"a quotient", back, &ir.PlantNoRetractionOntoU}, {"a remainder", rem, &ir.PlantDivisorPastTheWord}} {
		if out, err := genGo(t, c.src); err != nil || !strings.Contains(out, ".Uint64()") {
			t.Errorf("%s: %v\n%s", c.what, err, out)
		}
		if c.src == rem { // an entry point of windows takes no integer past the words
			if _, err := genWin(t, c.src); err != nil {
				t.Errorf("%s on windows: %v", c.what, err)
			}
		}
		*c.plant = true
		_, err := genGo(t, c.src)
		if *c.plant = false; err == nil {
			t.Errorf("%s: accepted with the rule off", c.what)
		}
	}
}

// A LONG DIVISION'S STEP IS A DIGIT (Knuth, TAOCP 2 §4.3.1; ir/interval.go's numeralQuotient): (r·B + a) / y < B where r is a remainder by y, with no test to say r < y, so the
// 2-by-1 division of the machine computes it. The fault wants the test.
func TestALongDivisionsStepIsADigit(t *testing.T) {
	const step = "export fn f(h ∈ 0..2^64-1, a ∈ 0..2^64-1, y ∈ 1..2^64-1) (0..2^64-1) { ((h % y << 64) + a) / y }\n"
	if out, err := genGo(t, step); err != nil || !strings.Contains(out, "bits.Div64") || strings.Contains(out, "big.") {
		t.Errorf("want the machine's division alone: %v\n%s", err, out)
	}
	ir.PlantQuotientRemainderUnread, ir.PlantFitUnasked = true, true // the prover has it by the quotient's law
	_, err := genGo(t, step)
	ir.PlantQuotientRemainderUnread, ir.PlantFitUnasked = false, false
	if err == nil {
		t.Error("planted: the quotient should not be known a digit")
	}
}
