package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A DIVISION OF THE DOUBLE WORD BY A RUN-TIME WORD IS THE THEORY'S ON GO (docs/eshapes-research.md §2): its quotient by divw,
// the guard h < w before the 2-by-1 division, where the printer wrote bits.Div64 alone. cmd/build's
// TestADivisionByAWordIsTheDoubleWords runs it.
func TestADivisionByAWordIsTheTheorysOnGo(t *testing.T) {
	const src = "export fn q(a ∈ 0..2^63-1, w ∈ 4..2^63-1) (0..2^63-1) { (a * 3) / w }\n"
	const guard = "its high digit is not below the divisor"
	code, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
	if err != nil || !strings.Contains(code, guard) || !strings.Contains(code, "bits.Div64") {
		t.Fatalf("q on Go: want the theory's division by a word, got %v\n%s", err, code)
	}
	ir.PlantWordDivisorPrinted = true
	code, err = surfaceGen(t, "go", map[string]string{"p.oro": src})
	ir.PlantWordDivisorPrinted = false
	if err != nil || strings.Contains(code, guard) {
		t.Errorf("with PlantWordDivisorPrinted, the printer's division should be back, so the witness can fail: %v", err)
	}
}
