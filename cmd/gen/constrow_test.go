package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A CONSTANT IS THE LITERAL OF THE LEAST ROW THAT HOLDS IT AND ITS USES (ADR 0252). `word` was refused on windows, W6: 2^63 as its
// numeral's sum, made once in the test and once before the branch, is two values to the verifier, and one literal now. `far` was
// taken to ℤ by 2^125 alone, its x, its quotient and its result integers of any size on Go. What they answer is cmd/build's
// TestAConstantOfTwoWordsAnswers.
func TestAConstantIsItsRowsLiteral(t *testing.T) {
	planted.Beside(t)
	const word = "export fn word(a ∈ 0..2^64-1, b ∈ 0..2^64-1) (Int) { x = a * b; if x > 5 && x < 2^63 { x / 2^32 } else { 0 - 1 } }\n"
	const far = "export fn far(a ∈ 0..2^63-1, c ∈ -2^62..2^62) (Int) { x = ((2^31 + c) + (c * a)) - (7 + c); if x > 2^62 && x < 2^125 { x / 2^62 } else { 1 } }\n"
	onWindows := func(src string) (string, error) { return surfaceGen(t, "windows", map[string]string{"p.oro": src}) }
	if code, err := onWindows(word); err != nil || !strings.Contains(code, "i128 %v2, 9223372036854775808") {
		t.Errorf("on windows, want x compared with 2^63 in i128: %v\n%s", err, code)
	}
	if code, err := onWindows(far); err != nil || !strings.Contains(code, "42535295865117307932921825928971026432") || strings.Contains(code, "HeapAlloc") {
		t.Errorf("on windows, want x compared with the literal 2^125: %v\n%s", err, code)
	}
	// 2^125's high digit is 2^61, its low one 0
	if code, err := onGo(t, far); err != nil || strings.Contains(code, "big.") || !strings.Contains(code, "2305843009213693952") {
		t.Errorf("on Go, want two words and the literal's digits: %v\n%s", err, code)
	}
	// AT AN EXPORT the constant is the host's own, as before (ADR 0157)
	if code, err := onGo(t, "export fn k(a ∈ 0..1) (Int) { if a == 0 { 2^125 } else { 2^100 } }\n"); err != nil || !strings.Contains(code, "*big.Int") {
		t.Errorf("a constant an export returns is the host's integer: %v\n%s", err, code)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantConstantPieces = true
	_, err := onWindows(word)
	ir.PlantConstantPieces = false
	if err == nil || !strings.Contains(err.Error(), "W6") {
		t.Errorf("with the numeral's pieces kept, W6 refuses the guard on windows, so the witness can fail; got %v", err)
	}
	ir.PlantEConstantSupply = true
	code, err := onGo(t, far)
	ir.PlantEConstantSupply = false
	if err != nil || !strings.Contains(code, "big.") {
		t.Errorf("with 2^125 supplying ℤ, x is an integer of any size, so the witness can fail: %v\n%s", err, code)
	}
}
