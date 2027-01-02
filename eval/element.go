package eval

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// A CLAIM THAT CALLS A FUNCTION IS PROVEN AT ITS ELEMENTS (ADR 0231). ∀ x ∈ S : φ(x) is φ at an element of S nothing more is known of, and where φ calls
// a definition with a loop the logic has no term for it: it has what the definition says of itself, its `ensure`. So the claim is proven as a program is:
// in a region of the proof's own, x a parameter in S, each call in φ is run as code, its claims owed and gained as anywhere, and φ is asked of the
// values. Nothing reads the region, and it is erased with the claims (ir.ProofRegion): it is never run.
//
// A TABLE HANDED TO A CLAIMED DEFINITION THERE IS A TABLE OF ITS OWN, whatever rule made it, one for one rule: what the definition says holds of every
// table, and said of a rule's formula it would be of the formula's parts, w(u)(i) the text at u's start and i.

// byElements proves c at as, so, false where its parts are no formula even then: why says which.
func (e *ev) byElements(x Exp, en *env, claim func(p *ir.Prop, args []ir.V)) (why string) {
	if PlantClaimCallsUnrun || e.logic != nil || e.takes() || e.prog.normal || e.cur.closed {
		return loopInFormula
	}
	was, by, held := e.byCode, e.byPromise, e.during
	e.byCode, e.byPromise = &coded{}, false
	defer func() { e.byCode, e.byPromise = was, by }()
	defer func() {
		if r := recover(); r != nil {
			u, ok := r.(undecided)
			if !ok {
				panic(r)
			}
			e.back(held)
			why = u.what
		}
	}()
	e.inProof(nil, func() { e.atElement(x, en, claim) })
	return ""
}

// takes is whether a claim met here is taken and not owed: a definition's body at unknowns, whose claims are its calls', and
// the body of a definition proven whole; and what may rest on something refused before it (others.go).
func (e *ev) takes() bool {
	return e.given_ && !e.owesBody || e.believed || e.all != nil && e.all.rests && !PlantClaimPastARefusal
}

// A DEFINITION THAT TAKES A FUNCTION IS PROVEN WHOLE (ADR 0231; Hoare's rule of a procedure, of one with a procedure for its argument): its body's
// claims, its loops' invariants, its assertions, its indices and stores, once at unknowns of its sets with its function a symbol of which its header
// says what is known. A call then owes the header, and the claims of the function it gives, and the body's are true there: they were proven of
// every function the header admits. Owed again at the call they would be of the λ's own body, which a formula may not hold (a loop).
func (p *Program) whole(name string) bool {
	if PlantBodyProvenEachCall || p.claim(name) != proven {
		return false
	}
	return p.wholes[name]
}

// PlantProofInTheProgram has a definition's proof mark the program's places static (TestAProofLeavesNothingInTheProgram).
var PlantProofInTheProgram bool

// proveWhole proves a definition's body's claims with its own.
func (p *Program) proveWhole(name string) bool { return p.proveWholeWith(name, nil) }

// proveWholeWith is proveWhole, and ends, where it is asked for, is given which of its loops end.
func (p *Program) proveWholeWith(name string, ends *[]byte) bool {
	f, err := p.stagedAtUnknowns(name)
	if err == nil {
		var was *ir.Func
		if ends != nil {
			was = p.asItWas(name, f)
		}
		if err = ir.ProveDefinition(p.Target, f); err == nil && was != nil {
			*ends = p.endsIn(name, was)
		}
	}
	if err != nil && os.Getenv("ORO_DEF") != "" {
		fmt.Println("NOT WHOLE", name, err)
		for _, o := range ir.ProveOpen {
			fmt.Println("  OPEN", o)
		}
	}
	return err == nil
}

