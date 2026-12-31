package eval

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// A DRAFT (ADR 0321) IS THE PROGRAM, WHERE ITS CLAIMS ARE PROVEN: it is compiled as any program is, and is the same code. Where one is not, it is compiled as under -checked, what the first compile found open known to be, and
//
//	a claim left open that a run can decide is run where it stands;
//	one that no run can, of every integer or of a function of the logic, is said, and nothing takes it as known.
//
// So a proof is sought once, and why there is none is not looked for: a program is refused after both. Begun as under -checked, a large program was twice as long in compiling, its definitions compiled at each call, and four of the corpus that were proven
// were refused, whose loops over functions are run while compiling (draft-2026-12-30).
//
// WHAT IS NOT KNOWN IS NOT STATED. A claim proven, or run, is a statement of the IR that what follows reads. One that is neither is none, so no storage and no missing check rests on it. Two things rest on a claim without reading a statement:
// a definition's body and its header's promise, proven once of what its `where` allows, and a theorem's use. So a call whose own `where` was left has its body staged as one never proven, its claims and its promise this call's own, and a theorem that is not
// proven says nothing where it is used.
//
// WHERE ANOTHER RESTS ON IT AND CANNOT BE ASKED AGAIN, IT IS REFUSED AS EVER: a host's `where`, what a message is, what a function given to another is said to answer.

// PlantLeftIsKnown takes a claim a draft left for one that holds, and PlantLeftCallBelieved trusts the body of a call whose `where` was left (TestADraftTakesNothingLeftAsKnown).
var PlantLeftIsKnown, PlantLeftCallBelieved bool

// PlantTheoremLeftIsUsed uses a theorem that is not proven (TestADraftTakesNothingLeftAsKnown).
var PlantTheoremLeftIsUsed bool

// leaves is, of the claim named k, found open and no computation, what a draft runs of it: the conjuncts that are one, `true` where none is. The rest is said, and gone on without. nil where nothing may go without it.
func (e *ev) leaves(k string, p *ir.Prop, args []ir.V, of, said, why string) *ir.Prop {
	d := e.p.Draft
	if d.Runs() && of == core.LoopInvariantDef && e.invAt != nil {
		return e.leavesInvariant(d, *e.invAt, p, why)
	}
	if !d.Runs() || of != core.AssertDef && (of == "" || of != e.leaving) {
		return nil
	}
	run := []*ir.Prop{}
	if p.K == ir.PAnd {
		for _, q := range p.Subs {
			if ir.Unrunnable(q) == "" {
				run = append(run, q)
			}
		}
	}
	if len(run) > 0 {
		why += "; the rest of it is run"
	}
	d.Leave(k, e.placed(said)+": "+why)
	e.left++
	if PlantLeftIsKnown {
		e.emit(ir.Stmt{Op: ir.ORequire, Args: args, Claim: &ir.Claim{P: p, Of: of, Assumed: true}})
	}
	return ir.All(run...)
}

// placed is what a claim says, of the definition whose own it is and at its line, as a refusal names it.
func (e *ev) placed(said string) string {
	at := ""
	if name := core.ShowLifted(e.leaving); e.leaving != "" && !strings.HasPrefix(said, name+" ") {
		at = name
	}
	if e.line > 0 {
		if at != "" {
			at += ", "
		}
		at += fmt.Sprintf("line %d", e.line)
	}
	if at == "" {
		return said
	}
	return at + ": " + said
}

// sureOf is what of a claim is known where a definition is proven of what each of its calls will owe: a call it makes, a `where` there and what is promised back, a loop's invariant in it. A DRAFT MAY LEAVE THAT DEBT UNPAID, so what no run
// can decide is not taken: `twice` promised 2 * sum(t) for 2 * total(t), was proven of total's promise, and total's was left, so twice's was neither proven, run nor named (the book's finding 417). Proven without it, or asked at its calls.
// PlantUnpaidIsKnown.
func (e *ev) sureOf(p *ir.Prop) *ir.Prop {
	if p == nil || !e.p.Draft.Runs() || !e.given_ || e.owesBody || e.believed || PlantUnpaidIsKnown {
		return p
	}
	subs := []*ir.Prop{p}
	if p.K == ir.PAnd {
		subs = p.Subs
	}
	var kept []*ir.Prop
	for _, q := range subs {
		if ir.Unrunnable(q) == "" {
			kept = append(kept, q)
		}
	}
	if len(kept) == len(subs) {
		return p
	}
	return ir.All(kept...)
}

// PlantUnpaidIsKnown takes it all, as before (TestADraftNamesWhatRestsOnWhatItLeft).
var PlantUnpaidIsKnown bool

// invariantAt is a loop's invariant where it is owed, of what values.
type invariantAt struct {
	inv clo
	at  []Val
}

// leavesInvariant is leaves of a loop's invariant. ITS LOOP TOOK IT AS KNOWN at its head, before this was asked, so its parts that no run can decide are the loop's no more, and the program is staged again (Draft.Fresh).
func (e *ev) leavesInvariant(d *core.Draft, w invariantAt, p *ir.Prop, why string) *ir.Prop {
	subs, texts := []*ir.Prop{p}, termConjuncts(w.inv.src)
	parts := e.conjunctsSaid(w.inv, w.at, p, texts, core.ShowTerm)
	if p.K == ir.PAnd {
		subs = p.Subs
	}
	run := []*ir.Prop{}
	for i, q := range subs {
		no := ir.Unrunnable(q)
		if no == "" {
			run = append(run, q)
			continue
		}
		for j, t := range texts { // the one it is of, or each where that is not known
			if s := core.ShowTerm(t); parts == nil || s == parts[i] {
				if parts == nil && j > 0 {
					no = why
				}
				d.Unheld(unheldKey(w.inv.no, s), "a loop's invariant is not proven, and its loop does without it: "+s+": "+no)
			}
		}
	}
	e.left++
	return ir.All(run...)
}

