package main

import (
	"regexp"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// AN OPERATION OVER RESIDUES IS THE RING'S (gauntlet/results/residue-2026-12-02.md). σ(u) = ((u + 2^63) mod 2^64) − 2^63: the
// words pass converts the difference's operand, a value of U past 2^63, into S by r, which changes its integer, so the
// difference computes the residue of its ℤ result, the ring's operation, `wrap`. Exact, LLVM is told the i64 difference does
// not overflow the signed reading (`nsw`), which it does on the residues, by design: undefined behaviour.
func TestAnOperationOverResiduesIsTheRings(t *testing.T) {
	const src = "export fn sigma(u ∈ 0..2^64-1) (-2^63..2^63-1) { (u + 2^63) mod 2^64 - 2^63 }\n"
	nsw := regexp.MustCompile(`sub nsw i64`)
	code, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
	if err != nil || nsw.MatchString(code) {
		t.Fatalf("σ on windows: want its difference over residues without nsw, got %v\n%s", err, code)
	}
	ir.PlantResidueRedecided = true
	code, err = surfaceGen(t, "windows", map[string]string{"p.oro": src})
	ir.PlantResidueRedecided = false
	if err == nil && !nsw.MatchString(code) {
		t.Errorf("with PlantResidueRedecided, the difference should claim nsw again, so the witness can fail:\n%s", code)
	}
}
