package emit_test

import (
	"strings"
	"testing"
)

// A POSTCONDITION IS AN OBLIGATION, decided at its definition (ADR 0072, postconditions.md §2): the body's result must lie in
// the set the postcondition denotes, or the program is refused. Each program compiled by the compiler that ships (compileOn).

// ensures is the refusal of src on Go, or nil.
func ensures(t *testing.T, src string) error {
	t.Helper()
	_, err := compileOn(t, "go", src)
	return err
}

// A RANGE IN THE RESULT POSITION IS A GUARANTEE: `(LO..HI)` is `LO <= result && result <= HI`, and the false row is what makes
// the test discriminating.
func TestARangedResultIsChecked(t *testing.T) {
	if err := ensures(t, "export fn sq(n ∈ 0..100) (0..10000) { n * n }"); err != nil {
		t.Errorf("a true ranged result was refused: %v", err)
	}
	if err := ensures(t, "export fn sq(n ∈ 0..100) (0..5) { n * n }"); err == nil || !strings.Contains(err.Error(), "does not establish 0 <= result && result <= 5") {
		t.Errorf("a FALSE ranged result was accepted: %v", err)
	}
}

// A RELATIONAL POSTCONDITION IS DECIDED BY THE LOGIC (ADR 0145, 0148): `r >= n` of `n * n` on 0..100 is outside what an
// interval settles, and the term analysis had passed it "propagated and not proven", the old IR refused it as undecided;
// the compiler that ships proves it, and refuses the false `r <= n`.
func TestARelationalPostconditionIsDecided(t *testing.T) {
	if err := ensures(t, "export fn sq(n ∈ 0..100) (r ∈ Int) ensure r >= n { n * n }"); err != nil {
		t.Errorf("a true relational postcondition was refused: %v", err)
	}
	if err := ensures(t, "export fn sq(n ∈ 0..100) (r ∈ Int) ensure r <= n { n * n }"); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`, result <= n") {
		t.Errorf("a false relational postcondition was not refused: %v", err)
	}
}

// A BOUND PAST THE ENDS' RANGE is read exactly: `result <= 2^200` is met by every finite result, and not by an unbounded one.
func TestABoundPastTheEndsIsExact(t *testing.T) {
	big := "1606938044258990275541962092341162602522202993782792835301376" // 2^200
	if err := ensures(t, "export fn sq(n ∈ 0..100) (r ∈ Int) ensure r <= "+big+" { n * n }"); err != nil {
		t.Errorf("a finite result against 2^200 was refused: %v", err)
	}
	if err := ensures(t, "export fn sq(n ∈ Int) (r ∈ 0..) ensure r <= "+big+" { n * n }"); err == nil || !strings.Contains(err.Error(), "result <= "+big) {
		t.Errorf("an unbounded result was accepted against 2^200: %v", err)
	}
}

// A BIG RESULT'S RANGE IS DECIDED ON THE FACTS (resultclaim-2026-11-02): `(0..)` guarantees 0 <= result, and fib's sum of
// non-negative values establishes it on ℤ's facts, before its value is held above the word.
func TestABigResultRangeIsDecidedOnTheFacts(t *testing.T) {
	src := "export fn fib(n ∈ 0..1000) (0..) {\n    loop a = 0, b = 1, i = 0 { i >= n -> a; else -> again(b, a + b, i + 1) }\n}\n"
	if err := ensures(t, src); err != nil {
		t.Errorf("a big result was refused: %v", err)
	}
}
