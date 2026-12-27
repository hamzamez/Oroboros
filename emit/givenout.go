package emit

import (
	"fmt"
	"slices"

	"github.com/hamzamez/oroboros/core"
)

// WHAT A C CALL LEAVES IN A CELL IS NEW, OR HOLDS WHAT IT WAS GIVEN (com-research §8, item 1). `CreateObject(…) (q ∈ Option(K), r ∈ S) ensure q ↦ _ { … F(…, &q) }` answers q by writing it, so q is no answer of F's: it is read out
// of the cell once, after the call, and the claim is of what is read. So the claim is a step of its own after the reading,
//
//	{emp}  f(&c)  {c ↦ q ∗ q ↦ _}      q = read c;  k = given(q)  {k ↦ _}
//
// an identity, which LLVM folds and which says what a call that answers k would have said, `ensure k ↦ x` and `ensure k ↦ _`. Who asks what is given up, what holds what, and what the compiler ends, sees one more call and no new thing.

// PlantOutIsItsKind reads the cell an object of a kind with others below it is left in as a value of the kind, as Go's interfaces are given a cell (TestAnInterfaceIsItsBase).
var PlantOutIsItsKind bool

// outNamed is the cell parameter that the result t is written into, or −1.
func (p *Prim) outNamed(t *core.Term) int {
	if t.Kind != core.KName {
		return -1
	}
	if i := slices.Index(p.Names, t.Name); i >= 0 && slices.Contains(p.Outs, i) {
		return i
	}
	return -1
}

// heldToken says that q's answer holds its parameter i, `ensure p ↦ a`. A call that C is not given a says so of a right that has no address: an apartment, which an object is made in and which is left after it.
func (p *Prim) heldToken(i int) bool {
	if _, held := p.Holding[i]; held {
		return true
	}
	for _, holds := range p.OutNew {
		if slices.Contains(holds, p.Names[i]) {
			return true
		}
	}
	return false
}

// GivenOutName is the step for what q writes into the cell that is its argument i.
func GivenOutName(q string, i int) string {
	if _, raw := DeclaredName(q); !raw {
		q = RawName(q)
	}
	return fmt.Sprintf("%s#given%d", q, i)
}

// GivenOut is that step, and which arguments of q it is told of. q is asked for by its name, or by its raw call's where the target took it apart (retract.go).
func (tg *Target) GivenOut(q string, i int) (step Prim, from []int, ok bool) {
	step, ok = tg.Prims.Get(GivenOutName(q, i))
	if !ok {
		return step, nil, false
	}
	p, own := tg.Prims.Get(q)
	if !own {
		p = tg.Prims.At(RawName(q))
	}
	for _, x := range step.Names[1:] {
		if x != core.ResultName {
			from = append(from, slices.Index(p.Names, x))
		}
	}
	return step, from, true
}

// givenOuts makes the steps.
func (tg *Target) givenOuts() error {
	var names []string
	for n, p := range tg.Prims.All() {
		if len(p.OutNew) > 0 {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		for i, holds := range p.OutNew {
			if p.Pure {
				return fmt.Errorf("%s is pure, and says that %s is new: a pure call gives nothing (ADR 0191)", core.ShowName(n), core.Spell(p.Names[i]))
			}
			k := core.CellElem(p.Args[i])
			g := Prim{Name: GivenOutName(n, i), Args: []string{k}, Names: []string{p.Names[i]}, Result: k, New: []int{-1}, Kind: "expr", Form: "select i1 true, %1, %1", CellList: -1, Unwritten: map[string]bool{}}
			for _, x := range holds {
				at := slices.Index(p.Names, x)
				if at < 0 || slices.Contains(p.Outs, at) {
					return fmt.Errorf("%s: claims that what it answers holds %s, and %s is no parameter of its (ADR 0292)", core.ShowName(n), core.Spell(x), core.Spell(x))
				}
				if g.Holding == nil {
					g.Holding = map[int]int{}
				}
				g.Holding[len(g.Args)] = -1
				if p.Unwritten[x] {
					g.Unwritten[x] = true
				}
				g.Args, g.Names = append(g.Args, p.Args[at]), append(g.Names, x)
			}
			if err := p.under(&g, p.OutWhen[i]); err != nil {
				return err
			}
			tg.SetPrim(g.Name, g)
			tg.Names = append(tg.Names, g.Name)
		}
	}
	slices.Sort(tg.Names)
	return nil
}
