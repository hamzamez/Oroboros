package main

import (
	"path/filepath"
	"strings"
	"testing"

	"oroboros/ir"
)

// THE RUNG'S ASCRIPTIONS ARE ITS INPUT'S FACTS (rhotrace, 2026-12-02). On a target whose U is a pair, the rung ascribes a loop's
// word parameters their facts beside a value of U it holds exactly. It read them after renumbering the function, so
// `popcount`'s counter, 0..1000, was ascribed the constant 1000's fact, the decision after the rung made the loop ⊥, and every
// operation in it was proven. The law: a value not ⊥ at the rung's input is not ⊥ after it.
func TestTheRungAscribesItsInputsFacts(t *testing.T) {
	defer oldPath()() // the old pipeline's rung, read by its function names: the test goes with it at step 5(e1)
	made := func() int {
		type at struct{ fact, ty string }
		stages := map[string]map[ir.V]at{}
		ir.RhoTrace = func(stage string, f *ir.Func) {
			if f.Name != "gen-main" || stages[stage] != nil {
				return
			}
			m := map[ir.V]at{}
			for v := 0; v < f.NV(); v++ {
				if o := f.Origin(ir.V(v)); o >= 0 {
					m[o] = at{f.Fact(ir.V(v)), f.Types[v]}
				}
			}
			stages[stage] = m
		}
		defer func() { ir.RhoTrace = nil }()
		src := filepath.Join("..", "..", "examples", "big", "popcount.oro")
		if err := run("../../targets", src, "browser", filepath.Join(t.TempDir(), "p.js"), "", "../../lib", false, ""); err != nil {
			t.Fatal(err)
		}
		before, after := stages["rung"], stages["double"]
		if before == nil || after == nil {
			t.Fatal("the rung did not run on popcount's main: the premise is gone")
		}
		n := 0
		for o, a := range after {
			if b, ok := before[o]; ok && b.fact != "⊥" && a.fact == "⊥" && !strings.HasPrefix(a.ty, "big") {
				n++
			}
		}
		return n
	}
	ir.PlantAscribeRenumbered = true
	planted := made()
	ir.PlantAscribeRenumbered = false
	if planted == 0 {
		t.Fatal("PlantAscribeRenumbered made no value ⊥: the test cannot see the defect")
	}
	if n := made(); n > 0 {
		t.Fatalf("%d values ⊥ after the rung that were not before it", n)
	}
}
