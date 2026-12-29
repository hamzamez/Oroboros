package eval

import (
	"slices"
	"strconv"
)

// WHAT ITS SCOPE WRITES BY ELEMENT, A `var` HOLDS IN A BUFFER FROM ITS FIRST VALUE. `var t := xs` with a `t[i] := v` in its block is a buffer by its text (core/scope.go). One written by a function it is lent to, `put(t, i, v)`, or
// a table in a record, `l.t[i] := v`, was a value until its first write, which copied it; where that write was on one way of an `if`, the ways joined as a value, and the next write copied it again: in a loop, at every round.
//
// The parts written are read off the scope's text, a function's through the places it is lent (its own scope's, by the same reading). A part no text here writes is left as it is, and one a host writes is given its copy at the call (own).

// PlantWriteUnforeseen holds a value until it is written, as before (TestARecordsTableIsWrittenInPlace).
var PlantWriteUnforeseen bool

// PlantVarShares has a `var` begin with the storage of the one it is given, as before: the first store into either was refused by P3, where a `var` is of its own (TestAVarOfAVarIsItsOwn).
var PlantVarShares bool

// apartFrom is v, which init says and a new place begins with, with a copy of each buffer in it that another place still has: one init names, where the scope of the new place, body, names it too, or where it is of a block around this one
// and may be read when that goes on. (A buffer whose place is named no more is taken as it is.)
func (e *ev) apartFrom(v Val, init Exp, en *env, body Exp) Val {
	if e.logic != nil || PlantVarShares || !holdsLive(v) {
		return v
	}
	kept := false
	walkExp(init, 0, func(x Exp, d int) bool {
		n, ok := x.(Var)
		if !ok || n.D < d || kept {
			return !kept
		}
		p, ok := en.at(n.D-d, n.I).(place)
		if !ok {
			return true
		}
		if kept = e.home[p.l] != nil && e.home[p.l] != e.cur; !kept {
			walkExp(body, 0, func(y Exp, in int) bool {
				m, ok := y.(Var)
				kept = kept || ok && m.D == in+1+n.D-d && m.I == n.I
				return !kept
			})
		}
		return !kept
	})
	if !kept {
		return v
	}
	return e.copyLive(v)
}

// holdsLive is whether a buffer is in v.
func holdsLive(v Val) bool {
	switch v := v.(type) {
	case tab:
		return v.live
	case rec:
		return slices.ContainsFunc(v.vs, holdsLive)
	}
	return false
}

// copyLive is v with a copy of each buffer in it.
func (e *ev) copyLive(v Val) Val {
	switch t := v.(type) {
	case tab:
		if t.live {
			n := e.length(v)
			return e.fill(e.fresh(n, e.element(v)), n, v)
		}
	case rec:
		vs := slices.Clone(t.vs)
		for i := range vs {
			vs[i] = e.copyLive(vs[i])
		}
		return rec{t.labels, vs}
	}
	return v
}

// ownFirst is v, the first value of a place whose scope is body, with a buffer at each part that body writes by element.
func (e *ev) ownFirst(v Val, body Exp) Val {
	if e.logic != nil || PlantWriteUnforeseen || !holdsAValue(v) {
		return v
	}
	for _, path := range e.partsWritten(body, 0) {
		if tableAt(v, path) {
			v = e.ownedAt(v, path)
		}
	}
	return v
}

// holdsAValue is whether v is a table that is a value or a record with one in it.
func holdsAValue(v Val) bool {
	switch v := v.(type) {
	case tab:
		return !v.live
	case graph, rule:
		return true
	case rec:
		return slices.ContainsFunc(v.vs, holdsAValue)
	}
	return false
}

// tableAt is whether v holds a table at path that is a value.
func tableAt(v Val, path []string) bool {
	for _, l := range path {
		r, ok := v.(rec)
		i := slices.Index(r.labels, l)
		if !ok || i < 0 {
			return false
		}
		v = r.vs[i]
	}
	switch v := v.(type) {
	case tab:
		return !v.live
	case graph, rule:
		return true
	}
	return false
}

// partsWritten are the parts of the i-th binder of body's scope that body writes by element.
func (e *ev) partsWritten(body Exp, i int) (parts [][]string) {
	add := func(path []string) {
		if !slices.ContainsFunc(parts, func(q []string) bool { return slices.Equal(q, path) }) {
			parts = append(parts, path)
		}
	}
	// the part of the binder that x names, d binders in
	at := func(x Exp, d int) ([]string, bool) {
		var path []string
		for {
			switch t := x.(type) {
			case Get:
				path, x = append(path, t.L), t.X
				continue
			case Segment:
				if len(path) > 0 {
					return nil, false
				}
				x = t.B
				continue
			case Var:
				slices.Reverse(path)
				return path, t.D == d && t.I == i
			}
			return nil, false
		}
	}
	walkExp(body, 0, func(x Exp, d int) bool {
		switch t := x.(type) {
		case Assign:
			a, ok := t.X.(App)
			if g, isG := a.F.(Glob); ok && isG && g.Name == "set" && len(a.Args) == 3 {
				if path, ok := at(t.P, d); ok {
					add(path)
				}
			}
		case Borrow: // what is lent has a name of its own inside; a function that only lends it on has none
			for j, a := range t.Xs {
				if path, ok := at(a, d); ok {
					for _, q := range e.partsWritten(t.Body, j) {
						add(append(slices.Clone(path), q...))
					}
				}
			}
		case App:
			g, ok := t.F.(Glob)
			if !ok || e.p.Defs[g.Name] == nil || e.prog.logicKind(g.Name) != "" && !PlantTheoremLookedInto { // a theorem writes nothing, and has no value to look into
				break
			}
			f, _ := e.global(g.Name).(clo)
			lent := e.modes(g.Name, f)
			for k, a := range t.Args {
				if lent == nil || !lent(k) {
					continue
				}
				if path, ok := at(a, d); ok {
					for _, q := range e.partsLent(g.Name, f, k) {
						add(append(slices.Clone(path), q...))
					}
				}
			}
		}
		return true
	})
	return parts
}

// partsLent are the parts of its k-th parameter that a function writes by element, read once.
func (e *ev) partsLent(name string, f clo, k int) [][]string {
	key := name + "\x00" + strconv.Itoa(k)
	if ps, ok := e.lentParts[key]; ok {
		return ps
	}
	if e.lentParts == nil {
		e.lentParts = map[string][][]string{}
	}
	e.lentParts[key] = nil // a function of the program calls none that calls it (ADR 0014)
	e.lentParts[key] = e.partsWritten(f.lam.Body, k)
	return e.lentParts[key]
}

// PlantTheoremLookedInto asks a theorem used below a record in a `var` what it writes, and it is refused as no value, as before (TestATheoremOfALentRecordsPart).
var PlantTheoremLookedInto bool
