package ir

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"oroboros/core"
	"oroboros/emit"
)

// Builder makes a function of the IR statement by statement: the evaluator's code (spec/eval.md), where the old compiler's
// comes of lowering a residual (lower.go).
type Builder struct {
	tg   *emit.Target
	l    *lowerer
	sig  *core.Sig
	decl map[V]string
}

// Refused is a construction the IR has no meaning for, raised as a panic.
type Refused struct{ Msg string }

func NewBuilder(tg *emit.Target, sig *core.Sig) *Builder {
	b := &Builder{tg: tg, sig: sig, decl: map[V]string{}}
	b.l = &lowerer{tg: tg, decl: b.decl, opt: Options{Decided: true}, sig: sig}
	return b
}

func (b *Builder) Fresh() V         { return b.l.fresh() }
func (b *Builder) FreshN(n int) []V { return b.l.freshN(n) }

// Next is the value made next: what is below it is made already.
func (b *Builder) Next() V { return V(b.l.nv) }

// Declare gives v the set it is known to be in: a parameter's, a result's.
// Declared is v's declared type, "" where it has none.
func (b *Builder) Declared(v V) string { return b.decl[v] }

func (b *Builder) Declare(v V, ty string) {
	if ty != "" {
		b.decl[v] = ty
	}
}

// Integer is the language's integer operation a primitive applied to n arguments is, where its operands need no typing to tell.
func (b *Builder) Integer(name string, n int) (o Op, m Mode, via_ string, ok bool) {
	p, known := b.tg.Prims[name]
	if !known {
		return
	}
	if o, m, ok = b.l.integerOp(name, p, n); ok {
		via_ = via(b.tg, o, name)
	}
	return
}

// Call emits a call of a primitive, and gives its results.
func (b *Builder) Call(r *Region, name string, p emit.Prim, args []V) []V {
	defer refuse()
	b.l.call(r, name, p, args)
	return r.Stmts[len(r.Stmts)-1].Res
}

// Threaded emits a call whose results are its lent buffers' versions and then the host's.
func (b *Builder) Threaded(r *Region, name string, p emit.Prim, args []V) []V {
	defer refuse()
	return b.l.threadedCall(r, name, p, args)
}

func refuse() {
	if x := recover(); x != nil {
		if e, ok := x.(lowerError); ok {
			panic(Refused{e.msg})
		}
		panic(x)
	}
}

// CallbackParams are the arguments of p that are functions the host applies during the call.
func CallbackParams(p emit.Prim) map[int]bool { return callbackParams(p) }

// Realized reports a language name whose stated first realization is a term (ADR 0089).
func Realized(tg *emit.Target, name string) bool { return termRealized(tg, name) }

// Negate and Flip are a comparison's, as a π spells it, and Rel spells one.
func Negate(rel string) string { return negate(rel) }
func Flip(rel string) string   { return flip(rel) }
func Rel(o Op) string          { return cmpRel[o] }

// Finish is the function the statements made, typed and canonical.
func (b *Builder) Finish(name string, params []V, body *Region) (f *Func, err error) {
	sig, tg := b.sig, b.tg
	f = &Func{Name: name, Params: params, Body: body, Types: make([]string, b.l.nv)}
	var declared []string
	if sig != nil {
		declared = sig.Results
		if len(declared) == 0 && sig.Result != "" {
			declared = []string{sig.Result}
		}
	}
	opt := Options{Decided: true}
	typeFunc(tg, f, b.decl, declared)
	for promote(tg, f, opt) {
		typeFunc(tg, f, b.decl, declared)
	}
	if handleEqs(tg, f) {
		typeFunc(tg, f, b.decl, declared)
	}
	if changed, err := diagonals(tg, f); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	} else if changed {
		typeFunc(tg, f, b.decl, declared)
	}
	if sig != nil {
		n := len(sig.Results)
		// 1 = {()} IS THE EMPTY PRODUCT, no component (ADR 0198): a declared `()` yields none, its claim the result's kind's
		if n == 0 && sig.Result != "" && !sig.Unstated && (sig.Result != core.UnitType || PlantUnitOneComponent) {
			n = 1
		}
		if n > 0 && len(f.Results) == 0 && yieldArity(f.Body) < 0 {
			f.Results = append([]string(nil), declared...)
		}
		if n > 0 && n != len(f.Results) {
			return nil, fmt.Errorf("%s: declares %d result(s) and does not produce them: the body yields %d", name, n, len(f.Results))
		}
		for j, r := range declared {
			if n > 0 && !claimSorts(tg, f.Results[j], r) {
				return nil, fmt.Errorf("%s: its header declares result %s, and the body yields %s",
					core.ShowName(name), core.ShowSet(r), core.ShowSet(f.Results[j]))
			}
		}
		for j, r := range declared {
			if n > 0 && j < len(f.Results) && (declaresTable(tg, r) || (tg.Word.Unsigned || tg.Word.Pair) && tg.ValueType(r) == core.U64Type || decType(r)) {
				f.Results[j] = r
			}
		}
	}
	settleZeros(f, declared)
	Canonicalize(f)
	return f, nil
}

