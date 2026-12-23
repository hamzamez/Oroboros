package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A THEORY'S INSTANCE HAS NO HOST (step 5(e2)): an entry point's header is its host's interface, an `Array(Int)` from outside
// a table of ℤ (ADR 0147, 0189 item 3), but the limbs' instances are called by the plan alone, which hands them the
// representation's carrier, digits held in words. Staged by the evaluator through the entry rule, `render`'s numeral was
// `array (int -inf +inf)`, which the final pass does not narrow, beside the program's `array (int 0 16777215)` in one class:
// two types, refused by W5 (PlantTheoryHeaderIsHosts). With the header as written, as the reducer's instances had it, the
// fixed limbs' factorial (0..2^300, base 2^24) prints on windows.
func TestATheorysInstanceHasNoHost(t *testing.T) {
	planted.Beside(t)
	const src = `use win/print
fn fact(n ∈ 0..50) (0..2^300) {
    loop acc = 1, i = 2 { i > n -> acc; else -> again(acc * i, i + 1) }
}
export fn main() {
    print.print_str(decimal(fact(30)))
    print.print_str(decimal(fact(50)))
}
`
	const want = "265252859812191058636308480000000 30414093201713378043612608166064768844377641568960512000000000000"
	if got, err := runOn(t, src, "windows"); err != nil || strings.Join(strings.Fields(got), " ") != want {
		t.Errorf("%q, %v; want %s", got, err, want)
	}
	if !planted.Due(t) {
		return
	}
	// the release's two widths (W11) are compared first and differ too, so they are unread here
	eval.PlantTheoryHeaderIsHosts, ir.PlantReleaseWidthUnread = true, true
	_, err := runOn(t, src, "windows")
	eval.PlantTheoryHeaderIsHosts, ir.PlantReleaseWidthUnread = false, false
	if err == nil || !strings.Contains(err.Error(), "W5") || !strings.Contains(err.Error(), "array int -inf +inf") {
		t.Errorf("planted: %v", err)
	}
}
