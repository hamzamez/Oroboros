package core

import (
	"fmt"
	"slices"
	"strings"
)

// AN OBJECT WHOSE METHOD ANSWERS ANOTHER OF ITS KIND (answered-objects-research, ADR 0289). A definition whose header says it answers an interface of the host's, and whose body answers a
// record of functions, is a map c : S → F(S), S its parameters: an object is the unfold of c, and each next one is made where the host asks (Coquand 1993: the name stands under a function
// that only the host calls). So inside those functions the definition's name is its maker's, a function of the program that makes the object, and no call of the definition: it is unfolded
// where the program names it, as any is, and δ meets no cycle.

// MakerPrefix begins a definition's name where it is its maker's.
const MakerPrefix = "#makes:"

// ObjectPrefix begins the operation that makes a record of functions the host's object of a set, where a maker answers it: in its own arm of a choice, whose others may answer a host's.
const ObjectPrefix = "#makes-object:"

// PlantMakerAnywhere takes the name for the maker's wherever it stands in such a definition, in what the definition runs too: a call that has no end (TestAnObjectAnswersAnother).
var PlantMakerAnywhere bool

// PlantMakersCell lets such a definition have a cell of its own, a new one of each object it makes, which nothing says who shares (TestAnObjectAnswersAnother).
var PlantMakersCell bool

// Makers gives the definitions that answer objects, by whether a set is an interface a program may give as a record, their makers' names where they are named inside an answered record's functions,
// their own and each other's where they go round. It answers those named so, and
// refuses a definition that names itself where it runs, or that has a cell of its own (item 4).
func (p *Program) Makers(object func(set string) bool) (called map[string]bool, err error) {
	called = map[string]bool{}
	answers := map[string]bool{}
	for _, q := range p.Order {
		if s := p.Sigs[q]; s != nil && p.Defs[q] != nil && object(s.Result) {
			answers[q] = true
		}
	}
	if len(answers) == 0 {
		return called, nil
	}
	names := map[string][]string{}
	var in func(t *Term, out map[string]bool)
	in = func(t *Term, out map[string]bool) {
		if t == nil {
			return
		}
		if t.Kind == KName {
			out[t.Name] = true
		}
		for _, k := range t.Kids {
			in(k, out)
		}
	}
	for q, d := range p.Defs {
		out := map[string]bool{}
		in(d, out)
		for n := range out {
			if strings.HasPrefix(n, MakerPrefix) || strings.HasPrefix(n, ObjectPrefix) { // asked of a program before
				called[n] = true
			}
			if p.Defs[n] != nil {
				names[q] = append(names[q], n)
			}
		}
	}
	reaches := func(from, to string) bool {
		seen := map[string]bool{}
		var walk func(q string) bool
		walk = func(q string) bool {
			if q == to {
				return true
			}
			if seen[q] {
				return false
			}
			seen[q] = true
			return slices.ContainsFunc(names[q], walk)
		}
		return walk(from)
	}
	makers := map[string]bool{}
	for m := range answers {
		makers[m] = slices.ContainsFunc(names[m], func(n string) bool { return reaches(n, m) })
	}
	for _, q := range p.Order {
		if p.Defs[q] == nil {
			continue
		}
		round, others := map[string]bool{}, map[string]bool{}
		for m := range answers {
			if !makers[m] {
				continue
			}
			if others[m] = !reaches(m, q); others[m] {
				continue
			}
			if reaches(q, m) && slices.ContainsFunc(names[m], func(n string) bool { return reaches(n, q) }) {
				round[m] = true
			}
		}
		p.Defs[q] = made(p.Defs[q], others, called) // one that is no part of the round calls it as it is: one function makes every one
		if len(round) == 0 {
			continue
		}
		if PlantMakerAnywhere {
			p.Defs[q] = made(p.Defs[q], round, called)
			continue
		}
		hit := false
		a := &answering{of: func(f *Term) *Term {
			g := made(f, round, called)
			hit = hit || g != f
			return g
		}, fields: map[[2]int]int{}}
		if makers[q] {
			a.set = p.Sigs[q].Result
			called[ObjectPrefix+a.set] = true
		}
		p.Defs[q] = a.term(p.Defs[q], 0)
		switch {
		case hit && a.cell && !PlantMakersCell:
			return called, fmt.Errorf("%s answers an object that answers others of its kind, and has a `var` of its own: what such an object holds is what it was made with, its parameters, and does not change (ADR 0289)", ShowName(q))
		case makers[q] && namesIt(p.Defs[q], q):
			return called, fmt.Errorf("%s answers an object, and names itself where it runs, which has no end: it may name itself inside a function of the record it answers, which the host calls later (ADR 0289)", ShowName(q))
		}
	}
	return called, nil
}

