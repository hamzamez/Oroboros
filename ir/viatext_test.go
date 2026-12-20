package ir

import (
	"testing"

	"github.com/hamzamez/Oroboros/core"
)

// A CHOSEN REALIZATION READS BACK, whatever its name (spec/ir.md §10.4: the text is the printers' whole input). primText writes
// a name holding a mark of the compiler's own as a string, and `go.f<=` holds one, a slot's `=`; the reader took a name only,
// so the first program with a double's `<=` on Go, once Go stated its realizations, did not lower (realizego-2026-12-11).
func TestAChosenRealizationReadsBack(t *testing.T) {
	back := func(via string) string {
		ts, err := core.ReadRaw("(le via " + primText(via) + " %0 %1)")
		if err != nil {
			t.Fatal(err)
		}
		got, rest := viaOf(ts[0].Kids[1:])
		if got != "" && len(rest) != 2 {
			t.Errorf("%s: %d operands left, want 2", via, len(rest))
		}
		return got
	}
	for _, via := range []string{"go.f<", "go.f<=", "go.f>=", "llvm.udiv"} {
		if got := back(via); got != via {
			t.Errorf("via %s reads back as %q", via, got)
		}
	}
	PlantViaUnquoted = true
	defer func() { PlantViaUnquoted = false }()
	if got := back("go.f<="); got != "" {
		t.Errorf("with the name read only unquoted, via go.f<= should not read back, got %q", got)
	}
}
