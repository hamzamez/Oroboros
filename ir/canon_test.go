package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// THE FACTS ARE RENUMBERED WITH THE VALUES (Canonicalize): the printer reads the decision's facts where a function keeps them
// (a flag only where the IR proved it), so a fact left at a value's old number would speak of another value, dropping a flag it
// proves or claiming one it does not. A function whose parameter is %5, known in [3, 7], canonicalized: the parameter is %0, and
// so is its fact. PlantFactsUnrenumbered leaves the fact at 5.
func TestAFactFollowsItsValue(t *testing.T) {
	build := func() *Func {
		f := &Func{Name: "f", Params: []V{5}, Results: []string{"int"}, Types: make([]string, 6)}
		for i := range f.Types {
			f.Types[i] = "int"
		}
		f.Body = &Region{Stmts: []Stmt{{Op: OConst, Lit: core.Int(1), Res: []V{2}}}, T: TYield, Args: []V{5}}
		f.facts = make([]fact, 6)
		for i := range f.facts {
			f.facts[i] = topFact
		}
		f.facts[5] = fact{v: iv{lo: ei(3), hi: ei(7)}}
		return f
	}
	known := func(f *Func, v V) bool { return int(v) < len(f.facts) && !f.facts[v].v.nlo && !f.facts[v].v.phi }
	f := build()
	Canonicalize(f)
	if p := f.Params[0]; p != 0 || !known(f, p) {
		t.Errorf("the parameter is %%%d after Canonicalize, its fact known %v; want %%0, known", p, known(f, f.Params[0]))
	}
	PlantFactsUnrenumbered = true
	g := build()
	Canonicalize(g)
	PlantFactsUnrenumbered = false
	if known(g, g.Params[0]) {
		t.Error("PlantFactsUnrenumbered: the fact follows its value still, so this test cannot see it")
	}
}
