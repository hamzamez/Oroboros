package eval

import "github.com/hamzamez/oroboros/ir"

// A PART OF A TABLE IS THE TABLE AND TWO ENDS (tables.md, ADR 0074; arms-2026-12-23), and a program that goes on with less of what it had, a choice's
// arm or a loop's next round, chooses the ends and copies nothing:
//
//	t[a:b][c:d]             = t[a+c:a+d]
//	(c ? s[l:h] : t[m:k])   = (c ? s : t)[(c ? l : m) : (c ? h : k)]         t = t[0:len(t)]
//
// The second is a choice's (segments, join.go); a loop's variable is a choice too, between what it enters with and what each back edge brings.

// PlantPartOfPartNested keeps a part of a part as one of the other, so a loop's is deeper each round (TestALoopGoesOnWithAPartOfItsTable).
var PlantPartOfPartNested bool

// PlantLoopPartsShut carries a part in a loop as one value, as before: a loop's state is a segment and then another
// (TestALoopGoesOnWithAPartOfItsTable).
var PlantLoopPartsShut bool

// part is b[lo:hi].
func (e *ev) part(b, lo, hi Val) Val {
	s, ok := b.(seg)
	if !ok || e.logic != nil || PlantPartOfPartNested {
		return seg{b: b, lo: lo, hi: hi}
	}
	end := s.hi // t[a:b][c:len(t[a:b])] ends where t[a:b] does
	if d, ok := hi.(dyn); !ok || !e.isLengthOf(d.v, s) {
		end = e.prim("+", []Val{s.lo, hi})
	}
	return seg{b: s.b, lo: e.prim("+", []Val{s.lo, lo}), hi: end}
}

// partLength is len(b[lo:hi]) = hi - lo, noted as that length.
func (e *ev) partLength(t seg) Val {
	n := e.prim("-", []Val{t.hi, t.lo})
	if d, ok := n.(dyn); ok && e.logic == nil {
		if e.partOf == nil {
			e.partOf = map[ir.V]seg{}
		}
		e.partOf[d.v] = t
	}
	return n
}

// partIsEmpty says the comparison n == 0 is of the length of a part, n = hi - lo. It is a natural, so it is 0 where it is at most 0, and that is the form
// whose denial orders the ends: lo < hi, by which a search that goes on with half of what it has is seen to end. PlantEmptyPartByEquality.
func (e *ev) partIsEmpty(n, zero Val) bool {
	d, ok := n.(dyn)
	if !ok || !isZero(zero) || PlantEmptyPartByEquality || e.logic != nil {
		return false
	}
	t, ok := e.partOf[d.v]
	return ok && !isZero(t.lo)
}

// PlantEmptyPartByEquality asks whether a part is empty by its length's equality with 0 (TestALoopOverPartsEnds).
var PlantEmptyPartByEquality bool

// isLengthOf says v is the length s has: hi - lo as read of it, or hi where it begins the table.
func (e *ev) isLengthOf(v ir.V, s seg) bool {
	for i := 0; i < 64; i++ {
		if t, ok := e.partOf[v]; ok && same(t.b, s.b, 1<<30) && same(t.lo, s.lo, 1<<30) && same(t.hi, s.hi, 1<<30) {
			return true
		}
		src, ok := e.piSrc[v]
		if !ok {
			return false
		}
		v = src
	}
	return false
}

// opened is a loop's state with each part of a table in it its table and its ends, each a leaf of the state; closed is the state again.
func opened(v Val) Val {
	return throughout(v, func(v Val) Val {
		if s, ok := v.(seg); ok && !PlantLoopPartsShut {
			return tup{vs: []Val{s.b, s.lo, s.hi}, part: true}
		}
		return v
	})
}

func closed(v Val) Val {
	if t, ok := v.(tup); ok && t.part {
		return seg{b: t.vs[0], lo: t.vs[1], hi: t.vs[2]}
	}
	switch t := v.(type) {
	case tup:
		return t.with(every(t.vs, closed))
	case rec:
		return rec{t.labels, every(t.vs, closed)}
	}
	return v
}

// openedAs opens a back edge's value, a table whole where the state holds a part.
func openedAs(state, v Val) Val {
	switch s := state.(type) {
	case tup:
		if s.part {
			switch w := v.(type) {
			case tab, graph, rule:
				return tup{vs: []Val{w, integer(0), length{w}}, part: true}
			}
			return opened(v)
		}
		if w, ok := v.(tup); ok && len(w.vs) == len(s.vs) {
			out := make([]Val, len(w.vs))
			for i := range w.vs {
				out[i] = openedAs(s.vs[i], w.vs[i])
			}
			return w.with(out)
		}
	case rec:
		if w, ok := v.(rec); ok && len(w.vs) == len(s.vs) {
			out := make([]Val, len(w.vs))
			for i := range w.vs {
				out[i] = openedAs(s.vs[i], w.vs[i])
			}
			return rec{w.labels, out}
		}
	}
	return opened(v)
}

// partsLater are a loop's variables that enter as a table and go round, on some back edge, as a part of one.
func partsLater(inits []Val, cs []exit) []int {
	if PlantLoopPartsShut {
		return nil
	}
	var is []int
	for i, v := range inits {
		switch v.(type) {
		case tab, graph, rule:
		default:
			continue
		}
		for _, c := range cs {
			if t, ok := c.val.(tup); ok && !c.r.closed && len(t.vs) == len(inits) {
				if _, ok := t.vs[i].(seg); ok {
					is = append(is, i)
					break
				}
			}
		}
	}
	return is
}

func throughout(v Val, f func(Val) Val) Val {
	switch t := v.(type) {
	case tup:
		return t.with(every(t.vs, func(x Val) Val { return throughout(x, f) }))
	case rec:
		return rec{t.labels, every(t.vs, func(x Val) Val { return throughout(x, f) })}
	}
	return f(v)
}

func every(vs []Val, f func(Val) Val) []Val {
	out := make([]Val, len(vs))
	for i, v := range vs {
		out[i] = f(v)
	}
	return out
}
