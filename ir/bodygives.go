package ir

import (
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// WHAT A BODY GIVES ITS CALLER, TAKES OF IT AND HOLDS IS FOUND (ADR 0261, 0292; eval/bodies.go).
//
// A definition stands at its calls, where what a call of the host's gave is given up in the text it was given in, and nothing had to be said of it. Compiled once it is a function, and W19 refuses one that
// answers a handle and does not say so, or closes one that is its caller's. What it would have to say is what it was refused for, so the refusal carries it, and the body says it:
//
//	{emp}     h = opened(p)   {h ↦ _}     GivesUnsaid    the body then owes `ensure h ↦ _`, as a written one is owed
//	{h ↦ _}   shut(h)         {emp}       TakesUnsaid    the body is given h, and owes that every path gives it up
//	{emp}     g = of(h)       {g ↦ h}     HoldsUnsaid    and `ensure g ↦ h`
//
// None is believed: the body is asked by the rule that asks a written header, and each caller by the rule that asks after a host's call. Where either does not follow the body is opened.

// GivesUnsaid is a function that answers what a call gave it, as its result At, and says nothing of it.
type GivesUnsaid struct {
	At int
	by string
}

func (e *GivesUnsaid) Error() string {
	return e.by + " leaves the function, which does not say so: `ensure r ↦ _` tells its caller to give it up (ADR 0261)"
}

// TakesUnsaid is a function that gives up its parameter At, which is its caller's.
type TakesUnsaid struct {
	At  int
	why string
}

func (e *TakesUnsaid) Error() string { return e.why }

// HoldsUnsaid is a function whose answer holds its parameter Of, -1 where what it holds is none, and that does not say so.
type HoldsUnsaid struct {
	Of  int
	why string
}

func (e *HoldsUnsaid) Error() string { return e.why }

// PlantBodyGivesAlways forgets that a body gives what it answers under the tag it answers beside it (TestABodyGivesWhatItWasGiven).
var PlantBodyGivesAlways bool

// newUnder is, of each answer of f that is new, where another of its answers says it is there: a sum answered is its tag and its slots, and in the arm of another tag the slot is empty. Read off the arms the
// answer is made in: every one gives the tag as a number, and those that leave the slot empty give another than those that fill it.
func newUnder(f *Func, new []int) map[int]emit.Under {
	var out map[int]emit.Under
	def, of := map[V]*Stmt{}, map[V]V{}
	if len(new) > 0 {
		f.Walk(func(r *Region) {
			for _, p := range r.Pis {
				of[p.V] = p.Of
			}
			for i := range r.Stmts {
				for _, v := range r.Stmts[i].Res {
					def[v] = &r.Stmts[i]
				}
			}
		})
	}
	root := func(v V) V {
		for u, ok := of[v]; ok; u, ok = of[v] {
			v = u
		}
		return v
	}
	for _, j := range new {
		for k := range f.Results {
			if k == j {
				continue
			}
			there, empty, known := map[int64]bool{}, map[int64]bool{}, true
			var leaf func(slot, tag V, none bool)
			leaf = func(slot, tag V, none bool) {
				slot, tag = root(slot), root(tag)
				s, t := def[slot], def[tag]
				if s != nil && s == t && s.Op == OIf {
					a, b := slices.Index(s.Res, slot), slices.Index(s.Res, tag)
					for _, arm := range s.Sub {
						for _, args := range armEnds(arm) {
							leaf(args[a], args[b], none)
						}
					}
					return
				}
				if t != nil && t.Op == OIf { // `case h { 'none -> 0; 'some(_) -> 1 }`, the tag of what is none by its own value
					if c := def[root(t.Args[0])]; c != nil && c.Op == OCall && isNull(c.Name) && root(c.Args[0]) == slot {
						for i, arm := range t.Sub {
							for _, args := range armEnds(arm) {
								leaf(slot, args[slices.Index(t.Res, tag)], none || i == 0)
							}
						}
						return
					}
				}
				switch {
				case t == nil || t.Op != OConst || t.Lit == nil || t.Lit.Kind != core.KInt:
					known = false
				case none || slotEmpty(s):
					empty[t.Lit.Int] = true
				default:
					there[t.Lit.Int] = true
				}
			}
			for _, args := range armEnds(f.Body) {
				if max(j, k) < len(args) {
					leaf(args[j], args[k], false)
				}
			}
			if !known || len(empty) == 0 {
				continue
			}
			when := emit.When{}
			for c := range there {
				known = known && !empty[c]
				when = append(when, [2]int64{c, c})
			}
			if known {
				if out == nil {
					out = map[int]emit.Under{}
				}
				slices.SortFunc(when, func(a, b [2]int64) int { return int(a[0] - b[0]) })
				out[j] = emit.Under{Answer: k, When: when}
				break
			}
		}
	}
	return out
}

// slotEmpty is whether s makes a host's none, or a slot that holds nothing.
func slotEmpty(s *Stmt) bool {
	return s != nil && (s.Op == OZero || s.Op == OCall && len(s.Name) > 6 && s.Name[:6] == "#null:")
}

// armEnds is what each path out of a region gives.
func armEnds(r *Region) [][]V {
	switch r.T {
	case TBranch:
		return append(armEnds(r.Then), armEnds(r.Else)...)
	case TYield:
		return [][]V{r.Args}
	}
	return nil
}
