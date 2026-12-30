package eval

import (
	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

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
	if !isClo || e.logic != nil || PlantRuleGraphForgotten || !e.controls(t.f) && !readsAnother(c) {
		return e.ruleAt(t, i)
	}
	key := ruleElem{ruleKey{c.lam.id, c.env, t.at, 0, t.into}, i.t.Int}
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

// readsAnother is whether a rule's body applies a name it was given, a table or a function of the place it stands in. A ROUND THAT MAKES A TABLE FROM THE ONE BEFORE, Pascal's row from the row above, reads every table beneath
// it at each entry: 2^i of them at round i, so a loop of seventy rounds that is run while compiling met staging's step limit, and a right program was refused. PlantRoundsTableAgain.
func readsAnother(c clo) bool {
	if PlantRoundsTableAgain {
		return false
	}
	found := false
	walkExp(c.lam.Body, 0, func(x Exp, _ int) bool {
		if a, ok := x.(App); ok {
			_, name := a.F.(Var)
			found = found || name
		}
		return !found
	})
	return found
}

// PlantRoundsTableAgain computes such an entry at each read, as before (TestARunThatCostsTooMuchIsCode).
var PlantRoundsTableAgain bool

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

// byRule is `array { e(k) : k ∈ 0..n-1 }` where it is written. A rule is read at an index by staging e there, as often as it is read or never,
// which a term may be that does nothing (effects.md §2). One that runs an effect or writes a place happens once at each index, in order, where it
// is written, and the table is what it made. Read as a rule, `t = array { { io.print_int(k); k } : … }` printed nothing where t was not read, and
// twice where t[1] was read twice (ruleeffect-2026-12-22). PlantRuleEffectAtReads reads it so.
// NOR MAY ONE THAT ASKS A HOST'S OBJECT WAIT: the call does nothing, and answers of the object as it is where it stands (ADR 0256), so
// `t = array { size(l) + k : … }; push(l); t[0]` gave the size after the push. A place is read as it was (ruleOf); an object cannot be kept.
func (e *ev) byRule(n, f Val) Val {
	r := e.ruleOf(n, f)
	if e.logic != nil || PlantRuleEffectAtReads {
		return r
	}
	e.born(r)
	if d := e.deedsOf(f, map[string]bool{}); d.writes == "" && d.runs == "" && (d.reads == "" || PlantRuleReadsObjectLate) {
		return r
	}
	return e.tabulate(r)
}

// PlantRuleReadsObjectLate asks a host's object where the table is read, after what changed it, as before (TestARuleReadsAnObjectWhereItIsWritten).
var PlantRuleReadsObjectLate bool

// PlantRuleEffectAtReads runs a table's rule where the table is read, whatever it does, as before (TestARulesEffectHappensOnce).
var PlantRuleEffectAtReads bool

// inOrder is a rule's extension where making an element writes a place: filled by the loop `var t := array { … }` is, which carries what it
// writes from round to round as any loop does. A tabulation's body has no round before it, and the write was lost. PlantRuleWriteLost.
func (e *ev) inOrder(t rule) (Val, bool) {
	if e.logic != nil || PlantRuleWriteLost || e.deedsOf(t.f, map[string]bool{}).writes == "" {
		return nil, false
	}
	if e.tabler == nil {
		l := e.rd.read(core.FilledBy()).(Lam)
		e.tabler = &l
	}
	return e.apply(clo{lam: *e.tabler}, []Val{t.n, t.f}), true
}

// PlantRuleWriteLost makes a table whose rule writes a place as one whose does not, as before (TestARulesEffectHappensOnce).
var PlantRuleWriteLost bool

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

// PlantConstantTextIndexed asks the constant of a rule for its value at i, as before (TestAnEntryIsOfItsTablesKind).
var PlantConstantTextIndexed bool

// PlantRuleReadsNowInClaims has a claim read a rule's places as they are where the claim is, as before: `t = array { x + k : … }; x := a + 50; assert t[0] == a + 50` was accepted, and t[0] is a (TestARuleIsOfWhereItWasMadeInAClaim).
var PlantRuleReadsNowInClaims bool

// PlantProductsRuleReadsNow fills a table of products from its rule's places as they are where it is made, as before: the entries were what x had become (TestARuleIsOfWhereItWasMadeInAClaim).
var PlantProductsRuleReadsNow bool

// ruleAt is t's value at i, in the set of doubles a host is given where one is (rule.into).
func (e *ev) ruleAt(t rule, i Val) Val {
	if t.into == "" || e.logic != nil {
		return e.ruleValue(t, i)
	}
	if d, ok := i.(dyn); ok && e.sorts[d.v] == "" {
		e.sorts[d.v] = "int" // an index, which may be the entry
	}
	return e.included(e.ruleValue(t, i), t.into)
}

// ruleValue is t's value at i: its λ staged at i among the places as they were where t was made, in a claim too, which is of the same table.
func (e *ev) ruleValue(t rule, i Val) Val {
	if c, ok := t.f.(lit); ok && !PlantConstantTextIndexed { // k ↦ c, and c may be a text, which indexed is refused
		return c
	}
	if t.at == nil || e.logic != nil && PlantRuleReadsNowInClaims {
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
