package ir

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A PROGRAM OF PROCESSES RUN IN ANOTHER OF ITS ORDERS (ADR 0301 item 4, spec/processes.md §4). What a target does by default is one run of the set the meaning gives; here each choice the meaning leaves open is drawn, from a seed, so a run is any of
// the set and no other. Two things are chosen, and nothing else in §4 is:
//
//	which message on its way arrives next       among those that nothing on its way to the same process was sent before (ADR 0293)
//	which process goes on next                   where one has something to do and waits for nothing
//
// THE PLACES A PROCESS MAY BE STOPPED AT ARE FEW, by Lipton's reduction (1975). A receive commutes with what another does before it, a send, a start and an end with what another does after them, since an arrival is a step of its own; so a step is
// one with all that follows it up to the next thing done on the outside, and to stop before each of those, and before main's end, is to stop anywhere. The evaluator writes `#yield` there (eval/process.go), one for each call of the target's, whatever that is made of.
//
// WHAT A MESSAGE COMES AFTER IS KEPT, not guessed at. The past of a process is a set of messages on their way: those sent before what it does next by the → of ADR 0293. What it sends takes that set with it, and who takes the message adds it to its own.
// A message whose past has one to the same process waits for that one, and is among those to draw from when none is left. Of messages to one process the last alone is in the past of who sent it, since the last waits for the rest (Kshemkalyani and Singhal 1998).
//
//	ways   the messages that may arrive, each its number among those left (schedule.go's `left`), and for each process that goes on by itself the message that says so
//	cells  the pasts, linked: a message's number, which message it is, and the next
//	graves the past of each process that has ended, while something of it is on its way: a `watch` of it is told after all it sent

// the words of a message before its parts, in such a program
const (
	msgID     = msgHead + iota // the step that sent it, from 1 and never the same: 0 where it has arrived. Those a death tells are of one step
	msgPast                    // its past
	msgHeld                    // the first of those that wait for it, linked as those left are
	msgOrders                  // how many words there are
)

// the words of drawn.state
const (
	stateLast    = iota // the last number drawn
	stateSent           // how many messages were sent
	stateFree           // the first cell that is free
	stateOutside        // the past of what comes from outside, which is in order as it comes
	stateTold           // what a death being told has sent so far
	stateTimed          // the last message for later whose time has come, for each it is to
	stateWords
)

type drawn struct {
	ways, cells, graves, state V
	row                        int64 // where in a row its process's past is
}

// past is where a past is held: its first cell, from 1, in a table at a place.
type past struct{ table, at V }

// The faults a scheduler may have, each against one law of processes.md §4 (TestAnOrderDrawnIsOneTheMeaningAllows).
var (
	PlantSenderUnordered bool // two messages of one process to another arrive in any order
	PlantCauseOvertaken  bool // what was sent because of a message arrives before it
	PlantDeathToldEarly  bool // a death is told before what the dead one sent
	PlantEndInSteps      bool // what a death tells is of a step each, so what comes of one overtakes another
	PlantTimesUnordered  bool // two messages for later to one process arrive in any order, once the time of both has come
	PlantNeverStopped    bool // a process is never stopped but where it waits, so what it does on the outside in one step is never parted
)

// drawnOrder is Schedule for a program run in an order drawn. Where a process cannot be kept while it is stopped at one of those places, a value it holds there being of the host's and in no table, it is stopped where it waits alone, and that is noted.
func drawnOrder(tg *emit.Target, fs map[string]*Func, main string) (*Func, error) {
	tg.Orders.Processes = true
	f, err := schedule(tg, yielding(tg, fs, main, !PlantNeverStopped), main)
	if err != nil && !PlantNeverStopped {
		why := err
		if f, err = schedule(tg, yielding(tg, fs, main, false), main); err == nil {
			tg.Orders.Whole = why
		}
	}
	return f, err
}

// yielding is a copy of each function with its `#yield`s where a process may be stopped: of those the evaluator wrote, the ones that something done on the outside follows, and one before main's end. Where all is false, that one alone.
func yielding(tg *emit.Target, fs map[string]*Func, main string, all bool) map[string]*Func {
	out := map[string]*Func{}
	for n, f := range fs {
		g := *f
		g.Body = copyRegion(f.Body, func(v V) V { return v })
		keepYields(tg, g.Body, all)
		if n == main && !PlantNeverStopped {
			endsYield(g.Body)
		}
		out[n] = &g
	}
	return out
}