// stagedAtUnknowns stages a definition's body for its proof.
func (p *Program) stagedAtUnknowns(name string) (*ir.Func, error) {
	// THE PROOF LEAVES NOTHING IN THE PROGRAM. It stages the body, and staging says which places are static state and makes the functions a host keeps. Both are the program's, a place known by its number, and `main`'s
	// first `var` has the number of the definition's: the page of the book's §23.6 printed a cell nothing reads. So the proof has registers of its own, and what gives the host a function to keep is proven where
	// it is called
	static, host, slots, cbs, keep := p.staticAt, p.hostAt, p.slots, p.cbs, p.keep
	if !PlantProofInTheProgram {
		p.staticAt, p.hostAt, p.keep = map[int]slot{}, map[int]string{}, nil
	}
	defer func() { // a claim refused within passes through (atUnknowns)
		p.owing = false
		if !PlantProofInTheProgram {
			p.staticAt, p.hostAt, p.slots, p.cbs, p.keep = static, host, slots, cbs, keep
		}
	}()
	p.owing = true
	return p.atUnknowns(name)
}

// asWritten writes a definition with its header.
func (p *Program) asWritten(b *strings.Builder, n string) {
	fmt.Fprintf(b, "%s %s = %s\n", p.Logic[n], n, p.Defs[n])
	if sig := p.Sigs[n]; sig != nil {
		for _, q := range sig.Params {
			fmt.Fprintf(b, "  %s : %s %v %v %v\n", q.Name, q.Type, q.Arrow, q.Unstated, q.IsSet)
		}
		for _, t := range sig.Tags {
			if t != nil {
				fmt.Fprintf(b, "  tag %s %v\n", t.Key, t.Names)
			}
		}
		fmt.Fprintf(b, "  %q %q %v %v %v\n", sig.Takes, sig.Whole, sig.Unstated, sig.Entry, sig.Derived)
		fmt.Fprintf(b, "  %s %v where %v ensure %v\n", sig.Result, sig.Results, sig.Written, sig.Stated())
	}
}

// variantWritten writes a variant.
func (p *Program) variantWritten(b *strings.Builder, n string) {
	fmt.Fprintf(b, "%s %+v\n", n, *p.Resolved.Sums[n])
}

// reads is everything of the program a definition's proof reads: it and each definition it names, through every other, as written, with
// their headers, and the program's variants.
func (p *Program) reads(name string) string {
	seen := map[string]bool{}
	var ns []string
	var of func(n string)
	walk := func(t *core.Term) {
		var in func(t *core.Term)
		in = func(t *core.Term) {
			if t == nil {
				return
			}
			if t.Kind == core.KName {
				of(t.Name)
			}
			for _, k := range t.Kids {
				in(k)
			}
		}
		in(t)
	}
	of = func(n string) {
		if seen[n] || p.Defs[n] == nil {
			return
		}
		seen[n] = true
		ns = append(ns, n)
		walk(p.Defs[n])
		if sig := p.Sigs[n]; sig != nil {
			walk(sig.Written)
			walk(sig.Stated())
		}
	}
	of(name)
	sort.Strings(ns)
	var b strings.Builder
	for _, n := range ns {
		p.asWritten(&b, n)
	}
	var sums []string
	for n, s := range p.Resolved.Sums {
		sums = append(sums, fmt.Sprintf("%s %+v", n, *s))
	}
	sort.Strings(sums)
	b.WriteString(strings.Join(sums, "\n"))
	return b.String()
}

// unneeded is whether a fact of a body proven whole is left out where it is called: one of every element, a step of the proof that is done. What the
// call has is its `ensure`, stated after it. The bounds of an index and the like stay, which the intervals read.
//
// OF A DEFINITION WHOSE PROMISE STANDS FOR ITS BODY ALONE (takesFunction). One proven once for its copies' sake (shared.go) may promise nothing, and its caller has the copy, whole, to prove from: what a
// host's dialog promises of a path, `r != 0 ⇒ ∃ i : o'.lpstrFile[i] == 0`, was left out of the copy of the function that asks it, and TinyRetroPad, which saves to that path, was refused (the book's finding 349). PlantCopyWithoutItsSteps.
func (e *ev) unneeded(p *ir.Prop) bool {
	return e.believed && (e.promises || PlantCopyWithoutItsSteps) && !PlantBelievedWhole && ir.Quantified(p)
}

