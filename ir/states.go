package ir

import (
	"fmt"

	"github.com/hamzamez/oroboros/core"
)

// A THING THAT CHANGES HAS A NAME FOR EACH STATE (ADR 0294, spec/states.md): a statement says the states it reads and those it makes, as it says its operands and results, and one law says whether an order of them is right: every operand is made before
// it is used, and every statement finds each place at the state it reads.

// State is the K-th of the place P, numbered once in a function; K is 0 at the entry.
type State struct{ P, K int32 }

// The places every function has.
const (
	StateH   int32 = iota // every object that others may reach
	StateO                // what is seen outside
	StateN                // the names not yet given
	StateOwn              // the first of its own
)

// statesKept is the check: the function walked in its order, holding what state each place is at. It is one step a statement, and searches for nothing.
func statesKept(f *Func, why func(s *Stmt, vs []V, k State, by *Stmt) error) error {
	w := &stateWalk{f: f, why: why, made: map[State]*Stmt{}, given: map[V]*Stmt{}, called: map[V]bool{}}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, ss := range [2][]State{s.In, s.To} {
				for _, k := range ss {
					if was := w.made[k]; (was != nil || k.K == 0) && !PlantStateMadeTwice {
						w.fail(s, "makes a state that is made already, %s: a copy of a statement needs names of its own", stateSaid(k))
					}
					w.made[k] = s
				}
			}
			if s.Op == OCall {
				for _, a := range s.Args {
					w.called[a] = true
				}
			}
		}
	})
	w.region(f.Body, nil, nil)
	return w.err
}

type stateWalk struct {
	f      *Func
	cur    []int32 // what each place is at
	trail  []State // the places changed on the way here, each with what it was at
	made   map[State]*Stmt
	given  map[V]*Stmt // the functions to be given to calls
	called map[V]bool
	why    func(s *Stmt, vs []V, k State, by *Stmt) error // what to say of a read, in the program's words: nil, the states' own
	err    error
}

// around is a body on the way here: what stood when it began, and what may change in it.
type around struct {
	mark int
	s    *Stmt
	loop bool
	call *Stmt // the call a function is given to
}

func stateSaid(k State) string { return fmt.Sprintf("s%d.%d", k.P, k.K) }

func (w *stateWalk) fail(s *Stmt, format string, args ...any) {
	if w.err == nil {
		w.err = fmt.Errorf("%s: (%s %s) %s", w.f.at(s), s.Op, s.Name, fmt.Sprintf(format, args...))
	}
}

func (w *stateWalk) set(ks []State) {
	for _, k := range ks {
		w.grow(k.P)
		w.trail = append(w.trail, State{k.P, w.cur[k.P]})
		w.cur[k.P] = k.K
	}
}

func (w *stateWalk) grow(p int32) {
	for int(p) >= len(w.cur) {
		w.cur = append(w.cur, 0)
	}
}

func (w *stateWalk) undo(mark int) {
	for i := len(w.trail) - 1; i >= mark; i-- {
		w.cur[w.trail[i].P] = w.trail[i].K
	}
	w.trail = w.trail[:mark]
}

func hasPlace(ks []State, p int32) bool {
	for _, k := range ks {
		if k.P == p {
			return true
		}
	}
	return false
}

// ends asks that what changed since a body began is said to change by what is around it. PlantStateUnsaid.
func (w *stateWalk) ends(mark int, s *Stmt, said []State, how string) {
	if PlantStateUnsaid {
		return
	}
	for _, t := range w.trail[mark:] {
		if !hasPlace(said, t.P) {
			by := w.made[State{t.P, w.cur[t.P]}]
			line := ""
			if by != nil {
				line = ", at " + core.Where(by.Line, w.f.Name)
			}
			w.fail(s, "%s with a place changed%s, and does not say so (%s)", how, line, stateSaid(State{t.P, w.cur[t.P]}))
			return
		}
	}
}

