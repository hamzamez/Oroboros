package emit

import (
	"strings"
	"testing"
)

// A DOUBLE WORD INSTANCE AT A CONSTANT OWES ITS SET (gauntlet/results/dspec-2026-12-03.md): fn@x_x_0_0 is the theory's fn
// partially evaluated at its constant digits, λ(the others). fn … c …, normalized. The instance no longer assumes the constant
// parameter's set, so the constant is checked against it when the instance is built: divq~7's high digit is in 0..6, and at 9
// the 2-by-1 division's precondition h < d broken. lts against (0, 0) is the sign of the high digit, two parameters.
func TestADoubleWordInstanceAtAConstantOwesItsSet(t *testing.T) {
	tg, err := LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	inst, err := DoubleFunc(tg, "lts@x_x_0_0")
	if err != nil || len(inst.Sig.Params) != 2 {
		t.Fatalf("lts at (0, 0): want an instance of two digits, got %v, %v", inst, err)
	}
	if _, err := DoubleFunc(tg, "divq~7@3_x"); err != nil {
		t.Errorf("divq~7 at a high digit 3: %v", err)
	}
	// remq~7 at a high digit 9: a remainder is in 0..6 whatever h is, so nothing but the set refuses it, and the kernel's one
	// 2-by-1 division (bits.Div64(9, l, 7) on Go, which panics) would break its precondition h < d
	const why = "is not in its digit's set"
	if _, err := DoubleFunc(tg, "remq~7@9_x"); err == nil || !strings.Contains(err.Error(), why) {
		t.Fatalf("remq~7 at a high digit 9: want %q, got %v", why, err)
	}
	PlantDoubleConstUnowed = true
	defer func() { PlantDoubleConstUnowed = false }()
	if _, err := DoubleFunc(tg, "remq~7@8_x"); err != nil { // another name: an instance's refusal is memoized by it
		t.Errorf("with PlantDoubleConstUnowed, remq~7 at 8 should build, so the witness can fail: %v", err)
	}
}
