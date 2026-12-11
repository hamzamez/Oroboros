package main

import (
	"strings"
	"testing"

	"oroboros/ir"
)

// A λ DURING A CALL IS A REGION OF THE CALL (ADR 0143), its statements the program's: the words pass converts every flow in it
// into a declared position, as anywhere. A table made in EnumWindows's λ, of a size known at run time, is allocated and freed
// there, its size reaching VirtualAlloc's SIZE_T. Planted: ir.PlantFnRegionUnworded leaves the λ's region unwalked, and the
// size reaches the host as the signed word, W5 (owedsweep-2026-12-10: TestATableACallbackReadsLivesToItsCall's table is the
// caller's, so it no longer met the rule).
func TestALambdasRegionIsWorded(t *testing.T) {
	const src = "use win/print\nuse windows/winuser\nuse windows/errhandlingapi\n\nexport fn main() {\n" +
		"    print.print_int(winuser.EnumWindows(fn(h) {\n" +
		"        n = errhandlingapi.GetLastError() % 100 + 3\n" +
		"        var b := array { 0 : _ ∈ 0..n }\n" +
		"        b[0] := errhandlingapi.GetLastError() % 2\n" +
		"        s = b[0] + len(b)\n" +
		"        if s > 11 { 1 } else { 0 }\n    }))\n}\n"
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src}); err != nil {
		t.Fatalf("a table in a callback's λ: want it compiled, got %v", err)
	}
	ir.PlantFnRegionUnworded = true
	_, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
	ir.PlantFnRegionUnworded = false
	if err == nil || !strings.Contains(err.Error(), "W5") {
		t.Errorf("ir.PlantFnRegionUnworded: want W5 at the host's SIZE_T, got %v", err)
	}
}
