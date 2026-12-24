package ir

// THE CLOCK OF A PROGRAM OF PROCESSES (lib/clock.oro, ADR 0277). A process that waits stops as at a `receive`, for a message of the clock's, and leaves any other. Those that wait are in one table, a heap (Williams 1964): the i-th, when it is to go on and its
// name, no later than the 2i+1-th and the 2i+2-th. Between two turns those whose time has come are sent the clock's message; and where nothing else is on its way the program itself waits, until the first.
//
// Times are in microseconds of the target's clock that only goes on, since the program began. A process goes on not before its time, and as soon after as the turn it falls in ends.

const wokenKey = "#woken"

// PlantLastIsSoonest puts the last that waits first when the first has gone, whenever its time is, and PlantWokenByAny has any message end a wait (TestAProcessWaits).
var PlantLastIsSoonest, PlantWokenByAny bool

// sleep has the process go on after ms.
func (w *world) sleep(t *doing, ms V) {
	at := w.plus(w.op(OAdd, w.call("proc/clock.micros", w.origin), w.op(OMul, ms, w.num(1000))), 1) // one more, the clock's own being rounded down
	n := w.op(ODiv, w.vec("size", word, w.timers), w.num(2))
	w.push(word, w.timers, at, t.name)
	i := w.loop([]V{n}, func(ps []V) {
		w.branch(w.op(OEq, ps[0], w.zero(word)), func() { w.breaks(ps[0]) }, func() {
			up := w.op(ODiv, w.op(OSub, ps[0], w.num(1)), w.num(2))
			w.branch(w.op(OLe, w.timer(up, 0), at), func() { w.breaks(ps[0]) }, func() {
				w.timed(ps[0], w.timer(up, 0), w.timer(up, 1))
				w.continues(up)
			})
		})
	})
	w.timed(i[0], at, t.name)
}

// wakes sends the clock's message to each whose time has come, and waits where that is all there is to do.
func (w *world) wakes() {
	zero := w.zero(word)
	none := func() V { return w.op(OEq, w.vec("size", word, w.timers), zero) }
	w.either(none(), nil, func() []V { return nil }, func() []V {
		w.loop(nil, func([]V) {
			now := w.call("proc/clock.micros", w.origin)
			w.loop(nil, func([]V) {
				w.branch(none(), func() { w.breaks() }, func() {
					w.branch(w.op(OGt, w.timer(zero, 0), now), func() { w.breaks() }, func() {
						w.post(map[string][]V{word: {w.timer(zero, 1), w.num(int64(w.ctor[wokenKey]))}})
						w.soonest()
						w.continues()
					})
				})
			})
			w.branch(w.op(OGt, w.vec("size", word, w.next[word]), zero), func() { w.breaks() }, func() {
				w.call("proc/clock.pause", w.op(OSub, w.timer(zero, 0), now)) // some wait, none having been sent anything, and the first is after now
				w.continues()
			})
		})
		return nil
	})
}

// soonest takes the first of the heap out of it: the last is put where it goes down to.
func (w *world) soonest() {
	zero := w.zero(word)
	last := w.op(OSub, w.op(ODiv, w.vec("size", word, w.timers), w.num(2)), w.num(1))
	at, name := w.timer(last, 0), w.timer(last, 1)
	w.vec("cut", word, w.timers, w.op(OMul, last, w.num(2)))
	w.either(w.op(OEq, last, zero), nil, func() []V { return nil }, func() []V {
		if PlantLastIsSoonest {
			w.timed(zero, at, name)
			return nil
		}
		i := w.loop([]V{zero}, func(ps []V) {
			left := w.plus(w.op(OMul, ps[0], w.num(2)), 1)
			w.branch(w.op(OGe, left, last), func() { w.breaks(ps[0]) }, func() {
				right := w.plus(left, 1)
				down := w.either(w.op(OGe, right, last), []string{word}, func() []V { return []V{left} }, func() []V {
					return w.either(w.op(OLt, w.timer(right, 0), w.timer(left, 0)), []string{word}, func() []V { return []V{right} }, func() []V { return []V{left} })
				})[0]
				w.branch(w.op(OLe, at, w.timer(down, 0)), func() { w.breaks(ps[0]) }, func() {
					w.timed(ps[0], w.timer(down, 0), w.timer(down, 1))
					w.continues(down)
				})
			})
		})
		w.timed(i[0], at, name)
		return nil
	})
}

// timer is the i-th's time, or its name.
func (w *world) timer(i V, part int64) V {
	return w.vec("at", word, w.timers, w.plus(w.op(OMul, i, w.num(2)), part))
}

func (w *world) timed(i, at, name V) {
	b := w.op(OMul, i, w.num(2))
	w.vec("put", word, w.timers, b, at)
	w.vec("put", word, w.timers, w.plus(b, 1), name)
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
