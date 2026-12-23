package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// AN EXPORT'S OWN CLAIM IS ITS HOST CALL'S (eval/entry.go; the book's finding 317, ADR 0232 items 2 and 4): under -checked a claim its body does not establish is run where it is stated, and an
// export's result set and `ensure` were owed by no call: `export fn r(n ∈ 0..1000) (0..255) { n }` was `return v0`, with no note.
func TestAnExportsClaimIsItsHostCalls(t *testing.T) {
	for what, src := range map[string]string{
		"its result's set": "export fn r(n ∈ 0..1000) (0..255) { n }",
		"its ensure":       "export fn r(n ∈ 0..1000) (Int) ensure result < 256 { n }",
	} {
		code, err := genChecked(t, "go", src)
		if err != nil || !strings.Contains(code, "false here: the body does not establish") {
			t.Errorf("%s: %v\n%s", what, err, code)
		}
		eval.PlantExportClaimLost = true
		code, err = genChecked(t, "go", src)
		eval.PlantExportClaimLost = false
		if err == nil && strings.Contains(code, "false here") {
			t.Errorf("%s, with an export's claim owed nowhere: still run, so the test sees nothing", what)
		}
	}
}

// AN EXPORT'S CLAIM IS OWED, checked or not (exportclaim-2026-12-22): a claim left to each call was owed by none where the function is an export, whose call is its host's, so each of these compiled, and Go was given a function whose header is false.
func TestAnExportsClaimIsOwed(t *testing.T) {
	for what, c := range map[string][2]string{
		"false of a constant":            {"export fn f(n ∈ 0..9) (r ∈ Int) ensure r == 7 { 1 }", "does not establish its `ensure`, r == 7"},
		"beside a map's values":          {"export fn f(n ∈ 0..100, m ∈ Map(Int, 0..9)) (0..3) { n }", "does not establish 0 <= result && result <= 3"},
		"an ensure beside a map's":       {"export fn f(m ∈ Map(Int, 0..9)) (r ∈ Int) ensure r == 7 { len(m) }", "does not establish its `ensure`, r == 7"},
		"of a name nothing binds":        {"export fn f(n ∈ 0..9) (r ∈ Int) ensure q == 3 { n }", "q is not bound"},
		"true, beside a map's values":    {"export fn f(n ∈ 0..3, m ∈ Map(Int, 0..9)) (0..3) { n }", ""},
		"true of a constant":             {"export fn f(n ∈ 0..9) (r ∈ Int) ensure r == 7 { 7 }", ""},
		"beside a map's, from its where": {"export fn f(n ∈ 0..100, m ∈ Map(Int, 0..9)) (0..3) where n < 4 { n }", ""},
	} {
		_, err := genGo(t, c[0])
		switch {
		case c[1] == "" && err != nil:
			t.Errorf("%s: refused: %v", what, err)
		case c[1] != "" && (err == nil || !strings.Contains(err.Error(), c[1])):
			t.Errorf("%s: want a refusal saying %q, got %v", what, c[1], err)
		}
		if c[1] == "" || strings.Contains(what, "a map's") || !planted.Due(t) { // a map's values are owed at a call as a table's are, so its definition is proven by itself and left to nobody
			continue
		}
		eval.PlantExportClaimUnasked = true
		_, err = genGo(t, c[0])
		eval.PlantExportClaimUnasked = false
		if err != nil {
			t.Errorf("%s, with the claim owed by no one: still refused, so the test sees nothing: %v", what, err)
		}
	}
}

// WHAT A DEFINITION HANDS BACK IS OF THE SET ITS HEADER SAYS (ADR 0140, 0072; exportclaim-2026-12-22): a body that ends in `()`, or in the other results alone, gives what it was lent beside them, and a header's results were
// claimed of the body's value alone: with one of each, of none, and of a buffer alone, of `()`, which refused a correct program.
func TestWhatIsHandedBackIsOfItsSet(t *testing.T) {
	const w = "w ∈ Array(0..255) inout"
	for what, c := range map[string]struct {
		src, says string
		lost      bool // accepted where the results are claimed of the body's value alone
	}{
		"a number beside it, false": {"export fn f(" + w + ", n ∈ 0..99) (w' ∈ Array(0..255) inout, k ∈ 0..3) where 1 <= len(w) { w[0] := n; n }", "component 2 of its result is in 0..3", true},
		"and of a definition":       {"fn g(" + w + ", n ∈ 0..99) (w' ∈ Array(0..255) inout, k ∈ 0..3) where 1 <= len(w) { w[0] := n; n }\nexport fn f(n ∈ 0..99) (Int) { var b := array { 0 : _ ∈ 0..3 }\n g(b, n) }", "component 2 of its result is in 0..3", true},
		"its own, false":            {"export fn f(" + w + ", n ∈ 0..99) (w' ∈ Array(0..9) inout) where 1 <= len(w) { w[0] := n }", "in Array(0..9)", false},
		"the second's, false":       {"export fn f(v ∈ Array(0..255) inout, " + w + ", n ∈ 0..99) (v' ∈ Array(0..255) inout, w' ∈ Array(0..9) inout) where 1 <= len(w) { w[0] := n }", "component 2 of its result is in", true},
		"its ensure, false":         {"export fn f(" + w + ", n ∈ 0..99) (w' ∈ Array(0..255) inout) where 1 <= len(w) ensure w'[0] == 7 { w[0] := n }", "`w'`(0) == 7", false},
		"its ensure, true":          {"export fn f(" + w + ", n ∈ 0..99) (w' ∈ Array(0..255) inout) where 1 <= len(w) ensure w'[0] == n { w[0] := n }", "", false},
		"a number beside it, true":  {"export fn f(" + w + ", n ∈ 0..99) (w' ∈ Array(0..255) inout, k ∈ 0..3) where 1 <= len(w) { w[0] := n; n % 4 }", "", false},
		"of a definition, true":     {"fn g(" + w + ", n ∈ 0..9) (w' ∈ Array(0..255) inout) where 1 <= len(w) { w[0] := n }\nexport fn f(n ∈ 0..9) (Int) { var b := array { 0 : _ ∈ 0..3 }\n g(b, n)\n b[0] }", "", false},
	} {
		_, err := genGo(t, c.src)
		if c.says == "" && err != nil || c.says != "" && (err == nil || !strings.Contains(err.Error(), c.says)) {
			t.Errorf("%s: want a refusal saying %q, got %v", what, c.says, err)
		}
		if !c.lost || !planted.Due(t) {
			continue
		}
		eval.PlantHandedNotGiven = true
		_, err = genGo(t, c.src)
		eval.PlantHandedNotGiven = false
		if err != nil {
			t.Errorf("%s, claimed of the body's value alone: still refused, so the test sees nothing: %v", what, err)
		}
	}
}
