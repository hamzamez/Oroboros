package eval

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/ir/java"
	"github.com/hamzamez/oroboros/ir/js"
	"github.com/hamzamez/oroboros/ir/llvm"
)

// Unit is an entry point compiled.
type Unit struct {
	Name string
	Func *ir.Func
	Code string
	// Local is the export's own name, a triple's runtime entry's symbol (ADR 0123)
	Local string
	// def is the definition it is of, and entry says one of the program's entry points is, where another is what a process does
	def   string
	entry bool
	body  bool // a definition's body, called by its name (bodies.go), def that name: a process of the same definition is another function
	// Leg is what the decision proved of the entry, every instance counted (`oro check` reads it)
	Leg     *ir.Legality
	Started []Unit // the processes made into this entry's one function, each as it was decided
}

// outlineAt is the size below which a block is spliced back: every block where the printer is not LLVM's, for now.
func (p *Program) outlineAt(backend string) int {
	if !p.blocks {
		return 0
	}
	if backend != "llvm" {
		return 1 << 30
	}
	return OutlineAt
}

// OutlineAt is the LLVM printer's size below which a block is spliced back; a test sets 1 to keep every block a function, as the
// old compiler's ir.KeepThreshold kept every definition (reducerdel-2026-12-06 §4b).
var OutlineAt = 8

// Compile takes every entry point of a program through staging, the decision, the representations and the target's printer.
func Compile(tg *emit.Target, r *core.Resolved, prefix string, checked bool, note func(string)) (us []Unit, err error) {
	// A REFUSAL AND A NOTE NAME THE PROGRAM'S FUNCTIONS, by the names it gives them: an entry point's unit is named
	// prefix-local for the printer's namespace, and that name had reached what a reader is told, `gen-main` from build and
	// `intervals-main` from check, each command trimming its own prefix or not (assessment-2026-12-21 §5). The map from the
	// program's names to the printer's is injective, so its inverse is taken here, once. PlantPrinterNamesSaid.
	said := programNames(prefix, r)
	if note != nil {
		inner := note
		note = func(n string) { inner(said(n)) }
	}
	defer func() {
		if err != nil {
			if t := said(err.Error()); t != err.Error() {
				err = &namedError{err, t}
			}
		}
	}()
	err = drafted(r.Draft, checked, note, func(checked bool, note func(string), run map[string]bool) error {
		return attempts(tg, r.Draft, checked, note, run, func(how attempt, note func(string)) error {
			vs, err := compile(tg, r, prefix, checked, note, how, run, nil)
			if err == nil {
				us = vs
			}
			return err
		})
	})
	return us, err
}

// attempt is how a program is compiled, of the ways there are: none changes what it means, and one is tried where another refuses. general has a block's integer arguments be values, and alone asks of every definition whether it stands by itself (shared.go).
// probe has an entry of closeFrom statements or more left for the closed one.
type attempt struct{ general, alone, closed, probe bool }

// closesOn says a program's definitions may be compiled once on tg: not on the plain JVM, kept until Android's is run, where a table is a byte[] to its maker and a long[] to the body it is given to.
func closesOn(tg *emit.Target) bool {
	b, err := tg.ResolveBackend()
	return err == nil && b != "java"
}

