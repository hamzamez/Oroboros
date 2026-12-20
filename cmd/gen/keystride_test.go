package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A REALIZATION AT ITS STATIC ARGUMENTS IS ITS INSTANCE THERE (ir.InstanceAt, keystride-2026-12-08): the map's probe on the
// LLVM layer reads a slot's cells at s·slot + j, s = 2 + w the stride the compiler passes as a constant, and staged at it the
// read is proven, s·slot + j <= s·(n − 1) + 1 < s·n <= len(t) with n = len(t) / s by `sdiv`'s `ensure` and slot in [0, n − 1]
// by `and`'s: no clamp. Staged at its header, s is an unknown and s·slot a product no procedure decides. THE PLANTED FAULT stages
// every term at its header: the probe's read is refused, its index not following.
func TestARealizationAtItsStaticArgumentsIsItsInstance(t *testing.T) {
	const src = "use io\n\nexport fn main() {\n    var m := map(64)\n    m[\"a\"] := 1\n    m[\"b\"] := 2\n" +
		"    io.print_int(case m[\"a\"] { 'some(v) -> v; 'none -> 0 })\n}\n"
	if _, err := genWin(t, src); err != nil {
		t.Fatalf("a map keyed by strings on windows: %v", err)
	}
	ir.PlantInstanceUnfixed = true
	defer func() { ir.PlantInstanceUnfixed = false }()
	if _, err := genWin(t, src); err == nil || !strings.Contains(err.Error(), "is an indexing") {
		t.Errorf("staged at its header, the probe's read should not follow; got %v", err)
	}
}
