package ir

import (
	"fmt"
	"os"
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
