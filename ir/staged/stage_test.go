package staged

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/emit"
	"github.com/hamzamez/Oroboros/eval"
	"github.com/hamzamez/Oroboros/ir"
)

// staged is a program's entry points as the compiler stages them, by the evaluator (ADR 0203), each its IR function decided:
// what ir's tests read where they had built it by the old reducer and lowering (step 5(e2), assessment-2026-12-06 §5 item 2).
// prepare, when given, is applied to the target before the program is staged (a test's own declaration).
func staged(t *testing.T, target, src string, prepare ...func(*emit.Target) func()) ([]*ir.Func, error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	emit.ResetImports()
	layers, err := emit.SearchPath(path, filepath.Join("..", "..", "targets"))
	if err != nil {
		return nil, err
	}
	libs := []string{dir, filepath.Join("..", "..", "lib")}
	tg, err := emit.LoadTargetLayers(target, layers, libs)
	if err != nil {
		return nil, err
	}
	for _, p := range prepare {
		if p != nil {
			defer p(tg)()
		}
	}
	forms, err := core.ReadModule(src, path, core.ModulePath(path, []string{filepath.Join("..", "..", "lib")}))
	if err != nil {
		return nil, err
	}
	r, err := core.LoadResolved(forms, core.SearchPath(libs), tg)
	if err != nil {
		return nil, err
	}
	units, err := eval.Compile(tg, r, "t", false, nil)
	if err != nil {
		return nil, err
	}
	sort.Slice(units, func(i, j int) bool { return units[i].Name < units[j].Name }) // the exports in sorted order, as before
	var out []*ir.Func
	for _, u := range units {
		if u.Func != nil {
			out = append(out, u.Func)
		}
	}
	return out, nil
}

// calls is every call's primitive in fs, in order.
func calls(fs []*ir.Func) []string {
	var out []string
	for _, f := range fs {
		f.Walk(func(r *ir.Region) {
			for i := range r.Stmts {
				if r.Stmts[i].Op == ir.OCall {
					out = append(out, r.Stmts[i].Name)
				}
			}
		})
	}
	return out
}

// withFMA declares a fused multiply-add on tg, a realization of round(F64, a · b + c) no target declares, so the fused
// rounding can be told from two; it gives what undeclares it.
func withFMA(tg *emit.Target) func() {
	p := tg.Prims.At("go.fadd")
	p.Name = "go.fma"
	p.Names = []string{"a", "b", "c"}
	p.Args = []string{core.F64Name, core.F64Name, core.F64Name}
	ts, err := core.ReadRaw("(= result (round \"f64\" (+ (* a b) c) \"nearest\"))")
	if err != nil || len(ts) != 1 {
		panic(err)
	}
	p.Ensures = ts[0]
	tg.SetPrim("go.fma", p)
	ir.ForgetRealizations(tg)
	return func() {
		tg.DeletePrim("go.fma")
		ir.ForgetRealizations(tg)
	}
}
