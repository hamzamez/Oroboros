package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TWO TEXTS ARE EQUAL AS TWO NUMBERS ARE (ir/textno.go): an equation of them is symmetric and transitive, a text put into a table is there, and one the program writes out is no other it writes out.
func TestATextStoredIsThere(t *testing.T) {
	planted.Beside(t)
	const (
		no  = "does not establish its `ensure`"
		put = "export fn f(t ∈ Array(String), n ∈ Nat, x ∈ String) (r ∈ Array(String)) where n < len(t) ensure r[n] == x && (∀ k ∈ 0..len(t) - 1 : k != n ⇒ r[k] == t[k]) { var b := t; b[n] := x; b }"
		row = "set P = record { a ∈ Int, s ∈ String }\nfn g(t ∈ Array(P), x ∈ P) (r ∈ Array(P)) where len(t) > 0 ensure r[0] == x && (∀ k ∈ 1..len(t) - 1 : r[k] == t[k]) { var b := t; b[0] := x; b }\n" + "export fn f(x ∈ String, n ∈ 0..9) (Int) { g(array { record { a : n, s : x }, record { a : 2, s : \"\" } }, record { a : 5, s : x })[1].a }"
		out = "export fn f(x ∈ String) (r ∈ Bool) where x == \"a\" ensure r == false { x == \"b\" }"
	)
	logicAsk(t, []logicCase{
		{"a text stored", put, ""},
		{"a record with a text", row, ""},
		{"symmetric and transitive", "export fn f(a ∈ String, b ∈ String, c ∈ String) (r ∈ Bool) where a == b && c == b ensure r == true { c == a }", ""},
		{"two written out", out, ""},
		{"empty through another", "export fn f(a ∈ String, b ∈ String) (r ∈ Bool) where a == b && b != \"\" ensure r == false { a == \"\" }", ""},
		{"one place read twice", "export fn f(t ∈ Array(String), i ∈ Nat, j ∈ Nat) (r ∈ Bool) where i < len(t) && j < len(t) && i == j ensure r == true { t[i] == t[j] }", ""},
		{"of a choice", "export fn f(a ∈ String, b ∈ String, c ∈ Bool) (r ∈ String) ensure r == a || r == b { if c { a } else { b } }", ""},
		{"a copy by a loop", `export fn f(t ∈ Array(String)) (r ∈ Array(String)) ensure len(r) == len(t) && (∀ k ∈ 0..len(t) - 1 : r[k] == t[k]) {
    var b := array { "" : _ ∈ 0..len(t) - 1 }
    loop i = 0 invariant len(b) == len(t) && 0 <= i && i <= len(t) && (∀ k ∈ 0..i - 1 : b[k] == t[k]) { i >= len(t) -> b; else -> { b[i] := t[i]; again(i + 1) } }
}`, ""},
		// what is not so
		{"another text", "export fn f(t ∈ Array(String), n ∈ Nat, x ∈ String, y ∈ String) (r ∈ Array(String)) where n < len(t) ensure r[n] == y { var b := t; b[n] := x; b }", no},
		{"another place", "export fn f(t ∈ Array(String), n ∈ Nat, x ∈ String) (r ∈ Array(String)) where n < len(t) ensure ∀ k ∈ 0..len(t) - 1 : r[k] == x { var b := t; b[n] := x; b }", no},
		{"no text between two", "export fn f(x ∈ String) (r ∈ Bool) where x != \"a\" ensure r == true { x == \"b\" }", no},
		{"no second text", "export fn f(x ∈ String, y ∈ String) (r ∈ Bool) where x != \"\" && y != \"\" ensure r == true { x == y }", no},
	})
	// and the values said are texts
	logicAsk(t, []logicCase{{"said as texts", "export fn f(x ∈ String, y ∈ String, z ∈ String) (r ∈ Bool) where x != \"\" && y != \"\" && z == \"k\" ensure r == true { x == y || x == z }",
		"known: z == \"k\"\n  false at: x = \"a\", y = \"k\", z = \"k\""}})
	logicPlanted(t, &ir.PlantTextsNamed, "an equation of texts named by its sides", put, no)
	logicPlanted(t, &ir.PlantTextsOneNumber, "every text one number", "export fn f(x ∈ String) (r ∈ Bool) where x == \"a\" ensure r == true { x == \"b\" }", "")
}
