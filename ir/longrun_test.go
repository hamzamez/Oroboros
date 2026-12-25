package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A RUN COUNTS THE DIGITS IT MAKES. 3 squared 22 times has two million digits, made in 22 rounds: counted as rounds, a run by the compiler took a loop of forty for a short one and never ended, and a full check
// waited 37 minutes for one compile (2026-12-25). A sum of 22 rounds is a short run, and ends.
func TestARunCountsTheDigitsItMakes(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	tg, err := emit.LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	const three, zero, i, x, out, end, stop, sq, one, next = 0, 1, 2, 3, 4, 5, 6, 7, 8, 9
	loop := func(op Op) *Func {
		f := &Func{Name: "f", Types: make([]string, 10), Results: []string{"int"}, Body: &Region{T: TYield, Args: []V{out}, Stmts: []Stmt{
			{Op: OConst, Lit: core.Int(3), Res: []V{three}}, {Op: OConst, Lit: core.Int(0), Res: []V{zero}},
			{Op: OLoop, Args: []V{zero, three}, Res: []V{out}, Sub: []*Region{{Params: []V{i, x},
				Stmts: []Stmt{{Op: OConst, Lit: core.Int(22), Res: []V{end}}, {Op: OGe, Args: []V{i, end}, Res: []V{stop}}},
				T:     TBranch, Cond: stop, Then: &Region{T: TBreak, Args: []V{x}},
				Else: &Region{T: TContinue, Args: []V{next, sq}, Stmts: []Stmt{
					{Op: op, Args: []V{x, x}, Res: []V{sq}}, {Op: OConst, Lit: core.Int(1), Res: []V{one}}, {Op: OAdd, Args: []V{i, one}, Res: []V{next}}}}}}}}}}
		for v := range f.Types {
			f.Types[v] = "int"
		}
		f.Types[stop] = "bool"
		return f
	}
	// ended answers whether the compiler's run and the judge's came to the end of f
	ended := func(op Op) (run, judge bool) {
		f := loop(op)
		in := &interp{f: f, env: make([]cval, f.NV()), quiet: true, budget: closedBudget, tg: tg}
		func() {
			defer func() { run = recover() == nil }()
			in.region(f.Body)
		}()
		r, _, _ := runAgainst(tg, f, 1, false, nil)
		return run, r.left >= 0
	}
	if run, judge := ended(OAdd); !run || !judge {
		t.Errorf("a sum of 22 rounds: ended %v and %v, want both", run, judge)
	}
	if run, judge := ended(OMul); run || judge {
		t.Errorf("3 squared 22 times: ended %v and %v, want neither", run, judge)
	}
	PlantNumbersCostNothing = true
	defer func() { PlantNumbersCostNothing = false }()
	if run, judge := ended(OMul); !run || !judge {
		t.Errorf("PlantNumbersCostNothing: ended %v and %v, want both", run, judge)
	}
}