// unheldKey names a part of an invariant, by the invariant's number and what it says.
func unheldKey(no int64, says string) string { return fmt.Sprintf("%d|%s", no, says) }

// stated is an invariant without the parts a draft left, nil where none is left of it. PlantUnheldStated states them still.
func (e *ev) stated(inv *clo) *clo {
	d := e.p.Draft
	if !d.Runs() || inv.src == nil || PlantUnheldStated {
		return inv
	}
	ts, qs := termConjuncts(inv.src), conjuncts(inv.lam.Body)
	var kt []*core.Term
	var kq []Exp
	for i, t := range ts {
		if d.Holds(unheldKey(inv.no, core.ShowTerm(t))) {
			if kt = append(kt, t); len(qs) == len(ts) {
				kq = append(kq, qs[i])
			}
		}
	}
	if len(kt) == len(ts) {
		return inv
	}
	if len(kq) == 0 {
		for _, t := range kt { // its parts are not told apart as they are run, so what is left of it goes with the rest, and is said
			d.Unheld(unheldKey(inv.no, core.ShowTerm(t)), "a loop's invariant is stated by no part of it: "+core.ShowTerm(t))
		}
		return nil
	}
	c := *inv
	c.src, c.lam.Body = kt[0], kq[0]
	for i := 1; i < len(kq); i++ {
		c.src = core.App(core.Name("if"), c.src, kt[i], core.Bool(false))
		c.lam.Body = If{C: c.lam.Body, A: kq[i], B: Lit{T: core.Bool(false)}}
	}
	return &c
}

// PlantUnheldStated has a loop state still what a draft left of its invariant (TestADraftLeavesAnInvariant).
var PlantUnheldStated bool

// leavingAt has what f does say of its own claims, that def is whose they are.
func (e *ev) leavingAt(def string, f func()) {
	was := e.leaving
	e.leaving = def
	defer func() { e.leaving = was }()
	f()
}

// unprovenTheorem is whether a theorem's refusal is one a draft goes on past, and says so: not proven, and not seen to be false.
func (p *Program) unprovenTheorem(name string, why error) bool {
	d := p.Resolved.Draft
	if !d.Runs() {
		return false
	}
	if c := new(ir.ClaimRefused); !errors.As(why, &c) || c.Ran || c.False() {
		return false
	}
	d.Leave(theoremLeft+name, core.ShowName(name)+" is not proven, and nothing that uses it knows what it says")
	if p.led != nil {
		p.led.left[name] = true
	}
	return true
}

// theoremLeft names a theorem among what is left, which no claim's name begins with.
const theoremLeft = "theorem "

// drafted compiles by one in the ways a draft is, or in the one way any other program is.
func drafted(d *core.Draft, checked bool, note func(string), one func(checked bool, note func(string), open map[string]bool) error) error {
	if d == nil {
		return ran(checked, map[string]bool{}, note, func(open map[string]bool) error { return one(checked, note, open) })
	}
	open := map[string]bool{}
	var said []string
	noted := func(s string) { said = append(said, s) }
	tell := func(more ...string) {
		for _, s := range append(said, more...) {
			if note != nil {
				note(s)
			}
		}
	}
	if d.Way = core.DraftAsIs; !PlantDraftBegunChecked {
		err := one(false, noted, map[string]bool{})
		if err == nil {
			tell("a draft: every claim is proven")
			return nil
		}
		var o *ir.OpenClaims
		if errors.As(err, &o) && !PlantDraftSeeksTwice {
			for _, k := range o.Keys {
				open[k] = true
			}
		}
	}
	d.Way = core.DraftRun
	err := ran(true, open, nil, func(open map[string]bool) error {
		for {
			d.Again()
			said = nil
			err := one(true, noted, open)
			if d.Fresh() && !isFalse(err) { // a loop took as known what was left after: staged again without it
				continue
			}
			return err
		}
	})
	if err == nil {
		ls := d.Left()
		owes := []string{fmt.Sprintf("a draft: %d claim(s) are run where they stand, %d are not checked", d.RunHere(), len(ls))}
		for _, l := range ls {
			owes = append(owes, "  not checked: "+l)
		}
		tell(owes...)
		return nil
	}
	// A DRAFT TAKES EVERY PROGRAM THAT IS TAKEN WITHOUT IT. Its first way ends at the first claim not proven, and on Windows a program has another way to be compiled, its blocks no functions of their own, where the claim may be: so before a draft
	// is refused the program is compiled as it is, by every way (examples/net/pages.oro, refused as a draft of a claim that no run decides). PlantDraftRefusedEarly.
	if d.Cut && !isFalse(err) && !PlantDraftRefusedEarly {
		d.Way, said = core.DraftWhole, nil
		if ran(false, map[string]bool{}, noted, func(open map[string]bool) error { return one(false, noted, open) }) == nil {
			tell("a draft: every claim is proven")
			return nil
		}
	}
	return err
}

// PlantDraftRefusedEarly refuses it there, as before (TestADraftTakesWhatIsTakenWithoutIt).
var PlantDraftRefusedEarly bool

// isFalse is whether a refusal is of a claim seen to be false.
func isFalse(err error) bool {
	c := new(ir.ClaimRefused)
	return errors.As(err, &c) && c.False()
}

// PlantDraftSeeksTwice has the second way seek again what the first did not prove (TestADraftSeeksOnce).
var PlantDraftSeeksTwice bool

// PlantDraftBegunChecked begins a draft as under -checked (TestADraftIsTheProgramWhereItIsProven).
var PlantDraftBegunChecked bool
