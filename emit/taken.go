package emit

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// WHAT A CALL TAKES (ADR 0191 item 1, 0261 item 6; lock-research.md). A permission is given by one call and taken by another:
//
//	{emp}     p = GlobalLock(h)      {p ↦ v}     `ensure p ↦ _`
//	{p ↦ v}   GlobalUnlock(h, p)     {emp}       `where p ↦ _`
//
// A `where` says what a call needs, so p ↦ _ in one says the caller has p's view; and no `ensure p' ↦ _` gives it back. What it means for a program is in ir/taken.go.

// takeTaken reads the claims x ↦ _ off p's `where`; the rest of it stays.
func takeTaken(p *Prim, path string) error {
	if p.Where == nil {
		return nil
	}
	var rest []*core.Term
	for _, c := range conjuncts(p.Where) {
		if c.Kind != core.KApp || len(c.Kids) != 2 || c.Kids[0].Kind != core.KName || c.Kids[0].Name != core.GivenName {
			rest = append(rest, c)
			continue
		}
		x, at := c.Kids[1].Name, -1
		for i, n := range p.Names {
			if n == x {
				at = i
			}
		}
		name := core.ShowName(p.Name)
		switch {
		case at < 0:
			return fmt.Errorf("%s: %s takes %s ↦ _, and %s is no parameter of its (ADR 0261)", path, name, core.Spell(x), core.Spell(x))
		case core.IsCell(p.Args[at]): // a struct the call keeps the address of (core/keptstruct.go)
			if p.Kept == nil {
				p.Kept = map[int]bool{}
			}
			p.Kept[at] = true
			continue
		case !hostKind(p.Args[at]):
			return fmt.Errorf("%s: %s takes %s ↦ _, and %s is no host object: a table a call keeps is said by leaving `ensure %s' ↦ _` out "+
				"(ADR 0261)", path, name, core.Spell(x), core.Spell(x), core.Spell(x))
		case p.Pure:
			return fmt.Errorf("%s: %s is pure and takes %s ↦ _: taking is an effect (ADR 0261)", path, name, core.Spell(x))
		case p.Back[x]: // the whole of it for as long as it runs, which says more than being lent it where a type is shared (checkAlone)
			if p.Alone == nil {
				p.Alone = map[int]bool{}
			}
			p.Alone[at] = true
			continue
		}
		if p.Takes == nil {
			p.Takes = map[int]bool{}
		}
		p.Takes[at] = true
	}
	if len(rest) == len(conjuncts(p.Where)) {
		return nil
	}
	p.Where = nil
	for i := len(rest) - 1; i >= 0; i-- {
		if p.Where == nil {
			p.Where = rest[i]
		} else {
			p.Where = core.App(core.Name("if"), rest[i], p.Where, core.Bool(false))
		}
	}
	return nil
}

// checkAlone holds a call that needs an object to itself to a type that is shared: of any other, being lent it is having it alone.
func (tg *Target) checkAlone() error {
	var names []string
	for n, p := range tg.Prims.All() {
		if len(p.Alone) > 0 {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for n, p := range tg.Prims.All() {
		for i := range p.Takes {
			if tg.IsEmptyInterface(p.Args[i]) && !PlantBoxTaken {
				x := core.Spell(p.Names[i])
				return fmt.Errorf("%s takes %s ↦ _, and a %s is any object at all: which of the program's it is given is not seen, and it would be used after. Take the object's "+
					"own type (ADR 0261)", core.ShowName(n), x, core.ShowSet(p.Args[i]))
			}
		}
	}
	for _, n := range names {
		p := tg.Prims.At(n)
		for i := range p.Alone {
			if !tg.IsShared(p.Args[i]) {
				x := core.Spell(p.Names[i])
				return fmt.Errorf("%s takes %s ↦ _ and gives it back, `%s' ↦ _`, which is what a call is lent and says without either, where nothing says that a %s is shared, `axiom %s ⊆ Shared` (ADR 0261, 0267)",
					core.ShowName(n), x, x, core.ShowSet(p.Args[i]), core.ShowSet(p.Args[i]))
			}
		}
	}
	return nil
}

// PlantBoxTaken lets a call take the host's empty interface, as before: `keep(c)`, and c is written after (TestABoxIsNotTaken).
var PlantBoxTaken bool

// hostKind reports a parameter's set that is a host's own, by its name: no table, cell, buffer, number or string.
func hostKind(ty string) bool {
	switch ty {
	case "", "any", "int", "bool", "string", "error", "f64", core.UnitType:
		return false
	}
	return !strings.Contains(ty, " ")
}

// takenKey is the target's cache of who takes each kind.
type takenKey struct{}

// TakenBy are the calls that take a kind, `where p ↦ _` of a parameter p of it, in order.
func (tg *Target) TakenBy(kind string) []string {
	if v, ok := tg.Cache().Load(takenKey{}); ok {
		return v.(map[string][]string)[kind]
	}
	out := map[string][]string{}
	for n, p := range tg.Prims.All() {
		// A DECLARATION WITH AN `Option` PARAMETER IS A DEFINITION OVER ITS RAW CALL (retract.go), and the raw call is all there is of it here: passed over, ReleaseDC took nothing, and what GetDC gave was
		// never owed. Said once, by the name it was declared under. PlantRawTakesNothing.
		if d, raw := DeclaredName(n); raw {
			if _, both := tg.Prims.Get(d); both || PlantRawTakesNothing {
				continue
			}
			n = d
		}
		for i := range p.Takes {
			out[p.Args[i]] = append(out[p.Args[i]], n)
		}
	}
	for _, ns := range out {
		sort.Strings(ns)
	}
	tg.Cache().Store(takenKey{}, out)
	return out[kind]
}

// PlantRawTakesNothing looks for who takes a kind among the calls declared without an `Option` alone, as before (TestADeviceContextIsGivenBack).
var PlantRawTakesNothing bool

// IsNiche reports a niche's test, true where a host's answer is the value that says none (ADR 0146).
func IsNiche(name string) bool { return strings.HasPrefix(name, "#niche:") }
