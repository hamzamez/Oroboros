package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A λ DURING A CALL IS A REGION OF THE CALL (ADR 0143), its statements the program's: the words pass converts every flow in it
// into a declared position, as anywhere. In EnumWindows's λ a number past the signed word is made, held in the unsigned word.
// Planted: ir.PlantFnRegionUnworded leaves the λ's region unwalked, and the program is refused. Its first
// witness was a table's size reaching VirtualAlloc's SIZE_T there (owedsweep-2026-12-10); with one allocator (ADR 0244) the
// allocation is its term's, a function of its own, and no host's unsigned parameter is the λ's.
func TestALambdasRegionIsWorded(t *testing.T) {
	const src = "use win/print\nuse windows/winuser\nuse windows/errhandlingapi\n\nexport fn main() {\n" +
		"    print.print_int(winuser.EnumWindows(fn(h) {\n" +
		"        w = errhandlingapi.GetLastError() * 4294967296 + 4294967295\n" +
		"        if w % 7 == 3 { 1 } else { 0 }\n    }))\n}\n"
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src}); err != nil {
		t.Fatalf("a host's unsigned parameter in a callback's λ: want it compiled, got %v", err)
	}
	ir.PlantFnRegionUnworded = true
	_, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
	ir.PlantFnRegionUnworded = false
	// unwalked, the λ's operations past the signed word are no longer held in the unsigned word: the verifier refuses the
	// flow (W5) or the decision the operations
	if err == nil || !strings.Contains(err.Error(), "W5") && !strings.Contains(err.Error(), "cannot be proven to stay inside the word") {
		t.Errorf("ir.PlantFnRegionUnworded: want the λ's unsigned word refused, got %v", err)
	}
}
