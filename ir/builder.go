package ir

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// Builder makes a function of the IR statement by statement: the evaluator's code (spec/eval.md), where the old compiler's
// comes of lowering a residual (lower.go).
type Builder struct {
	Process  bool // the function is a process: a loop begun with its own big number is typed as ℤ's (typing.go)
	tg       *emit.Target
	l        *lowerer
	sig      *core.Sig
	decl     map[V]string
	sorts    []sortClaim // that a value is of a kind (sorts.go)
	forClaim map[V]bool  // what is read for a claim alone (reread.go)
	rows     map[V][]string
	copies   *Copies // the definitions' bodies in what it makes (copies.go)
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

// Redeclare is v of ty again, of no declared type where ty is "".
func (b *Builder) Redeclare(v V, ty string) {
	if delete(b.decl, v); ty != "" {
		b.decl[v] = ty
	}
}

// Rows says v is a table of products whose components are in these sets, side by side.
func (b *Builder) Rows(v V, sets []string) {
	if len(sets) < 2 {
		return
	}
	if b.rows == nil {
		b.rows = map[V][]string{}
	}
	b.rows[v] = sets
}

// Integer is the language's integer operation a primitive applied to n arguments is, where its operands need no typing to tell.
func (b *Builder) Integer(name string, n int) (o Op, m Mode, via_ string, ok bool) {
	p, known := b.tg.Prims.Get(name)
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

// Negate and Flip are a comparison's, as a π spells it, and Rel spells one.
func Negate(rel string) string { return negate(rel) }
func Flip(rel string) string   { return flip(rel) }
func Rel(o Op) string          { return cmpRel[o] }

// Finish is the function the statements made, typed and canonical.
func (b *Builder) Finish(name string, params []V, body *Region) (f *Func, err error) {
	sig, tg := b.sig, b.tg
	f = &Func{Name: name, Params: params, Body: body, Types: make([]string, b.l.nv), Process: b.Process}
	f.claims, f.copies, f.rows = claimsOwed(f), b.copies, b.rows
	var declared []string
	if sig != nil {
		declared = sig.Results
		if len(declared) == 0 && sig.Result != "" {
			declared = []string{sig.Result}
		}
		for j, r := range declared { // a set of doubles that a target names, by what it is: the name is of no representation
			if u := tg.UnfoldType("", r); u != r && core.IsF64Set(u) && !emit.PlantRoundedNameUnread {
				declared = slices.Clone(declared)
				declared[j] = u
			}
		}
	}
	opt := Options{Decided: true}
	typeFunc(tg, f, b.decl, declared)
	if includeIntegers(tg, f, b.decl, declared) {
		typeFunc(tg, f, b.decl, declared)
	}
	for promote(tg, f, opt) {
		typeFunc(tg, f, b.decl, declared)
	}
	if err := checkSorts(tg, f, b.sorts); err != nil {
		return nil, err
	}
	if handleEqs(tg, f) {
		typeFunc(tg, f, b.decl, declared)
	}
	if changed, err := diagonals(tg, f); err != nil {
		return nil, err // which says the function and its line
	} else if changed {
		typeFunc(tg, f, b.decl, declared)
	}
	if said := readAsNumber(tg, f); said != "" {
		return nil, fmt.Errorf("%s: %s (numbers.md §6.3)", name, said)
	}
	if f.Unjoined != "" {
		return nil, fmt.Errorf("%s: %s (types.md §3.2)", name, f.Unjoined)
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
		if n > 0 && len(f.Results) == 0 {
			var sets []string
			for _, d := range declared {
				sets = append(sets, core.ShowSet(d))
			}
			return nil, fmt.Errorf("%s: its header says it answers %s, and its body answers nothing, ()", name, strings.Join(sets, " × "))
		}
		if n > 0 && n != len(f.Results) {
			return nil, fmt.Errorf("%s: declares %d result(s) and does not produce them: the body yields %d", name, n, len(f.Results))
		}
		for j, r := range declared {
			if n > 0 && !claimSorts(tg, f.Results[j], r) {
				return nil, fmt.Errorf("%s: its header declares result %s, and the body yields %s",
					core.ShowName(name), core.ShowSet(r), setSaid(f.Results[j]))
			}
		}
		for j, r := range declared {
			if n > 0 && j < len(f.Results) && (declaresTable(tg, r) || (tg.Word.Unsigned || tg.Word.Pair) && tg.ValueType(r) == core.U64Type || decType(r) || wordRange(tg, r) && !PlantResultSetUnstated) {
				f.Results[j] = r
			}
		}
	}
	if b.forClaim != nil {
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == OCall && len(s.Res) == 1 {
					s.ForClaim = b.forClaim[s.Res[0]]
				}
			}
		})
	}
	settleZeros(tg, f, declared)
	Canonicalize(f)
	return f, nil
}

