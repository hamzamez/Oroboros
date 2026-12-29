package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A BODY IS CHOSEN BY THE SET GIVEN (ADR 0314, eval/inclusion.go): S ⊆ T, asked in a condition, is a truth value known while compiling, and each claim below holds of one answer alone.
func TestABodyIsChosenByTheSetGiven(t *testing.T) {
	planted.Beside(t)
	const sets = "set Row = record { a ∈ 0..9, b ∈ Bool }\nset Wide = record { a ∈ 0..99, b ∈ Bool }\nset Even = set { k ∈ 0..99 : k mod 2 == 0 }\nset C = 'red ∪ 'green\nset D = 'one ∪ 'two\nset Tenths = D(1, 0..10)\n"
	const row = "record { a : 1, b : true }"
	is := func(ask, given, want string) string {
		return sets + "fn f(S, T, x ∈ S, y ∈ T) (Int) { if " + ask + " { 1 } else { 0 } }\nexport fn g(n ∈ Nat) (Int) { r = f(" + given + "); assert r == " + want + "; r }"
	}
	const small, rows, unsure = "0..9, 0..99, 1, 1", "Row, Wide, " + row + ", " + row, "is not known: inclusion is decided of sets of numbers"
	logicAsk(t, []logicCase{
		{"a range in a wider one", is("S ⊆ T", small, "1"), ""},
		{"and the other way", is("T ⊆ S", small, "0"), ""},
		{"ℕ in ℤ", is("S ⊆ T", "Nat, Int, 1, 1", "1"), ""},
		{"ℤ in ℕ", is("S ⊆ T", "Int, Nat, 1, 1", "0"), ""},
		{"texts in ℤ", is("S ⊆ T", `String, Int, "a", 1`, "0"), ""},
		{"rows, part by part", is("S ⊆ T", rows, "1"), ""},
		{"and the other way", is("T ⊆ S", rows, "0"), ""},
		{"a record written there", is("S ⊆ record { a ∈ Nat, b ∈ Bool }", rows, "1"), ""},
		{"of other parts", is("S ⊆ record { a ∈ Nat, c ∈ Bool }", rows, "0"), ""},
		{"tables", is("Array(S) ⊆ Array(0..50)", small, "1"), ""},
		{"integers in tenths", is("S ⊆ Tenths", small, "1"), ""},
		{"and past their end", is("T ⊆ Tenths", small, "0"), ""},
		{"integers in the doubles", is("S ⊆ F64 && T ⊆ F64", small, "1"), ""},
		{"all of them in the doubles", is("S ⊆ F64", "Int, Int, 1, 1", "0"), ""},
		{"a product", is("S × T ⊆ Int × (0..9)", small, "0"), ""},
		{"a condition that is a range", is("S ⊆ set { k ∈ 0..99 : k > 5 }", small, "0"), ""},
		{"in connectives", is("!(S ⊆ T) || S ⊆ 0..5", small, "0"), ""},
		{"beside a test of a run", strings.Replace(is("S ⊆ 0..9 && x > 0", small, "1"), "assert r == 1; ", "", 1), ""},
		{"a condition that is none", is("S ⊆ Even", small, "1"), "has a condition no range says"},
		{"an end only a run knows", is("S ⊆ 0..x", small, "1"), "ends at what only a run knows"},
		{"two variants, a tag being of one", is("S ⊆ T", "C, D, 'red, 'one", "0"), ""},
		{"a union of ranges", is("S ⊆ 0..9 ∪ 20..30", small, "1"), unsure},
		{"no set", is("x ⊆ T", small, "1"), "x is none"},
		{"outside a condition", strings.Replace(is("b", small, "1"), "{ if b", "{ b = S ⊆ T; if b", 1), "`⊆` is inclusion"},
	})
	if !planted.Due(t) {
		return
	}
	eval.PlantInclusionTurned = true
	if err := logicGen(t, is("S ⊆ T", small, "0")); err != nil {
		t.Errorf("each answered the other way: %v; want a range not in a wider one", err)
	}
	eval.PlantInclusionTurned = false
	// ONE THAT LOOKS AT ITS SET IS NOT PROVEN AT TEXTS (free), where its body is the other; nor is one that names it.
	const asked = "set Row = record { a ∈ Int, b ∈ Bool }\nfn f(S, x ∈ S, n ∈ Nat) (r ∈ Int) ensure r == n { if S ⊆ Row { n + 1 } else { n } }\nexport fn g(n ∈ 0..9) (Int) { f(Row, " + row + ", n) }"
	const named = "set Row = record { a ∈ Int, b ∈ Bool }\nfn h(S, x ∈ S, n ∈ Nat) (Int) { if S ⊆ Row { n + 1 } else { n } }\nfn f(S, x ∈ S, n ∈ Nat) (r ∈ Int) ensure r == n { h(S, x, n) }\nexport fn g(n ∈ 0..9) (Int) { f(Row, " + row + ", n) }"
	for what, src := range map[string]string{"itself": asked, "in a definition it names": named} {
		if err := logicGen(t, src); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`") {
			t.Errorf("asked %s: %v; want its promise refused", what, err)
		}
	}
	eval.PlantAskedOfTexts = true
	defer func() { eval.PlantAskedOfTexts = false }()
	if err := logicGen(t, asked); err != nil {
		t.Errorf("proven at texts: %v; want it taken", err)
	}
}
