package main

import (
	"strings"
	"testing"

	"oroboros/presburger"
)

// A PROVEN ASSERTION COSTS NOTHING (presburger.Valid's component): an `assert`
// joins Γ after its point (spec/abstract.md §7), and a closed ∀ in Γ shares no
// symbol with a later goal, so the goal is decided with the hypotheses it
// shares symbols with. Models over disjoint symbols combine, so where the rest
// is satisfiable the answer is the same, and dropping hypotheses is sound
// whatever they are. A comparator's three laws, each proven alone, were
// refused together: the second was decided with the first's ∀ as one more
// block for Cooper's elimination, which ran past its budget. THE PLANTED FAULT
// decides every hypothesis with the goal, and the second law is refused
// again. A false law is refused with or without the component.
func TestAProvenAssertionCostsNothing(t *testing.T) {
	law := func(cmp string) string {
		return "use io\n\nfn cmp(x ∈ 0..999, y ∈ 0..999) (Int) { " + cmp + " }\n\n" +
			"export fn main() {\n" +
			"    assert ∀ x ∈ 0..999 : ∀ y ∈ 0..999 : (cmp(x, y) < 0 ⇔ cmp(y, x) > 0)\n" +
			"    assert ∀ x ∈ 0..999 : ∀ y ∈ 0..999 : ∀ z ∈ 0..999 : (cmp(x, y) > 0 && cmp(y, z) > 0 ⇒ cmp(x, z) > 0)\n" +
			"    assert ∀ x ∈ 0..999 : ∀ y ∈ 0..999 : ∀ z ∈ 0..999 : (cmp(x, y) == 0 ⇒ (cmp(x, z) < 0 ⇔ cmp(y, z) < 0))\n" +
			"    io.print_int(cmp(13, 22))\n}\n"
	}
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": law("x % 10 - y % 10")}); err != nil {
		t.Errorf("the last digit's comparator is a total preorder, each law after the last: %v", err)
	}
	// (x − y) % 10 is antisymmetric and not transitive: c(10, 5) = c(5, 0) = 5, c(10, 0) = 0
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": law("(x - y) % 10")}); err == nil ||
		!strings.Contains(err.Error(), "does not follow") {
		t.Errorf("(x − y) %% 10 is not transitive, and its law should be refused: %v", err)
	}
	defer oldPath()() // the fault is in Valid, the old compiler's route; the evaluator's prover factors by SatisfiesAll itself
	presburger.PlantRelevanceOff = true
	_, err := surfaceGen(t, "go", map[string]string{"p.oro": law("x % 10 - y % 10")})
	presburger.PlantRelevanceOff = false
	if err == nil {
		t.Error("with every hypothesis decided with the goal the second law should be refused: the witness cannot fail")
	}
}
