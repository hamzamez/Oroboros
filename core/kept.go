package core

import (
	"fmt"
)

// A FUNCTION THE HOST KEEPS (ADR 0191, 0193; browser-research §2). A `kept` parameter's
// triple takes the function's view and does not give it back: addEventListener returns,
// and the function runs at every later event, after every scope of the program has ended.
//
// THEOREM 1 (a kept λ's state is static). A cell it captures must outlive its scope, and a
// cell is a binder of a block (ADR 0047), so the cells with that extent are those of a
// block nothing encloses in time: an entry point's own. There is one of each, so the cell
// is its static slot, ADR 0133's, read by a load and written by a store in program order,
// and every kept λ over it shares it. A cell of a loop's body, of another λ or of a
// definition, which runs once for each call, would be one machine for each, and a buffer
// is frozen or released where its scope ends: each refused.
//
// What else it captures is a value, the one at the call that gave it to the host.

func keptRefusal(x, why string) error {
	return fmt.Errorf("a function the host keeps runs after the call that takes it, and %s, which it uses, %s: "+
		"its state is a `var` of the entry point's own block, one for the whole run (ADR 0193)", Spell(x), why)
}

// PlantKeptCaptures lets a kept λ capture a cell of any scope and a buffer: the host
// then runs it on a copy, or on storage that has another owner
// (TestAKeptFunctionsStateIsTheEntryPoints).
var PlantKeptCaptures bool

// keptCells marks the cells a kept λ captures, each to be a slot (slotScopes), and
// refuses what Theorem 1 does.
func keptCells(p *Program, cbs map[string][]CallbackArg) error {
	any := len(keptStructs(p)) > 0
	for _, as := range cbs {
		for _, a := range as {
			any = any || a.Kept
		}
	}
	if !any || PlantKeptIgnored {
		return nil
	}
	p.keptCells = map[string]bool{}
	kept := keptPositions(p, cbs)
	structs := keptStructPositions(p)
	p.markKept()
	p.hostCells = map[string]string{}
	type binder struct {
		x    string
		kind string // a cell's, a buffer's, or a parameter's mode
		once bool   // its scope runs once, with the program
	}
	for _, q := range p.Order {
		d := p.Defs[q]
		if d == nil {
			continue
		}
		var scope []binder
		if sig := p.Sigs[q]; sig != nil && d.Kind == KFn && len(sig.Params) == len(d.Params) {
			for i, sp := range sig.Params {
				switch {
				case IsCell(sp.Type):
					scope = append(scope, binder{d.Params[i], "inout", false})
				case IsBuffer(sp.Type):
					scope = append(scope, binder{d.Params[i], "buffer", false})
				}
			}
		}
		// captured is each place in scope a kept λ mentions, decided
		captured := func(lam *Term, scope []binder) error {
			for i := len(scope) - 1; i >= 0; i-- {
				b := scope[i]
				if !mentionsFree(lam, b.x) || PlantKeptCaptures {
					continue
				}
				hidden := false
				for _, c := range scope[i+1:] {
					hidden = hidden || c.x == b.x
				}
				switch {
				case hidden:
				case b.kind == "inout":
					return keptRefusal(b.x, "is a cell its definition is lent, back with its caller by then")
				case b.kind == "buffer":
					return keptRefusal(b.x, "is a buffer, frozen or released where its scope ends")
				case !b.once:
					return keptRefusal(b.x, "is a cell of a scope that runs more than once, or is not the entry point's")
				default:
					p.keptCells[q+"\x00"+b.x] = true
				}
			}
			return nil
		}
		var walk func(t *Term, scope []binder, once bool) error
		walk = func(t *Term, scope []binder, once bool) error {
			if t == nil || len(t.Kids) == 0 {
				return nil
			}
			if t.Kind == KFn {
				return walk(t.Body(), scope, once)
			}
			if isCellScope(t) {
				if err := walk(t.Kids[1], scope, once); err != nil {
					return err
				}
				lam := t.Kids[2]
				kind := "cell"
				if t.Kids[0].Name != CellName {
					kind = "buffer"
				}
				return walk(lam.Body(), append(append([]binder(nil), scope...), binder{lam.Params[0], kind, once}), once)
			}
			if t.Kind == KApp && t.Kids[0].Kind == KName {
				for i, ctype := range structs[t.Kids[0].Name] {
					if i+1 < len(t.Kids) {
						if err := p.keptStruct(q, t.Kids[i+1], func(x string) (string, bool, bool) {
							for k := len(scope) - 1; k >= 0; k-- {
								if scope[k].x == x {
									return scope[k].kind, scope[k].once, true
								}
							}
							return "", false, false
						}, ctype); err != nil {
							return err
						}
					}
				}
				for i := range kept[t.Kids[0].Name] {
					if i+1 < len(t.Kids) && t.Kids[i+1].Kind == KFn {
						if err := captured(t.Kids[i+1], scope); err != nil {
							return err
						}
					}
				}
			}
			// A λ RUNS ONCE WITH ITS BLOCK where it is a binding's or an elimination's,
			// its head no name; a loop's body, a rule's and a λ given to a call may run
			// many times
			inner := once
			if t.Kind == KApp && t.Kids[0].Kind == KName && t.Kids[0].Name != "let" && t.Kids[0].Name != BorrowName &&
				t.Kids[0].Name != RequireWhereName && t.Kids[0].Name != "if" {
				inner = false
			}
			for i, k := range t.Kids {
				o := inner
				if k.Kind != KFn {
					o = once
				}
				if i == 0 {
					o = once
				}
				if err := walk(k, scope, o); err != nil {
					return err
				}
			}
			return nil
		}
		if err := walk(d, scope, q == "main" || PlantKeptAnywhere); err != nil {
			return fmt.Errorf("%s: %w", q, err)
		}
	}
	return nil
}