// attempts compiles a program by try, the ways in their order.
//
// A LARGE PROGRAM HAS EACH DEFINITION'S BODY ONCE (closedly) and a small one all of them at their calls, where what a call gives is known: which is said by the entry staged, so a small program is asked nothing it was not before.
func attempts(tg *emit.Target, d *core.Draft, checked bool, note func(string), open map[string]bool, try func(how attempt, note func(string)) error) error {
	first := attempt{general: true}
	closes := !checked && len(open) == 0 && CloseFrom > 0 && closesOn(tg)
	if closes && CloseFrom == 1 {
		if stands, judged := closedly(tg, note, try); stands || judged != nil {
			return judged
		}
		closes = false
	}
	var err error
	if first.probe = closes; closes {
		var said []string
		if err = try(first, func(s string) { said = append(said, s) }); errors.Is(err, errLarge) {
			first.probe = false
			if stands, judged := closedly(tg, note, try); stands || judged != nil {
				return judged
			}
			err = try(first, note)
		} else if note != nil {
			for _, s := range said {
				note(s)
			}
		}
	} else {
		err = try(first, note)
	}
	var o *ir.OpenClaims
	if d.Begins() && (errors.As(err, &o) || errors.As(err, new(*ir.ClaimRefused)) || errors.As(err, new(*ir.NotFollows))) {
		d.Cut = byBlocks(tg) && !PlantGeneralVerdict || !PlantOnceCalledUnasked && errors.As(err, new(*ir.ClaimRefused))
		// what is not proven is run in a draft's way after this one, and is not sought in each of these (eval/draft.go)
		return err
	}
	if err != nil && byBlocks(tg) && !PlantGeneralVerdict && !errors.As(err, &o) && !errors.As(err, new(lostClaims)) { // the size dial never changes a verdict (general)
		ir.ForgetBlocked(tg)
		err = try(attempt{}, note)
	}
	if mayStandAlone(err) {
		ir.ForgetBlocked(tg)
		if try(attempt{alone: true}, note) == nil { // refused again, the first refusal is the program's
			err = nil
		}
	}
	if err != nil && byBlocks(tg) {
		ir.ForgetBlocked(tg)
	}
	return err
}

// A LOADING REFUSAL IS THE FILE'S: what the program's environment and the checks before staging refuse (a name no module
// binds, an address, a spread) is said with the file the program is, as the old route's loading said it; a refusal staging
// finds says the definition it is in. cmd/gen and cmd/build put the file before a FileError. PlantLoadingUnfiled.
// namedError is a refusal as the program's names say it, the error it was kept beneath (a FileError, an OpenClaims).
type namedError struct {
	err  error
	text string
}

func (e *namedError) Error() string { return e.text }
func (e *namedError) Unwrap() error { return e.err }

// programNames gives a text with each entry point's printer name, prefix-local, said as the program's, local; a longer
// name first, so that main2's is not taken for main's and a 2.
func programNames(prefix string, r *core.Resolved) func(string) string {
	var olds []string
	names := append([]string{}, r.Exports...)
	if !PlantExportsNamesAlone { // a process's function and one the program keeps are units of their own too: `intervals-worker` (the book's finding 362)
		for q := range r.Defs {
			names = append(names, q)
		}
	}
	for _, q := range names {
		olds = append(olds, prefix+"-"+strings.TrimSuffix(q[strings.LastIndex(q, ".")+1:], core.OwnSuffix))
	}
	sort.Slice(olds, func(i, j int) bool {
		return len(olds[i]) > len(olds[j]) || len(olds[i]) == len(olds[j]) && olds[i] < olds[j]
	})
	return func(t string) string {
		if PlantPrinterNamesSaid {
			return t
		}
		for _, o := range olds {
			l := o[len(prefix)+1:]
			// and said twice in a row, once: `third: third:` said nothing more
			t = strings.ReplaceAll(strings.ReplaceAll(t, o, l), l+": "+l+": ", l+": ")
		}
		return t
	}
}

// PlantExportsNamesAlone gives back the entry points' names alone, as before (TestABoundOfManyDigits).
var PlantExportsNamesAlone bool

// PlantPrinterNamesSaid leaves a refusal and a note with the printer's names, gen-main, as before (TestARefusalNamesTheProgramsFunction).
var PlantPrinterNamesSaid bool

type FileError struct{ Err error }

func (e *FileError) Error() string { return e.Err.Error() }
func (e *FileError) Unwrap() error { return e.Err }

func loading(err error) error {
	if err == nil || PlantLoadingUnfiled {
		return err
	}
	return &FileError{err}
}

// PlantLoadingUnfiled says a loading refusal without its file (TestALoadingRefusalSaysTheFile).
var PlantLoadingUnfiled bool

// PlantUncanonical prints an entry as the outlining left its numbers: the check's ir step then finds its file no print of its
// text (step 5(d)'s item 1).
var PlantUncanonical bool

// PlantGeneralVerdict lets the size dial refuse a program that its specialized code would compile.
var PlantGeneralVerdict bool

