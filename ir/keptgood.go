package ir

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// PlantKeptUnsaid says nothing of a table never given back (TestATableNeverGivenBackIsSaid).
var PlantKeptUnsaid bool

// KeptForGood says each table f makes and gives to a call that may keep it, so that nobody ends it (docs/ownership-research.md, "A table never given back"): a line a call, `line 5: SetSomething(t) may keep a table made here,
// which is then never given back`. Read off the rows that the release pass reads, on the layer that gives storage back; on a host that collects there is nothing to say.
func KeptForGood(tg *emit.Target, f *Func) []string {
	if !termRealized(tg, "release") || PlantKeptUnsaid {
		return nil
	}
	c := newRelCtxOf(tg, f, true)
	made := func(v V) (V, bool) { // a table made here that v may be
		seen := map[V]bool{}
		for todo := []V{c.rootOf(v)}; len(todo) > 0; todo = todo[1:] {
			w := todo[0]
			if seen[w] {
				continue
			}
			if seen[w] = true; c.births[w] {
				return w, true
			}
			for _, e := range c.edges[w] {
				todo = append(todo, c.rootOf(e))
			}
		}
		return 0, false
	}
	var said []string
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			p := tg.Prims.At(s.Name)
			if s.Op != OCall || p.Kind == emit.ProcessKind || s.FromTerm || strings.HasPrefix(s.Name, "term.") { // a realization's own term is no call of the program's
				continue
			}
			for j, a := range s.Args {
				if !c.table(a) || !(p.Program && j < len(p.Holds) && p.Holds[j] || p.HostCall() && !p.Pure && p.Lent(j).Keeps) {
					continue
				}
				v, ok := made(a)
				if !ok {
					continue
				}
				if _, held := p.Holding[j]; held && !slices.ContainsFunc(c.uses[v], func(u use) bool { return u.kind == useEscape }) {
					continue // until what holds it ends, and then it is given back (ADR 0292)
				}
				own, _, _ := strings.Cut(s.Name, "~") // a function kept as one has its header's digest after it
				what, call := "a table", core.ShowName(own)
				if isString(f.Types[v]) {
					what = "a text"
				}
				if s.Wrote != nil {
					call = core.ShowTerm(s.Wrote)
				}
				line := call + " may keep " + what + " made here, which is then never given back"
				if s.Line > 0 {
					line = core.Where(s.Line, f.Name) + ": " + line
				}
				if c.inLoop(loc{r, i}) {
					line += ", one at each round"
				}
				said = append(said, line)
			}
		}
	})
	return said
}

// inLoop says a statement stands in a loop of the function.
func (c *relCtx) inLoop(at loc) bool {
	for _, p := range c.chain(at) {
		if p.i >= 0 && p.i < len(p.r.Stmts) && p.r.Stmts[p.i].Op == OLoop && p != at {
			return true
		}
	}
	return false
}
