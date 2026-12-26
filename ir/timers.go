package ir

import "github.com/hamzamez/oroboros/emit"

// A MESSAGE SENT FOR LATER, `send(a, m, ms)` (ADR 0286, docs/outside-research.md §8), as Go keeps its timers. The message is written down now, among those left (`keep`), and a table
// has (when, order, its number) of each, a heap (Williams 1964): the i-th is no later than the 2i+1-th and the 2i+2-th, by when and then by which was asked for first. Between two turns
// those whose time has come are sent, as any is; and where nothing else is on its way the program itself waits, until the first.
//
// Times are in microseconds of the target's clock that only goes on. A message arrives not before its time, and as soon after as the turn it falls in ends.

// timerWords is the words of one: when, which it was, and the message's number.
const timerWords = 3

// PlantLastIsSoonest puts the last asked for first when the first has gone, whenever its time is, and PlantTimesAlone has two of one time go in no order (TestAMessageSentForLater).
var PlantLastIsSoonest, PlantTimesAlone bool

// later writes a message down for a time.
func (w *world) later(p emit.Prim, args []V) {
	ms := args[len(args)-1]
	at := w.plus(w.op(OAdd, w.call("proc/clock.micros"), w.op(OMul, ms, w.num(1000))), 1) // one more, the clock's own being rounded down
	w.asMessage(p, args[0], args[1:len(args)-1], func(vs map[string][]V) {
		zero := w.zero(word)
		n := w.keep(vs, zero)
		which := w.vec("at", word, w.asked, zero)
		w.vec("put", word, w.asked, zero, w.plus(which, 1))
		own := []V{at, which, n}
		i := w.many()
		w.push(word, w.timers, own...)
		up := w.loop([]V{i}, func(ps []V) {
			w.branch(w.op(OEq, ps[0], zero), func() { w.breaks(ps[0]) }, func() {
				up := w.op(ODiv, w.op(OSub, ps[0], w.num(1)), w.num(2))
				w.branch(w.sooner(own, w.timer(up)), func() { w.timed(ps[0], w.timer(up)); w.continues(up) }, func() { w.breaks(ps[0]) })
			})
		})
		w.timed(up[0], own)
	})
}

// clockEvery is how many messages are taken before the clock is read again while others are on their way: a turn may be of one message, and to read it took longer than the turn (servers-2026-12-26 §3). By messages and not by
// turns, a turn being as long as what was sent in the one before.
const clockEvery = 64

// PlantClockUnread never reads it while a message is on its way (TestAMessageForLaterComesWhereOthersDo).
var PlantClockUnread bool

// PlantNoTimeIsATime sends a message with no time to wait through the timers, behind what is sent after it, as before (TestAnOrderDrawnIsOneTheMeaningAllows).
var PlantNoTimeIsATime bool

// falls sends those whose time has come, and waits where that is all there is to do.
func (w *world) falls() {
	zero := w.zero(word)
	one := w.num(1)
	idle := w.either(w.op(OEq, w.vec("size", word, w.timers), zero), []string{"bool"}, func() []V { return []V{w.op(OEq, zero, zero)} }, func() []V {
		sent := w.vec("size", word, w.next[word])
		taken := w.op(OAdd, w.vec("at", word, w.asked, one), sent)
		again := w.either(w.op(OEq, sent, zero), []string{"bool"}, func() []V { return []V{w.op(OEq, zero, one)} }, func() []V {
			if PlantClockUnread {
				return []V{w.op(OEq, zero, zero)}
			}
			return []V{w.op(OLt, taken, w.num(int64(clockEvery*w.msgs[word])))}
		})[0]
		w.either(again, nil, func() []V { w.vec("put", word, w.asked, one, taken); return nil }, func() []V { w.vec("put", word, w.asked, one, zero); return nil })
		return []V{again}
	})[0]
	w.either(idle, nil, func() []V { return nil }, func() []V { w.waits(zero); return nil })
}

// waits is until more than n words of messages are on their way, there being one for later, or, where orders are drawn, until the time of one has come.
func (w *world) waits(n V) {
	zero := w.zero(word)
	var before V
	if w.drawn != nil {
		before = w.vec("size", word, w.timers)
	}
	w.loop(nil, func([]V) {
		now := w.call("proc/clock.micros")
		w.due(now)
		var come V
		if w.drawn != nil { // one has come, though it may wait for another (timeCame)
			come = w.op(OLt, w.vec("size", word, w.timers), before)
		} else {
			come = w.op(OGt, w.onWay(), n)
		}
		w.branch(come, func() { w.breaks() }, func() {
			w.call("proc/clock.pause", w.op(OSub, w.timerPart(zero, 0), now)) // there is one, nothing having been sent, and the first is after now
			w.continues()
		})
	})
}

