package eval

import "github.com/hamzamez/oroboros/core"

// PROVEN ONCE, TAKEN AT ITS COPIES (docs/modular-research.md §4). A definition's body is copied at each call, and every copy's claims were decided again, among all the others': the proof followed the copies
// and not the source. A definition whose claims are proven at the unknowns of its sets has them at every argument of those sets, which is what an instance of a ∀ is, so its copies take them as a theorem's.
// The caller still sees the copy whole, so nothing it could prove before is lost, and a definition that does not stand alone is proven at each call, as before.

// sharedAt is the call paths from which a definition is asked whether it stands: called once, its one copy is its proof.
const sharedAt = 2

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
	if PlantProvenEachCopy || p.normal || p.logicKind(name) != "" || core.IsLifted(name) || p.paths(name) < sharedAt {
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

// paths is how many call paths come to a definition from the program's entries, by its text.
func (p *Program) paths(name string) int {
	if p.pathsOf == nil {
		p.pathsOf = map[string]int{}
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
			if c, ok := p.pathsOf[n]; ok {
				return c
			}
			p.pathsOf[n] = 0
			c := 0
			for _, q := range p.Exports {
				if q == n {
					c = 1
				}
			}
			for d, k := range in[n] {
				c = min(c+k*of(d), 1<<20)
			}
			p.pathsOf[n] = c
			return c
		}
		for n := range p.Defs {
			of(n)
		}
	}
	return p.pathsOf[name]
}