// Unyielded takes them all out: of a program with no process there is one order.
func Unyielded(f *Func) {
	f.Walk(func(r *Region) { r.Stmts = slices.DeleteFunc(r.Stmts, isYield) })
}

func isYield(s Stmt) bool { n, _ := opOf(&s); return n == core.YieldName }

func keepYields(tg *emit.Target, r *Region, all bool) {
	kept := make([]Stmt, 0, len(r.Stmts))
	for i, s := range r.Stmts {
		if isYield(s) && !(all && doneOutside(tg, r, i+1)) {
			continue
		}
		for _, sub := range s.Sub {
			keepYields(tg, sub, all && (s.Op == OIf || s.Op == OLoop)) // no process stops in the middle of anything else
		}
		kept = append(kept, s)
	}
	r.Stmts = kept
	if r.T == TBranch {
		keepYields(tg, r.Then, all)
		keepYields(tg, r.Else, all)
	}
}

// doneOutside says that from r's statement i on something is done on the outside before the next `#yield`.
func doneOutside(tg *emit.Target, r *Region, i int) bool {
	for ; i < len(r.Stmts); i++ {
		s := &r.Stmts[i]
		if isYield(*s) {
			return false
		}
		if s.Op == OCall && !strings.HasPrefix(s.Name, "#") {
			if p, ok := tg.Prims.Get(s.Name); ok && !p.Pure {
				return true
			}
		}
		for _, sub := range s.Sub {
			if s.Op != OFn && doneOutside(tg, sub, 0) {
				return true
			}
		}
	}
	return r.T == TBranch && (doneOutside(tg, r.Then, 0) || doneOutside(tg, r.Else, 0))
}

func endsYield(r *Region) {
	if r.T == TBranch {
		endsYield(r.Then)
		endsYield(r.Else)
	} else if r.T == TYield {
		r.Stmts = append(r.Stmts, Stmt{Op: OCall, Name: core.YieldName})
	}
}

// ---- what is written

// The numbers drawn are Lehmer's (1951), x := 48271·x mod 2^31 − 1 (Park and Miller 1988, 1993): a product is below 2^47, so they are the same in every target's word.
const (
	drawTimes = 48271
	drawMod   = 1<<31 - 1
)

// SoonLater is how long a message for later may have to go, in microseconds, and still be drawn while others are on their way: the program then waits so long.
const SoonLater = 1_000_000

func (w *world) beginsDrawn() {
	d := w.drawn
	d.ways, d.cells, d.graves, d.state = w.vec("empty", word), w.vec("empty", word), w.vec("empty", word), w.vec("empty", word)
	zero := w.zero(word)
	seed := w.call("proc/order.seed") // the environment's, −1 where it says none
	seed = w.either(w.op(OLt, seed, zero), []string{word}, func() []V { return []V{w.num(w.tg.Orders.Seed)} }, func() []V { return []V{seed} })[0]
	w.within(seed, 0, emit.LastSeed)
	x := w.plus(seed, 1)
	state := []V{w.op(ORem, w.op(OMul, x, w.num(drawTimes)), w.num(drawMod))}
	for len(state) < stateWords {
		state = append(state, zero)
	}
	w.push(word, d.state, state...)
}

func (w *world) stateAt(i int64) V { return w.vec("at", word, w.drawn.state, w.num(i)) }

func (w *world) setState(i int64, v V) { w.vec("put", word, w.drawn.state, w.num(i), v) }

// draw is a number from 0 below n, which is 1 at least.
func (w *world) draw(n V) V {
	last := w.stateAt(stateLast)
	w.within(last, 1, drawMod-1)
	x := w.op(ORem, w.op(OMul, last, w.num(drawTimes)), w.num(drawMod))
	w.setState(stateLast, x)
	return w.op(ORem, x, n)
}

// within says in the text what is so of a number read from a table: an assumption is no code, and what divides by it is asked no more.
func (w *world) within(x V, lo, hi int64) {
	w.add(Stmt{Op: OAssume, Args: []V{w.op(OGe, x, w.num(lo))}})
	w.add(Stmt{Op: OAssume, Args: []V{w.op(OLe, x, w.num(hi))}})
}

