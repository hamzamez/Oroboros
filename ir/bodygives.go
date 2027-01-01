package ir

import (
	"fmt"
	"slices"
	"strings"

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

// WHAT A BODY IS GIVEN UNDER A TAG, IT TAKES UNDER THAT TAG. An `Option` given to a body is its tag and its slot, and the body gives up the handle in the slot where the tag says there is one:
//
//	{t ∈ S ⇒ h ↦ _}   named(t, h)   {emp}        S = {1}
//
// S is found and not guessed: the paths of the body that give h up know some of t, T, those that do not know some, N, and where T and N have nothing in common S is T, for of a t in it every path gives h up. It is the greatest claim the
// body stands under but for the values no path tells apart, and the body is asked it after by the rule that would ask a written one. At a call what is known of the tag there says whether h is gone (takesHere).

// TakesWhere is a function that gives up its parameter At, which is its caller's, where its parameter Tag is in When, and not on every path.
type TakesWhere struct {
	At, Tag int
	When    emit.When
	error
}

func (e *TakesWhere) Unwrap() error { return e.error }

// givenEnds is what the paths that give a thing up know of a tag, and what those that do not.
type givenEnds struct {
	taken, kept  emit.When // nil with takes, or keeps, is any
	takes, keeps bool
}

func (*givenEnds) join(w emit.When, some bool, known emit.When) emit.When {
	if !some {
		return known
	}
	return w.With(known)
}

// PlantTakesWhereUnfound finds no tag, as before: the body is opened (TestABodyTakesUnderATag).
var PlantTakesWhereUnfound bool

// PlantTakesWhereGuessed says where it is given up on every path, and not that it may be elsewhere (TestABodyTakesUnderATag): what the body is then asked refuses it, but for PlantTakenWhateverTheTag.
var PlantTakesWhereGuessed bool

// PlantTakenWhateverTheTag has a body give up what its tag does not say it was given (TestABodyTakesUnderATag).
var PlantTakenWhateverTheTag bool

// PlantTakenUnderNoTag has each caller take what it gave under a tag to be gone, whatever the tag (TestABodyTakesUnderATag).
var PlantTakenUnderNoTag bool

// PlantBodySaysToNobody has a body answer what a claim in its text says is new, its callers told nothing (TestABodyTellsWhatItsTextSays).
var PlantBodySaysToNobody bool

// takenWhere finds a parameter that says where v, given at `at`, is given up, nil where none does.
func (t *takenCtx) takenWhere(at loc, v V) *TakesWhere {
	of := slices.Index(t.f.Params, v)
	if of < 0 || PlantTakesWhereUnfound {
		return nil
	}
	defer func() { t.probe = nil }()
	for k, tag := range t.f.Params {
		if ty := t.f.Types[tag]; tag == v || ty != "int" && !strings.HasPrefix(ty, "int ") {
			continue
		}
		for _, meets := range []bool{true, false} { // as pathsOf
			t.probe, t.when, t.answer, t.meets = &givenEnds{}, nil, tag, meets && !PlantPathsNeverMeet && !PlantTakenForgetsNothing
			err := t.pathsKnowing(at, v, nil, "what it is given to give up")
			t.meets = false
			p := t.probe
			if err != nil || !p.takes || !p.keeps {
				continue
			}
			when := p.taken
			if PlantTakesWhereGuessed {
				when = when.Outside(p.kept)
			} else if when == nil || p.kept == nil || len(when.Meet(p.kept)) > 0 {
				continue
			}
			if len(when) > 0 {
				return &TakesWhere{At: of, Tag: k, When: when}
			}
		}
	}
	return nil
}

// tellsAt is whether the function's callers are told that they are given its answer i: a body's by what it is known to say, an entry point's by its header.
func (t *takenCtx) tellsAt(i int) bool {
	p, ok := t.tg.Prims.Get(t.f.Name)
	return !ok || !p.Body || p.Gives(i)
}

// takesHere is whether the call s has argument i, which it takes under a tag, where what is known on this path is h: apart has split what was both.
func (t *takenCtx) takesHere(h lockState, s *Stmt, p emit.Prim, i int) bool {
	u, under := p.TakesUnder[i]
	if !under || PlantTakenUnderNoTag {
		return true
	}
	tag := s.Args[u.Answer]
	if c, ok := h.truthOf(t, tag); ok {
		return !u.When.Excludes(emit.When{{c, c}})
	}
	return !u.When.Excludes(t.when.Meet(h.knows)) // the tag it was itself given under (apart)
}

// apart is what is known at a call that takes under a tag, as what has it take and what has it not, none where it is one of them. A tag of which nothing is known is refused: whether the call has the thing is then not known.
func (t *takenCtx) apart(h lockState, s *Stmt, p emit.Prim) ([]lockState, error) {
	if PlantTakenUnderNoTag {
		return nil, nil
	}
	for i, u := range p.TakesUnder {
		if !h.is[s.Args[i]] {
			continue
		}
		tag := s.Args[u.Answer]
		if _, ok := h.truthOf(t, tag); ok {
			continue
		}
		if !h.answers[tag] {
			return nil, fmt.Errorf("%s takes %s where its %s says so, and what that is there is not known", t.named(s), t.by, paramName(p, u.Answer))
		}
		known := t.when.Meet(h.knows)
		in, out := known.Meet(u.When), known.Outside(u.When)
		if len(in) == 0 || len(out) == 0 {
			continue
		}
		a, b := h.copy(), h.copy()
		a.knows, b.knows = in, out
		return []lockState{a, b}, nil
	}
	return nil, nil
}
