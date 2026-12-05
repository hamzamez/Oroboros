package main

import (
	"testing"

	"oroboros/core"
)

// A STORED RECORD KEEPS ITS PROGRAM'S VARIABLES (the book's finding 191). The pass that places records opens the
// residual by its binders' hints, and reduction leaves two binders of one hint, the outer read under the inner.
func TestAStoredRecordKeepsItsVariables(t *testing.T) {
	const src = `use io
fn k(a) { x = io.print_int(a + 1); a * 100 + x }
export fn main() {
    var ps := array { record { p : 1, q : 2 }, record { p : 3, q : 4 } }
    x = io.print_int(7)
    n = k(x)
    ps[1] := record { p : n, q : 5 }
    ignore(io.print_int(ps[1].p))
}
`
	for _, target := range []string{"go", "node", "java", "windows"} {
		if got, err := runOn(t, src, target); err != nil || got != "7 8 708" {
			t.Errorf("%s: %q, %v; want 7 8 708", target, got, err)
		}
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantRecordsUnhygienic = true
	defer func() { core.PlantRecordsUnhygienic = false }()
	if got, err := runOn(t, src, "go"); err != nil || got != "7 8 808" {
		t.Errorf("with the hints as reduction left them: %q, %v; want the wrong 808: the case cannot fail", got, err)
	}
}
