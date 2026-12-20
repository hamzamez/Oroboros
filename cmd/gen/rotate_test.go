package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A ROTATION BY A VARIABLE IS THE PAIR'S THEORY AT THE RUN'S COUNT (ir/pairs.go, vshl and vshru in targets/theory/double.oro; the book's finding 323): the
// browser holds the unsigned word as two 32-bit digits, and a shift of one by a count known at run time was refused for how it is held. Its answers are
// gauntlet/differential/cases/rotate-variable.oro's, on every target; here the fault refuses it again.
func TestARotationByAVariableIsAPairs(t *testing.T) {
	const src = "export fn rotr(x ∈ 0..2^64-1, r ∈ 0..63) (0..2^64-1) { ((x >> r) | (x << ((64 - r) mod 64))) mod 2^64 }\n"
	gen := func() error {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "p.oro"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return run("../../targets", filepath.Join(dir, "p.oro"), "browser", filepath.Join(dir, "p.js"), "", "../../lib", false, "")
	}
	if err := gen(); err != nil {
		t.Errorf("a rotation by a variable on the browser: %v", err)
	}
	ir.PlantPairShiftByAVariable = true
	err := gen()
	ir.PlantPairShiftByAVariable = false
	if err == nil || !strings.Contains(err.Error(), "not a constant: not built") {
		t.Errorf("with the shift by a variable refused, want it refused, got %v", err)
	}
}
