package ir

import (
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A MESSAGE FROM OUTSIDE EVERY PROCESS (ADR 0287): `send` in a function the host keeps, or runs beside others. The queue of a turn is the scheduler's alone, so what is sent there is put in
// another, behind the target's door, `proc/outside`, and between two turns the scheduler takes what is in it. A program that has such a function is open: where nothing is on its way it waits
// at the door, for the next message for later or for ever, and nothing says that nothing can happen, since the host may still call.

const door = "proc/outside."

// outsides are the functions of f that are run outside every process: those the host keeps, and those of a host that does not call them one after another during the call.
func outsides(tg *emit.Target, f *Func) map[V]bool {
	kept, out := KeptFns(tg, f), map[V]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OFn || len(s.Res) != 1 {
				continue
			}
			if _, cs, ok := tg.CallbackDecl(strings.TrimPrefix(s.Type, core.CallbackPrefix)); kept[s.Res[0]] || ok && !cs.Ordered {
				out[s.Res[0]] = true
			}
		}
	})
	return out
}

// sends says r has a `send` of its own.
func sends(r *Region) bool {
	found := false
	(&Func{Body: r}).Walk(func(r *Region) {
		for i := range r.Stmts {
			n, _ := opOf(&r.Stmts[i])
			found = found || n == core.SendName
		}
	})
	return found
}

// opens makes the door and the queue behind it.
func (w *world) opens() {
	w.door, w.came = w.call(door+"open"), map[string]V{}
	for _, cl := range w.classes {
		if w.msgs[cl] > 0 {
			w.came[cl] = w.vec("empty", cl)
		}
	}
}

// PlantDoorOpen has the host's threads and the scheduler at the queue at once, PlantNoBell puts a message there and tells nobody (TestAMessageFromOutside).
var PlantDoorOpen, PlantNoBell bool

func (w *world) behind(f func()) {
	if PlantDoorOpen {
		f()
		return
	}
	w.call(door+"enter", w.door)
	f()
	w.call(door+"leave", w.door)
}

// sendIn is a `send` outside every process.
func (w *world) sendIn(p emit.Prim, args []V) {
	w.behind(func() {
		w.asMessage(p, args[0], args[1:], func(vs map[string][]V) { w.into(w.came, vs) })
	})
	if !PlantNoBell {
		w.call(door+"ring", w.door)
	}
}

// hears puts what has come from outside after what is sent this turn, and waits at the door where that is all there is to do.
func (w *world) hears() {
	zero := w.zero(word)
	w.loop(nil, func([]V) {
		w.behind(func() {
			if w.drawn != nil {
				w.heard()
				return
			}
			for _, cl := range w.classes {
				if w.msgs[cl] == 0 {
					continue
				}
				n := w.vec("size", word, w.came[word])
				if cl != word {
					n = w.vec("size", cl, w.came[cl])
				}
				w.loop([]V{zero}, func(ps []V) {
					w.branch(w.op(OGe, ps[0], n), func() { w.breaks(ps[0]) }, func() {
						w.push(cl, w.next[cl], w.vec("at", cl, w.came[cl], ps[0]))
						w.continues(w.plus(ps[0], 1))
					})
				})
				w.vec("cut", cl, w.came[cl], zero)
			}
		})
		var now V
		if w.delays {
			now = w.call("proc/clock.micros")
			w.due(now)
		}
		w.branch(w.op(OGt, w.onWay(), zero), func() { w.breaks() }, func() {
			if !w.delays {
				w.call(door+"wait", w.door)
				w.continues()
				return
			}
			w.either(w.op(OEq, w.vec("size", word, w.timers), zero), nil, func() []V { w.call(door+"wait", w.door); return nil }, func() []V {
				w.call(door+"until", w.door, w.op(OSub, w.timerPart(zero, 0), now))
				return nil
			})
			w.continues()
		})
	})
}
