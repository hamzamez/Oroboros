package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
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