// wordRange says a declared set is a range of integers inside the target's word: an entry point's signature is ρ of its
// header's sets (ADR 0079), a result's as a parameter's, so the result keeps the range it declares (finding 305).
func wordRange(tg *emit.Target, ty string) bool {
	lo, hi, ok := core.IntRange(ty)
	return ok && lo >= tg.Word.Lo && hi <= tg.Word.Hi
}

// PlantResultSetUnstated types a declared range's result as the word, as before finding 305: the JVM returns `long` for a
// result claimed inside `int`.
var PlantResultSetUnstated bool

// Complete takes a function made by a Builder through the decision and the representations, as Entry takes a residual's.
func Complete(tg *emit.Target, f *Func, sig *core.Sig, all []*core.Sig, checked bool, note func(Note)) (*Func, *Legality, error) {
	g, _, leg, err := CompleteSplit(tg, f, sig, all, checked, note)
	return g, leg, err
}

// CompleteSplit is Complete, answering legality's decision (legal's) beside the last one: what the representations' terms add is
// their difference (factor-research: counted once a function).
func CompleteSplit(tg *emit.Target, f *Func, sig *core.Sig, all []*core.Sig, checked bool, note func(Note)) (*Func, *Legality, *Legality, error) {
	return CompleteGuarded(tg, f, sig, all, checked, note, nil)
}

// CompleteGuarded is CompleteSplit, legality's decision first given to guard, whose error stops it before the representations.
func CompleteGuarded(tg *emit.Target, f *Func, sig *core.Sig, all []*core.Sig, checked bool, note func(Note),
	guard func(*Legality) error) (*Func, *Legality, *Legality, error) {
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
		plan, first, err := legal(tg, f, sig, all, checked, note, inline)
		var g *Func
		var leg *Legality
		if err == nil && guard != nil {
			err = guard(first)
		}
		if err == nil {
			var at Legality
			at = *first // represent decides again and answers a new one; the first is kept as it was
			first = &at
			g, leg, err = represent(tg, f, sig, checked, note, plan, first)
		}
		var cs *CallSetError
		if err == nil || PlantNoInlineFallback || !errors.As(err, &cs) || inline[cs.instance()] {
			return g, first, leg, err
		}
		inline[cs.instance()] = true
		f = staged.Clone()
	}
}

// Legalized is a function whose legality is decided and whose representations are not yet chosen (factor-research): Legal's, to be
// continued by Represent where nothing is factored.
type Legalized struct {
	f       *Func
	sig     *core.Sig
	plan    emit.BigPlan
	leg     *Legality
	checked bool
}

// LegalOf is Legal, its function kept to be represented.
func LegalOf(tg *emit.Target, f *Func, sig *core.Sig, all []*core.Sig, checked bool, note func(Note)) (*Legalized, error) {
	if note == nil {
		note = func(Note) {}
	}
	plan, leg, err := legal(tg, f, sig, all, checked, note, map[string]bool{})
	if err != nil {
		return nil, err
	}
	return &Legalized{f: f, sig: sig, plan: plan, leg: leg, checked: checked}, nil
}

// Func is the function decided; Leg its legality.
func (l *Legalized) Func() *Func    { return l.f }
func (l *Legalized) Leg() *Legality { return l.leg }

// Represent takes the function on through the representations, as Complete would have: its marks' arguments dropped first.
func (l *Legalized) Represent(tg *emit.Target, note func(Note)) (*Func, *Legality, error) {
	if note == nil {
		note = func(Note) {}
	}
	at := *l.leg
	return represent(tg, l.f, l.sig, l.checked, note, l.plan, &at)
}