// ---- the pasts

const cellWords = 3

func (w *world) cellPart(c V, part int64) V { // where it is, c from 1
	return w.plus(w.op(OMul, w.op(OSub, c, w.num(1)), w.num(cellWords)), part)
}

func (w *world) cell(slot, id, next V) V {
	d, zero := w.drawn, w.zero(word)
	c := w.stateAt(stateFree)
	return w.either(w.op(OEq, c, zero), []string{word}, func() []V {
		w.push(word, d.cells, slot, id, next)
		return []V{w.op(ODiv, w.vec("size", word, d.cells), w.num(cellWords))}
	}, func() []V {
		w.setState(stateFree, w.vec("at", word, d.cells, w.cellPart(c, 2)))
		for i, v := range []V{slot, id, next} {
			w.vec("put", word, d.cells, w.cellPart(c, int64(i)), v)
		}
		return []V{c}
	})[0]
}

func (w *world) freed(c V) {
	w.vec("put", word, w.drawn.cells, w.cellPart(c, 2), w.stateAt(stateFree))
	w.setState(stateFree, c)
}

func (w *world) linked(c, next V) { w.vec("put", word, w.drawn.cells, w.cellPart(c, 2), next) }

// leftWord is where a word of the message numbered n among those left is.
func (w *world) leftWord(n V, part int64) V {
	return w.plus(w.offset(w.op(OSub, n, w.num(1)), w.msgs[word]), part)
}

// eachPast goes over a past from its cell c, the variables vs with it: f is given the cell's message and which it is, and answers the variables after it, or stops the walk by leaving its region ended.
func (w *world) eachPast(c V, vs []V, f func(c, slot, id, next V, vs []V)) []V {
	return w.loop(append([]V{c}, vs...), func(ps []V) {
		w.branch(w.op(OEq, ps[0], w.zero(word)), func() { w.breaks(ps...) }, func() {
			part := func(i int64) V { return w.vec("at", word, w.drawn.cells, w.cellPart(ps[0], i)) }
			f(ps[0], part(0), part(1), part(2), ps[1:])
		})
	})[1:]
}

// onItsWay says the message a cell names has not arrived.
func (w *world) onItsWay(slot, id V) V {
	return w.op(OEq, w.vec("at", word, w.left[word], w.leftWord(slot, msgID)), id)
}

func (w *world) first(p past) V { return w.vec("at", word, p.table, p.at) }

func (w *world) setPast(p past, c V) { w.vec("put", word, p.table, p.at, c) }

// unpast gives back what p holds.
func (w *world) unpast(p past) {
	w.eachPast(w.first(p), nil, func(c, _, _, next V, _ []V) { w.freed(c); w.continues(next) })
	w.setPast(p, w.zero(word))
}

// copied is a copy of p, what has arrived taken out of both.
func (w *world) copied(p past) V {
	zero := w.zero(word)
	out := w.eachPast(w.first(p), []V{zero, zero}, func(c, slot, id, next V, vs []V) {
		w.branch(w.onItsWay(slot, id), func() { w.linked(c, vs[0]); w.continues(next, c, w.cell(slot, id, vs[1])) }, func() { w.freed(c); w.continues(next, vs[0], vs[1]) })
	})
	w.setPast(p, out[0])
	return out[1]
}

// pastOf is what is before what t's process does next.
func (w *world) pastOf(t *doing) past {
	if w.drawn == nil {
		return past{}
	}
	return past{w.rowV[word], w.plus(w.at(t.arm(), word), w.drawn.row)}
}

// learns has t's process know what who sent it the message it has just taken knew. A message no arm took is no cause of anything, so it is said where one has.
func (w *world) learns(t *doing) {
	if w.drawn == nil || t.e.kind != receives || PlantCauseOvertaken {
		return
	}
	its := past{t.src[word], w.plus(w.offset(t.idx, w.msgs[word]), msgPast)}
	own := w.pastOf(t)
	w.eachPast(w.first(its), nil, func(c, slot, id, next V, _ []V) {
		w.branch(w.onItsWay(slot, id), func() {
			known := w.eachPast(w.first(own), []V{w.zero(word)}, func(_, at, by, after V, _ []V) {
				other := func() { w.continues(after, w.zero(word)) }
				w.branch(w.op(OEq, by, id), func() { w.branch(w.op(OEq, at, slot), func() { w.breaks(w.zero(word), w.num(1)) }, other) }, other)
			})[0]
			w.either(w.op(OEq, known, w.zero(word)), nil, func() []V { w.linked(c, w.first(own)); w.setPast(own, c); return nil }, func() []V { w.freed(c); return nil })
			w.continues(next)
		}, func() { w.freed(c); w.continues(next) })
	})
	w.setPast(its, w.zero(word))
}

