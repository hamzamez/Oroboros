package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// TestATheoremOfALentRecordsPart: a theorem is used on a table of a record in a `var` that the block writes by element (conslist-2026-12-29). The look ahead for what the block writes asked the theorem for its body, and it was refused as no value.
func TestATheoremOfALentRecordsPart(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use os
fn kept(a ∈ Array(Int), n ∈ Nat) () where n < len(a) && (∀ k ∈ 0..len(a) - 1 : a[k] >= 1) ensure a[n] >= 1 { if n > 0 { assert kept(a, n - 1) } }
export fn main() () {
    b = len(os.Args()) % 3
    var p := record { t : array { 1 : _ ∈ 0..15 }, n : 0 }
    p.t[b] := 2
    assert kept(p.t, b)
    io.print_int(p.t[b])
}
`
	answersOn(t, src, "2", "go", "windows")
	if !planted.Due(t) {
		return
	}
	defer func() { eval.PlantTheoremLookedInto = false }()
	eval.PlantTheoremLookedInto = true
	answersOn(t, src, "!is a theorem with its proof, and no value", "go")
}
