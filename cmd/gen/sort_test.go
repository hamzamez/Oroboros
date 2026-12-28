package gen

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// THE LANGUAGE'S SORT FOR A TABLE OF ANY LENGTH (lib/sort.oro, sort-research
// decision 1): an export taking any table compiles on every target, its
// indices proven inside the word with no length known. Two laws carry it:
//   - A GUARD'S OTHER SIDE IS ITS TERM (ir/relate.go): under d < n − lo, the
//     value n − lo unfolded to its atoms, so lo + d < n, and min(n, lo + d)
//     is computed with no intermediate past n;
//   - A DIFFERENCE COMPARED WITH 0 IS ITS TERMS COMPARED (core's
//     differenceCompared): ℤ an ordered group, x − y < 0 ⇔ x < y, so the
//     comparator x − y needs no difference: no BigInt per comparison on
//     JavaScript, no double word on Go.
//
// THE PLANTED FAULTS: the guard's other side opaque, and the sort for a table
// of any length is refused on Go; the difference kept, and JavaScript's
// comparison is a BigInt's again.
func TestTheLanguagesSortTakesATableOfAnyLength(t *testing.T) {
	planted.Beside(t)
	const src = "use sort\n\nexport fn digits(t ∈ Array(-9007199254740991..9007199254740991)) (Array(-9007199254740991..9007199254740991)) {\n" +
		"    sort.by(t, fn(x, y) { x % 10 - y % 10 })\n}\n\n" +
		"export fn ascending(t ∈ Array(-9007199254740991..9007199254740991)) (Array(-9007199254740991..9007199254740991)) {\n    sort.by(t, fn(x, y) { x - y })\n}\n"
	for _, tg := range []string{"go", "js", "java", "windows"} {
		if _, err := surfaceGen(t, tg, map[string]string{"p.oro": src}); err != nil {
			t.Errorf("%s: the sort of a table of any length: %v", tg, err)
		}
	}
	out, err := surfaceGen(t, "js", map[string]string{"p.oro": src})
	if err != nil || strings.Contains(out, "BigInt") {
		t.Errorf("x - y < 0 should be x < y on JavaScript, with no BigInt: %v", err)
	}
	if planted.Due(t) {
		core.PlantDifferenceKept = true
		out, err = surfaceGen(t, "js", map[string]string{"p.oro": src})
		core.PlantDifferenceKept = false
		if err == nil && !strings.Contains(out, "BigInt") {
			t.Error("with the difference kept JavaScript's comparison should be a BigInt's: the witness cannot fail")
		}
		ir.PlantRelateGuardOtherOpaque, ir.PlantFlowAskedAlone = true, true // the second hides it (pastrung-2026-12-28 §4)
		_, err = surfaceGen(t, "go", map[string]string{"p.oro": src})
		ir.PlantRelateGuardOtherOpaque, ir.PlantFlowAskedAlone = false, false
		if err == nil {
			t.Error("with a guard's other side opaque the sort of a table of any length should be refused on Go: the witness cannot fail")
		} else {
			t.Logf("the guard opaque: %v", err)
		}
	}
}
