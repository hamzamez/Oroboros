package emit

import (
	"fmt"
	"slices"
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
		if x, at, _, ok := core.GivenPart(c); ok {
			if p.Pure {
				return fmt.Errorf("%s: %s is pure and takes %s.%s ↦ _: taking is an effect (ADR 0261)", path, core.ShowName(p.Name), core.Spell(x), strings.Join(at, "."))
			}
			p.Parts = append(p.Parts, StructPart{Of: x, Path: at, Takes: true})
			continue
		}
		x, _, given := core.Given(c)
		if !given {
			rest = append(rest, c)
			continue
		}
		at := -1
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

// holding records that component at of p's answer holds its parameter x, `ensure k ↦ x` (ADR 0292):
//
//	{x ↦ v}   k = hold(x)      {k ↦ x}      x is out, and k has it
//	{k ↦ x}   end(k)           {x ↦ v}      and comes back with k's end, `where k ↦ _`
//
// What k is, a host's object that some call takes, is asked where the target is whole (checkHolding).
func (p *Prim) holding(x string, at int) error {
	i := slices.Index(p.Names, x)
	switch {
	case i < 0:
		return fmt.Errorf("claims that what it answers holds %s, and %s is no parameter of its (ADR 0292)", core.Spell(x), core.Spell(x))
	case p.Pure:
		return fmt.Errorf("is pure, and what it answers holds %s: holding is an effect (ADR 0292)", core.Spell(x))
	}
	held := map[int]int{i: at}
	for k, v := range p.Holding {
		held[k] = v
	}
	p.Holding = held
	return nil
}

// Holders are the kinds of object that hold a table of the program's, `ensure k ↦ x` of some call of the target; nil where there is none.
func (tg *Target) Holders() map[string]bool {
	if v, ok := tg.Cache().Load(holdersKey{}); ok {
		return v.(map[string]bool)
	}
	var out map[string]bool
	for _, p := range tg.Prims.All() {
		for _, j := range p.Holding {
			if out == nil {
				out = map[string]bool{}
			}
			out[p.answer(j)] = true
		}
	}
	tg.Cache().Store(holdersKey{}, out)
	return out
}

// holdersKey is the target's cache of them.
type holdersKey struct{}

// answer is the kind of component j of what a call answers, −1 the whole, an Option's the one it may be.
func (p Prim) answer(j int) string {
	res := p.Results
	if len(res) == 0 {
		res = []string{p.Result}
	}
	if some := core.OptionElem(res[max(j, 0)]); some != "" {
		return some
	}
	return res[max(j, 0)]
}

// checkHolding holds each answer that holds a table to be one a call takes, and the table to be left as it was and not said to be given back.
func (tg *Target) checkHolding() error {
	var names []string
	for n, p := range tg.Prims.All() {
		if len(p.Holding) > 0 {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		for i, j := range p.Holding {
			x, name, k, taken := core.Spell(p.Names[i]), core.ShowName(n), p.answer(j), false
			table, ends := strings.HasPrefix(p.Args[i], "array "), false
			for _, q := range tg.Prims.All() {
				for a := range q.Takes {
					taken = taken || q.Args[a] == k
					ends = ends || q.Args[a] == p.Args[i]
				}
			}
			switch {
			case !table && !ends:
				return fmt.Errorf("%s says that its answer holds %s, and %s is neither a table nor an object that a call takes, `where %s ↦ _`: nothing could end it too early, and there is nothing to hold (ADR 0292)", name, x, x, x)
			case p.Back[p.Names[i]]:
				return fmt.Errorf("%s says that its answer holds %s and that %s is given back when it answers, `%s' ↦ _`: it is one or the other (ADR 0292)", name, x, x, x)
			case table && !p.Unwritten[p.Names[i]]:
				return fmt.Errorf("%s says that its answer holds %s, and not that it leaves %s as it was, `%s' == %s`: what the host writes while it holds a table is not built (ADR 0292)", name, x, x, x, x)
			case !taken:
				return fmt.Errorf("%s says that its answer holds %s, and no call takes a %s, `where k ↦ _`: %s would never come back, which is what a declaration that does not say so means (ADR 0292)", name, x, core.ShowSet(k), x)
			}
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

// takenKey is the target's cache of who takes each set, and takenOf that of who takes a kind.
type (
	takenKey struct{}
	takenOf  struct{ kind string }
)

// PlantTakenExactly looks for who takes a kind among the calls of that kind's name alone, as before (TestAnEndOfAWiderSetIsAnEnd).
var PlantTakenExactly bool

// TakenBy are the calls that take a kind, in order: `where p ↦ _` of a parameter p whose set the kind is in. WHAT ENDS A SET ENDS EACH KIND IN IT (drawdelete-2027-01-01): a call that closes any of four is the end of each.
func (tg *Target) TakenBy(kind string) []string {
	takers := tg.takers()
	if PlantTakenExactly {
		return takers[kind]
	}
	if v, ok := tg.Cache().Load(takenOf{kind}); ok {
		return v.([]string)
	}
	var out []string
	for set, ns := range takers {
		if tg.Subsumes(kind, set) {
			out = append(out, ns...)
		}
	}
	sort.Strings(out)
	out = slices.Compact(out)
	tg.Cache().Store(takenOf{kind}, out)
	return out
}

// takers are the calls that take a parameter, by its set.
func (tg *Target) takers() map[string][]string {
	if v, ok := tg.Cache().Load(takenKey{}); ok {
		return v.(map[string][]string)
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
		if p.Body { // of a kind that a host's call takes, or it would take nothing
			continue
		}
		for i := range p.Takes {
			out[p.Args[i]] = append(out[p.Args[i]], n)
		}
	}
	for _, ns := range out {
		sort.Strings(ns)
	}
	tg.Cache().Store(takenKey{}, out)
	return out
}

// EndedBy are those of TakenBy a refusal names: the calls a program may make after which nothing is owed. One that gives another in its place leaves as much owed as it found, and one a module keeps to itself is nobody's to call: of an
// image never unloaded twenty-five functions were named, `UnloadImage` the last but one (raylib's wall 54). All of them where no other is. PlantTakersAll.
func (tg *Target) EndedBy(kind string) []string {
	all := tg.TakenBy(kind)
	var out []string
	for _, n := range all {
		p := tg.Prims.At(n)
		q, part, step := strings.Cut(n, "#taken.") // a struct's part, by the name it was declared under
		again := step && tg.GivenAnew(RawName(q)+"#taken:"+part)
		for j := range max(len(p.Results), 1) {
			t := p.Result
			if j < len(p.Results) {
				t = p.Results[j]
			}
			again = again || t == kind && p.Gives(j)
		}
		call := CallOf(n)
		mod := moduleOf(call)
		if name := strings.TrimPrefix(call, mod+"."); !again && !tg.Hides(mod, name) {
			out = append(out, n)
		}
	}
	if len(out) == 0 || PlantTakersAll {
		return all
	}
	return out
}

// PlantTakersAll names every call that takes a kind (TestWhatACStructOwns).
var PlantTakersAll bool

// PlantRawTakesNothing looks for who takes a kind among the calls declared without an `Option` alone, as before (TestADeviceContextIsGivenBack).
var PlantRawTakesNothing bool

// IsNiche reports a niche's test, true where a host's answer is the value that says none (ADR 0146).
func IsNiche(name string) bool { return strings.HasPrefix(name, "#niche:") }
