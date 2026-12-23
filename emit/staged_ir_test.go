package emit_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// A DEFINITION AS THE COMPILER THAT SHIPS STAGES IT (assessment-2026-12-06 §5 item 3): emit's tests of the IR's decision took a
// definition's normal form by the old reducer and lowered it; they take it now from the evaluator, staged as `oro` stages a
// normal form (eval.StageNormal, ADR 0212): its parameters unknowns, nothing decided, nothing represented, as the old lowering
// handed a function to the decision. A definition need not be exported nor state its sets.

// stagedOn is src's definition def (its first export where def is "") staged by the evaluator on tg.
func stagedOn(t *testing.T, tg *emit.Target, src, def string) (*ir.Func, error) {
	t.Helper()
	forms, err := core.Read(src)
	if err != nil {
		t.Fatal(err)
	}
	r, err := core.LoadResolved(forms, core.SearchPath([]string{filepath.Join("..", "lib")}), tg)
	if err != nil {
		return nil, err
	}
	if def == "" {
		if len(r.Exports) == 0 {
			t.Fatal("the program exports nothing")
		}
		def = r.Exports[0]
	}
	return eval.StageNormal(tg, r, def)
}

// decideSrc is the decision on src's definition def as staged: what the compiler proves of its shape.
func decideSrc(t *testing.T, tg *emit.Target, src, def string) decision {
	t.Helper()
	f, err := stagedOn(t, tg, src, def)
	if err != nil {
		t.Fatalf("staging: %v", err)
	}
	leg := ir.Decide(tg, f, false)
	return decision{Ops: leg.Ops, Proven: leg.Proven, Loops: leg.Loops, Terminates: leg.Halts, Unproven: leg.Unproven}
}

// compileOn is src compiled for target by the evaluator, its exports decided with their representations chosen (eval.Compile),
// or the compiler's refusal.
func compileOn(t *testing.T, target, src string) ([]*ir.Func, error) {
	t.Helper()
	units, err := compileUnits(t, target, src)
	var out []*ir.Func
	for _, u := range units {
		if u.Func != nil {
			out = append(out, u.Func)
		}
	}
	return out, err
}

// compiledCode is the text the compiler prints for src's exports on target, in their order, or its refusal.
func compiledCode(t *testing.T, target, src string) (string, error) {
	t.Helper()
	units, err := compileUnits(t, target, src)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, u := range units {
		b.WriteString(u.Code)
		b.WriteString("\n")
	}
	return b.String(), nil
}

// lastOn is the target the last program was compiled on: what it printed beside its functions is there (Target.Printed).
var lastOn *emit.Target

func compileUnits(t *testing.T, target, src string) ([]eval.Unit, error) {
	t.Helper()
	tg, err := emit.LoadTargetLayers(target, []string{filepath.Join("..", "targets")}, []string{filepath.Join("..", "lib")})
	if err != nil {
		t.Fatal(err)
	}
	forms, err := core.Read(src)
	if err != nil {
		return nil, err // the reader's refusal is the program's
	}
	lastOn = tg
	r, err := core.LoadResolved(forms, core.SearchPath([]string{filepath.Join("..", "lib")}), tg)
	if err != nil {
		return nil, err
	}
	return eval.Compile(tg, r, "t", false, nil)
}

// compileUnitsOn is src compiled by the evaluator on tg as the caller has it (a test that plants a fault in the target's own
// relations), its units or the compiler's refusal; a reader's refusal is the program's.
func compileUnitsOn(t *testing.T, tg *emit.Target, src string) ([]eval.Unit, error) {
	t.Helper()
	tg.PrintAnew()
	lastOn = tg
	forms, err := core.Read(src)
	if err != nil {
		return nil, err
	}
	r, err := core.LoadResolved(forms, core.SearchPath([]string{filepath.Join("..", "lib")}), tg)
	if err != nil {
		return nil, err
	}
	return eval.Compile(tg, r, "t", false, nil)
}
