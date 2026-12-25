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

// nameAtState asks that an object the prover names n where a pure call is given it is at one state wherever it is named so (spec/states.md §7): two readings the logic takes for one are of one content.
func (x *prover) nameAtState(n string, v V) {
	at, ok := x.points[x.now]
	if !ok || at.at >= len(at.r.Stmts) || !x.tg.Object(x.f.Types[v]) {
		return
	}
	s := &at.r.Stmts[at.at]
	if s.Op != OCall || len(s.To) > 0 || len(s.At) != 1 || !slices.Contains(s.Args, v) {
		return
	}
	if x.statesNamed == nil {
		x.statesNamed = map[string]State{}
	}
	if was, ok := x.statesNamed[n]; ok && was != s.At[0] {
		x.f.stateErr = fmt.Errorf("%s: the logic takes an object at %s and at %s for one (%s)", x.f.at(s), stateSaid(was), stateSaid(s.At[0]), n)
	} else if !ok {
		x.statesNamed[n] = s.At[0]
	}
}
