package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// AN UNSIGNED PARAMETER IS ITS OWN LOW DIGIT (found sweeping the corpus for the expansion's declines, 2026-12-03): an entry
// point's parameter in 0..2^64-1 is typed by its range, which is the unsigned word's row on Go, so the double word's theory
// takes it as the low digit of a natural, its high digit 0. Read by its type's spelling (`u64`) it went through the signed
// row's conversion, and IR_P did not verify: `(a * 3) / 4` with a ∈ 0..2^64-1 was refused on Go since ae15990a, where the
// JVM, windows and JavaScript compiled it.
func TestAnUnsignedParameterIsItsOwnLowDigit(t *testing.T) {
	// a product of two words is the kernel's as it stands (krow-2026-12-03); a sum of E and the parameter takes its digits
	const src = "export fn f(a ∈ 0..2^64-1) (0..2^64-1) { (a * 3 + a) / 8 }\n\n" +
		"export fn g(a ∈ 0..2^64-1) (0..6) { (a * a + a) % 7 }\n"
	code, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
	if err != nil || strings.Contains(code, "big.Int") || !strings.Contains(code, "bits.Mul64") {
		t.Fatalf("on Go: want the theory's digits, no big integer, got %v\n%s", err, code)
	}
	ir.PlantDigitRowBySpelling = true
	_, err = surfaceGen(t, "go", map[string]string{"p.oro": src})
	ir.PlantDigitRowBySpelling = false
	if err == nil || !strings.Contains(err.Error(), "does not verify") {
		t.Errorf("with PlantDigitRowBySpelling, IR_P should not verify, so the witness can fail: %v", err)
	}
}
