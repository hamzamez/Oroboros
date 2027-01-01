package eval

import (
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// A PLACE THAT CALLS WHICH MAY OVERLAP TOUCH IS A PROCESS THAT ANSWERS (ADR 0267). A host that keeps a function and does not promise its calls one after another may
// run two at once, or one beside main; a place it touches stands behind a lock, its set the lock's invariant, and what the program may do with it is a step: a call of
// a definition it is lent to, `hit(n)`. A step takes the lock, has the place as any other for as long as the definition runs, puts it back and gives the lock up; so
// the steps are taken in one order that respects each caller's own, and each finds the place in its set (kept-research §5's theorem; O'Hearn 2007). Nothing is known of
// it from one step to the next, since the load says only its set.

// step runs f at as with the shared places it is lent taken, or answers false where it is lent none.
func (e *ev) step(f clo, as []Val) (Val, bool) {
	sig := e.p.Sigs[f.def]
	if f.def == "" || f.def == e.entryOf || sig == nil || len(sig.Params) != len(as) {
		return nil, false
	}
	var took []int
	for i, a := range as {
		p, ok := a.(place)
		if ty := sig.Params[i].Type; !ok || !strings.HasPrefix(ty, "cell ") && (!strings.HasPrefix(ty, "buffer ") || PlantTableNoStep) { // `n ∈ S inout`, and a table's `t ∈ Array(S) inout`
			continue
		}
		if s, ok := e.store[p.l].(slot); ok && s.shared {
			took = addPlace(took, p.l)
		}
	}
	if len(took) == 0 {
		return nil, false
	}
	if len(e.locks) > 0 && !PlantStepInAStep {
		e.refuse("%s is lent %s inside a step that has %s: a step waits for nothing, and another may have the two the other way round (ADR 0267). Lend both to one definition, which takes them together",
			core.ShowName(f.def), e.placeName[took[0]], e.placeName[e.locks[0].l])
	}
	before := e.locks
	said := e.said_(f.def, as)
	for i, a := range as {
		if p, ok := a.(place); ok && len(p.path) == 0 && e.placeName[p.l] != "" {
			said.Kids[1+i] = core.Name(e.placeName[p.l])
		}
	}
	for _, l := range took { // by their places, the order they are bound in: two steps that take two places take them alike (Dijkstra 1968)
		s := e.store[l].(slot)
		e.locks = append(e.locks, taken{l, s})
		e.lock(s, "lock")
		if n := len(e.cur.Stmts); n > 0 && !e.cur.closed { // whose step it is, for the report of the calls' order (ir/overlap.go)
			src := core.App(core.Name(ir.StepName), core.Name(e.placeName[l]), said)
			src.Line = int32(e.line)
			e.cur.Stmts[n-1].Src = src
		}
		e.touch(l)
		e.store[l] = e.load(s)
	}
	now := e.locks
	v := e.apply(f, as)
	e.locks = now
	for _, h := range now[len(before):] {
		if !e.cur.closed {
			e.save(h.s, e.store[h.l])
		}
		e.store[h.l] = h.s
	}
	e.give(now[len(before):])
	e.locks = before
	return v, true
}

// PlantTableNoStep takes no call that is lent a shared table for a step (TestAStepIsLentATable).
var PlantTableNoStep bool

// taken is a shared place a step has.
type taken struct {
	l int
	s slot
}

// addPlace is a place among those taken, in order and once.
func addPlace(ls []int, l int) []int {
	i := 0
	for i < len(ls) && ls[i] < l {
		i++
	}
	if i < len(ls) && ls[i] == l {
		return ls
	}
	return append(ls[:i:i], append([]int{l}, ls[i:]...)...)
}

func (e *ev) lock(s slot, op string) {
	if err := e.tg.RegisterSlotLock(s.name); err != nil {
		e.refuse("%v", err)
	}
	e.hostN++ // another call's step may have been between: what was read before the lock is not what is there (PlantStampBlindToHosts)
	if n := core.SlotLeafName(s.name, 0, op); !e.cur.closed && !PlantStepTakesNoLock {
		e.b.Call(e.cur.Region, n, e.tg.Prims.At(n), nil)
	}
}

// give gives locks up, the last taken first.
func (e *ev) give(hs []taken) {
	for i := len(hs) - 1; i >= 0; i-- {
		if !e.cur.closed {
			e.lock(hs[i].s, "unlock")
		}
	}
}

// crash is what a step does before its process ends: the lock is given up and nothing is stored, a failure being no state (ADR 0267 item 5).
func (e *ev) crash() {
	if !PlantCrashKeepsTheLock {
		e.give(e.locks)
	}
}

// outside refuses a shared place touched outside a step: between a read and a write that are not one step another call may come, and what it wrote is lost.
func (e *ev) outside(l int, what string) {
	s, ok := e.store[l].(slot)
	if !ok || !s.shared || PlantSharedTouchedApart {
		return
	}
	n := core.ShowName(e.placeName[l])
	e.refuse("%s is %s here, and a function given to a host that may run two calls of it at once touches it too: between this and what comes next another call may change it (ADR 0267). "+
		"Lend it to a definition, `fn step(%s ∈ … inout) (…) { … }`, whose call is one step", n, what, n)
}

// PlantSharedTouchedApart reads and writes a shared place where it stands, as a place of one process: updates between are lost (TestACallThatMayOverlapHoldsWhatIsShared).
// PlantStepTakesNoLock runs a step with no lock: counts are lost (TestASharedPlaceIsTouchedByItsSteps).
// PlantStepInAStep takes a second lock inside a step (TestACallThatMayOverlapHoldsWhatIsShared).
// PlantCrashKeepsTheLock leaves the lock taken where a step's process ends: every later step waits for ever (TestASharedPlaceIsTouchedByItsSteps).
var PlantSharedTouchedApart, PlantStepTakesNoLock, PlantStepInAStep, PlantCrashKeepsTheLock bool
