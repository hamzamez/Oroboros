package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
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
	two := "export fn f(n ∈ 0..3) (Int) { var b := array { (0, false) : _ ∈ 0..3 }; b[n] := (1, true); b[1][0] }\n"
	pair := "export fn f(n ∈ 0..3) (Int) { var b := array { 0 : _ ∈ 0..3 }; b[n] := (1, 2); (x, y) = b[1]; x }\n"
	logicAsk(t, []logicCase{
		{"a number", of("0", "Int", "3"), ""},
		{"a number with a point", "export fn f(n ∈ 0..3) (Array(F64)) { var b := array { 0 : _ ∈ 0..3 }; b[n] := 1.5; b }\n", ""},
		{"a text", text, "f, line 1: this table is made of 0, a number, and what is stored in it here is String"},
		{"a text among texts", of(`""`, "String", `"a"`), ""},
		{"a truth value", of("0", "Bool", "true"), "what is stored in it here is Bool"},
		{"a zero read as a truth value, with nothing stored", "export fn f(n ∈ 0..3) (Bool) { b = array { 0 : _ ∈ 0..3 }; b[n] }\n", "Bool"},
		{"a zero of a buffer read as one", "export fn f(n ∈ 0..3) (Bool) { s = { var b := array { 0 : _ ∈ 0..3 }; b }; s[n] }\n", "its elements are in Bool"},
		{"a truth value among them", of("false", "Bool", "true"), ""},
		{"a pair", pair, "what is stored in it here is (Int, Int)"},
		{"a pair among pairs", "export fn f(n ∈ 0..3) (Int) { var b := array { (0, 0) : _ ∈ 0..3 }; b[n] := (1, 2); (x, y) = b[1]; x }\n", ""},
		{"a pair of zeros of two sets", two, ""},
		{"a pair of zeros, a part of another set", "export fn f(n ∈ 0..3) (Int) { var b := array { (0, false) : _ ∈ 0..3 }; b[n] := (1, 2); b[1][0] }\n", "a table holds values of N × Bool"},
		{"a record", "export fn f(n ∈ 0..3) (Int) { var b := array { 0 : _ ∈ 0..3 }; b[n] := record { a : 1, b : 2 }; b[1].a }\n", "what is stored in it here is record { a ∈ Int, b ∈ Int }"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantZerosOfAnyKind, "with a table of zeros left to its stores", text, "")
	logicPlanted(t, &ir.PlantZerosOfAnyKind, "with a table of zeros left to its stores, a pair", pair, "")
	// (0, false) = 0 of the product, the host's zeroed memory: no loop (the book's finding 350)
	loops := func() int { t.Helper(); return strings.Count(zerosText(t, two), "for ") }
	if n := loops(); n != 0 {
		t.Errorf("a table of a pair of zeros is filled by %d loop(s), which the host's fresh memory has done", n)
	}
	core.PlantZeroPartsFilled = true
	defer func() { core.PlantZeroPartsFilled = false }()
	if loops() == 0 {
		t.Error("with the parts' zeros filled again there is no loop, so this test cannot see the rule")
	}
}

func zerosText(t *testing.T, src string) string {
	t.Helper()
	out, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
