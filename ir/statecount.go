package ir

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// sayStates counts them, where ORO_STATES is "count".
func sayStates(f *Func) {
	if os.Getenv("ORO_STATES") != "count" {
		return
	}
	places, at, to := map[int32]bool{}, 0, 0
	calls, unsaid := 0, 0
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			at, to = at+len(s.At), to+len(s.To)+len(s.In)
			for _, k := range append(append(append([]State(nil), s.At...), s.To...), s.In...) {
				places[k.P] = true
			}
			if s.Op == OCall {
				calls++
				if len(s.At)+len(s.To) == 0 {
					unsaid++
				}
			}
		}
	})
	fmt.Fprintf(os.Stderr, "statecount %s places %d at %d made %d values %d calls %d without %d\n", f.Name, len(places), at, to, len(f.Types), calls, unsaid)
}

// judged is err, or, where ORO_STATES names a log as "judge:FILE", nothing, once the log says under which planted faults the states spoke (spec/states.md §7).
func judged(f *Func, when string, err error) error {
	if err == nil {
		err = f.stateErr
	}
	log, ok := strings.CutPrefix(os.Getenv("ORO_STATES"), "judge:")
	if !ok {
		return err
	}
	w, e := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if e != nil {
		return e
	}
	defer w.Close()
	fmt.Fprintf(w, "%s\t%s\t%t\t%s\t%v\n", when, core.ActivePlants(), err != nil, f.Name, err)
	return nil
}

// asked is a pure call the logic has a name for: of what, and the states it reads.
type asked struct {
	args []V
	at   []State
}

// nameAtState asks that two pure calls the logic names n alike are of one content (spec/states.md §7): of one object at one state, or of two that nothing has changed since each was made.
func (x *prover) nameAtState(n string, s *Stmt) {
	if StatesOn && !x.timeless && s.Op == OCall && len(s.At) > 0 && len(s.To) == 0 {
		x.oneContent(n, s, asked{s.Args, s.At})
	}
}

// claimAtState is nameAtState of a call e written in the claim the prover is at, whose operands are args.
func (x *prover) claimAtState(n string, e *Expr, args []V) {
	at, ok := x.points[x.now]
	if !StatesOn || !ok || at.r == nil || at.at < 0 || at.at >= len(at.r.Stmts) {
		return
	}
	s := &at.r.Stmts[at.at]
	if s.Op != ORequire && s.Op != OAssume {
		return
	}
	var a asked
	for _, k := range e.Args {
		if k.K != EArg {
			if k.K == ESym { // of an object the claim makes, which has no state
				return
			}
			continue
		}
		v := args[k.I]
		a.args = append(a.args, v)
		if b, ok := x.f.born[v]; ok {
			for _, q := range s.At {
				if q.P == b.P {
					a.at = append(a.at, q)
				}
			}
		}
	}
	if len(a.at) > 0 {
		x.oneContent(n, s, a)
	}
}

func (x *prover) oneContent(n string, s *Stmt, is asked) {
	was, ok := x.statesNamed[n]
	if !ok {
		if x.statesNamed == nil {
			x.statesNamed = map[string]asked{}
		}
		x.statesNamed[n] = is
		return
	}
	if slices.Equal(was.at, is.at) && x.oneObject(was.args, is.args) || x.asBorn(was) && x.asBorn(is) {
		return
	}
	x.f.stateErr = fmt.Errorf("%s: the logic takes %s of an object at %v and at %v for one answer", x.f.at(s), n, was.at, is.at)
}

// oneObject is whether each object of as is the one of bs: two that were made are two, however alike, and a table's element or a cell's is the one that is there.
func (x *prover) oneObject(as, bs []V) bool {
	for i, v := range as {
		if i >= len(bs) {
			return true
		}
		v, w := x.rep(v), x.rep(bs[i])
		if d := x.def[v]; v != w && x.object(v) && d != nil && d.Op != OIndex && d.Op != OCellGet {
			return false
		}
	}
	return true
}

// asBorn is whether each object asked of is as it was made.
func (x *prover) asBorn(a asked) bool {
	for _, k := range a.at {
		if !slices.ContainsFunc(a.args, func(v V) bool { return x.f.born[v] == k || x.f.born[x.rep(v)] == k }) {
			return false
		}
	}
	return true
}
