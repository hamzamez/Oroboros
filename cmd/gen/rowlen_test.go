package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A ROW'S LENGTH IS ITS TABLE'S AT ITS INDEX (ir/prove.go, length; congruence, the book's finding 324): every read of a table value at one index is one
// value, so `len(g[0]) > 0` proves the arm's g[0][0], where `&&` reads the first g[0] inside a choice the arm is not in. A guard on another row proves
// nothing of this one.
func TestARowsLengthIsItsTables(t *testing.T) {
	const proven = "export fn f(g ∈ Array(Array(0..9))) (Int) { if len(g) > 0 && len(g[0]) > 0 { g[0][0] } else { 0 } }\n" +
		"export fn v(g ∈ Array(Array(0..9)), i ∈ 0..5) (Int) { if i < len(g) && len(g[i]) > 0 { g[i][0] } else { 0 } }\n"
	const other = "export fn h(g ∈ Array(Array(0..9)), i ∈ 0..5) (Int) { if i < len(g) && len(g[0]) > 0 && 0 < len(g) { g[i][0] } else { 0 } }\n"
	if _, err := genGo(t, proven); err != nil {
		t.Errorf("a row's length guarded: %v", err)
	}
	if _, err := genGo(t, other); err == nil || !strings.Contains(err.Error(), "0 < len(g[i]) does not follow") {
		t.Errorf("a guard on g[0] proved g[i][0]: %v", err)
	}
	ir.PlantRowLengthsApart = true
	_, err := genGo(t, proven)
	ir.PlantRowLengthsApart = false
	if err == nil || !strings.Contains(err.Error(), "0 < len(g[0]) does not follow") {
		t.Errorf("with each read's length its own, want g[0][0] refused, got %v", err)
	}
}
