package ir

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// WHAT HOLDS A FUNCTION THAT IS CALLED IN ORDER IS CALLED IN ORDER TOO (ADR 0284 item 8).
//
// `bufio.NewWriter(w ∈ Writer ordered)` promises that the writer it answers calls w's methods one after another, on the thread of whoever calls the writer. That is the program's own while the writer is the
// program's. Given on to a host's function that may call it from another, `Cmd.setStdout`, the promise is of the wrong thread: a cell the program's function writes and `main` reads was read with no lock.
//
// So the values that may hold such a function are followed on from the call that keeps it: what a call answers that is given one, what else it is given and keeps it in, a table built of one, a join. One given where the
// host takes an interface with no `ordered` is refused, as the record itself there would have its cells behind a lock. A parameter of a type of the host's own is that type's method, run where it is called.

// PlantCarrierUnfollowed asks nothing of what holds a function called in order (TestWhatHoldsAnOrderedFunction).
var PlantCarrierUnfollowed bool

func decideCarried(tg *emit.Target, f *Func) error {
	if PlantCarrierUnfollowed || len(tg.Objects) == 0 {
		return nil
	}
	var calls []*Stmt
	holds := map[V]bool{}
	hold := func(vs ...V) (more bool) {
		for _, v := range vs {
			if v >= 0 && int(v) < len(f.Types) && !holds[v] && tg.HasMemory(entryOf(f.Types[v])) {
				holds[v], more = true, true
			}
		}
		return more
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall {
				continue
			}
			calls = append(calls, s)
			p, ok := tg.Prims.Get(s.Name)
			if !ok {
				continue
			}
			for k := range s.Args {
				if k >= len(p.Args) || !p.Kept[k] {
					continue
				}
				if _, cs, is := tg.CallbackDecl(strings.TrimPrefix(p.Args[k], core.CallbackPrefix)); is && cs.Ordered {
					hold(s.Res...)
					hold(s.Args...)
				}
			}
		}
	})
	if len(holds) == 0 {
		return nil
	}
	w := newWinCtx(tg, f)
	w.scan(f.Body)
	for more := true; more; {
		more = false
		for _, by := range []map[V][]V{w.flow, w.same, w.draws, w.into} {
			for a, bs := range by {
				if holds[a] && hold(bs...) {
					more = true
				}
			}
		}
		for _, s := range calls {
			p, ok := tg.Prims.Get(s.Name)
			for k, a := range s.Args {
				if !holds[a] {
					continue
				}
				if hold(s.Res...) {
					more = true
				}
				if (!ok || p.Lent(k).Keeps) && hold(s.Args...) {
					more = true
				}
			}
		}
	}
	for _, s := range calls {
		p, ok := tg.Prims.Get(s.Name)
		for k, a := range s.Args {
			if !holds[a] || !ok || k >= len(p.Args) || k == 0 && len(p.Names) > 0 && p.Names[0] == "self" || p.InTurn[k] || !takesAny(tg, p.Args[k]) {
				continue
			}
			return fmt.Errorf("%s: %s may call what it is given from another thread, and is given what holds a function of the program's that is to be called on this one: give it that function itself, whose cells are then behind a lock (ADR 0284)", f.at(s), core.ShowName(strings.TrimSuffix(s.Name, emit.LendSuffix)))
		}
	}
	return nil
}

// entryOf is what a table's entries are, and an Option's payload, or the set itself: a table of texts holds no function.
func entryOf(ty string) string {
	for {
		el := core.ArrayElem(ty)
		if el == "" {
			el = core.OptionElem(ty)
		}
		if el == "" {
			return ty
		}
		ty = el
	}
}

// takesAny is whether a parameter's set is an interface, a list of them or an Option of one: a set of the host's that others are parts of.
func takesAny(tg *emit.Target, ty string) bool {
	ty = entryOf(ty)
	return tg.HasMemory(ty) && tg.HasSubtypes(ty)
}
