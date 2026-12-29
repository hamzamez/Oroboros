package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TestAChoiceTakenOutLeavesItsArmsStates: a test that is proven is no choice, and what was read after the choice is read after the arm that stands in its place. The states the choice was said to leave were left with who
// read them, and right programs were refused by the judge of the order of things: etag, and two of Windows' (wholefill-2026-12-29).
func TestAChoiceTakenOutLeavesItsArmsStates(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	defer func(was bool) { ir.StatesOn = was }(ir.StatesOn)
	ir.StatesOn = true
	compile := func() error {
		_, err := genTree(t, map[string]string{"p.oro": `use io
export fn f(t ∈ Array(0..9), k ∈ 0..9) (Int) where len(t) <= 3 {
    if len(t) <= 4 { io.print_int(1) } else { io.print_int(2); io.print_int(3) }
    io.print_int(k)
    if len(t) <= 5 { () } else { io.print_int(2) }
    io.print_int(k + 1)
    if k < 5 { if len(t) <= 6 { io.print_int(4) } else { () } } else { () }
    io.print_int(k + 2)
    k
}
`})
		return err
	}
	if err := compile(); err != nil {
		t.Errorf("an arm in a choice's place: %v", err)
	}
	ir.PlantTakenArmUnstated = true
	defer func() { ir.PlantTakenArmUnstated = false }()
	if err := compile(); err == nil {
		t.Error("the choice's states left with who reads them, and nothing says so")
	}
}
