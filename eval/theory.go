package eval

import (
	"fmt"
	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"strings"
)

// A THEORY'S INSTANCE IS ITS MODULE'S ENTRY POINT (step 5(e2), stepfive-2026-12-03 §(e)). The double word's operations are
// staged here, where they were the old reducer's: the instance λx̄. fn pre x̄ is an entry point of emit/double.oro, its digits'
// sets the parameters' and its constants static arguments, so the partial evaluation at a constant digit is the evaluator's own
// (ADR 0203). ir cannot import the evaluator, so the evaluator registers itself.
func init() {
	ir.StageEntry = stageEntry
	ir.StageEntryAt = stageEntryAt
	// the switches an instance's staging reads are part of its stored key (ir/instcache.go): a test that runs every loop as
	// code (fuel 0) reads no instance staged with its loops run
	ir.CacheExtra = func() string {
		return fmt.Sprintf("fuel=%d outline=%d close=%d schedule=%v", StaticLoopFuel, OutlineAt, CloseFrom, !NoSchedule)
	}
}

// stageEntryAt is stageEntry with some parameters given constants: f(…, k, …) = f_k(…), the partial evaluation at a static
// argument (ADR 0203), the instance's parameters the others.
func stageEntryAt(tg *emit.Target, r *core.Resolved, name, irName string, fixed map[int]int64) (*ir.Func, error) {
	env, err := tg.EnvResolved(r)
	if err != nil {
		return nil, err
	}
	p := New(tg, r)
	p.env = env
	p.blocks, p.general = false, false
	p.theory = true
	p.fixed, p.fixedOf = fixed, name
	if err := p.Claims(); err != nil {
		return nil, err
	}
	f, _, err := p.Entry(name, irName)
	return f, err
}

func stageEntry(tg *emit.Target, r *core.Resolved, name, irName string) (*ir.Func, error) {
	env, err := tg.EnvResolved(r)
	if err != nil {
		return nil, err
	}
	p := New(tg, r)
	p.env = env
	// an instance is inlined at its site whole (ir.ExpandDouble, the pair's theory): no block of its own
	p.blocks, p.general = false, false
	p.theory = true // its header is the plan's carrier, not a host's interface (entry.go)
	if err := p.Claims(); err != nil {
		return nil, err
	}
	f, _, err := p.Entry(name, irName)
	return f, err
}

// termCall is a term's call of another that is a function of its own, moving a text (ir.CalledTerm): its header is asked as any call's, and its body is not written in the caller.
func (e *ev) termCall(def string, as []Val) Val {
	name, err := ir.TermFunction(e.tg, def)
	if err != nil {
		e.refuse("%v", err)
	}
	return e.one(ir.Stmt{Op: ir.OCall, Name: name, Args: e.atoms(as)})
}

// PlantTheoryHeaderIsHosts reads a theory instance's header as an entry point's host interface, as before: a limb instance's
// `Array(Int)` a table of ℤ, and windows' fixed-limb programs refused by W5 (TestTheLimbsInstancesByTheEvaluator).
var PlantTheoryHeaderIsHosts bool

// NormalForms are the program's exported definitions' normal forms against its target (ADR 0212): each staged by the evaluator
// with its parameters unknowns, their sorts inferred from their uses as for any definition, and stopped at IR_A (nothing decided,
// nothing represented); its residual read back as a term of the core (ir.Reify), in the order of r.Exports. A refusal ends them:
// the forms before it are given with it, as each export's form is its own.
func NormalForms(tg *emit.Target, r *core.Resolved, note func(string)) ([]*core.Term, error) {
	env, err := tg.EnvResolved(r)
	if err != nil {
		return nil, loading(err)
	}
	// the checks a compile makes on load (compile.go): every definition's names, no recursion (ADR 0014), addresses, spreads
	if err := env.CheckProgram(r.Terms); err != nil {
		return nil, loading(err)
	}
	if err := r.CheckAddresses(tg); err != nil {
		return nil, loading(err)
	}
	if err := r.CheckSpread(); err != nil {
		return nil, loading(err)
	}
	for _, n := range env.Shadowed() {
		if note != nil {
			note(fmt.Sprintf("%s is defined here and provided natively by target %q; the target's is used", n, tg.Name))
		}
	}
	p := New(tg, r)
	p.env = env
	p.blocks, p.general = false, false
	p.normal = true // staged and read back: no claim decided, no representation chosen (ADR 0212)
	var out []*core.Term
	for _, q := range r.Exports {
		f, _, err := p.Entry(q, "oro")
		if err != nil {
			return out, &ExportError{q, err}
		}
		var params []string
		d := r.Defs[q]
		if d != nil && d.Kind == core.KFn {
			params = d.Params
		}
		t := ir.Reify(tg, f, params)
		if d != nil && d.Kind != core.KFn && t.Kind == core.KFn && len(t.Params) == 0 {
			t = t.Body() // a constant's form is its value, `cap = 64`, no function of nothing
		}
		out = append(out, t)
	}
	return out, nil
}

// StageNormal is the definition name staged as NormalForms stages an export, its IR_A: its parameters unknowns whose sorts
// its uses infer, nothing decided, nothing represented. A definition need not be exported nor state its sets: what the old
// reducer's normal form of a definition was to a test that lowered it (emit's tests, assessment-2026-12-06 §5 item 3).
func StageNormal(tg *emit.Target, r *core.Resolved, name string) (*ir.Func, error) {
	env, err := tg.EnvResolved(r)
	if err != nil {
		return nil, loading(err)
	}
	if err := env.CheckProgram(r.Terms); err != nil {
		return nil, loading(err)
	}
	p := New(tg, r)
	p.env = env
	p.blocks, p.general = false, false
	p.normal = true
	f, _, err := p.Entry(name, "t-"+name[strings.LastIndex(name, ".")+1:])
	return f, err
}

// ExportError is an export's own refusal, where the normal forms before it stand.
type ExportError struct {
	Export string
	Err    error
}

func (x *ExportError) Error() string { return x.Err.Error() }
func (x *ExportError) Unwrap() error { return x.Err }
