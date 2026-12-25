package ir

import (
	"fmt"
	"os"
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
