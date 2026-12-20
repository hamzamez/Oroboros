package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A TEST NARROWS HOW A VALUE IS HELD (ADR 0234; ir/big.go's narrows). n is any integer, and in the arm that tests it inside the word it is a word: the operations there are the
// host's own. A use as a word asks nothing of
// the value the word was tested of. What is past the word there is computed past it (cmd/build's TestWhatATestNarrowedIsTheInteger).
func TestATestNarrowsHowAValueIsHeld(t *testing.T) {
	const hash = "export fn f(n ∈ Int) (Int) { if n >= 0 && n <= 1000 { (n * 7 + 3) % 11 } else { 0 } }\n"
	const index = "export fn f(n ∈ -9..2^62, t ∈ Array(0..9)) (Int) where len(t) == 10 { y = n * n * n; if y >= 0 && y < 10 { t[y] } else { 0 } }\n"
	out, err := genGo(t, hash)
	if err != nil || !strings.Contains(out, "* 7) + 3) % 11") {
		t.Errorf("want the word's arithmetic in the arm, got %v\n%s", err, out)
	}
	if _, err := genGo(t, index); err != nil {
		t.Errorf("a table read at what its test put inside it, the cube held exactly: %v", err)
	}

	ir.PlantGuardKeepsRow = true
	out, err = genGo(t, hash)
	ir.PlantGuardKeepsRow = false
	if err != nil || strings.Contains(out, "* 7) + 3) % 11") {
		t.Errorf("planted: the arm's arithmetic should be the big integer's: %v\n%s", err, out)
	}
	ir.PlantTaintThroughATest = true
	_, err = genGo(t, index)
	ir.PlantTaintThroughATest = false
	if err == nil || !strings.Contains(err.Error(), "cannot be proven") {
		t.Errorf("planted: the cube left a word for its index's sake should be refused: %v", err)
	}
}