func compile(tg *emit.Target, r *core.Resolved, prefix string, checked bool, note func(string), how attempt, run map[string]bool, all *refusals) ([]Unit, error) {
	backend, err := tg.ResolveBackend()
	if err != nil {
		return nil, err
	}
	env, err := tg.EnvResolved(r)
	if err != nil {
		return nil, loading(err)
	}
	if all != nil {
		env.Every = all.unbound(env)
	}
	if err := env.CheckProgram(r.Terms); err != nil {
		return nil, loading(err)
	}
	if err := r.CheckProcesses(); err != nil {
		return nil, loading(err)
	}
	if all != nil && len(all.absent) > 0 { // a program of another target's: the rest of it rests on what this one lacks
		return nil, nil
	}
	if err := r.CheckAddresses(tg); err != nil {
		return nil, loading(err)
	}
	if err := r.CheckSpread(); err != nil {
		return nil, loading(err)
	}
	p := New(tg, r)
	p.checked, p.run, p.unstaged = checked, run, map[string]bool{}
	if all == nil && !how.closed {
		p.led = newLedger(p)
	}
	p.env, p.all, p.prefix = env, all, prefix
	p.general, p.alone, p.probe = p.general && how.general, how.alone, how.probe
	p.untold = p.untoldWith(how.general, checked) && all == nil || how.closed // a refusal of it is said by the attempt after
	var sigs []*core.Sig
	for _, s := range r.Sigs {
		sigs = append(sigs, s)
	}
	var out []Unit
	p.keeping(sigs, note)
	if err := p.Claims(); err != nil {
		return nil, err
	}
	// LEGALITY PER INSTANCE, REPRESENTATION PER SHAPE (factor.go): every entry's legality decided inlined, then the definitions
	// its calls make one shape kept as functions at their hulls
	var legA map[string]*ir.Legality
	if Factor && p.blocks && backend == "llvm" && !p.normal && all == nil && !how.closed {
		var es [][2]string
		for _, q := range r.Exports {
			es = append(es, [2]string{q, prefix + "-" + strings.TrimSuffix(q[strings.LastIndex(q, ".")+1:], core.OwnSuffix)})
		}
		if legA, err = p.factor(es, sigs, checked); err != nil {
			return nil, err
		}
	}
	// each entry's refusal is its own: where every one is asked for, the next is asked too
	one := func(q string) error {
		local := strings.TrimSuffix(q[strings.LastIndex(q, ".")+1:], core.OwnSuffix)
		u := Unit{Name: prefix + "-" + local, Local: local, def: q, entry: slices.Contains(r.Exports, q)}
		// an entry point's header is refused at the line it is written on
		at := u.Name
		if d := r.Defs[q]; d != nil && d.Line > 0 && !PlantHeaderLineUnsaid {
			at += ", " + core.Where(d.Line, q)
		}
		if d := r.Defs[q]; r.Sigs[q] == nil && d != nil && d.Kind == core.KFn && len(d.Params) > 0 && !core.IsTupleBinder(d.Params[0]) {
			return fmt.Errorf("%s: its parameter %s states no set: a compiled entry point is called from outside the program, which cannot see what is asked of it (ADR 0206)", at, core.ShowName(d.Params[0]))
		}
		if s := r.Sigs[q]; s != nil {
			for _, x := range s.Params {
				if x.Unstated && len(p.familyAt(q)) > 0 {
					return fmt.Errorf("%s: its parameter %s is a set, which no caller outside the program can give (docs/setparam-research.md)", at, core.ShowName(s.Params[p.familyAt(q)[0]].Name))
				}
				if x.Type == "" || x.Unstated || x.Type == "any" && PlantAnyIsUnstated {
					return fmt.Errorf("%s: its parameter %s states no set: a compiled entry point is called from outside the program, which cannot see what is asked of it (ADR 0206)", at, core.ShowName(x.Name))
				}
			}
		}
		if _, err := ir.EntryHeader(tg, at, r.Sigs[q]); err != nil {
			return err
		}
		if stageOnly() {
			if !p.unstaged[q] {
				_, _, _ = p.Entry(q, u.Name) // its IR_A written, or, refused, no file
			}
			return nil
		}
		finishAs := func(f *ir.Func, leg *ir.Legality, note func(string), body bool) error {
			// EACH ENTRY DECIDED, its representations chosen and not yet final, a file of its own (ir's tests, ADR 0038)
			if d := os.Getenv("ORO_IRC_DIR"); d != "" {
				os.WriteFile(filepath.Join(d, f.Name+".ir"), []byte(ir.Print(&ir.Program{Target: tg.Name, Stage: ir.StageA,
					Funcs: []*ir.Func{f}})), 0o644)
			}
			// An entry point's caller is outside, and could give an address of anything; a body's are the program's own calls, each giving what its own code was given (closedwin-2026-12-27)
			if !body || PlantBodysAddressRefused {
				if err := ir.AddressInferred(tg, u.Name, r.Sigs[q], f); err != nil {
					return err
				}
			}
			if err := leg.RefusalUnder(u.Name, tg, checked); err != nil {
				return err
			}
			if err := leg.SizeRefusal(u.Name, tg); err != nil {
				return err
			}
			// A STORAGE TERM'S FUNCTION (ir's storage callees, storagecall-2026-12-07) is counted once a program, at the first
			// entry that calls it, as a kept definition is
			for _, c := range ir.Callees(tg, f) {
				if l, ok := ir.StorageLegality(tg, c.Name); ok && !p.counted[c.Name] {
					leg.Add(l)
					if p.counted == nil {
						p.counted = map[string]bool{}
					}
					p.counted[c.Name] = true
				}
			}
			ir.SelectShifts(tg, f)
			if p.blocks {
				if err := ir.Final(tg, f); err != nil {
					return err
				}
			}
			// A LOOP STAGING RAN is counted proven to end, its run the proof (ADR 0217 item 5)
			for n := range p.ran[f.Name] {
				leg.Ran(n)
			}
			// THE COUNT IS THE PROGRAM'S (5(c)): each entry's legality kept, and said once every entry is decided, each node of
			// the program's text counted at the first entry that has it, proven iff every instance in every entry is
			if note != nil && (leg.Ops > 0 || leg.Loops > 0) {
				p.counts = append(p.counts, entryCount{u.Name, *leg})
			}
			return nil
		}
		finish := func(f *ir.Func, leg *ir.Legality, note func(string)) error { return finishAs(f, leg, note, false) }
		if how.closed {
			p.closing = &closing{of: map[string]*body{}, first: map[string]string{}, fails: map[string]int{}, sigs: sigs, finish: func(b *body) error { return finishAs(b.f, b.leg, nil, true) }}
			defer func() { p.closing = nil }()
		}
		f, leg, _, err := p.completed(q, u.Name, sigs, checked, note, legA[q], finish)
		if err != nil {
			if p.untold {
				return err
			}
			return runAtFalse(tg, r, q, u.Name, err)
		}
		u.Func, u.Leg = f, leg
		out = append(out, u)
		if p.closing != nil {
			Bodies.Entries.Inc()
			p.closing.tellNotes(u.Name, note)
			for _, b := range p.closing.order {
				if n := len(p.counts); note != nil && n > 0 && p.counts[n-1].name == u.Name {
					p.counts[n-1].leg.Add(*b.leg)
				} else if note != nil && (b.leg.Ops > 0 || b.leg.Loops > 0) {
					p.counts = append(p.counts, entryCount{u.Name, *b.leg})
				}
				out = append(out, Unit{Name: b.name, Local: b.name, def: b.name, body: true, Func: b.f, Leg: b.leg})
			}
		}
		return nil
	}
	for _, q := range r.Exports {
		if err := one(q); err != nil && !all.takes(err) {
			return nil, err
		}
	}
	// WHAT IS STARTED is a function of the program beside its entries, and may start others (process.go)
	for i := 0; i < len(p.started); i++ {
		if q := p.started[i]; !slices.Contains(r.Exports, q) {
			if err := one(q); err != nil && !all.takes(err) {
				return nil, err
			}
		}
	}
	// AND WHAT MAKES AN OBJECT WHILE THE PROGRAM RUNS (maker.go)
	for i := 0; i < len(p.makers); i++ {
		if q := p.makers[i]; !slices.Contains(r.Exports, q) && !slices.Contains(p.started, q) {
			if err := one(q); err != nil && !all.takes(err) {
				return nil, err
			}
		}
	}
	if all != nil {
		return nil, nil
	}
	if !PlantProcessesPrinted && slices.ContainsFunc(out, func(u Unit) bool { return ir.HasProcesses(u.Func) }) {
		if out, err = scheduled(tg, prefix, out); err != nil {
			return nil, err
		}
	}
	// the blocks of every entry point are calls, then each is printed
	if p.blocks {
		if _, err := ir.Outline(tg, p.outlineAt(backend)); err != nil {
			return nil, err
		}
	}
	for i := range out {
		f := out[i].Func
		// THE FILE IS ITS TEXT'S PRINT (ADR 0038): numbered as the text is, in definition order, once the outlining has made its
		// calls, so printing the text read back writes this file (the old path's lowering ends so)
		if !PlantUncanonical {
			ir.Canonicalize(f)
		}
		switch backend {
		case "go":
			out[i].Code, err = golang.FromFunc(tg, f)
		case "js":
			out[i].Code, err = js.FromFunc(tg, f)
		case "java":
			out[i].Code, err = java.FromFunc(tg, f)
		case "llvm":
			out[i].Code, err = llvm.FromFunc(tg, f)
		case emit.OwnPrinter: // its text is the printer's, of the whole program (cmd/build/printer.go)
			err = ir.ToP(tg, f)
		default:
			return nil, fmt.Errorf("no code generator for backend %q", backend)
		}
		if err != nil {
			return nil, err
		}
	}
	if err := p.Kinds(); err != nil {
		return nil, err
	}
	if err := p.led.balance(); err != nil {
		return nil, err
	}
	p.noteCounts(note) // of a program that is accepted: a refused one was told its operations are bounded, and then that it is refused
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// PlantAnyIsUnstated reads a stated `Any` as no set, as before (TestAnEntryPointsAnyIsAStatedSet).
var PlantAnyIsUnstated bool

// factor decides each entry's legality with its definitions inlined, and keeps as functions the definitions its calls make one
// shape (factor.go). It answers each entry's legality, or nil where an entry's is not decided so, the program then compiled as
// before, whose own answer is the verdict.
func (p *Program) factor(entries [][2]string, sigs []*core.Sig, checked bool) (map[string]*ir.Legality, error) {
	legs := map[string]*ir.Legality{}
	callsOf := map[string][]ir.BlockCall{}
	in, out := map[int]bool{}, map[int]bool{}
	p.folded, p.said = map[int]bool{}, ir.Said{}
	p.counters = map[string][2]int{}
	p.record = true
	for _, qn := range entries {
		q := qn[0]
		p.counters[q] = [2]int{p.slots, p.cbs}
		f, sig, err := p.Entry(q, qn[1])
		if err != nil {
			if p.record = false; errors.Is(err, errLarge) {
				return nil, err
			}
			return nil, nil
		}
		// ITS CALLS' FACTS, read off a copy whose marks carry them (entry's); the entry itself decided as it is compiled
		marked := p.marked
		if marked == nil {
			p.record = false
			return nil, nil
		}
		if err := ir.CallFacts(p.Target, marked, checked); err != nil {
			p.record = false
			return nil, nil
		}
		f.HeadsOf(marked)
		// ITS LEGALITY, KEPT TO BE CONTINUED where nothing is factored: what it notes said then, in its place
		var notes []ir.Note
		l, err := ir.LegalOf(p.Target, f, sig, sigs, checked, func(n ir.Note) { notes = append(notes, n) })
		if p.phaseA == nil {
			p.phaseA = map[string]*legalized{}
		}
		p.phaseA[q] = &legalized{l, notes, err}
		if err != nil {
			p.record = false
			return nil, nil
		}
		leg := l.Leg()
		err = leg.RefusalUnder(qn[1], p.Target, checked)
		// AN OPERATION IN U OR E IS DECIDED WITH ITS WORD, selected after legality (ADR 0033, 0103): counted proven here, it is
		// proven in the second staging or that staging falls back, and the program is compiled as before, which decides it
		if err != nil && !checked && len(leg.Unproven) > 0 && leg.Unheld == 0 && leg.Trapped == 0 && leg.Closed == 0 && len(leg.SizeUnproven) == 0 {
			l := *leg
			l.Proven += len(l.Unproven)
			l.Unproven, l.InU = nil, false
			// AND ITS NODES SAY SO: a node is proven iff every instance is (5(c)), and every instance is counted proven now.
			// Left as decided, the instances read proven and the nodes not, and the entry this definition is first counted
			// at read more proven than counted: windows32's runtime, "15 of 10" (owedsweep-2026-12-10). PlantNodesUnraised.
			if l.Proven >= l.Ops && !PlantNodesUnraised {
				nodes := make(map[int]bool, len(l.Nodes))
				for n := range l.Nodes {
					nodes[n] = true
				}
				l.Nodes, l.NodeProven = nodes, l.NodeOps
			}
			leg, err = &l, nil
		}
		// UNDER -checked A TRAP IS A SITE'S, which the second staging could not find again: such a program is compiled as before
		if err == nil && (leg.Trapped > 0 || leg.Closed > 0) {
			err = fmt.Errorf("%d operation(s) trapped", leg.Trapped+leg.Closed)
		}
		// AND A CLAIM'S CHECK IS A SITE'S (runclaim.go): the second staging takes every claim for decided, so one that is run was run the first time alone, and
		// windows read past a table where Go stopped (openclaim-2026-12-12). PlantCheckStagedOver.
		if err == nil && len(p.run) > 0 && !PlantCheckStagedOver {
			err = fmt.Errorf("%d claim(s) run", len(p.run))
		}
		if err != nil {
			trace("factor: %s's legality: %v", q, err)
			p.record = false
			return nil, nil
		}
		legs[q] = leg
		callsOf[q] = ir.BlockCalls(p.Target, marked)
		ir.OpNodes(p.Target, marked, in, out)
		p.said.Read(p.Target, l.Func())
	}
	p.record = false
	p.proven = map[int]bool{}
	for n := range in {
		if !out[n] && !p.folded[n] {
			p.proven[n] = true
		}
	}
	if os.Getenv("ORO_FACTOR_NOKEEP") != "" { // the first staging continued alone, for a comparison
		return nil, nil
	}
	// A SHAPE IS ONE ENTRY'S (ADR 0214): an entry is a host's function of its own, specialized to its own calls, and a definition
	// called once in each of two shares nothing within either (examples/json/tree.oro's `walk`, 1.5–3.5% slower kept across its
	// two entries). PlantShapeAcrossEntries takes the calls of every entry together.
	p.keptBy = map[string]map[string]keptDef{}
	if PlantShapeAcrossEntries {
		var all []ir.BlockCall
		for _, qn := range entries {
			all = append(all, callsOf[qn[0]]...)
		}
		for _, qn := range entries {
			callsOf[qn[0]] = all
		}
	}
	any := false
	for _, qn := range entries {
		q, calls := qn[0], callsOf[qn[0]]
		for _, c := range calls {
			trace("factor: %s: call %s in %q at node %d kinds %q %v res %q %v", q, c.Def, c.In, c.Node, c.Kinds, c.Args, c.ResKinds, c.Res)
		}
		if err := p.keepDefs(hulls(p.Target, calls), calleesFirst(calls), sigs, OutlineAt); err != nil {
			p.forgetKept()
			return nil, err // PlantShapeNetOff's: a kept definition's refusal taken for the program's
		}
		p.keptBy[q] = p.kept
		any = any || len(p.kept) > 0
		if PlantShapeAcrossEntries {
			for _, rest := range entries {
				p.keptBy[rest[0]] = p.kept
			}
			break
		}
	}
	p.kept = nil
	if !any {
		return nil, nil
	}
	return legs, nil
}

// PlantShapeAcrossEntries keeps a definition by the calls of every entry together, as the first build did: tree's `walk`, one
// call in each of its two entries, is then one function, and the measured entry 1.5–3.5% slower (TestAShapeIsOneEntrys).
var PlantShapeAcrossEntries bool

// completed is an entry staged and taken through the decision and the representations, then finish's checks and IR_P. Where
// definitions are kept (factor.go), it is staged calling them, and its legality is the one decided with them inlined (legA): a
// failure there of any kind, finish's included, compiles it as before, with every definition inlined, what it noted unsaid.
// staging says an error is the staging's.
func (p *Program) completed(q, name string, sigs []*core.Sig, checked bool, note func(string), legA *ir.Legality,
	finish func(*ir.Func, *ir.Legality, func(string)) error) (*ir.Func, *ir.Legality, bool, error) {
	say := func(f *ir.Func, note func(string)) func(ir.Note) {
		return func(n ir.Note) {
			if p.closing != nil && p.closing.notes.hold(n) {
				return
			}
			if s := n.Say(f.Name); note != nil && s != "" {
				note(s)
			}
		}
	}
	pa := p.phaseA[q]
	delete(p.phaseA, q)
	p.kept = p.keptBy[q]
	defer func() { p.kept = nil }()
	if legA != nil && len(p.kept) > 0 {
		var said []string
		held := func(s string) { said = append(said, s) }
		p.factored = true
		c := p.counters[q]
		p.slots, p.cbs = c[0], c[1]
		f, sig, err := p.Entry(q, name)
		p.factored = false
		if err == nil {
			ir.HoldNodes(f, p.proven)
			ir.SayAgain(p.Target, f, p.said, p.folded)
		}
		var g *ir.Func
		var leg, first *ir.Legality
		if err == nil {
			// NOR A WIDER CLASS: a value held above the words where the program decided inlined held none (factor-research §2)
			g, first, leg, err = ir.CompleteGuarded(p.Target, f, sig, sigs, checked, say(f, held), func(first *ir.Legality) error {
				if first.Exact && !legA.Exact && !ir.PlantShapeOneClassOff {
					return fmt.Errorf("%s: holds an operation in ℤ that the program decided inlined does not", name)
				}
				return nil
			})
		}
		// ITS OWN DECISION DECIDES NO VERDICT, and a refusal there is no proof's but the hull's: the program is compiled as before
		if err == nil {
			err = leg.RefusalUnder(name, p.Target, checked)
			if err != nil {
				for _, u := range ir.UnprovenOps(p.Target, g) {
					trace("  unproven %s", u)
				}
			}
		}

		if err == nil {
			// THE COUNT: legality as decided inlined, each instance's (legA), and what the representations' terms add, once a
			// function: the entry's, and each kept definition's at the first entry that calls it
			out := *legA
			out.Add(leg.Added(first))
			var defs []string
			for _, c := range ir.Callees(p.Target, g) {
				for def, k := range p.kept {
					if k.name == c.Name && !p.counted[k.name] {
						defs = append(defs, def)
					}
				}
			}
			sort.Strings(defs)
			for _, def := range defs {
				out.Add(p.kept[def].added)
				said = append(said, p.kept[def].said...)
			}
			if err = finish(g, &out, held); err == nil {
				for _, def := range defs {
					if p.counted == nil {
						p.counted = map[string]bool{}
					}
					p.counted[p.kept[def].name] = true
				}
				for _, s := range said {
					if note != nil {
						note(s)
					}
				}
				Factored.Entries.Inc()
				trace("factor %s: kept %d; legality inlined %d/%d %d/%d, counted %d/%d %d/%d", name, len(p.kept),
					legA.Proven, legA.Ops, legA.Halts, legA.Loops, out.Proven, out.Ops, out.Halts, out.Loops)
				return g, &out, false, nil
			}
		}
		if PlantShapeNetOff || errors.As(err, new(*ir.Judged)) && !PlantJudgeOpens {
			return nil, nil, false, err
		}
		trace("factor %s: falls back: %v", name, err)
		Factored.FellBack.Inc()
		p.kept = nil
		c = p.counters[q]
		p.slots, p.cbs = c[0], c[1]
	}
	// WHERE NOTHING IS FACTORED, THE FIRST STAGING CONTINUED: its legality decided already, its representations chosen now, as
	// Complete would have; where they fail, it is staged again, whose answer is the verdict
	// AND A REFUSAL THERE IS THE PROGRAM'S: the same function is not decided again, which cost a refusal twice what it is (the raylib session's wall 8). PlantRefusedAgain.
	if pa != nil && pa.err != nil && !PlantRefusedAgain {
		for _, n := range pa.notes {
			if s := n.Say(name); note != nil && s != "" {
				note(s)
			}
		}
		return nil, nil, false, pa.err
	}
	if pa != nil && pa.err == nil {
		f := pa.l.Func()
		var said []string
		held := func(s string) { said = append(said, s) }
		for _, n := range pa.notes {
			say(f, held)(n)
		}
		g, leg, err := pa.l.Represent(p.Target, say(f, held))
		if err == nil {
			if err = finish(g, leg, held); err == nil {
				for _, s := range said {
					if note != nil {
						note(s)
					}
				}
				return g, leg, false, nil
			}
		}
		trace("factor %s: the first staging continued fails: %v", name, err)
	}
	// STAGED AGAIN, NAMED AS FIRST: its places and callbacks are numbered from where its first staging began, a refusal saying
	// the names the program alone would give them
	if c, ok := p.counters[q]; ok {
		p.slots, p.cbs = c[0], c[1]
	}
	f, sig, err := p.Entry(q, name)
	if err != nil {
		return nil, nil, true, err
	}
	for {
		g, leg, err := ir.Complete(p.Target, f, sig, sigs, checked, say(f, note))
		if err == nil {
			err = leg.Of(finish(g, leg, note))
		}
		if p.closing != nil && err == nil && leg.Exact && !PlantClosedExact {
			if h, no := p.again(errExact, f); no == nil {
				f = h
				continue
			}
		}
		if err == nil || p.closing == nil {
			return g, leg, false, err
		}
		if f, err = p.again(err, f); err != nil {
			return nil, nil, false, err
		}
	}
}

// untoldWith is whether a refusal of this compile is told to nobody: with the size dial set, one is compiled again without it, and that one's is the program's. So why it is one is not looked for. PlantUntoldExplained.
func (p *Program) untoldWith(general, checked bool) bool {
	return (general && !checked && byBlocks(p.Target) && !PlantGeneralVerdict || p.Resolved.Draft.Begins()) && !PlantUntoldExplained
}

// PlantUntoldExplained looks for the reasons of a refusal nobody is told, as before (TestARefusalIsDecidedOnce).
var PlantUntoldExplained bool

// PlantRefusedAgain decides an entry again whose first staging was refused, as before (TestARefusalIsDecidedOnce).
var PlantRefusedAgain bool

// legalized is an entry's first staging, its legality decided or refused, and what that noted.
type legalized struct {
	l     *ir.Legalized
	notes []ir.Note
	err   error
}

// entryCount is an entry's legality, kept until every entry is decided.
type entryCount struct {
	name string
	leg  ir.Legality
}

// noteCounts says each entry's count, the program's text counted once (5(c)): a node of an operation or a loop at the first
// entry that has it, proven iff every instance of it in every entry was, the rest per instance as decided.
func (p *Program) noteCounts(note func(string)) {
	if note == nil {
		return
	}
	all, allLoops := map[int]bool{}, map[int]bool{}
	for _, c := range p.counts {
		all, allLoops = andInto(all, c.leg.Nodes), andInto(allLoops, c.leg.LoopNodes)
	}
	seen, seenLoops := map[int]bool{}, map[int]bool{}
	for _, c := range p.counts {
		l := c.leg
		mine, mineLoops := map[int]bool{}, map[int]bool{}
		for n := range l.Nodes {
			if !seen[n] {
				seen[n], mine[n] = true, all[n]
			}
		}
		for n := range l.LoopNodes {
			if !seenLoops[n] {
				seenLoops[n], mineLoops[n] = true, allLoops[n]
			}
		}
		l.Nodes, l.LoopNodes = mine, mineLoops
		proven, ops, halts, loops := l.Counted()
		note(fmt.Sprintf("%s: %d of %d integer operations bounded; %d of %d loop(s) proven terminating", c.name, proven, ops, halts, loops))
	}
	p.counts = nil
}

// andInto is a ∧ b over the nodes either has met.
func andInto(a, b map[int]bool) map[int]bool {
	for n, v := range b {
		if w, ok := a[n]; ok {
			a[n] = w && v
		} else {
			a[n] = v
		}
	}
	return a
}

// PlantNodesUnraised leaves a kept definition's nodes as decided where its unproven instances are counted proven (compile.go).
var PlantNodesUnraised bool