// legal is complete's first half: what decides a verdict.
func legal(tg *emit.Target, f *Func, sig *core.Sig, all []*core.Sig, checked bool, note func(Note),
	inline map[string]bool) (emit.BigPlan, *Legality, error) {
	f.remember() // one who asks for facts is given the last analysis's where nothing changed f since (lastfacts.go)
	f.carries = !PlantVerdictsHeadsUnasked && (!checked || PlantHeadsUnderChecked)
	f.unstated = sig == nil || sig.Unstated
	if err := checkKinds(tg, f, false); err != nil {
		return emit.BigPlan{}, nil, err
	}
	if err := EndImplicit(tg, f); err != nil {
		return emit.BigPlan{}, nil, named(f.Name, err)
	}
	if err := judged(f, "named", CheckLent(tg, f)); err != nil {
		return emit.BigPlan{}, nil, named(f.Name, err)
	}
	if err := hostJudged(tg, f, "named"); err != nil {
		return emit.BigPlan{}, nil, err
	}
	onceFrozen(tg, f)
	rereads(tg, f)
	slotSets(tg, f)
	if err := checkMapKeys(tg, f); err != nil {
		return emit.BigPlan{}, nil, named(f.Name, err)
	}
	if err := CheckTaken(tg, f); err != nil {
		return emit.BigPlan{}, nil, named(f.Name, err)
	}
	if _, err := SelectNumbers(tg, f); err != nil {
		return emit.BigPlan{}, nil, named(f.Name, err)
	}
	asked := f.asAsked()
	claimed := f.withClaims()
	if err := decideNamed(tg, f, checked, checked || owesByName(f)); err != nil {
		return emit.BigPlan{}, nil, err
	}
	if err := asked(func(g *Func) error { return hostJudged(tg, g, "proven") }); err != nil {
		return emit.BigPlan{}, nil, err
	}
	plan, err := emit.PlanBig(tg, sig, holdsWide(tg, f), all...)
	if err != nil {
		return emit.BigPlan{}, nil, fmt.Errorf("%s: %w", f.Name, err)
	}
	if !plan.Holds() && hasWideMessage(tg, f) { // a message's number is held as its set is, whatever this function's own header says
		plan = emit.BigPlan{Host: tg.HasBig(), Var: !tg.HasBig(), Signed: !tg.HasBig()}
	}
	plan.Inline = inline
	if !plan.Holds() {
		eraseWide(tg, f)
	}
	shiftsByNothing(f)
	Fuse(tg, f)
	leg := decideFits(tg, f, claimed, sig, checked)
	if eraseAfter(f) { // two names are one value now, and the facts of neither are its
		f.facts = nil
		leg = Decide(tg, f, checked)
	}
	if err := CheckCallbackResults(tg, f); err != nil {
		return emit.BigPlan{}, nil, named(f.Name, err)
	}
	if err := CheckCallbackEffects(tg, f); err != nil {
		return emit.BigPlan{}, nil, named(f.Name, err)
	}
	if err := CheckShared(tg, f); err != nil {
		return emit.BigPlan{}, nil, named(f.Name, err)
	}
	if RecombineYields(tg, f, sig) {
		leg = Decide(tg, f, checked)
	}
	if testKeys(tg, f) {
		leg = Decide(tg, f, checked)
	}
	if decideGuards(tg, f) {
		leg = Decide(tg, f, checked)
	}
	leg = eraseCounters(tg, f, checked, leg)
	if d, rep := exactDemand(tg, f, sig); len(d) > 0 {
		f.exactDemand = d
		if !plan.Holds() {
			plan = emit.BigPlan{Host: tg.HasBig(), Var: !tg.HasBig(), Signed: !tg.HasBig(), Inline: inline}
		}
		for _, t := range exactNotes(f.Name, rep) {
			note(Note{Kind: NoteRefine, Text: t})
		}
	}
	leg.Wide, leg.Exact = plan.Holds(), len(f.exactDemand) > 0
	return plan, leg, nil
}

