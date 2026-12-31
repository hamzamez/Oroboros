package eval

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A CLAIM KEEPS NO OPERAND OF FORGOTTEN CODE (scratch): a value named while what is thrown away was made is made by nothing the program has. A whole program showed it while Windows staged a body a second time, whose analysis asked
// each operand of a claim for its facts and stopped at such a one (examples/logic/linkrev.oro, compiled still by TestAClaimForgetsWhatItForgot in cmd/gen); that staging is gone (ADR 0325).
func TestAScratchLeavesAClaimItsOwnOperands(t *testing.T) {
	planted.Beside(t)
	left := func() []ir.V {
		e := &ev{prog: &Program{}}
		e.logic = &claimant{}
		e.logic.arg(3)
		e.scratch(func() { e.logic.arg(3); e.logic.arg(7) })
		e.logic.arg(4)
		return e.logic.args
	}
	if got := left(); len(got) != 2 || got[0] != 3 || got[1] != 4 {
		t.Errorf("a claim names %v after a scratch; want its own, [3 4]", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantScratchOperandKept = true
	got := left()
	PlantScratchOperandKept = false
	if len(got) != 3 {
		t.Errorf("the operand kept: the claim names %v; want 7 among them", got)
	}
}