// inherits gives a process begun by t's what is before its beginning.
func (w *world) inherits(t *doing, name V) {
	if w.drawn == nil {
		return
	}
	w.setPast(w.pastOf(&doing{name: name, row: map[string]V{}}), w.copied(w.pastOf(t)))
}

// buried has the past of one that ends kept for who watches it after, where something of it is on its way.
func (w *world) buried(t *doing, b V) {
	if w.drawn == nil {
		return
	}
	own := past{w.rowV[word], w.plus(b, w.drawn.row)}
	if !w.watches {
		w.unpast(own)
		return
	}
	w.toldAll(own)
	rest := w.copied(own) // the copy has nothing that has arrived
	w.unpast(own)
	w.either(w.op(OEq, rest, w.zero(word)), nil, func() []V { return nil }, func() []V { w.setPast(w.pastOfDead(t.name), rest); return nil })
}

// pastOfDead is what one that has ended sent and knew: its grave, or one whose own has all arrived, or a new one.
func (w *world) pastOfDead(name V) past {
	if w.drawn == nil {
		return past{}
	}
	g, zero, none := w.drawn.graves, w.zero(word), w.num(-1)
	n := w.op(ODiv, w.vec("size", word, g), w.num(2))
	at := func(i V, part int64) V { return w.plus(w.op(OMul, i, w.num(2)), part) }
	found := w.loop([]V{zero, none}, func(ps []V) {
		w.branch(w.op(OGe, ps[0], n), func() { w.breaks(ps[1], none) }, func() {
			w.branch(w.op(OEq, w.vec("at", word, g, at(ps[0], 0)), name), func() { w.breaks(ps[0], ps[0]) }, func() {
				w.branch(w.op(OGe, ps[1], zero), func() { w.continues(w.plus(ps[0], 1), ps[1]) }, func() {
					w.eachArrived(past{g, at(ps[0], 1)})
					empty := w.op(OEq, w.vec("at", word, g, at(ps[0], 1)), zero)
					w.branch(empty, func() { w.continues(w.plus(ps[0], 1), ps[0]) }, func() { w.continues(w.plus(ps[0], 1), none) })
				})
			})
		})
	})
	i := w.either(w.op(OGe, found[0], zero), []string{word}, func() []V {
		w.vec("put", word, g, at(found[0], 0), name)
		return []V{found[0]}
	}, func() []V { w.push(word, g, name, zero); return []V{n} })[0]
	return past{g, at(i, 1)}
}

// eachArrived takes out of p what has arrived.
func (w *world) eachArrived(p past) {
	rest := w.eachPast(w.first(p), []V{w.zero(word)}, func(c, slot, id, next V, vs []V) {
		w.branch(w.onItsWay(slot, id), func() { w.linked(c, vs[0]); w.continues(next, c) }, func() { w.freed(c); w.continues(next, vs[0]) })
	})
	w.setPast(p, rest[0])
}

// ---- a message sent, and one that arrives

// sentBy puts a message on its way, sent by who has the past from.
func (w *world) sentBy(from past, vs map[string][]V) {
	if w.drawn == nil {
		w.post(vs)
		return
	}
	id := w.nextStep()
	n := w.onItsWayFrom(id, w.copied(from), vs)
	// and from here it is in its sender's past, in the place of those to the same process
	whom := vs[word][msgTo]
	rest := w.eachPast(w.first(from), []V{w.zero(word)}, func(c, slot, id, next V, vs []V) {
		w.branch(w.op(OEq, w.vec("at", word, w.left[word], w.leftWord(slot, msgTo)), whom), func() { w.freed(c); w.continues(next, vs[0]) }, func() { w.linked(c, vs[0]); w.continues(next, c) })
	})[0]
	w.setPast(from, w.cell(n, id, rest))
	w.waitsFor(n)
}

