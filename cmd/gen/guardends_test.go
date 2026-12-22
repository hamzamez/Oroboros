package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// AN EXISTENTIAL IS TRIED AT ITS GUARD'S ENDS (Bradley, Manna and Sipma 2006; specj-2026-12-12): the index set a quantifier over a
// table's reads is instantiated at is never empty. `∃ k ∈ 0..len(t) - 1 : t[k] == r`, the half of a maximum's claim that says it is an
// element, was refused of an `Array(Int)`, whose elements' set gives no read to try; with it goes the whole claim, proven here.
func TestAnExistentialIsTriedAtItsEnds(t *testing.T) {
	prog := func(body string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": body})
		return err
	}
	const maximum = "export fn max(t ∈ Array(Int)) (r ∈ Int) where len(t) > 0\n" +
		"    ensure (∀ k ∈ 0..len(t)-1 : t[k] <= r) && (∃ k ∈ 0..len(t)-1 : t[k] == r)\n{\n" +
		"    loop i = 1, m = t[0] invariant 1 <= i && i <= len(t) && (∀ k ∈ 0..i-1 : t[k] <= m) && (∃ k ∈ 0..i-1 : t[k] == m) {\n" +
		"        i >= len(t) -> m\n        t[i] > m    -> again(i + 1, t[i])\n        else        -> again(i + 1, m)\n    }\n}\n"
	if err := prog(maximum); err != nil {
		t.Errorf("a table's greatest element, one no other exceeds and one of them: %v", err)
	}
	says := func(claim string) string {
		return "export fn f(t ∈ Array(Int)) (Int) where len(t) >= 0 { assert " + claim + "; 1 }\n"
	}
	for _, claim := range []string{
		"∃ k ∈ 0..len(t)-1 : t[k] == t[k]",              // an empty table has no element
		"len(t) > 9 ⇒ ∃ k ∈ 1..len(t)-1 : t[k] == t[0]", // the first may be there once
	} {
		if err := prog(says(claim)); err == nil || !strings.Contains(err.Error(), "an `assert` does not follow") {
			t.Errorf("%s is false, and: %v", claim, err)
		}
	}
	// THE SAME CLAIM BY ITS NEGATION: ¬∀k. φ is ∃k. ¬φ, tried at its ends as that is
	tens := "export fn pair(n ∈ 10..10) (Int) {\n    var t := array { n : _ ∈ 0..1 }\n    assert !(∀ k ∈ 0..1 : t[k] < 10)\n    t[0]\n}\n"
	if err := prog(tens); err != nil {
		t.Errorf("not every one of two tens is below ten: %v", err)
	}
	if err := prog(strings.Replace(tens, "0..1 : t[k] < 10", "1..0 : t[k] < 10", 1)); err == nil {
		t.Error("of no place every claim is so, and its negation was proven")
	}
	ir.PlantEndsByTheSign = true
	err := prog(tens)
	ir.PlantEndsByTheSign = false
	if err == nil || !strings.Contains(err.Error(), "an `assert` does not follow") {
		t.Errorf("with the ends tried by the sign, the negation should not be proven, got %v", err)
	}
	ir.PlantGuardEndsUntried = true
	err = prog(maximum)
	ir.PlantGuardEndsUntried = false
	if err == nil || !strings.Contains(err.Error(), "invariant does not hold on entry") {
		t.Errorf("with the ends untried the maximum's claim should be refused, got %v", err)
	}
}
