package eval

import (
	"errors"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/tally"
)

// A LOOP'S INVARIANT, AND AN ASSERTION, IS SAID OF ITS DEFINITION, at every value its header takes (ADR 0333). Each call owes it of the values it gives, so one that is false at some other value was refused by nobody: the program was right, and its text was not. What a body says is proven at its calls still, as it
// may need what they know. Here it is run at values of the header's sets, and where a run is false at it, so is the text.

// InvariantsRun counts the definitions whose invariants were run.
var InvariantsRun tally.N

// PlantFalseInvariantUnasked leaves an invariant to the calls that are made, as before (TestAFalseInvariantIsRefusedWhereItIsWritten).
var PlantFalseInvariantUnasked bool

// PlantFalseAssertUnasked leaves an assertion to the calls that are made, as before (TestAFalseAssertIsRefusedWhereItIsWritten).
var PlantFalseAssertUnasked bool

// assertFalse begins what is said of an assertion that is false.
const assertFalse = "an `assert` is false: "

// PlantFalseRemembered says nothing of an invariant that another compile found false (the same test).
var PlantFalseRemembered bool

func (p *Program) invariantsRun() {
	if PlantFalseInvariantUnasked || p.checked || p.Resolved.Draft != nil || stageOnly() {
		return
	}
	var ns []string
	for n, d := range p.Defs {
		if d != nil && d.Kind == core.KFn && !p.wholes[n] && !slices.Contains(p.Resolved.Exports, n) && p.logicKind(n) == "" && len(p.familyAt(n)) == 0 && (statesInvariant(d) || statesAssert(d) && !PlantFalseAssertUnasked) {
			ns = append(ns, n)
		}
	}
	sort.Strings(ns)
	for _, n := range ns {
		if p.all != nil && p.all.defs[n] {
			continue
		}
		p.each(n, func() {
			msg, as := "", ""
			run := func() bool {
				InvariantsRun.Inc()
				if PlantRunReaches {
					defer p.led.apart()()
				} else if p.led != nil { // it asks nothing, and reaches nothing that is to be asked
					defer p.led.back(p.led.at())
				}
				f, err := p.stagedAtUnknowns(n)
				if err == nil {
					as = f.Name
					msg = ir.RunFalse(p.Target, f, func(c *ir.Claim) bool {
						return strings.HasPrefix(c.Say, core.LoopInvariantDef) || strings.HasPrefix(c.False, assertFalse) && !PlantFalseAssertUnasked
					})
				}
				return msg == ""
			}
			if !p.theorem(n, "its invariants and assertions, run\n"+p.reads(n), run) && msg == "" && !PlantFalseRemembered {
				run() // false as another compile found, whose words are not kept
			}
			if msg != "" {
				panic(refusal{msg: renamed(errors.New(msg), as, core.ShowName(n)).Error(), claim: true}) // `last_zero`, and not the name it is compiled by
			}
		})
	}
}

// PlantRunReaches has what is run for its invariants reach what it calls, as code that runs does (TestARunForInvariantsReachesNothing).
var PlantRunReaches bool
