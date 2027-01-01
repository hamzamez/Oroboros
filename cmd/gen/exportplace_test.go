package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// AN EXPORTED FUNCTION ANSWERS WHAT IS LEFT IN EACH PLACE IT IS LENT, and then its own answer (ADR 0335): a host has no place of the language to lend, and f ∈ T → T × R is what `x ∈ T inout` means.
func TestAnExportAnswersItsPlaces(t *testing.T) {
	planted.Beside(t)
	const p = "set P = record { a ∈ 0..9, b ∈ Bool }\n"
	bump := "export fn f(n ∈ 0..9 inout) () { if n < 9 { n := n + 1 } }\n"
	after := p + "export fn f(k ∈ P, b ∈ Array(0..9) inout, n ∈ 0..300 inout) (String) { if len(b) > 0 { b[0] := k.a }; n := k.a + n / 2; \"x\" }\n"
	table := p + "export fn f(k ∈ P, b ∈ Array(0..9) inout) () { if len(b) > 0 { b[0] := k.a } }\n"
	ask := func(what, src, want string) {
		t.Helper()
		got, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		if err != nil {
			t.Errorf("%s: %v", what, err)
			return
		}
		if !strings.Contains(got, want) {
			t.Errorf("%s: no `%s` in\n%s", what, want, got)
		}
	}
	for _, c := range []struct{ what, src, want string }{
		{"an integer", bump, "(v0 int) int {"},
		{"and the function's own answer", "export fn f(n ∈ 0..9 inout, by ∈ 0..3) (Bool) { if n + by <= 9 { n := n + by; true } else { false } }\n", "(v0 int, v1 int) (int, bool) {"},
		{"a truth value and a text", "export fn f(b ∈ Bool inout, s ∈ String inout) () { b := !b; s := \"x\" }\n", "(v0 bool, v1 string) (bool, string) {"},
		{"a record and an answer", p + "export fn f(k ∈ P inout, n ∈ 0..3) (Int) { k.a := n; n * 2 }\n", "(v0 int, v1 bool, v2 int) (int, bool, int) {"},
		{"a table after a record", table, "(v0 int, v1 bool, v2 []byte) []byte {"},
		{"and an integer", after, "(v0 int, v1 bool, v2 []byte, v3 int) ([]byte, int, string) {"},
	} {
		ask(c.what, c.src, c.want)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantEntryPlaceUndeclared = true
	defer func() { eval.PlantEntryPlaceUndeclared = false }()
	for _, src := range []string{bump, table} {
		if got, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err == nil {
			t.Errorf("PlantEntryPlaceUndeclared: it compiles all the same:\n%s", got)
		}
	}
}