// PlantCopyWithoutItsSteps leaves what is said of every element out of the copies of a definition proven once, as from 7a2792b3 to 2026-12-23 (TestACopyKeepsWhatAHostPromised).
var PlantCopyWithoutItsSteps bool

// PlantBelievedWhole states every step of a whole proof at each call again (TestACallHasASortsPromise counts them).
var PlantBelievedWhole bool

// takesFunction is whether a definition has a parameter that is a pure function its header states a law of.
func (p *Program) takesFunction(name string) bool {
	sig := p.Sigs[name]
	if sig == nil {
		return false
	}
	// AND ONE WITH A LOOP WHOSE INVARIANT IT STATES, and a promise: the steps between are its own, the same at every call. order.compare's
	// were owed again at each of the calls freq makes of it.
	if sig.Stated() != nil && statesInvariant(p.Defs[name]) && !PlantInvariantEachCall {
		return true
	}
	if sig.Written == nil {
		return false
	}
	for _, q := range sig.Params {
		if q.Arrow != nil {
			if _, _, pure := core.ArrowParts(q.Arrow); pure && core.Occurs(sig.Written, q.Name) {
				return true
			}
		}
	}
	return false
}

// statesInvariant is whether a body has a loop with an `invariant`.
func statesInvariant(t *core.Term) bool { return marked(t, core.LoopInvariantDef) }

// statesAssert is whether a body has an `assert`.
func statesAssert(t *core.Term) bool { return marked(t, core.AssertDef) }

func marked(t *core.Term, mark string) bool {
	if t == nil {
		return false
	}
	return t.Kind == core.KStr && t.Str == mark || slices.ContainsFunc(t.Kids, func(k *core.Term) bool { return marked(k, mark) })
}

// PlantInvariantEachCall proves whole only a definition that takes a function (TestALoopsInvariantIsProvenOnce).
var PlantInvariantEachCall bool

// PlantBodyProvenEachCall owes a body's claims at each call of it, as before (TestASortOwesAnOrderOfItsElements).
var PlantBodyProvenEachCall bool

// PlantArgumentBelieved takes the claims of the function a call gives with the body's (TestASortOwesAnOrderOfItsElements).
var PlantArgumentBelieved bool

// elemsDomain is, of each argument of the function at parameter i, the table whose elements it is declared to be one of; nil where none is.
func elemsDomain(sig *core.Sig, i int, as []Val) []Val {
	q := sig.Params[i]
	if q.Arrow == nil || !core.IsArrowSet(q.Arrow) || PlantElemsDomainUnowed {
		return nil
	}
	doms, _, _ := core.ArrowParts(q.Arrow)
	var out []Val
	any := false
	for _, d := range doms {
		out = append(out, nil)
		if t, ok := core.ElemsOf(d); ok {
			for j, r := range sig.Params {
				if r.Name == t && j < len(as) {
					out[len(out)-1], any = as[j], true
				}
			}
		}
	}
	if !any {
		return nil
	}
	return out
}

// owesElements owes that a function is applied to what its header says it takes, an element of a table (a range's is owed as any parameter's, apply): its
// laws are of those and say nothing of another, sort.by's `c(5000, 1)`. PlantElemsDomainUnowed.
func (e *ev) owesElements(def, param string, ts, as []Val) {
	for j, t := range ts {
		if t == nil || j >= len(as) || e.cur.closed {
			continue
		}
		x := as[j]
		p, args, why := e.formula(func() Val { return prop{e.isElement(t, x)} })
		if p == nil { // a rule, or a literal, is no table the logic has a name for: x is one of its elements where some index gives it
			p, args, why = e.formula(func() Val {
				r := e.read(t)
				if in := e.among(r, x); in != nil {
					return prop{in}
				}
				e.logic.n++
				k := term{&ir.Expr{K: ir.EVar, X: fmt.Sprintf("x%d", e.logic.n)}}
				in := ir.All(ir.Cmp("le", ir.Const(0), k.x), ir.Cmp("lt", k.x, e.termOf(e.length(r))))
				return prop{&ir.Prop{K: ir.PExists, X: k.x.X, Subs: []*ir.Prop{in, e.propOf(e.logicCompare("eq", e.elementAt(r, k), x))}}}
			})
		}
		said := fmt.Sprintf("%s's parameter %s takes elements of a table, and argument %d of it here", core.ShowName(def), core.ShowName(param), j+1)
		if p == nil {
			if e.takes() {
				continue
			}
			e.refuse("%s is not decided: %s", said, why)
		}
		e.requireSaying(p, args, def, e.what(p, args), said+" is not proven one", "")
	}
}

