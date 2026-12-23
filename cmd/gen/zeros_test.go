package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE MADE OF 0 IS OF NUMBERS (tables.md §14.3; zeros-2026-12-23). A fresh buffer is the host's zeroed memory, so what was never written reads as the zero of what is
// stored: with a text stored, "" where the program says 0.
func TestATableOfZerosIsOfNumbers(t *testing.T) {
	planted.Beside(t)
	of := func(zero, set, x string) string {
		return "export fn f(n ∈ 0..3) (" + set + ") { var b := array { " + zero + " : _ ∈ 0..3 }; b[n] := " + x + "; b[1] }\n"
	}
	text := of("0", "String", `"a"`)
	pair := "export fn f(n ∈ 0..3) (Int) { var b := array { 0 : _ ∈ 0..3 }; b[n] := (1, 2); (x, y) = b[1]; x }\n"
	logicAsk(t, []logicCase{
		{"a number", of("0", "Int", "3"), ""},
		{"a number with a point", "export fn f(n ∈ 0..3) (Array(F64)) { var b := array { 0 : _ ∈ 0..3 }; b[n] := 1.5; b }\n", ""},
		{"a text", text, "f, line 1: this table is made of 0, a number, and its elements are in String"},
		{"a text among texts", of(`""`, "String", `"a"`), ""},
		{"a truth value", of("0", "Bool", "true"), "its elements are in Bool"},
		{"a zero read as a truth value, with nothing stored", "export fn f(n ∈ 0..3) (Bool) { b = array { 0 : _ ∈ 0..3 }; b[n] }\n", "Bool"},
		{"a zero of a buffer read as one", "export fn f(n ∈ 0..3) (Bool) { s = { var b := array { 0 : _ ∈ 0..3 }; b }; s[n] }\n", "its elements are in Bool"},
		{"a truth value among them", of("false", "Bool", "true"), ""},
		{"a pair", pair, "its elements are of 2 values, a tuple or a variant"},
		{"a pair among pairs", "export fn f(n ∈ 0..3) (Int) { var b := array { (0, 0) : _ ∈ 0..3 }; b[n] := (1, 2); (x, y) = b[1]; x }\n", ""},
		{"a record", "export fn f(n ∈ 0..3) (Int) { var b := array { 0 : _ ∈ 0..3 }; b[n] := record { a : 1, b : 2 }; b[1].a }\n", "its elements are a record"},
	})
	logicPlanted(t, &ir.PlantZerosOfAnyKind, "with a table of zeros left to its stores", text, "")
	logicPlanted(t, &ir.PlantZerosOfAnyKind, "with a table of zeros left to its stores, a pair", pair, "")
}
