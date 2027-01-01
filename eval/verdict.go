package eval

import (
	"fmt"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/tally"
)

// A VERDICT IS KEPT (verdicts-2027-01-01). That a definition's header is proven of its body is a function of the compiler, the target and the text of everything the definition reads, as that a body is proven whole is (ir/theorem.go). The proof's questions have long
// been answered from the store, and the definition was staged at unknowns all the same, everything it calls opened in it and in each of those again, to ask them: in `json/tasks` the library's reader of a string was staged 749 times in a compile that proved nothing new.
//
// WHAT IS KEPT IS THE HEADER'S ALONE, its result and its `ensure`: what the body asserts is each call's to prove, and is asked there.
//
// ONLY WHERE THE PROOF SEES NO MORE THAN THE TEXT: no function the host keeps yet, no lemma in the middle of its own proof, no draft, no run of claims, nobody who is to be given the proof. Elsewhere it is decided as before.
//
// THE LEDGER CLOSES AS IT DID. A proof at unknowns is no code that runs, so it reaches nothing: what a body's claims owe is asked of the code that reaches them, the verdict read or not, and a claim in an arm no call takes is asked of nobody either way.
// The header's two are all a proof alone may end, and those a verdict read ends (ledger.said).

// A WAY OF COMPILING IS NO PART OF THE KEY. A large program is staged two ways, its blocks' numbers known or its bodies apart, and none changes what it means (attempt), so what is proven one way is read by the other, in the one compile too.
// PlantVerdictByWay has each way prove its own (TestAVerdictIsKept).
var PlantVerdictByWay bool

// VerdictsRead counts the verdicts read, for tests.
var VerdictsRead tally.N

// PlantVerdictForgotten decides each claim in every compile, as before (TestAVerdictIsKept).
var PlantVerdictForgotten bool

// PlantVerdictUntold reads a verdict and does not say that the header's claims have their end, so they are lost (TestAVerdictIsKept).
var PlantVerdictUntold bool

// PlantVerdictKeyedByName keeps a verdict by the definition's name alone: a body that is edited has its old one (TestAVerdictIsKept).
var PlantVerdictKeyedByName bool

// contextFree is whether a proof made now sees the definition's text and nothing else.
func (p *Program) contextFree(name string) bool {
	return !p.checked && len(p.run) == 0 && p.all == nil && !p.Resolved.Draft.Begins() && !p.Resolved.Draft.Runs() && ir.ProveHook == nil && onUnknowns == nil &&
		p.logicKind(name) == "" && len(p.inProof) == 0 && len(p.staticAt) == 0 && len(p.hostAt) == 0 && p.slots == 0 && p.cbs == 0
}

// verdict is where name's is kept, nil where it may not be.
func (p *Program) verdict(name string) (get func() []byte, put func([]byte)) {
	if PlantVerdictForgotten || !p.contextFree(name) {
		return nil, nil
	}
	text := ""
	if !PlantVerdictKeyedByName {
		text = fmt.Sprintf("%s\x00theory=%v normal=%v", p.reads(name), p.theory, p.normal)
		if PlantVerdictByWay {
			text += fmt.Sprint(p.general, p.alone, p.blocks)
		}
	}
	return ir.Keeps(p.Target, "verdict", name, text, "eval.PlantVerdictUntold", "eval.PlantVerdictByWay", "eval.PlantVerdictKeyedByName", "emit.PlantFragmentsInNoOrder")
}

// heldBefore is whether name's header was proven by an earlier compile, and its loops' ends are then known too.
func (p *Program) heldBefore(name string, get func() []byte) bool {
	if get == nil {
		return false
	}
	b := get()
	if len(b) != 1+len(p.loopsOf(name)) || b[0] != 1 {
		return false
	}
	p.endsKept(name, b[1:])
	if p.led != nil && !PlantVerdictUntold {
		put(p.led, &p.led.said, name)
	}
	VerdictsRead.Inc()
	return true
}

// keepVerdict keeps that name's header is proven, unless the proof saw more than its text, or asked nothing of a claim of it.
func (p *Program) keepVerdict(name string, put func([]byte)) {
	if put == nil || !p.contextFree(name) {
		return
	}
	if p.led != nil {
		for _, c := range p.led.lost(name, true) {
			if c.Kind == core.ClaimOfResult || c.Kind == core.ClaimOfEnsure {
				return
			}
		}
	}
	ends := p.ends[name]
	if n := len(p.loopsOf(name)); len(ends) != n {
		if n > 0 && !PlantEndsOfEachCopy { // not asked of its loops, and what is not asked is not kept
			return
		}
		ends = make([]byte, n)
	}
	put(append([]byte{1}, ends...))
}
