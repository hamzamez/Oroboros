package eval

import (
	"errors"
	"fmt"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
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
// THE LEDGER CLOSES OR IT IS DONE AGAIN. A claim may be asked nowhere but in a proof that is now read, where no code reaches it; so a compile that read a verdict and is left with a claim asked of nobody is made again with none read (keptOrNot), and what is told is that one's.

// VerdictsRead counts the verdicts read, and CompiledAnew the compiles made again with none, for tests.
var VerdictsRead, CompiledAnew tally.N

// PlantVerdictForgotten decides each claim in every compile, as before (TestAVerdictIsKept).
var PlantVerdictForgotten bool

// PlantVerdictOfTheBodyToo takes a kept verdict for the end of what the body asserts too (TestAVerdictIsKept).
var PlantVerdictOfTheBodyToo bool

// PlantVerdictKeyedByName keeps a verdict by the definition's name alone: a body that is edited has its old one (TestAVerdictIsKept).
var PlantVerdictKeyedByName bool

// contextFree is whether a proof made now sees the definition's text and nothing else.
func (p *Program) contextFree(name string) bool {
	return !p.anew && !p.checked && len(p.run) == 0 && p.all == nil && !p.Resolved.Draft.Begins() && !p.Resolved.Draft.Runs() && ir.ProveHook == nil && onUnknowns == nil &&
		p.logicKind(name) == "" && len(p.inProof) == 0 && len(p.staticAt) == 0 && len(p.hostAt) == 0 && p.slots == 0 && p.cbs == 0
}

// verdict is where name's is kept, nil where it may not be.
func (p *Program) verdict(name string) (get func() []byte, put func([]byte)) {
	if PlantVerdictForgotten || !p.contextFree(name) {
		return nil, nil
	}
	text := ""
	if !PlantVerdictKeyedByName {
		text = fmt.Sprintf("%s\x00general=%v alone=%v blocks=%v theory=%v normal=%v", p.reads(name), p.general, p.alone, p.blocks, p.theory, p.normal)
	}
	return ir.Keeps(p.Target, "verdict", name, text, "eval.PlantVerdictOfTheBodyToo", "eval.PlantVerdictKeyedByName")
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
	if p.led != nil {
		put(p.led, &p.led.said, name)
		if PlantVerdictOfTheBodyToo {
			put(p.led, &p.led.stored, name)
		}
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

// keptOrNot compiles with the verdicts that are kept, and again with none where a claim is then asked of nobody. What is noted is the one's whose answer it is.
func keptOrNot(tg *emit.Target, how attempt, note func(string), try func(how attempt, note func(string)) error) error {
	var said []string
	err := try(how, func(s string) { said = append(said, s) })
	if errors.As(err, new(lostClaims)) {
		said, how.anew = nil, true
		CompiledAnew.Inc()
		err = try(how, func(s string) { said = append(said, s) })
	}
	if note != nil {
		for _, s := range said {
			note(s)
		}
	}
	return err
}
