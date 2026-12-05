package main

import (
	"os"
	"strings"
	"testing"

	"oroboros/core"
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
	b, err := os.ReadFile("../../examples/callbacks/csort.oro")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	const want = "1 1 2 3 3 4 5 5 5 6 9 100"
	if out, err := buildAndRun(t, src, "go", ""); err != nil || strings.Join(strings.Fields(out), " ") != want {
		t.Errorf("counting sort: %q, %v; want %s", out, err, want)
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantBufferHigherNotExpanded = true
	if _, err := buildAndRunNoExec(t, src, "go"); err == nil || !strings.Contains(err.Error(), "R3: the buffer h is mentioned by a function") {
		t.Errorf("with the expansion after the check the histogram should be refused by R3: %v", err)
	}
	core.PlantBufferHigherNotExpanded = false
	core.PlantElementFactErased = true
	if _, err := buildAndRunNoExec(t, src, "go"); err == nil || !strings.Contains(err.Error(), "is a store, defined only on its table's domain") {
		t.Errorf("with the decided claim erased the histogram's store should be refused: %v", err)
	}
	core.PlantElementFactErased = false
}
