package core

import (
	"fmt"
	"strings"
)

// A NAME OF A HOST THE TARGET HAS NOT is why a program of that host is refused, before anything else is
// (ADR 0001, 0002: a target-native name is where "this target cannot do it" is a true answer). The scope is
// checked on the environment, after the state translation, and the translation reads a call by its
// declaration: with none, a λ at `addEventListener` is a function over a cell, and the counter was told on Go
// about its cell (the book's finding 163). So what the translation refuses is first asked whether every name
// of an imported module is one.

// Provider says whether a target declares the qualified name q.
type Provider interface{ Provides(q string) bool }

// PlantUnprovidedLast reports the translation's refusal, as before (TestAHostTheTargetHasNot).
var PlantUnprovidedLast bool

// unprovided is err, or the first name of d whose module no file and no declaration of the target gives.
func (p *Program) unprovided(q string, d *Term, th TargetTheory, err error) error {
	pr, ok := th.(Provider)
	if err == nil || !ok || PlantUnprovidedLast {
		return err
	}
	absent := map[string]bool{}
	for _, u := range p.Unresolved {
		absent[u] = true
	}
	var found string
	var walk func(t *Term)
	walk = func(t *Term) {
		if t == nil || found != "" {
			return
		}
		if t.Kind == KName {
			if i := strings.LastIndex(t.Name, "."); i > 0 && absent[t.Name[:i]] && p.Defs[t.Name] == nil && !pr.Provides(t.Name) {
				found = t.Name
			}
			return
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	walk(d)
	if found == "" {
		for _, n := range p.Order {
			if walk(p.Defs[n]); found != "" {
				q = n
				break
			}
		}
	}
	if found == "" {
		return err
	}
	where := "at the top level"
	if q != "" {
		where = "in " + ShowName(q)
	}
	mod := found[:strings.LastIndex(found, ".")]
	return fmt.Errorf("%s: %s is not bound — it is not a parameter, not a definition, and not a primitive on this target\n"+
		"  `use %s` matched no file on the search path and this target provides no module %s either, so every name "+
		"from it is unbound. Check the path.", where, ShowName(found), mod, mod)
}
