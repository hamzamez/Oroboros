package emit_test

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A COUNTER SET BACK ENDS (ir/sct.go, changesSize; nested-2026-12-12): the size-change theorem is of any finite set of measures, and a variable
// that rises across one back edge and falls across another has two, p and −p, where one direction was guessed. Loops that never end stay
// unproven, whichever measures they are given.
func TestARestartedCounterEnds(t *testing.T) {
	ends := func(body string) bool {
		t.Helper()
		rep := reportGo(t, "export fn f(t ∈ Array(0..9)) (Bool) where len(t) == 9 {\n    "+body+"\n}")
		return rep.Loops > 0 && rep.Terminates == rep.Loops
	}
	const two = "loop n = 0, k = 0 { n >= 27 -> true; k >= 9 -> again(n + 1, 0); t[k] == 3 -> false; else -> again(n, k + 1) }"
	for _, c := range []struct {
		body string
		want bool
	}{
		{two, true},
		{"loop n = 0, d = 1, k = 0 { n >= 27 -> true; d > 9 -> again(n + 1, 1, 0); k >= 9 -> false; t[k] == d -> again(n, d + 1, 0); else -> again(n, d, k + 1) }", true},
		// k is set back and nothing else moves
		{"loop k = 0, b = true { !b -> true; k >= 9 -> again(0, b); else -> again(k + 1, t[k] != 12) }", false},
		// n moves only where a cell is 3, and k is set back for ever
		{"loop n = 0, k = 0 { n >= 27 -> true; k >= 9 -> again(n, 0); t[k] == 3 -> again(n + 1, k + 1); else -> again(n, k + 1) }", false},
		// k set back by one and forward by one
		{"loop k = 4 { k >= 9 || k <= 0 -> true; t[k] == 3 -> again(k - 1); else -> again(k + 1) }", false},
	} {
		if got := ends(c.body); got != c.want {
			t.Errorf("%s: proven to end %v, want %v", c.body, got, c.want)
		}
	}
	ir.PlantOneOrientation = true
	defer func() { ir.PlantOneOrientation = false }()
	if ends(two) {
		t.Error("with one direction guessed, want the loop unproven")
	}
}
