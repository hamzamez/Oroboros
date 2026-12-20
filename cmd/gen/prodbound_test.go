package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// THEOREM 3 HOLDS AT EVERY ITERATION (ADR 0179; the book's finding 190). The head's fact is of p after each k ≤ B
// back edges, the entry's value and every product between, so it is the greatest of them; and past 2¹⁶ edges the
// largest factor is the last.
func TestAProductsBoundHoldsAtEveryIteration(t *testing.T) {
	zero := "export fn f(n ∈ 0..3) (0..HI) { loop q = 0, p = 5 { q >= n -> p; else -> again(q + 1, p * q) } }\n"
	far := "export fn f(n ∈ 0..70000) (0..1) { loop q = 1, p = 1 { q > n -> p; else -> again(q + 1, p * q) } }\n"
	refused := func(src string) bool {
		_, err := onGo(t, src)
		return err != nil && strings.Contains(err.Error(), "does not establish")
	}
	low := strings.Replace(zero, "HI", "0", 1)
	if !refused(low) {
		t.Errorf("a product by a counter from 0 is 5 at n = 0: want 0..0 refused")
	}
	if !refused(far) {
		t.Errorf("the factorial to 70000: want 0..1 refused")
	}
	if _, err := onGo(t, strings.Replace(zero, "HI", "10", 1)); err != nil {
		t.Errorf("5, 5 · 1 and 5 · 1 · 2 are within 0..10: %v", err)
	}
	ir.PlantLastProductIsTheLargest = true
	if refused(low) {
		t.Errorf("with the last product taken for the largest, 0..0 is still refused: the case cannot fail")
	}
	ir.PlantLastProductIsTheLargest = false
	ir.PlantFirstFactorIsTheLargest = true
	defer func() { ir.PlantFirstFactorIsTheLargest = false }()
	if refused(far) {
		t.Errorf("with the first factor taken for the largest, 0..1 is still refused: the case cannot fail")
	}
}
