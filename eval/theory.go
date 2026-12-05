package eval

import (
	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

// A THEORY'S INSTANCE IS ITS MODULE'S ENTRY POINT (step 5(e2), stepfive-2026-12-03 §(e)). The double word's operations are
// staged here, where they were the old reducer's: the instance λx̄. fn pre x̄ is an entry point of emit/double.oro, its digits'
// sets the parameters' and its constants static arguments, so the partial evaluation at a constant digit is the evaluator's own
// (ADR 0203). ir cannot import the evaluator, so the evaluator registers itself.
func init() { ir.StageEntry = stageEntry }

func stageEntry(tg *emit.Target, r *core.Resolved, name, irName string) (*ir.Func, error) {
	env, err := tg.EnvResolved(r)
	if err != nil {
		return nil, err
	}
	p := New(tg, r)
	p.env = env
	// an instance is inlined at its site whole (ir.ExpandDouble, the pair's theory): no block of its own
	p.blocks, p.general = false, false
	p.theory = true // its header is the plan's carrier, not a host's interface (entry.go)
	if err := p.Claims(); err != nil {
		return nil, err
	}
	f, _, err := p.Entry(name, irName)
	return f, err
}

// PlantTheoryHeaderIsHosts reads a theory instance's header as an entry point's host interface, as before: a limb instance's
// `Array(Int)` a table of ℤ, and windows' fixed-limb programs refused by W5 (TestTheLimbsInstancesByTheEvaluator).
var PlantTheoryHeaderIsHosts bool
