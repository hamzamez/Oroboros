package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// TWO FUNCTIONS OF ONE CALL HAVE ONE CELL (sharedcell-2026-12-24): what one writes the other may not read as it was before the call. FieldsFuncSeq promises no order of its
// first function's calls, so it is refused; without the read it runs. Before, the program printed 2 where Go's own prints 4.
func TestTwoFunctionsOfOneCallShareACell(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nuse go/strings\nuse go\nexport fn main() {\n    var seen := 0\n    strings.FieldsFuncSeq(\"a1b2c3d\", fn(r) { r == 48 + seen + 1 }, fn(w) { if seen < 9 { seen := seen + 1 } else { () }; true })\n    ignore(io.print_int(seen))\n}\n"
	if _, err := buildOnly(t, src, "go"); err == nil || !strings.Contains(err.Error(), "reads seen, which another function given to the same call writes") {
		t.Errorf("%v; want it refused", err)
	}
	if got, err := runOn(t, strings.Replace(src, "48 + seen + 1", "49", 1), "go"); err != nil || strings.TrimSpace(got) != "2" {
		t.Errorf("%q %v, want 2", got, err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantFunctionsShareNothing = true
	defer func() { eval.PlantFunctionsShareNothing = false }()
	if got, err := runOn(t, src, "go"); err != nil || strings.TrimSpace(got) != "2" {
		t.Errorf("planted: %q %v, want 2, the wrong answer", got, err)
	}
}
