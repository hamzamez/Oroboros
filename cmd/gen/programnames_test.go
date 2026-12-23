package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A REFUSAL NAMES THE PROGRAM'S FUNCTION by the name the program gives it (assessment-2026-12-21 §5): `main2`, never the
// printer's `gen-main2`, and never `main` and a 2, a longer name being said first; where the refusal names it twice, both.
// With the printer's names said, as before, it named gen-main2.
func TestARefusalNamesTheProgramsFunction(t *testing.T) {
	planted.Beside(t)
	const src = "export fn main(x ∈ 0..9) (0..99) { x * x }\nexport fn main2(t ∈ Array(0..9), i ∈ 0..9) (0..9) { t[i] }\n"
	for _, target := range []string{"go", "windows"} {
		got := genErr(t, src, target)
		if !strings.HasPrefix(got, "main2, line 2: ") || strings.Contains(got, "gen-") {
			t.Errorf("%s: %q; want it to begin main2 and to name no gen-", target, firstLine(got))
		}
	}
	if planted.Due(t) {
		eval.PlantPrinterNamesSaid = true
		defer func() { eval.PlantPrinterNamesSaid = false }()
		if got := genErr(t, src, "go"); !strings.HasPrefix(got, "gen-main2, line 2: ") {
			t.Errorf("with the printer's names said: %q; want gen-main2", firstLine(got))
		}
	}
}