// PlantElemsDomainUnowed applies a function of a table's elements to anything (TestASortOwesAnOrderOfItsElements).
var PlantElemsDomainUnowed bool

// loopInFormula is why a claim has no formula where a function it calls loops: the one reason it is proven at its elements instead.
const loopInFormula = "a loop in a formula"

// PlantClaimEffectRun runs a claim's call whatever it does (TestAClaimMayCallWhatLoops).
var PlantClaimEffectRun bool

// coded is what a proof at elements has made.
type coded struct {
	under  bool    // the claim speaks of a quantified variable
	inLoop bool    // a loop of the program's own values is being run for it
	home   *region // where the call being run for it began,
	inArm  bool    // and whether a loop of known rounds stood in an arm there
	asked  bool    // the claim's own formula is being made, whose calls are run; a claim met while running them makes its own
	rules  []Val   // each rule given to a claimed definition,
	tabs   []Val   // and the table it is
}

// inProof is a region of a proof's own, of its parameters: what is made in it nothing reads.
func (e *ev) inProof(ps []ir.V, f func()) {
	body := &region{Region: &ir.Region{Params: ps, T: ir.TYield}, fn: true}
	e.within(body, func() {
		f()
		if e.cur.closed {
			body.T = ir.TUnreachable
		}
	})
	e.one(ir.Stmt{Op: ir.OFn, Type: ir.ProofRegion, Sub: []*ir.Region{body.Region}})
}

// atElement proves one part of a claim, each ∀ at an element of its set.
func (e *ev) atElement(x Exp, en *env, claim func(p *ir.Prop, args []ir.V)) {
	switch t := x.(type) {
	case If: // φ ∧ ψ, ψ where φ holds
		if b, ok := t.B.(Lit); ok && b.T.Kind == core.KBool && !b.T.IsTrue() {
			if !PlantClaimHalfProven {
				e.atElement(t.C, en, claim)
			}
			e.atElement(t.A, en, claim)
			return
		}
	case App:
		g, ok := t.F.(Glob)
		// A CLAIM WITH A NAME IS WHAT IT SAYS: of `q ∈ Heap(S, c)`, which says ok(q, c), the parts are ok's. By its name it was one part with a call in it, of no element. PlantNamedClaimWhole.
		if ok && !core.IsFormulaHead(g.Name) && core.HasFormula(e.p.Defs[g.Name]) && e.prog.logicKind(g.Name) == "" && len(e.prog.familyAt(g.Name)) == 0 && !PlantNamedClaimWhole {
			if c, is := e.global(g.Name).(clo); is && len(c.lam.Params) == len(t.Args) {
				e.atElement(c.lam.Body, &env{e.evalsBy(t.Args, en, (*ev).argOrSet), c.env}, claim)
				return
			}
		}
		if phi, is := separated(t); ok && is && !PlantNamedClaimWhole {
			e.atElement(phi.Body, &env{[]Val{e.eval(t.Args[1], en)}, en}, claim)
			return
		}
		l, isFn := ofOne(t)
		if !ok || g.Name != core.ForallName || !isFn {
			break
		}
		defer func(was bool) { e.byCode.under = was }(e.byCode.under)
		e.byCode.under = true
		u := e.b.Fresh()
		e.b.Declare(u, "int")
		if n := l.Params[0]; e.names[u] == nil && !strings.HasPrefix(n, "#") {
			e.names[u] = core.Name(n) // an index of it that may pass its table is said by it
		}
		if s, ok := t.Args[0].(App); ok && len(s.Args) == 1 {
			if f, ok := s.F.(Glob); ok && (f.Name == core.ElemsName || f.Name == "elems" && e.p.Defs["elems"] == nil) { // of a table's elements, at an index of it
				e.inProof([]ir.V{u}, func() {
					tab := e.read(e.eval(s.Args[0], en))
					if p, args, _ := e.formula(func() Val {
						if in := e.among(tab, dyn{u}); in != nil {
							return prop{in}
						}
						panic(undecided{"no literal"})
					}); p != nil { // one of a literal's values is an element as it is
						e.assumeThat(p, args, "#element")
						e.atElement(l.Body, &env{[]Val{dyn{u}}, en}, claim)
						return
					}
					p, args, why := e.formula(func() Val {
						return prop{ir.All(ir.Cmp("le", ir.Const(0), e.termOf(dyn{u})), ir.Cmp("lt", e.termOf(dyn{u}), e.termOf(e.length(tab))))}
					})
					if p == nil {
						panic(undecided{why})
					}
					e.assumeThat(p, args, "#element")
					e.atElement(l.Body, &env{[]Val{e.apply(tab, []Val{dyn{u}})}, en}, claim)
				})
				return
			}
		}
		us, v := []ir.V{u}, Val(dyn{u})
		if !isRangeExp(t.Args[0]) { // a range is of integers, and its ends are the formula's to read
			set := e.eval(t.Args[0], en)
			if base, _, ok := e.conditioned(set); ok && e.prog.denotes(base) == "string" && !PlantElementAnInteger {
				e.b.Declare(u, "string")
			}
			if rows := e.rowsIn(set); rows != "" {
				us = nil
				v = e.unknown(rows, &us)
			}
		}
		e.inProof(us, func() {
			p, args, why := e.formula(func() Val { return prop{e.member(v, e.eval(t.Args[0], en))} })
			if p == nil {
				panic(undecided{why})
			}
			e.assumeThat(p, args, "#element")
			e.atElement(l.Body, &env{[]Val{v}, en}, claim)
		})
		return
	}
	e.byCode.asked = true
	p, args, why := e.formula(func() Val { return e.eval(x, en) })
	e.byCode.asked = false
	if p == nil {
		panic(undecided{why})
	}
	claim(p, args)
}