// nextStep names one more step that sends.
func (w *world) nextStep() V {
	id := w.plus(w.stateAt(stateSent), 1)
	w.setState(stateSent, id)
	return id
}

// onItsWayFrom keeps a message sent by the step id with its past, and gives its number.
func (w *world) onItsWayFrom(id, its V, vs map[string][]V) V {
	vs[word][msgID], vs[word][msgPast] = id, its
	return w.keep(vs, w.zero(word))
}

// told is one of the messages a death is told by. They are of one step, the end: none is before another, and each is before all that comes of any (ADR 0293), so toldAll has each carry them all, once they are all there.
func (w *world) told(vs map[string][]V) {
	id := w.plus(w.stateAt(stateSent), 1)
	w.setState(stateTold, w.cell(w.onItsWayFrom(id, w.zero(word), vs), id, w.stateAt(stateTold)))
}

func (w *world) toldAll(from past) {
	w.nextStep()
	all, its := w.stateAt(stateTold), from
	if PlantDeathToldEarly {
		its = past{w.drawn.state, w.num(stateOutside)}
	}
	sent := func() {
		w.eachPast(all, nil, func(_, slot, id, next V, _ []V) { w.setPast(from, w.cell(slot, id, w.first(from))); w.continues(next) })
	}
	if !PlantEndInSteps {
		sent()
	}
	w.eachPast(all, nil, func(_, slot, _, next V, _ []V) {
		w.vec("put", word, w.left[word], w.leftWord(slot, msgPast), w.copied(its))
		w.waitsFor(slot)
		w.continues(next)
	})
	if PlantEndInSteps {
		sent()
	}
	w.eachPast(all, nil, func(c, _, _, next V, _ []V) { w.freed(c); w.continues(next) })
	w.setState(stateTold, w.zero(word))
}

// timeCame puts on its way n, a message for later whose time has come. OF TWO TO ONE PROCESS THE ONE DUE FIRST ARRIVES FIRST (ADR 0303), and they come here in that order: it waits for the one before it to the same process, and for nothing else, being
// in order with no other. What it waits for has arrived where it does, so who takes it learns nothing by it.
func (w *world) timeCame(n V) {
	zero := w.zero(word)
	if PlantTimesUnordered {
		w.push(word, w.drawn.ways, n)
		return
	}
	id, whom := w.nextStep(), w.vec("at", word, w.left[word], w.leftWord(n, msgTo))
	out := w.eachPast(w.stateAt(stateTimed), []V{zero, zero}, func(c, slot, id, next V, vs []V) {
		w.branch(w.onItsWay(slot, id), func() {
			w.branch(w.op(OEq, w.vec("at", word, w.left[word], w.leftWord(slot, msgTo)), whom), func() { w.linked(c, zero); w.continues(next, vs[0], c) }, func() { w.linked(c, vs[0]); w.continues(next, c, vs[1]) })
		}, func() { w.freed(c); w.continues(next, vs[0], vs[1]) })
	})
	w.vec("put", word, w.left[word], w.leftWord(n, msgID), id)
	w.vec("put", word, w.left[word], w.leftWord(n, msgPast), out[1])
	w.setState(stateTimed, w.cell(n, id, out[0]))
	w.waitsFor(n)
}

// waitsFor puts the message n among those that may arrive, or among those that wait for one of its past.
func (w *world) waitsFor(n V) {
	zero := w.zero(word)
	whom := w.vec("at", word, w.left[word], w.leftWord(n, msgTo))
	own := w.vec("at", word, w.left[word], w.leftWord(n, msgID))
	b := w.eachPast(w.vec("at", word, w.left[word], w.leftWord(n, msgPast)), []V{zero}, func(_, slot, id, next V, _ []V) {
		on := func() { w.continues(next, zero) }
		w.branch(w.onItsWay(slot, id), func() {
			w.branch(w.op(OEq, w.vec("at", word, w.left[word], w.leftWord(slot, msgTo)), whom), func() {
				w.branch(w.op(OEq, id, own), on, func() { w.breaks(zero, slot) })
			}, on)
		}, on)
	})[0]
	if PlantSenderUnordered {
		b = zero
	}
	w.either(w.op(OEq, b, zero), nil, func() []V { w.push(word, w.drawn.ways, n); return nil }, func() []V {
		w.vec("put", word, w.links, w.op(OSub, n, w.num(1)), w.vec("at", word, w.left[word], w.leftWord(b, msgHeld)))
		w.vec("put", word, w.left[word], w.leftWord(b, msgHeld), n)
		return nil
	})
}

