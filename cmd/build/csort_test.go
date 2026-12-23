package build

import (
	"os"
	"strings"
	"testing"
)

// A DEFINITION OF THE PROGRAM'S IS A BUFFER'S HOST (ADR 0144 for a buffer,
// callbacks-buffer-research step 2): `each(t, fn(x) { h[x] := h[x] + 1 })` is
// expanded before R0–R4 are decided, so the λ's store is a store in each's
// loop, and counting sort's histogram is written by a λ. Its index is proven
// by the parameter's set read at the read x is bound to (ADR 0170), inside a
// call inlined where the call's claim was decided, so the decided claim is a
// fact of the body. examples/callbacks/csort.oro sorts π's digits and 100
// tables, and prints 1 1 2 3 3 4 5 5 5 6 9 and 100. THE PLANTED FAULTS: the
// expansion after the check, which refuses the histogram by R3, and the
// decided claim erased, which refuses its store.
func TestADefinitionIsABuffersHost(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../../examples/callbacks/csort.oro")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	const want = "1 1 2 3 3 4 5 5 5 6 9 100"
	// windows too, where the histogram's definition is kept as a function (ADR 0113): its counts were once refused as
	// past max_len by one (the book's finding 137), which the evaluator's trip bound no longer is
	for _, target := range []string{"go", "windows"} {
		if out, err := buildAndRun(t, src, target, ""); err != nil || strings.Join(strings.Fields(out), " ") != want {
			t.Errorf("counting sort on %s: %q, %v; want %s", target, out, err, want)
		}
	}
}
