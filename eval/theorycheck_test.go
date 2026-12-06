package eval_test

import (
	"path/filepath"
	"strings"
	"testing"

	"oroboros/emit"
	"oroboros/ir"
	"oroboros/planted"
)

// THE COMPILER'S LIBRARIES ARE THEORIES CHECKED ONCE, ON EVERY TARGET THEY SERVE (ADR 0035, 0099, 0101; step 4a, the reducer's
// instances deleted). What the old tests asked of each theory by the reducer (ir's TestTheLibraryIsDecidedOnEveryTargetItServes,
// emit's TestTheNumeralsOfAnyLengthCheckAsATheory, TestTheLimbLibraryChecksAsATheory, TestALimbDivisorNeedsItsPrecondition) is
// asked here of the instances a program's call stages, by the evaluator:
//   - every K(ℕ*) operation a plan calls is decided under its parameters' sets on every target whose integers above the word
//     are K(ℕ*), windows and windows32; THE FAULT reads the two-digit lemma on ℤ's operations alone, and windows32's `div` is
//     undecided (P4 would inline it and each program pay: two compiled for over 20 minutes, noend-2026-11-17);
//   - every fixed-limb operation at every width the corpus uses and at the extremes, on every target that takes the rung;
//     THE FAULT states no divisor's `where`, and short division is refused.
func TestTheTheoriesAreCheckedOnceOnTheirTargets(t *testing.T) {
	load := func(name string) *emit.Target {
		t.Helper()
		tg, err := emit.LoadTargetLayers(name, []string{filepath.Join("..", "targets")}, []string{filepath.Join("..", "lib")})
		if err != nil {
			t.Fatal(err)
		}
		return tg
	}
	for _, name := range []string{"windows", "windows32"} {
		tg := load(name)
		if tg.HasBig() || !tg.HoldsZ() {
			t.Fatalf("%s should hold ℤ as K(ℕ*)", name)
		}
		for _, fn := range ir.NatCalled() {
			if _, err := ir.NatCallee(tg, fn); err != nil {
				t.Errorf("%s: an instance a program calls is not decided: %s: %v", name, fn, err)
			}
		}
	}
	for _, name := range []string{"go", "js", "java", "windows"} {
		tg := load(name)
		for _, bits := range []int{54, 201, 1301, 4096} {
			n, lim := emit.LimbWidth(bits)
			for _, fn := range emit.LimbFns() {
				if fn == "to-host" && !tg.HasBig() {
					continue // it names the host's bignum
				}
				if _, err := ir.LimbInstance(tg, fn, n, lim); err != nil {
					t.Errorf("%s at %d bits: %s: %v", name, bits, fn, err)
				}
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantQuotientWordOnly, ir.PlantRepresentationRedecided = true, true
	_, err := ir.NatCallee(load("windows32"), "div") // the instances are memoized by the target: a fresh one
	ir.PlantQuotientWordOnly, ir.PlantRepresentationRedecided = false, false
	if err == nil || !strings.Contains(err.Error(), "not decided") {
		t.Errorf("with the lemma on ℤ's operations alone windows32's div should be undecided, so the check reaches the rule; got %v", err)
	}
	emit.PlantLimbDivisorUnstated = true
	defer func() { emit.PlantLimbDivisorUnstated = false }()
	n, lim := emit.LimbWidth(77) // a width no other case caches
	if _, err := ir.LimbInstance(load("go"), "div-small", n, lim); err == nil {
		t.Error("short division with no divisor's `where` was decided, so the theory's check is vacuous")
	}
}

// A DOUBLE WORD INSTANCE AT A CONSTANT OWES ITS SET (dspec-2026-12-03; emit's TestADoubleWordInstanceAtAConstantOwesItsSet, by
// the reducer until step 4a): fn@x_x_0_0 is the theory's fn partially evaluated at its constant digits; the constant is
// checked against its parameter's set when the instance is staged. divq~7 at a high digit 3 builds; remq~7 at 9 is refused,
// its 2-by-1 division's precondition h < d broken (on Go bits.Div64(9, l, 7) panics). PLANTED: emit.PlantDoubleConstUnowed.
func TestADoubleWordInstanceAtAConstantOwesItsSetStaged(t *testing.T) {
	tg, err := emit.LoadTargetLayers("go", []string{filepath.Join("..", "targets")}, []string{filepath.Join("..", "lib")})
	if err != nil {
		t.Fatal(err)
	}
	if f, err := ir.DoubleInstance(tg, "lts@x_x_0_0"); err != nil || len(f.Params) != 2 {
		t.Fatalf("lts at (0, 0): want an instance of two digits, got %v", err)
	}
	if _, err := ir.DoubleInstance(tg, "divq~7@3_x"); err != nil {
		t.Errorf("divq~7 at a high digit 3: %v", err)
	}
	const why = "is not in its digit's set"
	if _, err := ir.DoubleInstance(tg, "remq~7@9_x"); err == nil || !strings.Contains(err.Error(), why) {
		t.Fatalf("remq~7 at a high digit 9: want %q, got %v", why, err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantDoubleConstUnowed = true
	defer func() { emit.PlantDoubleConstUnowed = false }()
	if _, err := ir.DoubleInstance(tg, "remq~7@8_x"); err != nil && strings.Contains(err.Error(), why) {
		t.Errorf("with PlantDoubleConstUnowed remq~7 at 8 should pass the set's check, so the witness can fail: %v", err)
	}
}
