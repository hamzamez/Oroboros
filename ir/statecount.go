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

// nameAtState asks that two pure calls the logic names n alike are of one content (spec/states.md §7): of one object at one state, or of two that nothing has changed since each was made.
func (x *prover) nameAtState(n string, s *Stmt) {
	if s.Op != OCall || len(s.At) == 0 || len(s.To) > 0 {
		return
	}
	if x.statesNamed == nil {
		x.statesNamed = map[string]*Stmt{}
	}
	was := x.statesNamed[n]
	if was == nil {
		x.statesNamed[n] = s
		return
	}
	if slices.Equal(was.At, s.At) || x.asBorn(was) && x.asBorn(s) {
		return
	}
	x.f.stateErr = fmt.Errorf("%s: the logic takes %s of an object at %v and of one at %v for one answer", x.f.at(s), core.ShowName(s.Name), was.At, s.At)
}

// asBorn is whether each object s reads is as it was made.
func (x *prover) asBorn(s *Stmt) bool {
	for _, k := range s.At {
		if !slices.ContainsFunc(s.Args, func(a V) bool { return x.f.born[a] == k || x.f.born[x.rep(a)] == k }) {
			return false
		}
	}
	return true
}