// goesOn has a process go on by itself, when it is drawn.
func (w *world) goesOn(name V) {
	vs := map[string][]V{word: {name}}
	for _, cl := range w.classes {
		for len(vs[cl]) < w.msgs[cl] {
			vs[cl] = append(vs[cl], w.zero(cl))
		}
	}
	w.push(word, w.drawn.ways, w.keep(vs, w.zero(word)))
}

// draws is the end of a turn: one that may is drawn and is the next turn's one message, once what the outside and the clock have for the program is on its way too.
func (w *world) draws() {
	d, zero := w.drawn, w.zero(word)
	if w.open {
		w.hears()
	} else if w.delays {
		w.either(w.op(OEq, w.vec("size", word, w.timers), zero), nil, func() []V { return nil }, func() []V { w.waits(zero); return nil })
	}
	all := w.vec("size", word, d.ways)
	w.either(w.op(OEq, all, zero), nil, func() []V { return nil }, func() []V {
		k := w.fresh(w.f.Types[all]) // as the guard knows it, so what divides by it is asked nothing
		w.r.Pis = append(w.r.Pis, Pi{V: k, Of: all, Other: zero, Rel: "ne"})
		var i V
		if w.delays { // or none of these, before the first of those for later
			soon := w.either(w.op(OEq, w.vec("size", word, w.timers), zero), []string{word}, func() []V { return []V{zero} }, func() []V {
				ms := w.op(OSub, w.timerPart(zero, 0), w.call("proc/clock.micros"))
				return w.either(w.op(OLe, ms, w.num(SoonLater)), []string{word}, func() []V { return []V{w.num(1)} }, func() []V { return []V{zero} })
			})[0]
			i = w.draw(w.op(OAdd, k, soon))
			i = w.either(w.op(OLt, i, k), []string{word}, func() []V { return []V{i} }, func() []V {
				w.waits(k)
				// what has come may wait for one that is on its way already, and then one of those is drawn
				return w.either(w.op(OGt, w.vec("size", word, d.ways), k), []string{word}, func() []V { return []V{k} }, func() []V { return []V{w.draw(k)} })
			})[0]
		} else {
			i = w.draw(k)
		}
		n, last := w.vec("at", word, d.ways, i), w.op(OSub, w.vec("size", word, d.ways), w.num(1))
		w.vec("put", word, d.ways, i, w.vec("at", word, d.ways, last))
		w.vec("cut", word, d.ways, last)
		held := w.vec("at", word, w.left[word], w.leftWord(n, msgHeld))
		w.vec("put", word, w.left[word], w.leftWord(n, msgID), zero) // it has arrived
		w.sentNow(n)
		w.loop([]V{held}, func(ps []V) {
			w.branch(w.op(OEq, ps[0], zero), func() { w.breaks(zero) }, func() {
				next := w.vec("at", word, w.links, w.op(OSub, ps[0], w.num(1)))
				w.waitsFor(ps[0])
				w.continues(next)
			})
		})
		return nil
	})
}

// heard puts what has come from outside on its way, each after those that came before it: whom they were sent by is not known, and the door is one.
func (w *world) heard() {
	zero := w.zero(word)
	n := w.op(ODiv, w.vec("size", word, w.came[word]), w.num(int64(w.msgs[word])))
	w.loop([]V{zero}, func(ps []V) {
		w.branch(w.op(OGe, ps[0], n), func() { w.breaks(ps[0]) }, func() {
			vs := map[string][]V{}
			for _, cl := range w.classes {
				for j := range w.msgs[cl] {
					vs[cl] = append(vs[cl], w.vec("at", cl, w.came[cl], w.plus(w.offset(ps[0], w.msgs[cl]), int64(j))))
				}
			}
			w.sentBy(past{w.drawn.state, w.num(stateOutside)}, vs)
			w.continues(w.plus(ps[0], 1))
		})
	})
	for _, cl := range w.classes {
		if w.msgs[cl] > 0 {
			w.vec("cut", cl, w.came[cl], zero)
		}
	}
}