// PlantNamedClaimWhole proves a claim that a definition states, or a set's condition, as one part, as before (TestAnOrderIsOfTexts).
var PlantNamedClaimWhole bool

// PlantElementAnInteger takes the element a claim is proven at for an integer whatever its set, as before: `c ∈ order.Preorder(String)` given order.compare_strings was "u is Int, but String is required here" (TestAnOrderIsOfTexts).
var PlantElementAnInteger bool

// isRangeExp is whether a set is written lo..hi.
func isRangeExp(x Exp) bool {
	a, ok := x.(App)
	if !ok {
		return false
	}
	g, ok := a.F.(Glob)
	return ok && g.Name == ".."
}

// separated is φ of x ∈ { y ∈ S : φ(y) }, a header's claim of a set by separation and no more: S is claimed by the header's own set (inLifted).
func separated(t App) (Lam, bool) {
	if g, ok := t.F.(Glob); !ok || g.Name != core.MemberName || len(t.Args) != 4 {
		return Lam{}, false
	}
	set, ok1 := t.Args[0].(Lit)
	base, ok2 := t.Args[2].(Lit)
	phi, ok3 := t.Args[3].(Lam)
	return phi, ok1 && ok2 && ok3 && set.T.Str == core.SepAtom(0) && !strings.Contains(base.T.Str, "#sep") && len(phi.Params) == 1
}

func ofOne(t App) (Lam, bool) {
	if len(t.Args) != 2 {
		return Lam{}, false
	}
	l, ok := t.Args[1].(Lam)
	return l, ok && len(l.Params) == 1
}

