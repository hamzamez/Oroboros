package eval

import "github.com/hamzamez/oroboros/tally"

// A LOOP INSIDE A LOOP BEGINS WHERE IT ENDED A ROUND BEFORE (warmloop-2026-12-30).
//
// What a loop's variables are is the least fixed point of its round, found from below: the state it enters with, each part that a jump back changes made a variable, and the body staged again until no more is (loop). A loop inside it is found so in each of those rounds,
// so a nest of d loops, each settled in the usual two, staged its innermost body 2^d times.
//
// The outer's state only rises, and what the inner settles on rises with it: a jump that brings another value for some x brings another where x is any value. So what the inner settled on in a round is below what it settles on in the next, and from
// any state below the least fixed point the same rounds reach the same least fixed point (Kleene; Bourdoncle 1993, the inner component begun again from where it stands). The innermost body is staged d + 1 times.
//
// WHICH LOOP IS THE SAME ONE is by its path: the applications and the loops it stands in, each its node in the text, and which of those of one path it is. It is asked again what a path cannot say: a variable that began as changed, and that no jump changes, has no
// place in the least state, and the loop begins from nothing.

// settling is what the loops met in one round of a loop, or in a function's body, settled on.
type settling struct {
	was, now map[uint64]*settled // the round's before, and this one's
	nth      map[uint64]int      // how many of each path were met
}

// settled is what one loop settled on: which leaves of its variables and of each place are variables, and what the loops of its last round did.
type settled struct {
	vars   []bool
	places map[int][]bool
	in     map[uint64]*settled
}

// PlantLoopColdEachRound begins every loop from nothing each time, as before (TestANestOfLoopsIsStagedOnceADepth).
var PlantLoopColdEachRound bool

// PlantWarmEverything begins a loop with every part of it a variable, as a memory of another loop's would, and PlantWarmBelieved asks nothing of what it began with (TestALoopsStateIsTheLeast).
var PlantWarmEverything, PlantWarmBelieved bool

// LoopRounds counts the rounds loops are staged in, for a test.
var LoopRounds tally.N

// along is a path with one node more.
func along(path uint64, node int) uint64 { return (path ^ uint64(node+1)) * 1099511628211 }

// remembered is the memory's key for the loop at node, met now, and what it settled on a round before, nil where it was not met.
func (e *ev) remembered(node int) (uint64, *settled) {
	m := e.settles
	if m == nil || PlantLoopColdEachRound {
		return 0, nil
	}
	k := along(e.path, node)
	n := m.nth[k]
	m.nth[k] = n + 1
	k = along(k, -2-n)
	return k, m.was[k]
}

// begunAs is a state with the leaves that were variables variables from the start, where it is of the shape it had.
func begunAs(v Val, vars []bool) Val {
	as := atoms(v)
	if PlantWarmEverything {
		vars = make([]bool, len(as))
		for i := range vars {
			vars[i] = true
		}
	}
	if len(as) != len(vars) {
		return v
	}
	as = append([]Val(nil), as...)
	for i := range as {
		if vars[i] {
			as[i] = changes{}
		}
	}
	return with(v, as)
}

// variablesOf says which leaves of a state are variables, nil where it is not of from's shape or none is.
func variablesOf(state, from Val) []bool {
	as := atoms(state)
	if len(as) != len(atoms(from)) {
		return nil
	}
	out, is := make([]bool, len(as)), false
	for i := range as {
		_, out[i] = as[i].(changes)
		is = is || out[i]
	}
	if !is {
		return nil
	}
	return out
}

// moved is whether every variable of a state is given another value than its own by one of the jumps back.
func moved(state, now Val, back []Val) bool {
	as, ns := atoms(state), atoms(now)
	if len(as) != len(ns) {
		return false
	}
	seen := make([]bool, len(as))
	for _, b := range back {
		bs := like(state, b)
		if len(bs) != len(as) {
			return false
		}
		for i := range bs {
			seen[i] = seen[i] || !same(ns[i], bs[i], 1<<30)
		}
	}
	for i := range as {
		if _, ok := as[i].(changes); ok && !seen[i] {
			return false
		}
	}
	return true
}

// leastState is whether each variable the loop began with is given another value by a jump back, in its own variables and in the places.
func (e *ev) leastState(before *settled, state, now Val, store, held map[int]Val, cs []exit) bool {
	var back []Val
	var stores []map[int]Val
	for _, c := range cs {
		if !c.r.closed {
			back, stores = append(back, c.val), append(stores, c.store)
		}
	}
	if (before.vars != nil || PlantWarmEverything) && !moved(state, now, back) {
		return false
	}
	for id := range before.places {
		v, ok := store[id]
		if !ok {
			continue
		}
		back = back[:0]
		for _, s := range stores {
			back = append(back, s[id])
		}
		if !moved(v, held[id], back) {
			return false
		}
	}
	return true
}
