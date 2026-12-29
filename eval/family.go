package eval

import (
	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A MEMBER OF A FAMILY IS MADE WHERE IT IS CALLED (core/family.go; docs/setparam-research.md §3): `push(0..9, t, n, x)` calls push#[int 0 9], the definition push is at 0..9, made once for its sets.

// PlantFamilyUnmade calls the family itself, whose header names a set that is none (TestAHeaderNamesASetItIsGiven).
var PlantFamilyUnmade bool

// PlantMemberForgetsItsSet makes the member of the whole sort whatever set the call gives, so that `push(0..9, t, n, 12)` owes nothing (the same test).
var PlantMemberForgetsItsSet bool

// familyAt are a definition's parameters that are sets its header names.
func (p *Program) familyAt(name string) []int {
	at, ok := p.families[name]
	if !ok {
		if d := p.Defs[name]; d != nil && d.Kind == core.KFn && !PlantFamilyUnmade {
			if at = core.FamilyAt(p.Sigs[name], emit.TypeNames); len(at) > 0 && len(d.Params) != len(p.Sigs[name].Params) {
				at = nil
			}
		}
		if p.families == nil {
			p.families = map[string][]int{}
		}
		p.families[name] = at
	}
	return at
}

// memberOf is what a call of a family calls, and with what; f and as themselves where f is none.
func (e *ev) memberOf(f Val, as []Val) (Val, []Val) {
	c, ok := f.(clo)
	if !ok || c.def == "" {
		return f, as
	}
	at := e.prog.familyAt(c.def)
	if len(at) == 0 {
		return f, as
	}
	sig := e.p.Sigs[c.def]
	if len(as) != len(sig.Params) {
		e.refuse("%s takes %d arguments, %s among them a set, and is given %d", core.ShowName(c.def), len(sig.Params), core.ShowName(sig.Params[at[0]].Name), len(as))
	}
	if _, left := as[at[0]].(setGap); left {
		as = e.leftOut(c.def, sig, at, as)
	}
	sets, names := map[string]string{}, make([]string, 0, len(at))
	for _, i := range at {
		s, ok := e.asSet(as[i])
		if !ok {
			e.refuse("%s's parameter %s is a set, which its header names, and it is given %s", core.ShowName(c.def), core.ShowName(sig.Params[i].Name), e.kindSaid(as[i]))
		}
		if PlantMemberForgetsItsSet {
			if _, _, isRange := core.IntRangeBig(s); isRange {
				s = "int"
			}
		}
		sets[sig.Params[i].Name] = s
		names = append(names, s)
	}
	n := core.AtSets(c.def, names)
	if e.p.Defs[n] == nil {
		sub := func(ty string) string {
			return emit.InPlaceOf(ty, sets)
		}
		e.p.AddMember(c.def, n, at, sets, sub)
		if err := e.tg.HeaderSets(n, e.p.Sigs[n], e.prog.Resolved.Sums); err != nil {
			panic(refusal{msg: err.Error()})
		}
	}
	drop := map[int]bool{}
	for _, i := range at {
		drop[i] = true
	}
	var out []Val
	for i, a := range as {
		if !drop[i] {
			out = append(out, a)
		}
	}
	if e.prog.claimsOf(e.p.Sigs[n]) || e.prog.variantResult(e.p.Sigs[n]) {
		e.prog.claim(n) // as every definition's is, whoever calls it (Claims)
	}
	return e.global(n), out
}

// asSet is the set a value is, by its text.
func (e *ev) asSet(v Val) (string, bool) {
	switch v := v.(type) {
	case set:
		return v.ty, true
	case tup: // ℕ in a formula, the pair of its ends
		if len(v.vs) == 2 && openEnd(v.vs[1]) {
			if n, ok := intOf(v.vs[0]); ok {
				return "int " + n.String() + " +inf", true
			}
		}
	}
	return "", false
}
