package build

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// THE CLOSEST PAIR BY SQUARED DISTANCE (ADR 0110): `dist2` claims
// 0..2^63-1 for dx² + dy², differences in ±(2³¹ − 1), true since a square is
// non-negative and 2(2³¹ − 1)² < 2⁶³. A result's claim is decided by the IR's
// intervals (ADR 0072), where x·x for one operand is [m², M²]; the box of two
// independent factors put it below zero, and the claim was refused.
// PlantSquareBox refuses it again. The refinement layer's F12 (0 ≤ x·x) is a
// different procedure, for obligations, and does not decide a result's claim.
func TestTheClosestPairIsComparedBySquares(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	b, err := os.ReadFile("../../examples/num/closest.oro")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	const want = "65"
	for _, target := range []string{"go", "windows"} {
		if got, err := runOnMayFail(t, src, target); err != nil || got != want {
			t.Errorf("%s: want %s, got %q, %v", target, want, got, err)
		}
	}
	for _, target := range []string{"js", "java"} {
		if got, err := runOn(t, src, target); err != nil || got != want {
			t.Errorf("%s: want %s, got %q, %v", target, want, got, err)
		}
	}
	// the evaluator's claims are its prover's too, whose square is x² ≥ |x|: both faults planted there, and its models are not cut by tangents
	ir.PlantSquareBox, ir.PlantSquareAbsUnread, ir.PlantSquareUncut = true, true, true
	_, err = runOnMayFail(t, src, "go")
	ir.PlantSquareBox, ir.PlantSquareAbsUnread, ir.PlantSquareUncut = false, false, false
	if err == nil || !strings.Contains(err.Error(), "dist2") {
		t.Errorf("with the square boxed, dist2's claim should be refused: %v", err)
	}
}
