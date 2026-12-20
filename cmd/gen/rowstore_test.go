package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
)

// A STORE INTO A ROW IS REFUSED SAYING SO (eval/eval.go, component; the book's finding 318): a row of a table of tables is a value, and `g[1][2] := 5` wrote into its storage as a
// buffer's: under -checked IR_P did not verify (W7), and without it a bound true of the row was the reason given. A component of a table of tuples is stored, as decided (spec/local.md).
func TestAStoreIntoARowIsRefusedSayingSo(t *testing.T) {
	const row = "export fn f(k ∈ 0..9) (Int) {\n    var g := array { array { 1, 2, 3 }, array { 4, 5, 6 } }\n    g[1][2] := 5\n    g[1][2] + k\n}\n"
	const tuple = "export fn f(k ∈ 0..9) (Int) {\n    var g := array { (1, 2), (3, 4) }\n    g[1][0] := 5\n    k\n}\n"
	for _, checked := range []bool{false, true} {
		gen := func(src string) (string, error) {
			if checked {
				return genChecked(t, "go", src)
			}
			return genGo(t, src)
		}
		if _, err := gen(row); err == nil || !strings.Contains(err.Error(), "a store into one cell of an element of a table, which is a value: a row of a table of tables, whose store is not built") {
			t.Errorf("checked %v: want the row's store refused saying so, got %v", checked, err)
		}
		if _, err := gen(tuple); err != nil {
			t.Errorf("checked %v: a component of a table of tuples: %v", checked, err)
		}
	}
	eval.PlantRowStoredInPlace = true
	_, err := genChecked(t, "go", row)
	eval.PlantRowStoredInPlace = false
	if err == nil || !strings.Contains(err.Error(), "W7") {
		t.Errorf("with a row stored into in place, want IR_P's W7 under -checked, got %v", err)
	}
}
