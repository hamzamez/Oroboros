package emit

import (
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A HOST'S STRING IS A TABLE OF BYTES (ADR 0190 item 3). Go's string is B*, the
// free monoid on the bytes, and B* ≅ Array(0..255) by the two conversions the
// host has, b = bytes_of_string and s = string_of_bytes. The isomorphism is
// stated on its declarations, each an `ensure`:
//
//	fn string_of_bytes(b ∈ Array(0..255)) (s ∈ bytestring) ensure bytes_of_string(s) == b
//	fn bytes_of_string(s ∈ bytestring) (b ∈ Array(0..255)) ensure b == utf8_encode(s)
//
// the first b ∘ s = id, the second what b is on Σ* ⊂ B*, the language's own
// isomorphism (ADR 0187), so a literal's bytes are the literal table they are.
// A claim over a host's string is then one over a table, `bytes_of_string(a)[i]`,
// and is decided as any is.
//
// The laws are read in a claim and nowhere else: in the program, b(s(t)) is a
// copy, and t may be a buffer written since (ADR 0069).

// hostLaws are the laws a target's declarations state: inverse[g] = f where
// g(f(x)) = x, and encodes[g] where g is utf8_encode on Σ*.
type hostLaws struct {
	inverse map[string]string
	encodes map[string]bool
	// claims are the declarations whose `where` applies a conversion with a law
	claims map[string]bool
}

// PlantHostLawUnread reads no law, so a `where` over a string's bytes is an
// opaque term (TestAHostStringIsATableOfBytes).
var PlantHostLawUnread bool

// PlantLawOfWhatChanges reads a law of an object a call may change, as before (TestALawIsOfWhatNeverChanges).
var PlantLawOfWhatChanges bool

// readLaws takes each declaration's law off its `ensure`, which the refinement
// layer does not read: it is an equation of tables and no linear fact.
func (tg *Target) readLaws() {
	tg.laws = hostLaws{inverse: map[string]string{}, encodes: map[string]bool{}, claims: map[string]bool{}}
	var names []string
	for n, p := range tg.Prims.All() {
		if p.Ensures != nil && p.Pure && len(p.Args) == 1 {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		if len(p.Names) != 1 || p.Names[0] == "" {
			continue
		}
		x := p.Names[0]
		kept := []*core.Term{}
		changed := false
		for _, c := range conjuncts(p.Ensures) {
			// OF WHAT NEVER CHANGES: a string's bytes are the bytes it was made of at any time, and a list's length is the number
			// it was made with until it is written; that promise is an `ensure` like another, of the answer as it was made
			if g, ok := tg.lawInverse(moduleOf(n), c, x); ok && (!tg.Object(p.Result) || PlantLawOfWhatChanges) {
				tg.laws.inverse[g], changed = n, true
				continue
			}
			if isEncodeLaw(c, x) {
				tg.laws.encodes[n], changed = true, true
				continue
			}
			kept = append(kept, c)
		}
		if changed {
			p.Ensures = nil
			for _, c := range kept {
				p.Ensures = conjTerm(p.Ensures, c)
			}
			tg.SetPrim(n, p)
		}
	}
	for n, p := range tg.Prims.All() {
		if p.Where != nil && tg.mentionsLaw(moduleOf(spelled(n)), p.Where) {
			tg.laws.claims[n] = true
		}
	}
}

// LawInverse is f where the target's declarations state g(f(x)) = x (string_of_bytes for bytes_of_string), or "".
func (tg *Target) LawInverse(g string) string {
	if PlantHostLawUnread {
		return ""
	}
	return tg.laws.inverse[g]
}

// LawEncodes is whether the target's declarations state g(s) = utf8_encode(s) of a text s.
func (tg *Target) LawEncodes(g string) bool { return !PlantHostLawUnread && tg.laws.encodes[g] }

// mentionsLaw says whether t applies a conversion with a law.
func (tg *Target) mentionsLaw(mod string, t *core.Term) bool {
	if t == nil {
		return false
	}
	if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KName {
		if g, ok := tg.hostFn(mod, t.Kids[0].Name); ok && (tg.laws.inverse[g] != "" || tg.laws.encodes[g]) {
			return true
		}
	}
	for _, k := range t.Kids {
		if tg.mentionsLaw(mod, k) {
			return true
		}
	}
	return false
}

// lawInverse reads `g(result) == x`, g a declaration in scope of module mod.
func (tg *Target) lawInverse(mod string, c *core.Term, x string) (string, bool) {
	if !isApp(c, "=", 2) {
		return "", false
	}
	a, b := c.Kids[1], c.Kids[2]
	if a.Kind == core.KName && a.Name == x {
		a, b = b, a
	}
	if b.Kind != core.KName || b.Name != x || a.Kind != core.KApp || len(a.Kids) != 2 || a.Kids[0].Kind != core.KName ||
		a.Kids[1].Kind != core.KName || !isResult(a.Kids[1].Name) {
		return "", false
	}
	return tg.hostFn(mod, a.Kids[0].Name)
}

// isEncodeLaw reads `result == utf8_encode(x)`.
func isEncodeLaw(c *core.Term, x string) bool {
	if !isApp(c, "=", 2) {
		return false
	}
	a, b := c.Kids[1], c.Kids[2]
	if b.Kind == core.KName && isResult(b.Name) {
		a, b = b, a
	}
	return a.Kind == core.KName && isResult(a.Name) && isApp(b, "utf8-encode", 1) && b.Kids[1].Kind == core.KName && b.Kids[1].Name == x
}

func isResult(n string) bool { return n == core.ResultName }

func isApp(t *core.Term, op string, n int) bool {
	return t.Kind == core.KApp && len(t.Kids) == n+1 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == op
}

// hostFn is the declaration n names in module mod: mod's own, or the nearest
// enclosing module's (ADR 0025), or itself where it is qualified.
func (tg *Target) hostFn(mod, n string) (string, bool) {
	if strings.Contains(n, ".") {
		_, ok := tg.Prims.Get(n)
		return n, ok
	}
	for m := mod; ; {
		if _, ok := tg.Prims.Get(qualify(m, n)); ok {
			return qualify(m, n), true
		}
		i := strings.LastIndex(m, "/")
		if i < 0 {
			_, ok := tg.Prims.Get(n)
			return n, ok
		}
		m = m[:i]
	}
}