// Complete takes a function made by a Builder through the decision and the representations, as Entry takes a residual's.
func Complete(tg *emit.Target, f *Func, sig *core.Sig, all []*core.Sig, checked bool, note func(Note)) (*Func, *Legality, error) {
	if note == nil {
		note = func(Note) {}
	}
	// WHICH DEFINITIONS ARE KEPT NEVER CHANGES A VERDICT (ADR 0102, P4): a call of a program function whose arguments are not
	// in its parameters' sets inlines that instance, and the entry is taken through the passes again, from the function as
	// staged, at most once per instance, so the program is accepted wherever inlining accepts it. The old Entry did so; the
	// evaluator's Complete refused instead (found moving ir's factoring tests). PlantNoInlineFallback refuses, as ADR 0101 did.
	staged := f.Clone()
	inline := map[string]bool{}
	for {
		g, leg, err := complete(tg, f, sig, all, checked, note, inline)
		var cs *CallSetError
		if err == nil || PlantNoInlineFallback || !errors.As(err, &cs) || inline[cs.instance()] {
			return g, leg, err
		}
		inline[cs.instance()] = true
		f = staged.Clone()
	}
}

// complete is Complete's one pass, the instances in inline decided at their sites.
func complete(tg *emit.Target, f *Func, sig *core.Sig, all []*core.Sig, checked bool, note func(Note),
	inline map[string]bool) (*Func, *Legality, error) {
	f.unstated = sig == nil || sig.Unstated
	if err := checkMapKeys(tg, f); err != nil {
		return nil, nil, fmt.Errorf("%s: %v", f.Name, err)
	}
	if err := CheckWindows(tg, f); err != nil {
		return nil, nil, fmt.Errorf("%s: %v", f.Name, err)
	}
	if _, err := SelectNumbers(tg, f); err != nil {
		return nil, nil, fmt.Errorf("%s: %v", f.Name, err)
	}
	if err := decideClaims(tg, f, checked); err != nil {
		return nil, nil, err
	}
	plan, err := emit.PlanBig(tg, sig, holdsWide(tg, f), all...)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", f.Name, err)
	}
	plan.Inline = inline
	if !plan.Holds() {
		eraseWide(tg, f)
	}
	Fuse(tg, f)
	leg := DecideExpanded(tg, f, checked)
	if err := CheckCallbackResults(tg, f); err != nil {
		return nil, nil, fmt.Errorf("%s: %v", f.Name, err)
	}
	if err := CheckCallbackEffects(tg, f); err != nil {
		return nil, nil, fmt.Errorf("%s: %v", f.Name, err)
	}
	if RecombineYields(tg, f, sig) {
		leg = Decide(tg, f, checked)
	}
	if d, rep := exactDemand(tg, f, sig); len(d) > 0 {
		f.exactDemand = d
		if !plan.Holds() {
			plan = emit.BigPlan{Host: tg.HasBig(), Var: !tg.HasBig(), Signed: !tg.HasBig(), Inline: inline}
		}
		for _, t := range exactNotes(f.Name, rep) {
			note(Note{Kind: NoteRefine, Text: t})
		}
	}
	if plan.Holds() {
		// THE RUNG'S INPUT, decided and not yet selected, a file of its own (ir's tests of the selection, ADR 0038)
		if d := os.Getenv("ORO_IRB_DIR"); d != "" {
			os.WriteFile(filepath.Join(d, f.Name+".ir"), []byte(Print(&Program{Target: tg.Name, Stage: StageA,
				Funcs: []*Func{f}})), 0o644)
		}
		if leg, err = theRung(tg, f, f.Name, sig, plan, checked, note); err != nil {
			return nil, nil, err
		}
	}
	f.predictedE = nil // the prediction is the rung's input's
	leg, err = afterRung(tg, f, f.Name, sig, checked, leg, note)
	if err != nil {
		return nil, nil, err
	}
	return f, leg, nil
}