// answering walks what a definition answers to the functions of its records, each given to of.
type answering struct {
	of     func(*Term) *Term
	set    string         // the interface it answers, for a maker
	cell   bool           // there is a cell between it and one
	fields map[[2]int]int // how often each bound variable, by its binder's level and its index, stands as one
}

// term is t, under level binders, with each function of a record it answers given to of.
func (a *answering) term(t *Term, level int) *Term {
	kid := func(i, level int) *Term {
		u := *t
		u.Kids = slices.Clone(t.Kids)
		u.Kids[i] = a.term(t.Kids[i], level)
		return &u
	}
	switch {
	case t.Kind == KFn:
		return kid(0, level+1)
	case t.Kind != KApp || len(t.Kids) == 0:
		return t
	}
	last := len(t.Kids) - 1
	h := t.Kids[0]
	if h.Kind == KFn { // a block: what follows its bindings, and a function bound to a name that stands only in such a record
		u := kid(0, level)
		for i := 1; i <= last && i <= len(h.Params); i++ {
			if n := a.fields[[2]int{level, i - 1}]; n > 0 && n == standing(h.Kids[0], 0, i-1) {
				if u.Kids[i].Kind == KFn {
					u.Kids[i] = a.of(u.Kids[i])
				}
			}
			delete(a.fields, [2]int{level, i - 1})
		}
		return u
	}
	if h.Kind != KName { // a value taken apart, `case`: each arm
		if t.Kids[last].Kind == KFn {
			return kid(last, level)
		}
		return t
	}
	switch h.Name {
	case RecName:
		u := *t
		u.Kids = slices.Clone(t.Kids)
		for i, k := range u.Kids {
			switch k.Kind {
			case KFn:
				u.Kids[i] = a.of(k)
			case KBound:
				a.fields[[2]int{level - 1 - k.Depth, k.Index}]++
			}
		}
		if a.set != "" {
			return App(Name(ObjectPrefix+a.set), &u)
		}
		return &u
	case "if":
		if len(t.Kids) == 4 {
			u := *t
			u.Kids = []*Term{h, t.Kids[1], a.term(t.Kids[2], level), a.term(t.Kids[3], level)}
			return &u
		}
	case CellName, PlaceName, MapPlaceName, BuildName:
		a.cell = true
		return kid(last, level)
	case ClaimName, RequireWhereName, RequireName, AscribeName, BorrowName:
		return kid(last, level)
	}
	return t
}

// standing is how often the variable at index i of the binder depth out stands in t.
func standing(t *Term, depth, i int) (n int) {
	if t.Kind == KBound && t.Depth == depth && t.Index == i {
		return 1
	}
	if t.Kind == KFn {
		depth++
	}
	for _, k := range t.Kids {
		n += standing(k, depth, i)
	}
	return n
}

// made is t with each name of round its maker's.
func made(t *Term, round, called map[string]bool) *Term {
	if t.Kind == KName {
		if round[t.Name] {
			u := *t
			u.Name = MakerPrefix + t.Name
			called[u.Name] = true
			return &u
		}
		return t
	}
	var u *Term // t, copied where the first part of it differs
	for i, k := range t.Kids {
		n := made(k, round, called)
		if n == k {
			continue
		}
		if u == nil {
			v := *t
			u = &v
			u.Kids = slices.Clone(t.Kids)
		}
		u.Kids[i] = n
	}
	if u != nil {
		return u
	}
	return t
}
