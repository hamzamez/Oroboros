package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
)

// A CELL'S PRIME IS WHAT THE BODY LEAVES IN IT (the plan's item 5, a cell's x'; j.md §2.4, ADR 0066 item 7): a definition
// lent a cell, `x ∈ S inout`, states in its `ensure` what it leaves there as x', beside x, the value it was given. The
// claim is decided at the definition, so a true one compiles, a false one is refused by its formula, and the cell's set
// holds on the way out too (x ∈ 0..99 with x := x + 1 needs x < 99). THE PLANTED FAULT reads x' as the value before
// the body: the true claim is then refused and a false one, x' == x, proven.
func TestACellsPrimeIsWhatTheBodyLeaves(t *testing.T) {
	prog := func(ensure string) string {
		return "use io\n\nfn bump(x ∈ 0..99 inout) where x < 99 ensure " + ensure + " { x := x + 1 }\n\n" +
			"export fn main(n ∈ 0..50) { var c := n; bump(c); io.print_int(c) }\n"
	}
	if _, err := genGo(t, prog("x' == x + 1")); err != nil {
		t.Errorf("x' == x + 1 refused: %v", err)
	}
	if _, err := genGo(t, prog("x' == x + 2")); err == nil || !strings.Contains(err.Error(), "x'") {
		t.Errorf("x' == x + 2: want a refusal naming x', got %v", err)
	}
	if _, err := genGo(t, prog("x' == x")); err == nil {
		t.Errorf("x' == x proven")
	}
	if _, err := genGo(t, strings.Replace(prog("x' == x + 1"), " where x < 99", "", 1)); err == nil || !strings.Contains(err.Error(), "0..99") {
		t.Errorf("a cell left past its set: want the set's refusal, got %v", err)
	}
	eval.PlantPrimeIsBefore = true
	defer func() { eval.PlantPrimeIsBefore = false }()
	if _, err := genGo(t, prog("x' == x")); err != nil {
		t.Errorf("with x' read before the body, x' == x still refused: %v", err)
	}
}
