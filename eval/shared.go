package eval

import (
	"errors"
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// PROVEN ONCE, TAKEN AT ITS COPIES (docs/modular-research.md §4). A definition's body is copied at each call, and every copy's claims were decided again, among all the others': the proof followed the copies
// and not the source. A definition whose claims are proven at the unknowns of its sets has them at every argument of those sets, which is what an instance of a ∀ is, so its copies take them as a theorem's.
// The caller still sees the copy whole, so nothing it could prove before is lost, and a definition that does not stand alone is proven at each call, as before.

// sharedAt is the call paths from which a definition is asked whether it stands: called once, its one copy is its proof.
const sharedAt = 2

// asksFrom is it for this attempt. A PROOF AMONG ITS CALLER'S FACTS MAY BE LOST IN THEM, there being a most that is asked: `reach.traced`, called once by a program that made its own graph, was refused, and called twice, proven by itself, it passed.
// So before a program is refused each of its definitions is asked by itself (compile.go). PlantOnceCalledUnasked.
func (p *Program) asksFrom() int {
	if p.proving != "" && !PlantProofByItsProgram {
		return sharedAt
	}
	if p.alone {
		return 1
	}
	return sharedAt
}

// PlantProofByItsProgram proves a definition by how often the program that is compiled calls those it calls, as before (TestAProofIsOfItsTextAlone).
var PlantProofByItsProgram bool

// proves is what a definition's proof is made in: OF ITS TEXT ALONE, since its verdict is kept for every program that has the text. How often a definition is called was counted from the program's entries, so one that asked a road twice, by itself,
// was refused after 488 s, and after another program had stored the road's proof it was accepted in 1.6 s (libowed-2026-12-26).
func (p *Program) proves(name string) (end func()) {
	was := p.proving
	p.proving = name
	return func() { p.proving = was }
}

// PlantOnceCalledUnasked refuses at the first attempt (TestADefinitionCalledOnceStandsAlone).
var PlantOnceCalledUnasked bool

// mayStandAlone is whether err is a claim's that was not proven, and not of one found false.
func mayStandAlone(err error) bool {
	var c *ir.ClaimRefused
	return !PlantOnceCalledUnasked && errors.As(err, &c) && !c.False()
}

// PlantSharedUnproven takes the claims of a definition called twice whether or not they were proven (TestADefinitionProvenIsTakenAtItsCalls).
var PlantSharedUnproven bool

// PlantSharedClaimAsked asks a definition its claim where its header makes none (TestWhatDoesNotStandAloneIsItsCalls).
var PlantSharedClaimAsked bool

// PlantProvenEachCopy proves a definition again at each copy, as before (TestADefinitionProvenIsTakenAtItsCalls).
var PlantProvenEachCopy bool

// shared is whether a definition is called on several paths and proven whole, so that its copies' claims are taken.
func (p *Program) shared(name string) bool {
	if d := p.Defs[name]; d == nil || d.Kind != core.KFn { // a host's, or a value
		return false
	}
	if PlantProvenEachCopy || p.normal || p.logicKind(name) != "" || core.IsLifted(name) || p.paths(name) < p.asksFrom() {
		return false
	}
	if PlantSharedUnproven {
		return true
	}
	// a header that says nothing of its result has no claim to decide, and one that does is refused where it is false. Asked of every header, `fn money(c ∈ 0..10^9) { c * 0.01 }` was refused by itself, no double being
	// 0.01, though a program compares `money(a) < money(b)` exactly
	if sig := p.Sigs[name]; sig != nil && (p.claimsOf(sig) || PlantSharedClaimAsked) && p.claim(name) != proven {
		return false
	}
	return p.stands(name)
}

// paths is how many call paths come to a definition from the program's entries, or from the definition that is being proven, by its text.
func (p *Program) paths(name string) int {
	from := p.proving
	if PlantProofByItsProgram {
		from = ""
	}
	if p.pathsOf[from] == nil {
		if p.pathsOf == nil {
			p.pathsOf = map[string]map[string]int{}
		}
		paths := map[string]int{}
		p.pathsOf[from] = paths
		in := map[string]map[string]int{} // of each definition, how often each other names it
		for d, t := range p.Defs {
			var walk func(t *core.Term)
			walk = func(t *core.Term) {
				if t == nil {
					return
				}
				if t.Kind == core.KName && p.Defs[t.Name] != nil && t.Name != d {
					if in[t.Name] == nil {
						in[t.Name] = map[string]int{}
					}
					in[t.Name][d]++
				}
				for _, k := range t.Kids {
					walk(k)
				}
			}
			walk(t)
		}
		var of func(n string) int
		of = func(n string) int {
			if c, ok := paths[n]; ok {
				return c
			}
			paths[n] = 0
			c := 0
			if from == n || from == "" && slices.Contains(p.Exports, n) {
				c = 1
			}
			for d, k := range in[n] {
				c = min(c+k*of(d), 1<<20)
			}
			paths[n] = c
			return c
		}
		for n := range p.Defs {
			of(n)
		}
	}
	return p.pathsOf[from][name]
}

// saysOfEach is whether a definition states what a run would ask of element after element: an invariant of a loop, or a promise. A NOTATION'S APPLICATION IS RUN, and a claim of a run is decided by its numbers, so a proof
// of the body for any text buys nothing but for these, which the run then takes as known. Asked of every definition, the reader of `prolog#{ … }#` was tried for six seconds and never proven, in every program with a rule in it (modular-2026-12-26).
func (p *Program) saysOfEach(name string) bool {
	return statesInvariant(p.Defs[name]) || p.Sigs[name] != nil && p.Sigs[name].Stated() != nil
}

// PlantNotationProven tries the proof of every definition a notation's application calls, as before (TestANotationsReaderIsNotProven).
var PlantNotationProven bool
