package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// AT AN ENTRY POINT, where the caller's tables are the host's integers of any size: compared entry by entry,
// never by Go's slices.Equal, whose equality of *big.Int is the pointers' (the book's finding 189).
func TestTheDiagonalOfAnExportsTableOfZ(t *testing.T) {
	src := func(set string) string {
		return "export fn h(s ∈ Array(" + set + "), t ∈ Array(" + set + ")) (Int) { if s == t { 1 } else { 0 } }\n"
	}
	for _, set := range []string{"0..2^80", "Int"} {
		text, err := onGo(t, src(set))
		if err != nil || strings.Contains(text, "slices.Equal") || !strings.Contains(text, ".Cmp(") {
			t.Errorf("Array(%s): %v, want each entry's own comparison:\n%s", set, err, text)
		}
	}
	if text, err := onGo(t, src("0..9")); err != nil || !strings.Contains(text, "slices.Equal") {
		t.Errorf("a table of words is the host's equality: %v\n%s", err, text)
	}
	ir.PlantDiagonalOfReferences = true
	text, err := onGo(t, src("0..2^80"))
	ir.PlantDiagonalOfReferences = false
	if err != nil || !strings.Contains(text, "slices.Equal") {
		t.Errorf("the references' equality, as before: %v\n%s: the case cannot fail", err, text)
	}
	emit.PlantDiagonalOfWordsOnly = true
	_, err = onGo(t, src("Int"))
	emit.PlantDiagonalOfWordsOnly = false
	if err == nil || !strings.Contains(err.Error(), "but a number is required here") {
		t.Errorf("no diagonal at a table of ℤ: %v, want a table refused where a word is taken: the case cannot fail", err)
	}
}
