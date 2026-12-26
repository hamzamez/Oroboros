package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A LOOP THAT STAGING RUNS COSTS NO MORE THAN ITS BUDGET (eval/loop.go, staticLoop; ADR 0217). Pascal's row made from the row above by a rule is read out of it, and that one out of the one above: 2^i entries at round i, each once now. And a run that is long whatever it is made
// of is left to the program: a loop of some million steps was tried until staging's own limit, and a right program refused for it.
func TestARunThatCostsTooMuchIsCode(t *testing.T) {
	planted.Beside(t)
	const row = `use io
use int
export fn main() () {
    r = loop i = 1, up = array { 1 } {
        i >= 24 -> up
        else -> {
            fn at(j ∈ Int) (Int) { if j < 0 || j >= len(up) { 0 } else { up[j] } }
            again(i + 1, array { at(j - 1) + at(j) : j ∈ 0..i })
        }
    }
    ignore(io.print_line(int.decimal(r[11])))
}
`
	const long = `use io
use int
fn inner(k ∈ 0..4000) (0..1008) { loop j = 0, s = k % 1009 { j >= 3000 -> s; else -> again(j + 1, (s * 31 + j) % 1009) } }
export fn main() () {
    r = loop i = 0, s = 0 { i >= 3500 -> s; else -> again(i + 1, (s * 7 + inner(i)) % 1009) }
    ignore(io.print_line(int.decimal(r)))
}
`
	for _, c := range []struct{ what, src, want string }{{"a row of the row above", row, "1352078"}, {"ten million steps", long, "463"}} {
		if got, err := runOnMayFail(t, c.src, "go"); err != nil || got != c.want {
			t.Errorf("%s: %q, %v, want %s", c.what, got, err, c.want)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRoundsTableAgain, eval.PlantRunWithoutBudget = true, true
	_, err := runOnMayFail(t, row, "go")
	eval.PlantRoundsTableAgain, eval.PlantRunWithoutBudget = false, false
	if err == nil || !strings.Contains(err.Error(), "the step limit") {
		t.Errorf("each entry again at each read: want the step limit, got %v", err)
	}
	eval.PlantRunWithoutBudget = true
	_, err = runOnMayFail(t, long, "go")
	eval.PlantRunWithoutBudget = false
	if err == nil || !strings.Contains(err.Error(), "the step limit") {
		t.Errorf("a run with no budget: want the step limit, got %v", err)
	}
}
