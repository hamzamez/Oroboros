package main

import (
	"strings"
	"testing"

	"oroboros/ir"
)

// THE SELECTION'S OTHER OPERATIONS ARE THE THEORY'S ON GO (docs/eshapes-research.md §3): a signed value of E shifted right and
// kept in E is the theory's eshrs, its high digit read signed by sread, where the printer wrote an arithmetic shift of the high
// digit, uint64(int64(h) >> k). cmd/build's TestTheSelectionsOperationsAreTheDoubleWords runs the four.
func TestTheSelectionsOperationsAreTheTheorysOnGo(t *testing.T) {
	const src = "export fn shr(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1) (-2^62..2^62) { ((a * b) >> 5) / 2^60 }\n"
	const printers = "uint64(int64("
	code, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
	if err != nil || strings.Contains(code, printers) {
		t.Fatalf("shr on Go: want the theory's shift, got %v\n%s", err, code)
	}
	ir.PlantDoubleShiftsPrinted = true
	code, err = surfaceGen(t, "go", map[string]string{"p.oro": src})
	ir.PlantDoubleShiftsPrinted = false
	if err != nil || !strings.Contains(code, printers) {
		t.Errorf("with PlantDoubleShiftsPrinted, the printer's shift should be back, so the witness can fail: %v", err)
	}
}
