package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A SIZE THAT IS NOT PROVEN IS REFUSED IN A BODY COMPILED APART TOO, by `build` and `run` as by `gen`: the program was built, printed 0 and stopped with an illegal instruction.
func TestABodysSizeIsAskedOfAProgramThatRuns(t *testing.T) {
	closing(t)
	const src = `use io
use os

fn rest(n ∈ 0..100, a ∈ 0..200) (Int) {
    t = alloc(array { i : i ∈ 0..n - a })
    loop i = 0, s = 0 { i >= len(t) -> s; else -> again(i + 1, s + t[i]) }
}

export fn main() {
    k = len(os.Args()) % 50 + 1
    io.print_int(rest(k, 3))
    io.print_int(rest(k, FROM))
}
`
	const no = "cannot be proven to have a size"
	for _, target := range []string{"go", "windows"} {
		if _, err := runOnMayFail(t, strings.Replace(src, "FROM", "k * 3", 1), target); !says(err, no) {
			t.Errorf("on %s a table of fewer than no places is made: %v", target, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantBodysSizeUnasked = true
	_, err := runOnMayFail(t, strings.Replace(src, "FROM", "k * 3", 1), "windows")
	eval.PlantBodysSizeUnasked = false
	if says(err, no) {
		t.Error("it is refused though no body's size is asked")
	}
	// and the entry's sizes are asked while the one body they rest on can be opened, not when the whole way is to be given up
	ir.PlantLentUnrelated = true
	one := openedOf(t, placeInLent, "go", "2 3 6")
	eval.PlantSizeAskedLast = true
	none := openedOf(t, placeInLent, "go", "2 3 6")
	ir.PlantLentUnrelated, eval.PlantSizeAskedLast = false, false
	if one != 1 || none != 0 {
		t.Errorf("%d and %d bodies are opened for a size in the entry, want 1 and 0", one, none)
	}
}
