package emit_test

import (
	"regexp"
	"strings"
	"testing"
)

// A TABLE OF PRODUCTS, printed by the compiler that ships. At an entry point's boundary it is the host's one table, strided (the
// caller hands one slice); inside a function it is its columns, one table per component (ADR 0189, ρ position by position), where
// the old compiler's FlattenProducts strided it everywhere. These tests asked that pass's arity to travel through `build`, `let`
// and a renamed loop variable; with columns there is no arity to carry, and what is asked is that each component is its own table.

// A PROJECTION AT THE BOUNDARY IS AN UNCURRIED INDEX, and the element width comes through the components. `sp[w][1]` is
// `sp[2w+1]`, and a pair of `0..65535` is a `[]uint16`: the type flattens with the term or the representation is lost.
func TestAProjectionBecomesAStridedIndex(t *testing.T) {
	got, err := compiledCode(t, "go", `export fn f(sp ∈ Array(0..65535 × 0..65535)) (Int) where len(sp) < 1000 {
    loop acc = 0, w = 0 { w >= len(sp) -> acc; else -> again(acc + (sp[w][1] - sp[w][0]), w + 1) }
}`)
	if err != nil {
		t.Fatal(err)
	}
	// The IR numbers its values, so the stride is checked by shape: a uint16
	// slice read at 2w and at 2w + 1.
	for _, want := range []string{`func TF\(v\d+ \[\]uint16\)`, `\(2 \* v\d+\)`, `\(\(2 \* v\d+\) \+ 1\)`} {
		if !regexp.MustCompile(want).MatchString(got) {
			t.Errorf("missing %s:\n%s", want, got)
		}
	}
	// AND THE LENGTH IS IN ELEMENTS, NOT SLOTS. A program that asks how many
	// words there are must not be told how many offsets there are, and getting
	// this wrong is a loop that runs twice as long over half a table.
	if !regexp.MustCompile(`\((v\d+|len\(v\d+\)) / 2\)|\((v\d+|len\(v\d+\)) >> 1\)`).MatchString(got) {
		t.Errorf("the length must be divided by the arity:\n%s", got)
	}
}

// INSIDE A FUNCTION A TABLE OF PRODUCTS IS ITS COLUMNS: a buffer of pairs written in program order, `b[k] := (k + 1, k * 2)`, is
// two tables each written at k, and `b[n][1] - b[n][0]` reads each at n, with no stride; through a helper that returns the table,
// inlined and bound by a name, the same (a column nothing reads is made by nothing, so both are read).
func TestATableOfProductsInsideIsItsColumns(t *testing.T) {
	for what, src := range map[string]string{
		"in program order": "export fn run(n ∈ 0..50) (Int) {\n    var b := array { (0, 0) : _ ∈ 0..n }\n" +
			"    loop k = 0 {\n        k <= n -> { b[k] := (k + 1, k * 2); again(k + 1) }\n" +
			"        else -> b[n][1] - b[n][0]\n    }\n}\n",
		"through a helper": "fn mk(n) {\n    var t := array { (0, 0) : _ ∈ 0..n - 1 }\n" +
			"    loop i = 0 { i >= n -> t; else -> { t[i] := (i, i * 2); again(i + 1) } }\n}\n" +
			"export fn u(n ∈ 1..50) (Int) {\n    sp = mk(n)\n    loop acc = 0, w = 0 { w >= n -> acc; else -> again(acc + sp[w][1] - sp[w][0], w + 1) }\n}\n",
	} {
		got, err := compiledCode(t, "go", src)
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if n := strings.Count(got, "make([]"); n < 2 {
			t.Errorf("%s: want a table per component, found %d:\n%s", what, n, got)
		}
		if regexp.MustCompile(`\(2 \* v\d+\)`).MatchString(got) {
			t.Errorf("%s: a table inside a function is no strided table:\n%s", what, got)
		}
	}
}