// keptPositions are the argument positions a host keeps, by the name called: a
// declaration's own, and a definition's parameter that its body gives to one, the
// least fixpoint (a view handed on is taken by whoever takes it).
func keptPositions(p *Program, cbs map[string][]CallbackArg) map[string]map[int]bool {
	kept := map[string]map[int]bool{}
	for n, as := range cbs {
		for _, a := range as {
			if a.Kept {
				if kept[n] == nil {
					kept[n] = map[int]bool{}
				}
				kept[n][a.Index] = true
			}
		}
	}
	if PlantKeptNotHandedOn {
		return kept
	}
	for grew := true; grew; {
		grew = false
		for _, q := range p.Order {
			d := p.Defs[q]
			if d == nil || d.Kind != KFn {
				continue
			}
			at := map[string]int{}
			for i, x := range d.Params {
				at[x] = i
			}
			var walk func(t *Term)
			walk = func(t *Term) {
				if t == nil {
					return
				}
				if t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName {
					for i := range kept[t.Kids[0].Name] {
						if i+1 < len(t.Kids) && t.Kids[i+1].Kind == KName {
							if j, ok := at[t.Kids[i+1].Name]; ok && !kept[q][j] {
								if kept[q] == nil {
									kept[q] = map[int]bool{}
								}
								kept[q][j], grew = true, true
							}
						}
					}
				}
				if t.Kind == KFn {
					walk(t.Body())
					return
				}
				for _, k := range t.Kids {
					walk(k)
				}
			}
			walk(d.Body())
		}
	}
	return kept
}

// PlantKeptNotHandedOn reads a definition that hands its λ to a host that keeps it as
// one that applies it, and PlantKeptAnywhere a definition's block as main's
// (TestAKeptFunctionsStateIsTheEntryPoints).
var PlantKeptNotHandedOn, PlantKeptAnywhere bool

// PlantKeptIgnored reads a kept λ as one the host calls during the call, as before: the
// cell is threaded through a call whose λ runs after it, and the counter shows 0 where 2
// was clicked (TestAKeptFunctionsStateIsTheEntryPoints).
var PlantKeptIgnored bool
