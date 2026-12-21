package eval

import "github.com/hamzamez/oroboros/ir"

// A TABLE BY A RULE IS A VALUE (ADR 0253; data.md §1). `t = array { e(k) : k ∈ 0..n-1 }` is the graph {(k, e(k))}, and a name bound with
// `=` never changes (ADR 0047), so what e reads of a cell or a buffer is what it held where t was bound. The graph is not made there: it
// is read at i by staging e(i), where the read is. So a rule keeps the places its λ reaches as they were, and is staged among them. Read
// as they are at the read, `x := 1; t = array { x + k : … }; x := 50; t[0]` was 50, where the same table given by its values was 1, and
// a table made of t had either, as its graph was remembered or not.

// ruleElem is an element of a rule, the rule's key and the index.
type ruleElem struct {
	ruleKey
	k int64
}

// ruleElement is t's value at a known index, staged once (call-by-need, as the whole graph is, ruleGraph): a rule whose body chooses or
// loops may read another, and that another, so an element under d tables made of tables cost every one beneath it again at each read,
// and the grammar of grammars in lib/grammar 2.3 s of every program that imports it (rulevalue-2026-12-19). Kept where its value is
// static and its staging wrote nothing down.
func (e *ev) ruleElement(t rule, i lit) Val {
	c, isClo := t.f.(clo)
	if !isClo || e.logic != nil || PlantRuleGraphForgotten || !controls(t.f) {
		return e.ruleAt(t, i)
	}
	key := ruleElem{ruleKey{c.lam.id, c.env, t.at, 0}, i.t.Int}
	if v, ok := e.ruleElems[key]; ok {
		return v
	}
	before, at := len(e.cur.Stmts), e.cur
	v := e.ruleAt(t, i)
	if e.cur == at && !e.cur.closed && len(e.cur.Stmts) == before && static(v) {
		if e.ruleElems == nil {
			e.ruleElems = map[ruleElem]Val{}
		}
		e.ruleElems[key] = v
	}
	return v
}

// held is what the places a rule reaches held where it was made.
type held struct {
	store  map[int]Val
	writes int // the places written by then, for a place kept in memory (slot), whose contents no value of the compiler is
}

// PlantRuleReadsNow reads a rule's places as they are where it is read, as before (TestATableByARuleIsAValue).
var PlantRuleReadsNow bool

// ruleOf is the table by the rule f on [0, n), made here.
func (e *ev) ruleOf(n, f Val) rule {
	r := rule{n: n, f: f}
	if e.logic != nil || len(e.store) == 0 || PlantRuleReadsNow {
		return r
	}
	ls := map[int]bool{}
	reached(f, map[*env]bool{}, ls)
	for l := range ls {
		if v, ok := e.store[l]; ok {
			if r.at == nil {
				r.at = &held{store: map[int]Val{}, writes: e.nwrites}
			}
			r.at.store[l] = v
		}
	}
	return r
}

// reached puts in ls the places v reaches: itself, or through a function's environment or a product's parts. A rule in it holds its own.
func reached(v Val, seen map[*env]bool, ls map[int]bool) {
	switch v := v.(type) {
	case place:
		ls[v.l] = true
	case tup:
		for _, x := range v.vs {
			reached(x, seen, ls)
		}
	case rec:
		for _, x := range v.vs {
			reached(x, seen, ls)
		}
	case graph:
		for _, x := range v.vs {
			reached(x, seen, ls)
		}
	case seg:
		reached(v.b, seen, ls)
	case shifted:
		reached(v.b, seen, ls)
	case clo:
		for en := v.env; en != nil && !seen[en]; en = en.up {
			seen[en] = true
			for _, x := range en.vs {
				reached(x, seen, ls)
			}
		}
	}
}

// ruleAt is t's value at i: its λ staged at i among the places as they were where t was made.
func (e *ev) ruleAt(t rule, i Val) Val {
	if t.at == nil || e.logic != nil {
		return e.apply(t.f, []Val{i})
	}
	moved, stale := false, []int(nil)
	for l, was := range t.at.store {
		now, ok := e.store[l]
		if _, kept := now.(slot); kept && e.nwrites != t.at.writes {
			stale = append(stale, l)
		}
		if !ok || !identical(was, now) {
			moved = true
		}
	}
	if len(stale) > 0 {
		was := e.stale
		e.stale = map[int]bool{}
		for _, l := range stale {
			e.stale[l] = true
		}
		defer func() { e.stale = was }()
	}
	if !moved {
		return e.apply(t.f, []Val{i})
	}
	now := e.store
	e.store = copyStore(now)
	for l, was := range t.at.store {
		e.store[l] = was
	}
	v := e.apply(t.f, []Val{i})
	for l, was := range t.at.store {
		if !identical(was, e.store[l]) {
			e.refuse("a table's rule writes %s: a table is a value, and reading it changes nothing", e.bufName(l))
		}
	}
	e.store = now
	return v
}

// staleRead refuses the read of a place kept in memory for its host, at a rule made before a write: what it held then is nowhere.
func (e *ev) staleRead(l int) {
	if e.stale[l] {
		e.refuse("a table by a rule reads %s, which is kept in memory for its host and may have been written since the table was bound: the "+
			"table is of what it held then (ADR 0253). Keep the table with `alloc(…)` where it is bound", e.bufName(l))
	}
}

// identical says two values are one without reading a table's entries: a place no one wrote holds the very value it held.
func identical(a, b Val) bool {
	if x, ok := a.(graph); ok {
		y, ok := b.(graph)
		return ok && len(x.vs) == len(y.vs) && (len(x.vs) == 0 || &x.vs[0] == &y.vs[0])
	}
	return same(a, b, 1<<30)
}

func sameHeld(a, b *held, mark ir.V) bool {
	if a == nil || b == nil {
		return a == b
	}
	if len(a.store) != len(b.store) {
		return false
	}
	for l, v := range a.store {
		if w, ok := b.store[l]; !ok || !same(v, w, mark) {
			return false
		}
	}
	return true
}
