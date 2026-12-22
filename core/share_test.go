package core

import (
	"fmt"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A REWRITE OF THE BOUND VARIABLES SHARES WHAT IT LEAVES ALONE (bigcompile-2026-12-22). A block of n statements is n λs, each over the rest, and closing or opening one copied all the rest, so making and reading it took n² nodes: 4 GB for 1,600 statements. What is made
// now is of the order of n, so a block twice as long makes about twice as much. Planted: PlantRewriteCopies, four times.
func TestALongFunctionsTermsAreShared(t *testing.T) {
	made := func(n int) float64 {
		return testing.AllocsPerRun(3, func() {
			b := Name("k")
			for i := n; i > 0; i-- { // f(k, x1); x2 = …: each statement reads the name before it
				b = App(Name("then"), App(Name("f"), Name(fmt.Sprint("x", i-1))), Fn([]string{fmt.Sprint("x", i)}, b))
			}
			for b.Kind == KApp { // and is opened from the outside in, as the resolver does
				b = b.Kids[2].Body()
			}
		})
	}
	if a, b := made(150), made(300); b > 2.5*a {
		t.Errorf("a block of 150 statements makes %.0f objects and one of 300 %.0f: more than in proportion", a, b)
	}
	if !planted.Due(t) {
		return
	}
	PlantRewriteCopies = true
	defer func() { PlantRewriteCopies = false }()
	if a, b := made(150), made(300); b < 3*a {
		t.Errorf("PlantRewriteCopies: %.0f and %.0f, the plant unseen", a, b)
	}
}
