package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// WHAT A CELL IS LEFT HOLDING IS CLAIMED (ADR 0197; spec/local.md §5): `x ∈ S inout` lends a place whose every value is in S, the
// caller's after the call as before, so what the body leaves there owes S, as a lent buffer's elements do. The evaluator owed
// nothing of a cell, found when step 5(e1) unpinned componentwrite's assertion: `fn bump(x ∈ 0..5 inout, k ∈ 0..9) { x := k }`
// compiled, and its caller believed x in 0..5. A record's is its fields', and a body that keeps the claim compiles.
func TestWhatACellIsLeftHoldingIsClaimed(t *testing.T) {
	const main = "export fn f(n ∈ 0..9) (Int) { var s := 0\n    z = bump(s, n)\n    z + s\n}\n"
	scalar := "fn bump(x ∈ 0..5 inout, k ∈ 0..9) (0..5) { x := k; 5 }\n" + main
	record := "set P = record { a ∈ 0..5, b ∈ 0..5 }\nfn bump2(s ∈ P inout, k ∈ 0..9) (0..5) { s.b := k; 5 }\n" +
		"export fn f(n ∈ 0..9) (Int) { var s := record { a : 0, b : 0 }\n    z = bump2(s, n)\n    z + s.b\n}\n"
	kept := "fn bump(x ∈ 0..5 inout, k ∈ 0..9) (0..5) { if x + k <= 5 { x := x + k }; 5 }\n" + main
	for what, c := range map[string]struct{ src, says string }{
		"a scalar":   {scalar, "bump, line 1: the body does not establish that what it leaves in the cell it is lent is in 0..5; it leaves [0, 9]"},
		"a record's": {record, "bump2, line 2: the body does not establish that what it leaves in the cell it is lent is in record { a ∈ 0..5, b ∈ 0..5 }"},
	} {
		if _, err := onGo(t, c.src); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: want %q, got %v", what, c.says, err)
		}
	}
	if _, err := onGo(t, kept); err != nil {
		t.Errorf("a body that keeps the claim: %v", err)
	}
	eval.PlantCellLeftUnclaimed = true
	_, err := onGo(t, scalar)
	eval.PlantCellLeftUnclaimed = false
	if err != nil {
		t.Errorf("PlantCellLeftUnclaimed: still refused, so this test cannot see the claim: %v", err)
	}
}
