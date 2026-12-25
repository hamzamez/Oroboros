package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// TWO TAGS OF ONE NUMBER ARE NOT ONE VALUE (the raylib session's wall 6, 2026-12-25). The halves of a pair have 1 and 0 in the two arms of a choice, and were joined into one variable, of the first half's set: the second,
// taken apart, was refused as a value of the first's. And a number that agrees with a tag is no tag.
func TestAPairOfTwoVariants(t *testing.T) {
	planted.Beside(t)
	const src = `use io
set Phase = 'falling ∪ 'melting(0..24)
set Event = 'quiet ∪ 'melt(0..4)
fn settle(n ∈ 0..4) (Phase, Event) { if n >= 1 { ('melting(24), 'melt(n)) } else { ('falling, 'quiet) } }
fn count(n ∈ 0..4) (Event, 0..1) { if n >= 1 { ('melt(n), 1) } else { ('quiet, 0) } }
export fn main() {
    loop n = 0 {
        n > 2 -> ()
        else -> {
            (p, e) = settle(n)
            (_, k) = count(n)
            ignore(io.print_line(decimal((case e { 'quiet -> 0; 'melt(k) -> k }) + (case p { 'falling -> 10; 'melting(m) -> m }) + 100 * k)))
            again(n + 1)
        }
    }
}
`
	for _, target := range []string{"go", "browser", "windows"} {
		if out, err := runOn(t, src, target); err != nil || out != "10 125 126" {
			t.Errorf("%s: %q, %v", target, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantTagsOfTwoSetsShared = true
	defer func() { eval.PlantTagsOfTwoSetsShared = false }()
	if _, err := runOn(t, src, "go"); err == nil {
		t.Error("the two halves' tags joined into one: nothing is refused")
	}
}
