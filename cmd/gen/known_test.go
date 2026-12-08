package main

import (
	"strings"
	"testing"

	"oroboros/ir"
)

// A REFUSAL SAYS WHAT IS KNOWN (ir/known.go, the book's finding 312; hamza, 2026-12-08: "agree"): where a claim does not follow,
// the facts the decision set against it, in the program's names and notation, those connected to the goal's variables through
// the facts, the nearest first, at most eight, and how many more; a bound that is the target word's, and a length's 0 <=, say how
// a value is held and are left out. `t[i]` with `i <= n` and `n <= len(t)` knows 0 <= i, i <= n, n <= len(t), and not that
// i < len(t). THE PLANTED FAULTS: the line unsaid; every fact said, the word's bounds among them.
func TestARefusalSaysWhatIsKnown(t *testing.T) {
	const chain = "export fn get(t ∈ Array(Int), i ∈ Int, n ∈ Int) (Int) where 0 <= i && i <= n && n <= len(t) { t[i] }\n"
	_, err := genGo(t, chain)
	if err == nil || !strings.Contains(err.Error(), "i < len(t) does not follow\n  known: 0 <= i, i <= n, n <= len(t)") {
		t.Errorf("want the facts in the program's names, nearest first; got %v", err)
	}
	if err != nil && strings.Contains(err.Error(), "9223372036854775807") {
		t.Errorf("a bound at the target's word is no fact of the program: %v", err)
	}
	// ten facts, eight said
	const many = "export fn sum(a ∈ 0..100, b ∈ 0..100, c ∈ 0..100, d ∈ 0..100, g ∈ 0..100) (Int) { s ∈ 0..100 = a + b + c + d + g; s }\n"
	if _, err := genGo(t, many); err == nil || !strings.Contains(err.Error(), "(and 2 more)") || strings.Count(err.Error(), ", ") != 7 {
		t.Errorf("want eight facts and (and 2 more); got %v", err)
	}
	ir.PlantKnownUnsaid = true
	_, err = genGo(t, chain)
	ir.PlantKnownUnsaid = false
	if err == nil || strings.Contains(err.Error(), "known:") {
		t.Errorf("under PlantKnownUnsaid no known: line, got %v", err)
	}
	ir.PlantKnownUnfiltered = true
	_, err = genGo(t, chain)
	ir.PlantKnownUnfiltered = false
	if err == nil || !strings.Contains(err.Error(), "9223372036854775807") {
		t.Errorf("under PlantKnownUnfiltered the word's bounds should be said, got %v", err)
	}
}
