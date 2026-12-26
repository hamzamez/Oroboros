package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// TestAKnownLoopIsRunBesideACell: a loop over what is known is run while compiling whatever else the program has changed by then, and one that writes a cell not known, by whatever name, is code.
func TestAKnownLoopIsRunBesideACell(t *testing.T) {
	const beside = `use io
use os
fn asked(o ∈ Int) (r ∈ Int) where 0 <= o { o }
fn called(b, x) { loop i = 0 { i >= len(b) -> 0 - 1; b[i] == x -> i; else -> again(i + 1) } }
export fn main() {
    var t := array { 0 : _ ∈ 0..9 }
    t[len(os.Args()) % 2] := 3
    var c := len(os.Args()) % 2
    ignore(io.print_int(asked(called(array { 4, 5, 6 }, 5)) + t[0] + t[1] + (c - c)))
}
`
	// the loop's own numbers are known, and a round writes a cell that is not by a function a record holds
	const writes = `use io
use os
export fn main() {
    var c := len(os.Args()) % 2
    r = record { put : fn(x) { c := x } }
    n = loop i = 0 { i >= 3 -> i; else -> { r.put(i + 5); again(i + 1) } }
    ignore(io.print_int(n * 10 + c))
}
`
	answersOn(t, beside, "4", "go", "windows")
	answersOn(t, writes, "37", "go", "windows")
	if !planted.Due(t) {
		return
	}
	eval.PlantCellInScopeKeepsALoop = true
	got, ok := answeredOn(t, beside, "!0 <= o", "go")
	eval.PlantCellInScopeKeepsALoop = false
	if !ok {
		t.Errorf("with the loop left as code beside a cell: %s", got)
	}
	eval.PlantRoundsWriteLost = true
	defer func() { eval.PlantRoundsWriteLost = false }()
	if got, ok := answeredOn(t, writes, "37", "go"); ok {
		t.Errorf("with a round's write lost it still answers %s: the witness cannot fail", got)
	}
}