// AN ENTRY A CLAIM READS IS THE PROGRAM'S, at an index that is: `∀ i ∈ 0..len(t) - 1 : compare_strings(t[i], t[i]) <= 0` gave the call a term and not a value, so the call was a symbol and its promise unread, where the same
// of `a = t[i]` followed (sortany-2026-12-29). entryRun reads it, its index owed as any read's; a term of another form is none.
func (e *ev) entryRun(t term) (Val, bool) {
	if t.x.K != ir.EAt || t.x.L.K != ir.EArg || PlantEntryInClaimUnrun || PlantOperandByPlace {
		return nil, false
	}
	var at func(x *ir.Expr) *ir.Expr // the index with each operand a name for its value: nil where it is computed otherwise
	named := map[string]Val{}
	at = func(x *ir.Expr) *ir.Expr {
		switch x.K {
		case ir.EConst:
			return x
		case ir.EArg:
			n := fmt.Sprint(x.I)
			named[n] = dyn{ir.V(x.I)}
			return &ir.Expr{K: ir.EVar, X: n}
		case ir.EAdd, ir.ESub:
			if l, r := at(x.L), at(x.R); l != nil && r != nil {
				return &ir.Expr{K: x.K, L: l, R: r}
			}
		}
		return nil
	}
	k := at(t.x.R)
	if k == nil {
		return nil, false
	}
	logic := e.logic
	e.logic, e.byCode.asked = nil, false
	defer func() { e.logic, e.byCode.asked = logic, true }()
	return e.apply(tab{shape: dyn{-1}, cols: []Val{dyn{ir.V(t.x.L.I)}}}, []Val{e.termHere(k, nil, named)}), true
}

// PlantEntryInClaimUnrun leaves such a call a symbol, as before (TestAnEntryInAClaimIsRead).
var PlantEntryInClaimUnrun bool

// ran is a call in a claim, run: its value, where every argument is one of the program's.
func (e *ev) ran(f Val, as []Val) (Val, bool) {
	_, ok := f.(clo)
	if !ok || e.byCode == nil || !e.byCode.asked || e.logic == nil {
		return nil, false
	}
	// A CLAIM HAS NO EFFECT (ADR 0049): a call that writes, or runs a host's, is not run for it, and one lent a place is not
	if !PlantClaimEffectRun && e.impurity(f) != "" {
		return nil, false
	}
	vs := make([]Val, len(as))
	for i, a := range as {
		switch a := a.(type) {
		case prop:
			return nil, false
		case term:
			v, ok := e.entryRun(a)
			if !ok {
				return nil, false
			}
			vs[i] = v
		case place:
			if !PlantClaimEffectRun {
				return nil, false
			}
			vs[i] = a
		default:
			vs[i] = a
		}
	}
	logic := e.logic
	e.logic, e.byCode.asked = nil, false
	defer func() { e.logic, e.byCode.asked = logic, true }()
	by := e.byCode
	home, inArm := by.home, by.inArm
	defer func() { by.home, by.inArm = home, inArm }()
	by.home, by.inArm = e.cur, false
	v := e.apply(f, vs)
	// THE CALL'S TEXT IS THE GUARD'S, OR NEITHER FOLLOWS FROM THE OTHER. What a loop opens to is said after the loop, which adds to the text of the region it stands in: in an `if`'s arm that is the `if`'s own, and
	// `if n > 0 && good(x) { ask(x) }`, ask's `where` good(x), was refused for a loop of eight rounds in an arm of good's (goodask-2026-12-31). So there it is not opened in place: the call is run once more with its loops
	// opened, and the two are one value. PlantOpenedInAnArm.
	if by.inArm && !by.under && !e.cur.closed {
		by.under = true
		defer func() { by.under = false }()
		e.alsoOpened(v, e.apply(f, vs))
	}
	return v, true
}

// PlantOpenedInAnArm says what a loop opens to in the arm it stands in, as before (TestAGuardsLoopIsTheClaims).
var PlantOpenedInAnArm bool

// A HOST'S FUNCTION WHOSE PROMISE IS NO LAW IS RUN SO TOO. What a pure function promises of integers alone goes with its symbol wherever that stands (ir.Law). What `strings.Compare(a, b)` promises is of the bytes
// of two strings, where they first differ, and a symbol had none of it: `sort.by(…, strings.Compare)` was refused its order, which the declaration says. Called at an element it has it, as anywhere in a program.

