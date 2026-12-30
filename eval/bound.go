package eval

import (
	"maps"

	"github.com/hamzamez/oroboros/ir"
)

// A TABLE BOUND BEFORE A LOOP IS MADE BEFORE IT (ADR 0071: work stays where it was written). A static table is a value, made for the program where one is
// wanted, and wanted inside a loop it was made there at every turn: a buffer that starts as a table built the whole table again for each element it copied, and
// a table of 64 KB hashed a hundred times was filled a hundred times. Where it is made is the least place that has it once: in front of the outermost loop
// entered since the table was written. One written inside the loop is the loop's own work and stays.
//
// What the loop's guards say is not said in front of it, so a table by a rule whose arithmetic is of a value a guard spoke of, or that owes a claim, is made
// where it is read, as its elements are (byRule).

// born notes where a table was written.
func (e *ev) born(v Val) Val {
	if e.logic != nil {
		return v
	}
	if k, ok := bornOf(v); ok {
		if e.bornIn == nil {
			e.bornIn = map[any]*region{}
		}
		if _, had := e.bornIn[k]; !had {
			e.bornIn[k] = e.cur
		}
	}
	return v
}

// bornOf is what a static table is known by: a graph's first element, a rule's λ and the environment it was made in.
func bornOf(v Val) (any, bool) {
	switch v := v.(type) {
	case graph:
		if len(v.vs) > 0 {
			return &v.vs[0], true
		}
	case rule:
		if c, ok := v.f.(clo); ok && v.at == nil {
			return ruleKey{lam: c.lam.id, env: c.env, into: v.into}, true
		}
	}
	return nil, false
}

type boundKey struct {
	top *region
	of  any
}

// ahead makes a table in front of the outermost loop entered since it was written, once for that loop; false where there is none, or where it cannot be made there.
func (e *ev) ahead(v Val) (tab, bool) {
	if e.logic != nil || e.cur.closed || e.anew || PlantTableMadeEachTurn {
		return tab{}, false
	}
	k, ok := bornOf(v)
	if !ok {
		return tab{}, false
	}
	if g, isGraph := v.(graph); isGraph && literal(g) { // a table of constants is constTable's
		return tab{}, false
	}
	in := e.bornIn[k]
	way := append(append([]*region(nil), e.outer...), e.cur)
	at, top := -1, -1
	for i, r := range way {
		if r == in && in != nil {
			at = i
		} else if at >= 0 && r.fn { // a function a host is given makes its own
			return tab{}, false
		} else if at >= 0 && top < 0 && r.many {
			top = i
		}
	}
	if top < 0 {
		return tab{}, false
	}
	key := boundKey{way[top], k}
	if t, had := e.bound_[key]; had {
		return t, len(t.cols) > 0
	}
	if e.bound_ == nil {
		e.bound_ = map[boundKey]tab{}
	}
	e.bound_[key] = tab{} // where it is not made there, it is not tried again
	if r, isRule := v.(rule); isRule {
		if d := e.deedsOf(r.f, map[string]bool{}); d.writes != "" || d.runs != "" {
			return tab{}, false
		}
	}
	r := &region{Region: &ir.Region{}}
	var t tab
	func() {
		cur, outer, ren, store, truth := e.cur, e.outer, e.ren, e.store, e.truthOf
		defer func() { e.cur, e.outer, e.ren, e.store, e.truthOf = cur, outer, ren, store, truth }()
		e.cur, e.outer, e.truthOf = r, append([]*region(nil), way[:top]...), maps.Clone(way[top].truth0)
		e.ren, e.store = map[ir.V]ir.V{}, copyStore(way[top].store0)
		for a, b := range way[top].ren0 {
			e.ren[a] = b
		}
		switch v := v.(type) {
		case graph:
			t = e.materialize(v)
		case rule:
			t = e.tabulate(v)
		}
	}()
	if r.closed || !e.aloof(r.Region, way[top:]) {
		return tab{}, false
	}
	t.fresh = nil // every turn reads it, so none may write it
	way[top].pending = append(way[top].pending, r.Stmts...)
	e.bound_[key] = t
	return t, true
}

// aloof is whether what a region writes needs nothing of the loop's: no value made in it, no claim, and no arithmetic of a value its guards spoke of.
func (e *ev) aloof(r *ir.Region, loop []*region) bool {
	its, mine := map[ir.V]bool{}, map[ir.V]bool{}
	note := func(r *ir.Region, m map[ir.V]bool) {
		for _, v := range r.Params {
			m[v] = true
		}
		for _, p := range r.Pis {
			m[p.V] = true
		}
		for _, s := range r.Stmts {
			for _, v := range s.Res {
				m[v] = true
			}
		}
	}
	for _, l := range loop {
		note(l.Region, its)
	}
	ok := true
	var walk func(r *ir.Region)
	walk = func(r *ir.Region) {
		if r == nil {
			return
		}
		note(r, mine)
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch s.Op {
			case ir.ORequire, ir.OFn:
				ok = false
			}
			for _, v := range s.Args {
				if its[v] || !mine[v] && e.ren[v] != 0 && s.Op != ir.OTabulate && s.Op != ir.ONew && s.Op != ir.OArray && !PlantGuardForgotten {
					ok = false
				}
			}
			for _, b := range s.Sub {
				walk(b)
			}
		}
		for _, v := range r.Args {
			ok = ok && !its[v]
		}
		for _, p := range r.Pis {
			ok = ok && !its[p.Of] && !its[p.Other]
		}
		ok = ok && (r.T != ir.TBranch || !its[r.Cond])
		walk(r.Then)
		walk(r.Else)
	}
	walk(r)
	return ok
}

// PlantTableMadeEachTurn makes a table where it is read, whatever loop that is in, as before (TestATableIsMadeWhereItWasWritten).
var PlantTableMadeEachTurn bool

// PlantGuardForgotten makes a table in front of a loop whose guards its arithmetic rests on (TestATableIsMadeWhereItWasWritten).
var PlantGuardForgotten bool