// represent is complete's second half: the rung, the representations and ι, which choose how each value is held and each
// operation computed, and decide no verdict (ADR 0210).
func represent(tg *emit.Target, f *Func, sig *core.Sig, checked bool, note func(Note), plan emit.BigPlan, leg *Legality) (*Func, *Legality, error) {
	f.remembers, f.carries = true, !checked || PlantHeadsUnderChecked
	defer f.forget()
	var err error
	// A CLOSED LOOP IS RUN (ADR 0250), its legality taken: what follows reads the facts of what it left
	if !checked && RunClosed(tg, f) > 0 {
		leg = Decide(tg, f, checked)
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
	for _, n := range f.ranNodes { // a loop a closed run ran, its run its proof (ADR 0250, 0217 item 5)
		leg.Ran(n)
	}
	if StatesOn {
		if err := judged(f, "moved", statesKept(f, nil)); err != nil {
			return nil, nil, fmt.Errorf("states: %w", err)
		}
		sayStates(f)
	}
	if err := hostJudged(tg, f, "moved"); err != nil {
		return nil, nil, err
	}
	return f, leg, nil
}

// PlantGivenWideUnasked asks nothing for a number given past the word, as before (TestABodyGivenANumberPastTheWord).
var PlantGivenWideUnasked bool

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
	// AND A NUMBER GIVEN IN IT (wideparam-2026-12-29): an export's header says so, and a body compiled apart has none. One that compares what it is given and computes nothing took no rung, and Go was handed `v0 == 0` of a *big.Int.
	if tg.HasBig() && !PlantGivenWideUnasked { // where there is none an export given one is refused, and `Nat` of a runtime function is its word
		for _, p := range f.Params {
			if tg.ValueType(f.Types[p]) == core.BigType {
				out = core.App(core.Name(core.AscribeName), core.Str(core.BigType), core.Int(0))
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
				// A HOST'S PARAMETER IN THE RUNG asks for the rung (ADR 0219 item 5): math/big's Sign(n) widens its word argument
				// though nothing in the function is held exactly (big.go's widenAtCall). PlantHostBigUnwidened asks nothing.
				if p, ok := tg.Prims.Get(s.Name); ok && s.Name != "decimal" && !PlantHostBigUnwidened {
					for _, a := range p.Args {
						if tg.ValueType(a) == core.BigType {
							out = core.App(core.Name(core.AscribeName), core.Str(core.BigType), core.Int(0))
						}
					}
				}
				// AND A HOST'S RESULT IN IT: the host answers its integer of any size, held in ℤ whatever the program does with it, so
				// `bi.SetBytes(b) > 0`, where nothing else is past the word, took no rung and its comparison was the word's, of a
				// value typed `big` (the verifier's W5; golibecdsa-2026-12-12). PlantHostBigResultUnasked asks nothing.
				if p, ok := tg.Prims.Get(s.Name); ok && !PlantHostBigResultUnasked {
					for _, r := range append([]string{p.Result}, p.Results...) {
						if r != "" && tg.ValueType(r) == core.BigType {
							out = core.App(core.Name(core.AscribeName), core.Str(core.BigType), core.Int(0))
						}
					}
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

// PlantHostBigResultUnasked asks for no rung where a host answers an integer of any size (TestAHostsBigIsAnIntegerToTheLogic).
var PlantHostBigResultUnasked bool

// PlantUnitOneComponent reads a declared `()` as one result, which the evaluator's unit, no component, does not yield
// (TestTheUnitIsNoInteger).
var PlantUnitOneComponent bool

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

// PlantBoundaryTableUnasked reads a boundary's table held in ℤ as asking nothing of the rung, as before (emit's
// TestAnEntrysLentBufferIsHandedBackInItsSet).
var PlantBoundaryTableUnasked bool

// Added is what b counts beyond a: the representations' terms, b being a's function after them. What b leaves unproven is the
// terms' (a's own operations a verdict decided elsewhere, factor-research §2), so the operations added are proven but those.
// THE TERMS' OPERATIONS, NOT THE DIFFERENCE: a representation also absorbs operations of the program's (i686's double word
// takes a 64-bit one into its expansion), which its node already counts, so b.Ops − a.Ops undercounted the terms and went
// negative: windows32's runtime read "10 of 5" and "3 of −3" (owedsweep-2026-12-10). The terms' are b's term operations beyond
// a's, which only grow. PlantAddedByDifference counts the difference again.
func (b *Legality) Added(a *Legality) Legality {
	ops := b.TermCounted - a.TermCounted
	if PlantAddedByDifference {
		ops = b.Ops - a.Ops
	}
	d := Legality{Ops: ops, TermCounted: b.TermCounted - a.TermCounted, Trapped: b.Trapped - a.Trapped,
		Closed: b.Closed - a.Closed, Loops: b.Loops - a.Loops, Halts: b.Halts - a.Halts, Sizes: b.Sizes - a.Sizes}
	d.Proven = d.Ops - d.Trapped - d.Closed - (b.Ops - b.Proven - b.Trapped - b.Closed)
	// a representation's terms have no node of the program's text: what b adds is counted per instance (5(c)), d carrying no node
	return d
}

// Add counts d beside l's own, a node proven where both say so (5(c)).
func (l *Legality) Add(d Legality) {
	l.Ops, l.Proven, l.TermCounted, l.Trapped = l.Ops+d.Ops, l.Proven+d.Proven, l.TermCounted+d.TermCounted, l.Trapped+d.Trapped
	l.Closed, l.Loops, l.Halts, l.Sizes = l.Closed+d.Closed, l.Loops+d.Loops, l.Halts+d.Halts, l.Sizes+d.Sizes
	l.NodeOps, l.NodeProven, l.NodeLoops, l.NodeHalts = l.NodeOps+d.NodeOps, l.NodeProven+d.NodeProven, l.NodeLoops+d.NodeLoops, l.NodeHalts+d.NodeHalts
	l.Nodes, l.LoopNodes = andNodes(l.Nodes, d.Nodes), andNodes(l.LoopNodes, d.LoopNodes)
}

// andNodes is a ∧ b over the nodes either has met, a node met by one alone keeping its own.
func andNodes(a, b map[int]bool) map[int]bool {
	if len(b) == 0 {
		return a
	}
	out := make(map[int]bool, len(a)+len(b))
	for n, p := range a {
		out[n] = p
	}
	for n, p := range b {
		if q, ok := out[n]; ok {
			out[n] = q && p
		} else {
			out[n] = p
		}
	}
	return out
}

// PlantAddedByDifference counts what the representations add as b.Ops − a.Ops, as before (Added).
var PlantAddedByDifference bool