// region walks r, whose arm or body in is the nearest that a yield ends and loop the nearest a break or a continue does.
func (w *stateWalk) region(r *Region, in, loop *around) {
	if w.err != nil || r == nil {
		return
	}
	for i := range r.Stmts {
		w.stmt(&r.Stmts[i], loop)
	}
	if len(r.At) > 0 {
		s := &Stmt{Op: OThe, Name: r.T.String()}
		if in != nil {
			s = in.s
		} else if loop != nil {
			s = loop.s
		}
		if in != nil || loop != nil {
			w.reads(s, s, r.Args, r.At)
		} else {
			w.reads(s, nil, r.Args, r.At)
		}
	}
	switch r.T {
	case TBranch:
		for _, arm := range [2]*Region{r.Then, r.Else} {
			mark := len(w.trail)
			w.region(arm, in, loop)
			w.undo(mark)
		}
	case TYield:
		if in != nil {
			said := in.s.To
			if in.call != nil {
				said = in.s.In
				w.ends(in.mark, in.call, in.call.To, "is given a function that ends")
			} else if in.s.Op == OTabulate { // an entry's end is the next one's beginning, and the rule's
				w.ends(in.mark, in.s, in.s.In, "goes round")
			}
			w.ends(in.mark, in.s, said, "ends")
		}
	case TBreak:
		if loop != nil {
			w.ends(loop.mark, loop.s, loop.s.To, "is left")
		}
	case TContinue:
		if loop != nil {
			w.ends(loop.mark, loop.s, loop.s.In, "goes round")
		}
	}
}

// reads asks that each place is at the state s says.
func (w *stateWalk) reads(s, told *Stmt, vs []V, ks []State) {
	for _, k := range ks {
		w.grow(k.P)
		if at := w.cur[k.P]; at != k.K && !PlantStateUnread {
			by := w.made[State{k.P, w.ended(k, at)}]
			if w.why != nil && w.err == nil {
				if k.K == during {
					by = nil
				}
				if w.err = w.why(told, vs, k, by); w.err != nil {
					return
				}
			}
			if k.K == during {
				w.fail(s, "is given a part of what it changes, which it reads at no one state (%s): copy it first", stateSaid(State{k.P, at}))
			} else if by == nil {
				w.fail(s, "reads %s, which is not made here", stateSaid(k))
			} else {
				w.fail(s, "reads what (%s %s) at %s has changed (%s, now %s)", by.Op, by.Name, core.Where(by.Line, w.f.Name), stateSaid(k), stateSaid(State{k.P, at}))
			}
			return
		}
	}
}

// ended is the state that k's place was changed to from k, the last time it was there, and at where it never was on the way here.
func (w *stateWalk) ended(k State, at int32) int32 {
	for i := len(w.trail) - 1; i >= 0; i-- {
		if t := w.trail[i]; t == k {
			return at
		} else if t.P == k.P {
			at = t.K
		}
	}
	return w.cur[k.P]
}

func (w *stateWalk) stmt(s *Stmt, loop *around) {
	if w.err != nil {
		return
	}
	if w.reads(s, s, s.Args, s.At); w.err != nil {
		return
	}
	body := func(b *Region, a *around, l *around) {
		mark := len(w.trail)
		a.mark = mark
		if a.loop || a.call != nil || s.Op == OTabulate {
			w.set(a.s.In)
		}
		if a.loop {
			w.region(b, nil, a)
		} else {
			w.region(b, a, l)
		}
		w.undo(mark)
	}
	switch s.Op {
	case OFn:
		if len(s.Res) == 1 && w.called[s.Res[0]] { // run by the call it is given to, and not here
			w.given[s.Res[0]] = s
			return
		}
		for _, b := range s.Sub {
			body(b, &around{s: s, call: s}, nil)
		}
	case OLoop, OTabulate:
		for _, k := range s.In {
			if !hasPlace(s.To, k.P) {
				w.fail(s, "begins a round at a state of a place (%s) and leaves it at none", stateSaid(k))
			}
		}
		for _, b := range s.Sub {
			body(b, &around{s: s, loop: s.Op == OLoop}, nil)
		}
	default:
		for _, b := range s.Sub {
			body(b, &around{s: s}, loop)
		}
	}
	if s.Op == OCall {
		for _, a := range s.Args {
			if fn := w.given[a]; fn != nil {
				for _, b := range fn.Sub {
					body(b, &around{s: fn, call: s}, nil)
				}
			}
		}
	}
	w.set(s.To)
}

// PlantStateUnread lets a statement read a state that is gone (TestAnOrderIsRightByItsStates).
var PlantStateUnread bool

// PlantStateUnsaid lets a body end with a place changed that nothing around it says (TestAnOrderIsRightByItsStates).
var PlantStateUnsaid bool

// PlantStateMadeTwice lets two statements make one state (TestAnOrderIsRightByItsStates).
var PlantStateMadeTwice bool