// onWay is how much is on its way: the words of the next turn's messages, or how many may be drawn.
func (w *world) onWay() V {
	if w.drawn != nil {
		return w.vec("size", word, w.drawn.ways)
	}
	return w.vec("size", word, w.next[word])
}

// due sends those whose time is not after now.
func (w *world) due(now V) {
	zero := w.zero(word)
	w.loop(nil, func([]V) {
		w.branch(w.op(OEq, w.vec("size", word, w.timers), zero), func() { w.breaks() }, func() {
			w.branch(w.op(OGt, w.timerPart(zero, 0), now), func() { w.breaks() }, func() {
				if n := w.timerPart(zero, 2); w.drawn != nil {
					w.timeCame(n)
				} else {
					w.sentNow(n)
				}
				w.soonest()
				w.continues()
			})
		})
	})
}

// sentNow puts the n-th of the messages written down at the end of what is sent, and frees its place.
func (w *world) sentNow(n V) {
	i := w.op(OSub, n, w.num(1))
	vs := map[string][]V{}
	for _, cl := range w.classes {
		if w.msgs[cl] == 0 {
			continue
		}
		b := w.offset(i, w.msgs[cl])
		for j := range w.msgs[cl] {
			vs[cl] = append(vs[cl], w.vec("at", cl, w.left[cl], w.plus(b, int64(j))))
		}
	}
	w.post(vs)
	zero := w.zero(word)
	w.vec("put", word, w.links, i, w.vec("at", word, w.loose, zero))
	w.vec("put", word, w.loose, zero, n)
}

// soonest takes the first of the heap out of it: the last is put where it goes down to.
func (w *world) soonest() {
	zero := w.zero(word)
	last := w.op(OSub, w.many(), w.num(1))
	own := w.timer(last)
	w.vec("cut", word, w.timers, w.op(OMul, last, w.num(timerWords)))
	w.either(w.op(OEq, last, zero), nil, func() []V { return nil }, func() []V {
		if PlantLastIsSoonest {
			w.timed(zero, own)
			return nil
		}
		i := w.loop([]V{zero}, func(ps []V) {
			left := w.plus(w.op(OMul, ps[0], w.num(2)), 1)
			w.branch(w.op(OGe, left, last), func() { w.breaks(ps[0]) }, func() {
				right := w.plus(left, 1)
				down := w.either(w.op(OGe, right, last), []string{word}, func() []V { return []V{left} }, func() []V {
					return w.either(w.sooner(w.timer(right), w.timer(left)), []string{word}, func() []V { return []V{right} }, func() []V { return []V{left} })
				})[0]
				w.branch(w.sooner(w.timer(down), own), func() { w.timed(ps[0], w.timer(down)); w.continues(down) }, func() { w.breaks(ps[0]) })
			})
		})
		w.timed(i[0], own)
		return nil
	})
}

// sooner says a goes before b: its time is before, or is the same and it was asked for first.
func (w *world) sooner(a, b []V) V {
	if PlantTimesAlone {
		return w.op(OLt, a[0], b[0])
	}
	return w.either(w.op(OEq, a[0], b[0]), []string{"bool"}, func() []V { return []V{w.op(OLt, a[1], b[1])} }, func() []V { return []V{w.op(OLt, a[0], b[0])} })[0]
}

// many is how many wait.
func (w *world) many() V { return w.op(ODiv, w.vec("size", word, w.timers), w.num(timerWords)) }

func (w *world) timerPart(i V, part int64) V {
	return w.vec("at", word, w.timers, w.plus(w.op(OMul, i, w.num(timerWords)), part))
}

// timer is the i-th.
func (w *world) timer(i V) []V {
	return []V{w.timerPart(i, 0), w.timerPart(i, 1), w.timerPart(i, 2)}
}

func (w *world) timed(i V, own []V) {
	b := w.op(OMul, i, w.num(timerWords))
	for part, v := range own {
		w.vec("put", word, w.timers, w.plus(b, int64(part)), v)
	}
}

// loop writes a loop whose variables, of the word, begin at init; f writes its body, and it ends with breaks.
func (w *world) loop(init []V, f func([]V)) []V {
	s := Stmt{Op: OLoop, Halts: true, Args: init}
	in := &Region{}
	for range init {
		in.Params, s.Res = append(in.Params, w.fresh(word)), append(s.Res, w.fresh(word))
	}
	s.Sub = []*Region{in}
	outer := w.r
	w.r = in
	f(in.Params)
	w.r = outer
	w.add(s)
	return s.Res
}

func (w *world) breaks(vs ...V) { w.r.T, w.r.Args = TBreak, vs }

func (w *world) continues(vs ...V) { w.r.T, w.r.Args = TContinue, vs }