// promises is whether p is such a function, of a value that is no table (ir/claimtable.go makes those).
func promises(tg *emit.Target, p emit.Prim) bool {
	return p.Pure && !p.Spec && p.Ensures != nil && len(p.Results) <= 1 && len(p.Args) > 0 && ir.ElemOf(tg, p.Result) == "" && !PlantHostPromiseUnread
}

// PlantHostPromiseUnread has a host's function in a claim be a symbol of which nothing is said, as before (TestStringsAreInOrder).
var PlantHostPromiseUnread bool

// ranHost is ran of a host's function.
func (e *ev) ranHost(name string, as []Val) (Val, bool) {
	if e.byCode == nil || !e.byCode.asked || e.logic == nil {
		return nil, false
	}
	as = append([]Val(nil), as...)
	for i, a := range as {
		switch a := a.(type) {
		case prop, place, clo:
			return nil, false
		case term:
			v, ok := e.entryRun(a)
			if !ok {
				return nil, false
			}
			as[i] = v
		}
	}
	logic := e.logic
	e.logic, e.byCode.asked = nil, false
	defer func() { e.logic, e.byCode.asked = logic, true }()
	return e.prim(name, as), true
}

// owedFormula is formula of a claim that is owed: where a host's promise is asked for, its call has no term, and the claim is proven at its elements.
func (e *ev) owedFormula(f func() Val) (p *ir.Prop, args []ir.V, why string) {
	defer func(was bool) { e.byPromise = was }(e.byPromise)
	e.byPromise = !PlantClaimCallsUnrun && e.byCode == nil && e.logic == nil && !e.takes() && !e.prog.normal && !e.cur.closed
	return e.formula(f)
}

// asTables gives a claimed definition its tables, in a proof at elements.
func (e *ev) asTables(as []Val) []Val {
	out := append([]Val(nil), as...)
	for i, a := range out {
		r := e.read(a)
		switch r.(type) {
		case rule, graph, seg:
		default:
			continue
		}
		found := false
		for k, was := range e.byCode.rules {
			if same(was, r, 1<<30) && (e.madeBefore(e.byCode.tabs[k]) || PlantTableOfATrialKept) {
				out[i], found = e.byCode.tabs[k], true
				break
			}
		}
		if !found {
			t := e.table(r)
			e.byCode.rules, e.byCode.tabs = append(e.byCode.rules, r), append(e.byCode.tabs, t)
			out[i] = t
		}
	}
	return out
}

// madeBefore is whether what made each column of a table is before this point: in a region around it, or put in front of one. A loop is run by staging to see whether it stays static, and what was made in
// the run is taken back where it does not (staticLoop); a table made in one arm is not in the other. The proof of a claim by code kept the tables it had made and gave one back all the same, a value that
// nothing defines: the compiler stopped at it in one program (the codecs' finding 1), and a smaller number would have been another value's. PlantTableOfATrialKept.
func (e *ev) madeBefore(v Val) bool {
	t, ok := v.(tab)
	if !ok {
		return true
	}
	made := func(v ir.V) bool {
		in := func(ss []ir.Stmt) bool {
			for i := len(ss) - 1; i >= 0; i-- {
				if slices.Contains(ss[i].Res, v) {
					return true
				}
			}
			return false
		}
		for _, r := range append([]*region{e.cur}, e.outer...) {
			if in(r.Stmts) || in(r.pending) || slices.Contains(r.Params, v) {
				return true
			}
		}
		return slices.ContainsFunc(e.hoisted, func(s ir.Stmt) bool { return slices.Contains(s.Res, v) })
	}
	for _, c := range t.cols {
		if d, ok := c.(dyn); ok && !made(d.v) {
			return false
		}
	}
	return true
}

// PlantTableOfATrialKept gives a claim's proof a table back wherever it was made (TestATableOfATrialIsMadeAgain).
var PlantTableOfATrialKept bool

// PlantClaimHalfProven proves of φ ∧ ψ, at elements, ψ alone (TestAClaimMayCallWhatLoops).
var PlantClaimHalfProven bool

// PlantClaimCallsUnrun refuses a claim that calls a definition with a loop, as before (TestAClaimMayCallWhatLoops).
var PlantClaimCallsUnrun bool
