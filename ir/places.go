package ir

import "sort"

// THE PLACES OF AN EFFECT (ADR 0269 item 1, effects-research §2): φ, what is read and what is written. A place is a cell, a leaf of a static slot, a host's object, or the world, ω, which is all a declaration that says nothing may touch beside what it is given.
// A table is none: the IR threads one as versions, so a value names its state and two of one value are never in each other's way.
//
// Bernstein's condition (1966) is the law they are for: what reads and writes in places apart may be done in either order, and at once.

type placeKind uint8

const (
	inWorld  placeKind = iota
	inCell             // a cell, by the reference to it
	inObject           // a host's object, by its name
	inSlot             // a leaf of a slot
)

// Place is one.
type Place struct {
	kind placeKind
	v    V
	slot string
	leaf int
}

// World is ω.
var World = Place{}

func (p Place) less(q Place) bool {
	switch {
	case p.kind != q.kind:
		return p.kind < q.kind
	case p.v != q.v:
		return p.v < q.v
	case p.slot != q.slot:
		return p.slot < q.slot
	}
	return p.leaf < q.leaf
}

// Places is a set of them, in order, never written once made.
type Places []Place

func placesOf(ps ...Place) Places {
	sort.Slice(ps, func(i, j int) bool { return ps[i].less(ps[j]) })
	out := Places(ps[:0])
	for i, p := range ps {
		if i == 0 || p != ps[i-1] {
			out = append(out, p)
		}
	}
	return out
}

// Or is the union.
func (a Places) Or(b Places) Places {
	switch {
	case len(b) == 0:
		return a
	case len(a) == 0:
		return b
	}
	i, j, more := 0, 0, false
	for j < len(b) { // most unions add nothing: a loop's rounds, a call written again
		for i < len(a) && a[i].less(b[j]) {
			i++
		}
		if i == len(a) || a[i] != b[j] {
			more = true
			break
		}
		j++
	}
	if !more {
		return a
	}
	out := make(Places, 0, len(a)+len(b))
	i, j = 0, 0
	for i < len(a) || j < len(b) {
		switch {
		case j == len(b) || i < len(a) && a[i].less(b[j]):
			out, i = append(out, a[i]), i+1
		case i == len(a) || b[j].less(a[i]):
			out, j = append(out, b[j]), j+1
		default:
			out, i, j = append(out, a[i]), i+1, j+1
		}
	}
	return out
}

func (a Places) has(k placeKind) bool {
	for _, p := range a {
		if p.kind == k {
			return true
		}
	}
	return false
}

// Meet is a place of both that `of` keeps, and whether there is one.
func (a Places) Meet(b Places, of func(Place) bool) (Place, bool) {
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i].less(b[j]):
			i++
		case b[j].less(a[i]):
			j++
		case of(a[i]):
			return a[i], true
		default:
			i, j = i+1, j+1
		}
	}
	return Place{}, false
}

// Apart is Bernstein's condition over the places `of` keeps: neither writes what the other reads or writes. It gives the first place where they are not.
func (e Effect) Apart(f Effect, of func(Place) bool) (Place, bool) {
	if p, ok := e.Writes.Meet(f.Writes, of); ok {
		return p, false
	}
	if p, ok := e.Writes.Meet(f.Reads, of); ok {
		return p, false
	}
	if p, ok := f.Writes.Meet(e.Reads, of); ok {
		return p, false
	}
	return Place{}, true
}