// holdsWide is a term that asks for an integer above the word where the function does: what PlanBig reads. A statement in an
// arm the decision proves dead asks it for nothing it then holds: its values are ⊥, inside S (no demand), and a closed
// constant in U is U's literal (ADR 0211), so the rung it runs holds nothing (stepfive-2026-12-03, the dead-arm rule removed).
func holdsWide(tg *emit.Target, f *Func) *core.Term {
	out := core.Int(0)
	// A BOUNDARY'S TABLE HELD IN ℤ asks for the rung (ADR 0189 item 3): an export's `w ∈ Array(Int) linear` written with a word
	// and read nowhere asked for nothing else, so no rung ran and Go was handed `v0[0] = 1` into a []*big.Int, its import
	// missing too (emitstaged-2026-12-06). PlantBoundaryTableUnasked.
	if !PlantBoundaryTableUnasked {
		for _, p := range f.Params {
			if ty := f.Types[p]; integerTable(tg, ty) && tg.ValueType(ElemOf(tg, unbuffer(ty))) == core.BigType {
				out = core.App(core.Name(core.AscribeName), core.Str(ElemOf(tg, unbuffer(ty))), core.Int(0))
			}
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch s.Op {
			case OCall:
				if t := core.App(core.Name(s.Name)); emit.MentionsBig(tg.Word, t) {
					out = t
				}
			case OThe:
				if t := core.App(core.Name(core.AscribeName), core.Str(s.Type), core.Int(0)); emit.MentionsBig(tg.Word, t) {
					out = t
				}
			}
		}
	})
	return out
}

// PlantUnitOneComponent reads a declared `()` as one result, which the evaluator's unit, no component, does not yield
// (TestTheUnitIsNoInteger).
var PlantUnitOneComponent bool

// PlantDeadArmAsks reads a statement the decision proves never runs as asking for the rung (TestADeadArmAsksForNoRung).
var PlantDeadArmAsks bool

// eraseWide removes the claims above the word of a function that holds nothing there: a range inside it stays a fact.
func eraseWide(tg *emit.Target, f *Func) {
	as := map[V]V{}
	f.Walk(func(r *Region) {
		var out []Stmt
		for _, s := range r.Stmts {
			if s.Op == OThe && len(s.Args) == 1 && len(s.Res) == 1 {
				lo, hi, ok := core.IntRangeBig(s.Type)
				if !ok || lo == nil || hi == nil || !lo.IsInt64() || !hi.IsInt64() || !tg.Word.Contains(lo, hi) {
					as[s.Res[0]] = s.Args[0]
					continue
				}
			}
			out = append(out, s)
		}
		r.Stmts = out
	})
	f.rename(as)
}

// rename reads each value of as by the name it is of.
func (f *Func) rename(as map[V]V) {
	if len(as) == 0 {
		return
	}
	to := func(v V) V {
		for {
			w, ok := as[v]
			if !ok {
				return v
			}
			v = w
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Pis {
			r.Pis[i].Of, r.Pis[i].Other = to(r.Pis[i].Of), to(r.Pis[i].Other)
		}
		for i := range r.Stmts {
			for j, a := range r.Stmts[i].Args {
				r.Stmts[i].Args[j] = to(a)
			}
		}
		for j, a := range r.Args {
			r.Args[j] = to(a)
		}
		if r.T == TBranch {
			r.Cond = to(r.Cond)
		}
	})
}

// PlantBoundaryTableUnasked reads a boundary's table held in ℤ as asking nothing of the rung, as before (emit's
// TestAnEntrysLentBufferIsHandedBackInItsSet).
var PlantBoundaryTableUnasked bool
