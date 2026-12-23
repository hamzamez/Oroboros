package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A WORD'S CUBE IS PRINTED ON WINDOWS (K(ℕ*), ADR 0099): a = 2⁶³ − 1 − i, a·a·a past every word and the double word, held
// exactly. A one-pass mul-small(X, k) leaves unread only the widening it replaced by its word k, not X = big-of(k) beside it,
// which it still reads as limbs (PlantBothWideningsDead: X's widening dropped, big-of left a call, and the program refused at
// nat.mul-small's parameter, a table whose elements have no fact; the message had printed the unset fact as [0, 0]). Refused
// on both routes since 2026-12-03, set aside as `ifjoin`'s; its value is Python's.
func TestACubeIsPrintedOnWindows(t *testing.T) {
	planted.Beside(t)
	const src = `use io
export fn main() {
    loop i = 0 {
        i < 3 -> {
            a = 2^63 - 1 - i
            io.print_int(a * a * a)
            again(i + 1)
        }
        else -> ()
    }
}
`
	const want = "784637716923335095224261902710254454442933591094742482943 " +
		"784637716923335094969050127519550606928412983852609306616 " +
		"784637716923335094713838352328846759469232608831604785125"
	for _, target := range []string{"windows", "windows32", "go"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: %q, %v; want %s", target, got, err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantBothWideningsDead = true
	_, err := runOn(t, src, "windows")
	ir.PlantBothWideningsDead = false
	// the widening's fact lost: named at the limb instance's argument by the old realizations, at the comparison that reads
	// the unbounded value by the evaluator's (realgap-2026-12-06)
	if err == nil || !strings.Contains(err.Error(), "argument 1 of nat.mul-small~tok is a table whose elements have no fact") &&
		!strings.Contains(err.Error(), "of [-inf, +inf] against") && !strings.Contains(err.Error(), "cannot be proven to stay inside the word") && !strings.Contains(err.Error(), "where shr is not built") {
		t.Errorf("planted: %v", err)
	}
	// a small constant held as its numeral, read by the last pass as a word: windows32's digits are below 2^32, and nothing says these are
	ir.PlantSmallNumeralAWord = true
	_, err = runOn(t, "use io\nuse os\nexport fn f(q ∈ 1..300) (Int) { x = loop i = 1, x = 1 { i > q -> x; else -> again(i + 1, x * 3) }; y = x + 7; if y > 5 { 1 } else { 2 } }\n"+
		"export fn main() () { n = len(os.Args()); ignore(io.print_int(f(if n < 1 { 1 } else { if n > 300 { 300 } else { n } }))) }\n", "windows32")
	ir.PlantSmallNumeralAWord = false
	if err == nil || !strings.Contains(err.Error(), "its elements are only known to lie in") {
		t.Errorf("planted: a small numeral read as a word: %v", err)
	}
}
