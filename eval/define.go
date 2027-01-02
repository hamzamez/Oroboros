package eval

import (
	"fmt"
	"github.com/hamzamez/oroboros/tally"
	"os"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// A DEFINITION'S OWN CLAIM IS PROVEN ONCE, of its body at unknowns of its sets (spec/eval.md §5, Hoare's procedure rule): its calls then
// assume it. Where there is no unknown of a parameter's set, a function's, each call proves it of its own.

// status is what is known of a definition's claim.
type status uint8

const (
	unasked status = iota
	proven         // of every argument its sets hold
	each           // of no argument but a call's own
)

// claims is whether a header says anything of what its definition gives.
func (p *Program) claims(sig *core.Sig) bool {
	return p.claimsBy(sig, func(ty string) string { return ty })
}

// claimsBy is claims with each set read through unfold, what a set's name denotes on the target (ADR 0073): `(go.Word)` is
// -2^63..2^63-1, a claim, where read as written it was none and `fn f(n ∈ Int) (go.Word) { n }` returned 2^70 (finding 176).
func (p *Program) claimsOf(sig *core.Sig) bool {
	if PlantSetNameUnfolded {
		return p.claims(sig)
	}
	return p.claimsBy(sig, func(ty string) string {
		if u := p.Target.UnfoldType("", ty); u != "" && strings.HasPrefix(u, "int") {
			return u
		}
		return ty
	})
}

// variantResult is whether a header declares a variant among its results, flattened to its tag and slots (core/reduce.go) and
// kept as its tag set: a claim on its tag (ADR 0196).
func (p *Program) variantResult(sig *core.Sig) bool {
	if sig == nil || sig.Derived || PlantResultTagUnclaimed {
		return false
	}
	for _, t := range sig.Tags {
		if t != nil {
			return true
		}
	}
	return false
}

func (pr *Program) claimsBy(sig *core.Sig, unfold func(string) string) bool {
	saysOf := func(ty string) bool { return pr.saysOf(unfold(ty)) }
	if sig == nil || sig.Derived {
		return false
	}
	if sig.Stated() != nil {
		return true
	}
	for _, p := range sig.Params {
		if strings.HasPrefix(p.Type, "buffer ") && saysOf(p.Type) {
			return true
		}
		if el := core.CellElem(p.Type); el != "" && saysOf(el) && !PlantCellLeftUnclaimed {
			return true
		}
		if strings.HasPrefix(p.Type, "map ") && saysOf(p.Type) && pr.lendsMaps(sig) {
			return true
		}
	}
	says := func(ty string) bool { return saysOf(ty) }
	for _, r := range sig.Whole {
		if says(r) {
			return true
		}
	}
	for _, r := range sig.Results {
		if says(r) {
			return true
		}
	}
	return says(sig.Result)
}

// PlantLentMapUnclaimed asks nothing of what a definition leaves in a map it is lent where its header says nothing else (TestAMapsClaimIsOfItsValuesByEachRule).
var PlantLentMapUnclaimed bool

// lendsMaps is whether a header's definition is lent a map: a map's type is written alike lent or not, and what is lent is a place in the body.
func (pr *Program) lendsMaps(sig *core.Sig) bool {
	if PlantLentMapUnclaimed {
		return false
	}
	if pr.lentMaps == nil {
		pr.lentMaps = map[*core.Sig]bool{}
		for n, s := range pr.Sigs {
			if s == nil || pr.Defs[n] == nil || !slices.ContainsFunc(s.Params, func(p core.SigParam) bool { return strings.HasPrefix(p.Type, "map ") }) {
				continue
			}
			l, ok := pr.rd.exp(pr.Defs[n]).(Lam)
			if !ok {
				continue
			}
			if b, ok := l.Body.(Borrow); ok {
				for _, x := range b.Xs {
					if v, ok := x.(Var); ok && v.D == 0 && v.I < len(s.Params) && strings.HasPrefix(s.Params[v.I].Type, "map ") {
						pr.lentMaps[s] = true
					}
				}
			}
		}
	}
	return pr.lentMaps[sig]
}

// saysOf is whether being in a set says more than its kind: a range, or a product, a record or a table of one.
func (pr *Program) saysOf(ty string) bool {
	ty = pr.denotes(ty)
	if lo, hi, ok := core.RangeEnds(ty); ok {
		return lo != nil || hi != nil
	}
	if ofNumbers(ty) { // a set of numbers with fractions: its grid and its ends
		return !PlantNumbersSayNothing
	}
	if core.IsRecord(ty) {
		_, ts := core.RecordFields(ty)
		for _, t := range ts {
			if pr.saysOf(t) {
				return true
			}
		}
		return false
	}
	for _, c := range core.ProdTypes(ty) {
		if pr.saysOf(c) {
			return true
		}
	}
	if _, x, ok := core.MapTypes(unbuffer(ty)); ok && !PlantMapResultUnclaimed { // a map's values, as a table's elements
		return pr.saysOf(x)
	}
	if el := core.ArrayElem(ty); el != "" {
		return pr.saysOf(el)
	}
	if v, ok := pr.variant(ty); ok && !PlantVariantSaysNothing { // a variant, its payloads'
		for _, t := range v.slots {
			if pr.saysOf(t) {
				return true
			}
		}
	}
	return false
}

// PlantNumbersSayNothing reads no claim in a set of numbers with fractions but where a parameter's or a binding's value is one, as before: a definition's result said to be a price, and a
// table's elements, were asked of nobody (TestANumbersSetIsAClaimEverywhere, TestAResultInASetOfNumbersIsOwed).
var PlantNumbersSayNothing bool

// PlantFalseClaimForgotten answers a claim found false, asked again, as one its calls decide, as before (TestAClaimFoundFalseStaysFalse).
var PlantFalseClaimForgotten bool

// claim decides a definition's, once.
func (p *Program) claim(name string) status {
	if s := p.claimed[name]; s != unasked {
		// FOUND FALSE, IT IS FALSE TO WHOEVER ASKS AGAIN. The refusal is met where the definition is first called, and what tries a thing one way and then another (a loop run by staging and then made as code, a call
		// computed) takes any refusal for "not this way"; the second way was then told that the claim is each call's, and a false header was accepted (listone-2026-12-29 §4). PlantFalseClaimForgotten.
		if r, was := p.notProven[name]; was && s == each && !PlantFalseClaimForgotten {
			if p.all != nil && p.all.defs[name] {
				panic(already{})
			}
			panic(r)
		}
		return s
	}
	// A TARGET DEFINITION'S CLAIM IS A THEOREM OF ITS TARGET (ADR 0035's rule): decided under its header's sets, of names only its
	// target binds, it is the same for every program staged on that target, the realizations' and the theories' included, so it
	// is decided once on it, keyed by the planted faults that may change it. A program function registered since (a kept
	// function, a callback) is a name no target definition reads. A refusal is not kept: each program says its own.
	// PlantTargetClaimEach decides it at every program again.
	if p.Target.IsDefinition(name) && !PlantTargetClaimEach {
		key := targetClaim{name, core.ActivePlants()}
		if v, ok := p.Target.Cache().Load(key); ok {
			p.claimed[name] = v.(targetAnswer).is
			p.endsKept(name, v.(targetAnswer).ends)
			TargetClaimsAnswered.Inc()
			if p.led != nil {
				p.led.stored[name] = true
			}
			return p.claimed[name]
		}
		s := p.decideClaim(name) // a refusal panics past the store
		p.Target.Cache().Store(key, targetAnswer{s, p.ends[name]})
		return s
	}
	return p.decideClaim(name)
}

// decideClaim is claim's decision.
func (p *Program) decideClaim(name string) status {
	p.claimed[name] = each
	if p.provenFreely(name) {
		p.claimed[name] = proven
		return proven
	}
	defer p.arrows(name)()
	defer p.led.apart()()
	defer p.proves(name)()
	if p.takesFunction(name) && !PlantBodyProvenEachCall {
		text, ends := p.reads(name), []byte(nil)
		whole := p.theorem(name, text, func() bool { return p.proveWholeWith(name, &ends) })
		if whole {
			p.endsOfWhole(name, text, ends)
			if p.wholes == nil {
				p.wholes = map[string]bool{}
			}
			p.claimed[name], p.wholes[name] = proven, true
			return proven
		}
	}
	get, put := p.verdict(name)
	if p.heldBefore(name, get) {
		p.claimed[name] = proven
		return proven
	}
	f, err := p.atUnknowns(name)
	if err != nil && os.Getenv("ORO_DEF") != "" {
		fmt.Println("DEF", name, err)
	}
	if err != nil && p.led != nil {
		p.led.left[name] = true
	}
	// A REFUSAL OF SORT AT THE UNKNOWNS IS THE DEFINITION'S (ADR 0204): no argument changes a value's kind, so it is not left to
	// each call, which may take the value apart by its own variant (a header's false variant read by V's constructors,
	// TestAVariantsTagIsNoOthers). PlantUnknownsSortLeft leaves it to the calls.
	if u, ok := err.(unknowns); ok && u.sort && !PlantUnknownsSortLeft {
		msg := u.msg
		if s := core.ShowLifted(name); !strings.HasPrefix(msg, s+" ") {
			msg = s + ": " + msg
		}
		panic(refusal{msg: msg, sort: true})
	}
	if err == nil {
		d := p.Resolved.Draft
		was := p.asItWas(name, f)
		var why error
		if before, ok := d.Before(name); ok && !PlantDraftSeeksTwice {
			why = before
		} else if why = ir.ProveDefinition(p.Target, f); why != nil && d.Begins() && p.logicKind(name) != "lemma" { // of a theorem it is asked again whether it is false, which that way does not look for
			d.NotProven(name, why)
		}
		if why != nil && p.checked && !PlantOpenRefused && (p.logicKind(name) != "lemma" || p.unprovenTheorem(name, why)) { // its claims are each call's, and run there; a theorem is of no call
			if p.led != nil && p.logicKind(name) != "lemma" && !PlantUncalledAskedOfNobody {
				p.led.left[name] = true
				p.led.eachs[name] = notProvenAs(name, f, why)
			}
			return p.claimed[name]
		} else if why != nil {
			r := refusal{msg: notProvenAs(name, f, why).Error(), claim: true}
			if p.notProven == nil {
				p.notProven = map[string]refusal{}
			}
			p.notProven[name] = r // for who asks again: a lemma used by another's proof was "not proven: <nil>" the second time
			panic(r)
		}
		p.claimed[name] = proven
		if was != nil {
			p.endsKept(name, p.endsIn(name, was))
		}
		p.keepVerdict(name, put)
	}
	return p.claimed[name]
}

// notProvenAs is why, of the definition by its name once: the claim's function is its own (claim-f), which the message need not name again.
func notProvenAs(name string, f *ir.Func, why error) error {
	shown, said := core.ShowLifted(name), strings.TrimPrefix(why.Error(), f.Name)
	if _, line, ok := strings.Cut(shown, " at line "); ok { // `the λ at line 1` has said it
		said = strings.TrimPrefix(said, ", line "+line)
	}
	return &toldAs{shown + said, why}
}

// PlantUncalledAskedOfNobody says of a function that nothing calls, whose claim is not proven, that the compiler lost it, as before (TestADraftOfAFunctionNothingCalls).
var PlantUncalledAskedOfNobody bool

// PlantNestedClaimSwallowed takes a false claim asked within another definition for a body that cannot be staged, as before (TestAFalseClaimIsRefusedWhereverItIsAsked).
var PlantNestedClaimSwallowed bool

// onUnknowns, where a test sets it, is given each definition staged by itself.
var onUnknowns func(e *ev, name string, f *ir.Func)

// PlantProofsKindUnasked asks nothing of the kind of what a definition answers in its own proof, as before (TestABodyThatMakesAnElementIsProvenAtItsSet).
var PlantProofsKindUnasked bool

// PlantProofTrustsTheStaging asks the typing, in a proof, of those values alone whose kind the staging does not say: a choice of a text and of what a map of integers held was said to be a text
// (TestABodyThatMakesAnElementIsProvenAtItsSet).
var PlantProofTrustsTheStaging bool

// PlantProofForgets has a proof of a whole body learn that it is one after its header is read, which may have proven another definition and then said that nothing is being proven: what the
// body states, a loop's invariant or an assertion, was then taken as known and the definition said to be proven whole (TestAProofWithinAProof).
var PlantProofForgets bool

// PlantDefinitionUnnamed leaves a definition's parameters without their names where it is proven (TestAFalseClaimIsRunFirst).
var PlantDefinitionUnnamed bool

// atUnknowns is a definition's body at unknowns of its sets, owing its claim and nothing else: what its body owes is each call's.
func (p *Program) atUnknowns(name string) (f *ir.Func, err error) {
	def, sig := p.Defs[name], p.Sigs[name]
	owing := p.owing
	if !PlantProofForgets { // this proof's, and no proof's within it
		p.owing = false
	}
	if sig == nil && owing { // of a definition of no parameters, no header is no claim
		sig = &core.Sig{Result: "any", Unstated: true}
	}
	if def == nil || def.Kind != core.KFn || sig == nil || len(def.Params) != len(sig.Params) {
		return nil, fmt.Errorf("no body")
	}
	set := make([]string, len(sig.Params)) // what each parameter is an unknown of
	for i, q := range sig.Params {
		set[i] = q.Type
		if q.Arrow != nil && p.Target.Prims.At(arrowName(q.Name)).Form == "" {
			return nil, fmt.Errorf("a function")
		}
		// A PARAMETER WITH NO SET has no unknowns to range over: the claim is of each call's argument, decided at each instance
		// (ADR 0101), as the old compiler decided it. At an unbounded unknown, `fn r(x) (0..255) { round(0..255, x) }` was refused
		// for r(7.25) (TestAClaimOnARoundingIsDecided). PlantUnstatedAtUnknowns. Not a lifted λ (ADR 0158): its free locals are
		// parameters of no set by the ADR, a claimed λ decided for every value of them, so `j = k + 1; fn(n ∈ 0..9) (0..15)
		// { n + j }` stays refused (the book's no-lambda-context).
		if q.Arrow == nil && !core.IsLifted(name) && (q.Type == "" || q.Type == "any" || q.Type == core.UnstatedResult) && !PlantUnstatedAtUnknowns { // an arrow's set is its arrow
			return nil, fmt.Errorf("a parameter with no set")
		}
	}
	e := p.ev(&core.Sig{Params: sig.Params, Result: "any", Unstated: true})
	e.messages = sig.Takes
	e.given_, e.defining, e.everyKind = true, true, !PlantProofTrustsTheStaging
	if p.Target.IsDefinition(name) {
		if i := strings.LastIndexByte(name, '.'); i > 0 {
			e.unkMod = name[:i]
		}
	}
	defer func() {
		switch x := recover().(type) {
		case nil:
		case refusal:
			// A CLAIM OF ANOTHER DEFINITION, asked here first, is that one's and false at its own sets: it is no trouble of staging this one at unknowns. It was taken for one, and `fn b(n ∈ 0..9) (0..5) { n }` was accepted
			// where a definition before it in the alphabet called it (reviewed-2026-12-25). PlantNestedClaimSwallowed.
			if x.claim && !PlantNestedClaimSwallowed {
				panic(x)
			}
			f, err = nil, unknowns{x}
		case ir.Refused:
			f, err = nil, fmt.Errorf("%s", x.Msg)
		case reshape, restart:
			f, err = nil, fmt.Errorf("a shape")
		default:
			panic(x)
		}
	}()
	body := &region{Region: &ir.Region{T: ir.TYield}}
	e.cur = body
	var params []ir.V
	v := e.eval(p.rd.exp(def), nil)
	c, ok := v.(clo)
	if !ok {
		return nil, fmt.Errorf("no function")
	}
	var as []Val
	for _, q := range sig.Params {
		if q.Arrow != nil {
			as = append(as, glob{arrowName(q.Name)})
			continue
		}
		as = append(as, e.unknown(set[len(as)], &params))
	}
	e.places(name, v, as)
	e.elementsOf(sig, as)
	e.given(name, as)
	as = e.header(c, as)
	// A PARAMETER NOTHING HAS NAMED IS SAID BY ITS NAME where something of the body is refused: a lemma's step (the book's finding 326), and what a definition does with a double, `round(F32, w * h)`, said "`…` * `…`". PlantLemmaUnnamed.
	for i, q := range sig.Params {
		if d, ok := e.read(as[i]).(dyn); ok && !PlantLemmaUnnamed {
			e.nameBound(d.v, q.Name)
		}
	}
	if p.logicKind(name) == "lemma" { // its steps are its proof's, owed here and nowhere else
		e.proving, e.provingAt, e.given_ = name, as, false
		e.unknowns = &params
	}
	e.owesBody = owing
	if PlantProofForgets {
		e.owesBody = p.owing
	}
	e.arrowDom = map[string][]Val{}
	for i, q := range sig.Params {
		if q.Arrow != nil {
			e.arrowDom[arrowName(q.Name)] = elemsDomain(sig, i, as)
			if all := e.saidApplied(name, sig, i, as); len(all) > 0 && !PlantConditionOfAGivenUnproven {
				if e.arrowSaid == nil {
					e.arrowSaid = map[string]clo{}
				}
				e.arrowSaid[arrowName(q.Name)] = clo{says: all, domOf: name, domParam: q.Name}
			}
		}
	}
	before := e.reads(as)
	r := e.eval(c.lam.Body, &env{as, c.env})
	e.notReached(sig.ResultNo)
	e.notReached(sig.EnsureNo)
	if !e.cur.closed && e.proving == "" { // a lemma's conclusion was owed at its proof's ends
		e.given_ = false
		// ITS KIND TOO, which each call asks of its own answer: this proof stands for the definition at every other set of the family (ADR 0313), and `fn next(S, t ∈ Array(S)) (r ∈ S) { t[0] + 1 }` was proven at texts and
		// answered 6 of 0..5 (setgiven-2026-12-29).
		if !PlantProofsKindUnasked {
			e.answering = !PlantProofTrustsTheStaging
			e.answersKind(name, sig, as, r)
			e.answering = false
		}
		r = e.made(sig, r)
		e.owesResult(c.lam.Body, func() { e.owesOwn(name, sig, as, before, r) })
	}
	if body.closed {
		body.T = ir.TUnreachable
	}
	e.top(body.Region)
	ir.Prune(p.Target, body.Region, params, e.b.Asked()...)
	e.tellCopies()
	if !PlantDefinitionUnnamed {
		e.binders(body.Region) // and its loops' variables their own: a table's claim was false at nothing
	}
	if f, err = e.b.Finish("claim-"+name, params, body.Region); err == nil {
		f.Unrun = p.logicKind(name) == "lemma" // here, whichever way its claims are then decided
		// ITS PARAMETERS HAVE THE HEADER'S NAMES in what is said of a refusal, `false at: t = 5`: they had none, and the values a claim was false at were left out
		if !PlantDefinitionUnnamed {
			f.ParamNames = make([]string, len(params))
			for i, q := range sig.Params {
				x := e.read(as[i])
				if t, ok := x.(tab); ok && len(t.cols) == 1 {
					x = t.cols[0]
				}
				if d, ok := x.(dyn); ok {
					if k := slices.Index(params, d.v); k >= 0 {
						f.ParamNames[k] = q.Name
					}
				}
			}
		}
		if onUnknowns != nil {
			onUnknowns(e, name, f)
		}
	}
	return f, err
}

// unsaid is a set's kind, the least set that says nothing of its values; false where a variant's payload is to be taken apart for it.
func (p *Program) unsaid(ty string) (string, bool) {
	ty = p.Target.UnfoldType("", ty)
	switch {
	case !p.saysOf(ty):
		return ty, true
	case strings.HasPrefix(ty, "int "):
		return "int", true
	case core.IsRecord(ty):
		ls, ts := core.RecordFields(ty)
		for i, t := range ts {
			u, ok := p.unsaid(t)
			if !ok {
				return "", false
			}
			ls[i] += ": " + u
		}
		return "record{" + strings.Join(ls, "; ") + "}", true
	}
	return "", false
}

// PlantLemmaUnnamed says a definition's parameter that its body names nowhere as `…` (TestALemmaIsAnInduction).
var PlantLemmaUnnamed bool

// unknowns is a refusal a definition's body met at unknowns.
type unknowns struct{ refusal }

func (u unknowns) Error() string { return u.msg }

// Kinds refuses a definition nothing calls whose body takes a value of one kind for another: every value of its sets does (ADR 0204).
func (p *Program) Kinds() (err error) {
	defer func() { // a claim of what one of them calls (atUnknowns)
		switch x := recover().(type) {
		case nil:
		case refusal:
			err = fmt.Errorf("%s", x.msg)
		default:
			panic(x)
		}
	}()
	if err := p.proveLogic(); err != nil {
		return err
	}
	var ns []string
	for n, sig := range p.Sigs {
		d := p.Defs[n]
		if _, host := p.Target.Prims.Get(n); host || p.Logic[n] != "" || d == nil || sig == nil || p.applied[n] || d.Kind != core.KFn || len(d.Params) != len(sig.Params) || isMember(n) && !PlantMemberForgottenAgain {
			continue
		}
		stated := true
		for _, q := range sig.Params {
			stated = stated && q.Type != "" && q.Type != "any" && q.Arrow == nil
		}
		if stated {
			ns = append(ns, n)
		}
	}
	sort.Strings(ns)
	for _, n := range ns {
		// ITS CODE IS THROWN AWAY, and so asked nothing (ledger.go): a table by a rule made to see its entries' kind said that what the rule calls had been given its arguments, by a program that never calls it, and every program was
		// refused that used a module holding such a function (unreached-2026-12-29).
		at := p.led.at()
		_, err := p.atUnknowns(n)
		if !PlantKindsAsked {
			p.led.back(at)
		}
		if u, ok := err.(unknowns); ok && u.sort {
			return fmt.Errorf("%s: %s", core.ShowName(n), u.msg)
		}
	}
	return nil
}

// PlantKindsAsked keeps what it wrote (TestAFunctionNobodyCallsAsksNothing).
var PlantKindsAsked bool

// reads is arguments as they are now, a place by what it holds.
func (e *ev) reads(as []Val) []Val {
	out := make([]Val, len(as))
	for i, a := range as {
		out[i] = e.read(a)
	}
	return out
}

// owesOwn is a definition's claim of what it gives.
func (e *ev) owesOwn(name string, sig *core.Sig, as, before []Val, r Val) {
	// A DECLARED VARIANT IS A CLAIM ON ITS TAG (ADR 0196): each tag the body answers is of the variant the header declares,
	// whoever reads the value. `fn pick(k ∈ Int) (Option(Int))` answering a program's 'y and 'x compiled, its callers taking it
	// apart by V's constructors (TestAVariantsTagIsNoOthers). PlantResultTagUnclaimed.
	if len(sig.Tags) == 1 && sig.Tags[0] != nil && !PlantResultTagUnclaimed {
		want := sig.Tags[0].Key
		if f, _, ok := core.Applied(want); ok {
			want = f
		}
		if t, ok := e.read(r).(tup); ok && len(t.vs) > 0 {
			if got := e.tagOf(t.vs[0]); got != "" && got != want {
				panic(refusal{fmt.Sprintf("%s answers a value of %s, and its header declares %s: two variants are two sets, whatever their shapes (ADR 0196)",
					core.ShowName(name), core.ShowName(got), sig.Tags[0]), true, false, 0, false})
			}
		}
	}
	defer func(was asked) { e.on = was }(e.on)
	e.on = asked{}
	whole := e.withLent(name, sig, as, r)
	each := func(i int, x Val, ty string) { // each result's set, counted by which it is
		no, _ := e.nosOf(name, sig)
		was := e.asks(no, "")
		if i > 0 {
			e.into(fmt.Sprintf("#%d", i))
		}
		e.owesSet(name, x, ty)
		e.on = was
	}
	if len(sig.Whole) > 0 && !PlantVariantSaysNothing {
		// A VARIANT AMONG THE RESULTS is one set, its claim its payloads' under its tag (sumclaim.go), where the flattened slots
		// were each claimed whatever the tag was: 'none of Option(1..9) was refused, its unselected slot the integer 0
		if len(sig.Whole) == 1 {
			each(0, whole, sig.Whole[0])
		} else if t, ok := e.read(whole).(tup); ok && len(t.vs) == len(sig.Whole) {
			for i, x := range t.vs {
				e.claimPart = i + 1
				each(i+1, x, sig.Whole[i])
			}
			e.claimPart = 0
		}
	} else if len(sig.Results) > 1 {
		if t, ok := whole.(tup); ok && len(t.vs) == len(sig.Results) {
			for i, x := range t.vs {
				e.claimPart = i + 1
				each(i+1, x, sig.Results[i])
			}
			e.claimPart = 0
		}
	} else {
		each(0, whole, sig.Result)
	}
	for i, p := range sig.Params { // what is left in what it was lent
		e.lentAndHandedOn(name, p.Name, as[i])
		if _, ok := as[i].(place); ok && holdsMany(p.Type) && e.prog.saysOf(p.Type) {
			ty := p.Type
			if strings.HasPrefix(ty, "map ") && !PlantLentMapUnclaimed {
				ty = "buffer " + ty
			}
			e.owesSet(name, as[i], ty)
		}
		// AND IN A CELL (ADR 0197; spec/local.md §5): `x ∈ S inout` lends a place whose every value is in S, the caller's
		// after the call as before, so what the body leaves there owes S, as a buffer's elements do. `fn bump(x ∈ 0..5 inout,
		// k ∈ 0..9) { x := k }` compiled, and its caller believed x in 0..5. PlantCellLeftUnclaimed.
		// (a cell held in a callback's static slot owes its set at every write already, leaf by leaf: save)
		if pl, ok := as[i].(place); ok && !PlantCellLeftUnclaimed {

			if _, held := e.store[pl.l].(slot); held {
				continue
			}
			if el := core.CellElem(p.Type); el != "" && e.prog.saysOf(el) {
				if u := e.tg.UnfoldType("", el); u != "" && strings.HasPrefix(u, "int") {
					el = u
				}
				x := as[i]
				f, args, why := e.formula(func() Val { return prop{e.inSet(e.read(x), el)} })
				if f == nil {
					e.refuse("%s: what it leaves in %s, in %s, is not decided: %s", core.ShowName(name), p.Name, core.ShowSet(el), why)
				}
				e.requireSaying(f, args, name, e.what(f, args)+" of what it leaves in "+p.Name, "the body does not establish "+resultIn("cell "+el, 0), "")
			}
		}
	}
	if t := sig.Stated(); t != nil {
		e.ofResult(name, sig, t, as, before, r, false)
	}
}

// withLent is what a definition gives, r, with what it hands back in its place: a result `b' ∈ Array(V) linear` is the parameter b as the body leaves it (ADR 0140), which a body ending in `()`, or in the
// other results, does not say again. Without it the sets of the results had no value each: `(w' ∈ …, k ∈ 0..3)` of a body ending in an n of 0..99 was asked of none, and w' alone was asked of `()`.
// A header that hands back fewer than it is lent does not say which here, the names being gone: each is asked of the first that is lent and its set of every other. PlantHandedNotGiven.
func (e *ev) withLent(name string, sig *core.Sig, as []Val, r Val) Val {
	sets := sig.Whole
	if len(sets) == 0 {
		sets = sig.Results
	}
	if len(sets) == 0 {
		sets = []string{sig.Result}
	}
	own := []Val{r}
	if t, ok := e.read(r).(tup); ok && (len(sets) > 1 || len(t.vs) == 0) {
		own = t.vs
	}
	n := 0
	for _, s := range sets {
		if core.IsBuffer(s) {
			n++
		}
	}
	if n == 0 || len(own)+n != len(sets) || PlantHandedNotGiven {
		return r
	}
	var lent []Val
	for i, p := range sig.Params {
		if _, ok := as[i].(place); ok && core.IsBuffer(p.Type) {
			lent = append(lent, as[i])
		}
	}
	if len(lent) < n {
		return r
	}
	which := len(lent) == n
	var out []Val
	for _, s := range sets {
		switch {
		case !core.IsBuffer(s):
			out, own = append(out, own[0]), own[1:]
		case which:
			out, lent = append(out, lent[0]), lent[1:]
		default:
			for _, x := range lent[1:] {
				e.owesSet(name, x, s)
			}
			out = append(out, lent[0])
		}
	}
	if len(out) == 1 {
		return out[0]
	}
	return tup{vs: out}
}

// lentAndHandedOn refuses a definition that gives what it was lent to a call that may keep it: the storage is its caller's, who reads it after. Said here, where it is the lender's; read by the claim of its set, it was a
// buffer with no name "used after", where nothing the program wrote uses it (the book's finding 388).
func (e *ev) lentAndHandedOn(name, param string, v Val) {
	p, ok := v.(place)
	if !ok || PlantLentHandedUnnamed {
		return
	}
	for _, s := range storage(e.store[p.l]) {
		if by, handed := e.handed[s]; handed && !by.keeps {
			e.refuse("%s is lent %s and gives it to %s, whose declaration does not say it is as it was (`ensure %s' == %s`): the host may have written it, which a parameter `inout` says (ADR 0261)", core.ShowName(name),
				core.ShowName(param), core.ShowName(strings.SplitN(by.call, "#", 2)[0]), by.param, by.param)
		} else if handed {
			e.refuse("%s is lent %s, which its caller has again after it, and gives it to %s, whose declaration does not give it back (`ensure %s' ↦ _`): the host may keep it (ADR 0191). Give the call a copy",
				core.ShowName(name), core.ShowName(param), core.ShowName(strings.SplitN(by.call, "#", 2)[0]), by.param)
		}
	}
}

// PlantLentHandedUnnamed leaves it to whatever reads the place next, as before (TestWhatIsLentAndHandedOnIsNamed).
var PlantLentHandedUnnamed bool

// PlantHandedNotGiven claims a header's results of the body's value alone (TestWhatIsHandedBackIsOfItsSet).
var PlantHandedNotGiven bool

// holdsMany is whether a set's values are tables or maps, whose elements a claim of the set is of.
func holdsMany(ty string) bool {
	_, _, m := core.MapTypes(unbuffer(ty))
	return m || core.ArrayElem(ty) != ""
}

func (e *ev) owesSet(name string, v Val, ty string) {
	ty = e.prog.denotes(ty)
	if !e.prog.saysOf(ty) {
		return
	}
	if e.owesPartsOfNumbers(name, e.read(v), ty) {
		return
	}
	what := "the body"
	if who, _, ok := emit.GivenAs(name); ok {
		what = who
	}
	owes := func(p *ir.Prop, args []ir.V) {
		defer func(was bool) { e.deep = was }(e.deep)
		e.deep = true
		e.requireSaying(p, args, name, e.what(p, args)+" of its result", what+" does not establish "+resultIn(ty, e.claimPart), "")
	}
	p, args, why := e.formula(func() Val { return prop{e.inSet(e.read(v), ty)} })
	if p == nil && byElements(why) && !PlantRulesLoopUndecided {
		// A TABLE BY A RULE THAT CALLS WHAT LOOPS has no formula of its entries, and is the table it makes: that one is made where nothing reads it, and what it holds is what the loop was found to answer (the raylib session's wall 50)
		if w, ok := e.read(v).(rule); ok {
			e.inProof(nil, func() {
				t := e.table(w)
				if p, args, _ = e.formula(func() Val { return prop{e.inSet(t, ty)} }); p != nil {
					owes(p, args)
				}
			})
			if p != nil {
				return
			}
		}
	}
	if p == nil {
		e.refuse("%s's result in %s is not decided: %s", core.ShowName(name), core.ShowSet(ty), why)
	}
	owes(p, args)
}

// PlantRulesLoopUndecided refuses a result by a rule that calls what loops as undecided (TestARuleThatLoopsIsInItsSet).
var PlantRulesLoopUndecided bool

// ofResult owes or assumes a header's `ensure`: over its parameters, each a lent one's value before it, and what it gives.
func (e *ev) ofResult(name string, sig *core.Sig, t *core.Term, as, before []Val, r Val, assumed bool) {
	_, no := e.nosOf(name, sig)
	if !assumed {
		defer func(was asked) { e.on = was }(e.asks(no, ""))
	}
	if t = e.ofMemory(name, sig, t, as, r, assumed); t == nil {
		return
	}
	ns, vs := names(sig), append([]Val(nil), before...)
	for i, a := range as {
		if _, ok := a.(place); ok {
			after := e.read(a)
			if PlantPrimeIsBefore && i < len(before) {
				after = before[i]
			}
			ns, vs = append(ns, sig.Params[i].Name+"'"), append(vs, after)
		}
	}
	ns, vs = append(ns, core.ResultName), append(vs, r)
	if t, ok := r.(tup); ok {
		// A SUM AMONG THE RESULTS IS ITS TAG AND ITS SLOTS (the book's finding 150): the signature's results are flattened so
		// (core/reduce.go), its `ensure` naming the places, and the value, a sum one component of it, is flattened to match
		comps := t.vs
		for j, x := range comps {
			ns, vs = append(ns, core.ResultWhole(j)), append(vs, x)
		}
		if len(sig.Results) > len(comps) && !PlantSumComponentWhole {
			var flat []Val
			for _, x := range comps {
				if u, ok := x.(tup); ok && len(u.vs) > 0 {
					flat = append(flat, u.vs...)
				} else {
					flat = append(flat, x)
				}
			}
			comps = flat
		}
		for j, x := range comps {
			ns, vs = append(ns, core.ResultComponent(j)), append(vs, x)
		}
	}
	c := e.over(name+"#ensure", t, ns)
	c.said = sig.Said
	if assumed { // proven where the definition is, so true of every run
		defer func(was bool) { e.theorem = was }(e.theorem)
		e.theorem = true
	}
	e.holds(c, vs, name, assumed)
}

// ofMemory owes what an `ensure` says of memory, `r ↦ _` and `x' ↦ _` (ADR 0261 item 4), and gives back the rest of it, nil where that was all. A host's is believed, read off its declaration; a function's own is decided at its body, on the connection graph (ir/given.go), and at a call
// there is nothing to assume: the body is there.
func (e *ev) ofMemory(name string, sig *core.Sig, t *core.Term, as []Val, r Val, assumed bool) *core.Term {
	_, no := e.nosOf(name, sig)
	var rest []*core.Term
	parts := whole(t)
	for _, c := range parts {
		x, holds, given := core.Given(c)
		if !given {
			rest = append(rest, c)
			continue
		}
		var path []string // of a part of a record it answers, `t.id ↦ _` (ADR 0305)
		if y, at, _, part := core.GivenPart(c); part {
			x, path = y, at
		}
		shown := x
		if s, ok := sig.Said[x]; ok {
			shown = s
		}
		shown = strings.Join(append([]string{shown}, path...), ".")
		var of, others, held []ir.V
		mode, holder := ir.GivesNew, -1
		if holds != "" {
			if holder = slices.IndexFunc(sig.Params, func(q core.SigParam) bool { return q.Name == holds }); holder < 0 || strings.HasSuffix(x, "'") {
				e.refuse("%s claims %s ↦ %s: what is new, a result, holds a parameter (ADR 0292)", core.ShowName(name), shown, core.ShowName(holds))
			}
			held = e.memory(as[holder])
		}
		if p, back := strings.CutSuffix(x, "'"); back {
			mode = ir.GivesBack
			i := slices.IndexFunc(sig.Params, func(q core.SigParam) bool { return q.Name == p })
			if i < 0 {
				e.refuse("%s claims %s ↦ _, and %s is no parameter of its (ADR 0261)", core.ShowName(name), shown, p)
			}
			of, others = e.memory(as[i]), e.memory(r)
		} else {
			v, ok := r, x == core.ResultName
			if u, several := r.(tup); several && !ok {
				at := 0 // a component's place counts a variant before it as its tag and its slots; a variant's own is ResultWhole
				for j := range u.vs {
					here := x == core.ResultWhole(j) || x == core.ResultComponent(at)
					if at++; len(sig.Results) > len(u.vs) {
						if w, sum := u.vs[j].(tup); sum && len(w.vs) > 0 {
							at += len(w.vs) - 1
						}
					}
					if here {
						v, ok = u.vs[j], true
					} else { // no other name has it, another result's neither
						others = append(others, e.memory(u.vs[j])...)
					}
				}
			}
			if !ok {
				e.refuse("%s claims %s ↦ _, and %s is no result of its: a call gives the memory of its result, `r ↦ _`, or a parameter's back, `x' ↦ _` (ADR 0261)", core.ShowName(name), shown, shown)
			}
			for _, l := range path {
				if w, is := e.read(v).(rec); !is || !slices.Contains(w.labels, l) {
					e.refuse("%s claims %s ↦ _, and what it answers has no part of that name (ADR 0305)", core.ShowName(name), shown)
				}
				v = e.get(v, l)
			}
			of = e.memory(v)
			for i, a := range as {
				if i != holder {
					others = append(others, e.memory(a)...)
				}
			}
		}
		var end *ir.End
		if no != 0 && !assumed && e.runs() {
			end = e.prog.led.end(endKey{no, "[mem]", range_})
		}
		if assumed || len(of) == 0 {
			if !assumed { // of what has no memory
				end.Is()
			}
			continue
		}
		what := " ↦ _"
		if holds != "" {
			what = " ↦ " + core.ShowName(holds)
		}
		e.emit(ir.Stmt{Op: ir.ORequire, Args: slices.Concat(of, others, held),
			Claim: &ir.Claim{P: &ir.Prop{K: ir.PTrue}, Of: name, What: shown + what, Memory: mode, Subjects: len(of), Held: len(held), End: end}})
	}
	if len(rest) == len(parts) {
		return t
	}
	var out *core.Term
	for i := len(rest) - 1; i >= 0; i-- {
		if out == nil {
			out = rest[i]
		} else {
			out = core.App(core.Name("if"), rest[i], out, core.Bool(false))
		}
	}
	return out
}

// memory is the values of the IR whose memory a value is.
func (e *ev) memory(v Val) (out []ir.V) {
	switch x := v.(type) {
	case dyn:
		out = append(out, x.v) // what has none is passed over there
	case place:
		return e.memory(e.store[x.l])
	case tup:
		for _, y := range x.vs {
			out = append(out, e.memory(y)...)
		}
	case rec:
		for _, y := range x.vs {
			out = append(out, e.memory(y)...)
		}
	case tab:
		for _, y := range x.cols {
			out = append(out, e.memory(y)...)
		}
	case mapv:
		return e.memory(x.v)
	case seg:
		return e.memory(x.b)
	}
	return out
}

// shown is a condition as a message says it: as written, a result by the name its header gives it (the book's finding 313).
func (c clo) shown() string {
	if len(c.said) == 0 {
		return componentsSaid(core.ShowTerm(c.src))
	}
	m := map[string]*core.Term{}
	for k, n := range c.said {
		m[k] = core.Name(n)
	}
	return componentsSaid(core.ShowTerm(core.Rename2(c.src, m)))
}

// componentsSaid says a result of several that the header gives no name, `result#0` to the compiler, by its place.
func componentsSaid(s string) string {
	for j := 0; strings.Contains(s, "`"+core.ResultName+"#"); j++ {
		if j > 99 { // no header has as many
			return s
		}
		s = strings.ReplaceAll(s, "`"+core.ResultComponent(j)+"`", fmt.Sprintf("component %d of its result", j+1))
	}
	return s
}

// nameOf is one of a condition's names as a message says it.
func (c clo) nameOf(n string) string {
	if s, ok := c.said[n]; ok {
		return s
	}
	return n
}

// resultIn is a result's set as a formula over `result`, as the checker says it: `0 <= result && result <= 9`, or, for a
// component of several results, `that component 2 of its result is in 0..9`.
func resultIn(ty string, component int) string {
	if component > 0 {
		return fmt.Sprintf("that component %d of its result is in %s", component, core.ShowSet(ty))
	}
	if el, ok := strings.CutPrefix(ty, "buffer "); ok { // a lent buffer's, what the call leaves there (ADR 0197)
		if strings.HasPrefix(el, "map ") {
			return "that what it leaves in the map it is lent is in " + core.ShowSet(el)
		}
		return "that what it leaves in the buffer it is lent is in " + core.ShowSet("array "+el)
	}
	if el, ok := strings.CutPrefix(ty, "cell "); ok { // and a lent cell's
		return "that what it leaves in the cell it is lent is in " + core.ShowSet(el)
	}
	lo, hi, ok := core.RangeEnds(ty)
	if !ok {
		return "that its result is in " + core.ShowSet(ty)
	}
	var ps []string
	if lo != nil {
		ps = append(ps, lo.String()+" <= result")
	}
	if hi != nil {
		ps = append(ps, "result <= "+hi.String())
	}
	return strings.Join(ps, " && ")
}

// PlantCellLeftUnclaimed owes nothing of what a definition leaves in a cell it is lent (TestWhatACellIsLeftHoldingIsClaimed).
// PlantPrimeIsBefore binds a lent place's x' in an `ensure` to its value before the body, as x is: `ensure x' == x`
// on `x := x + 1` is then proven and `x' == x + 1` refused (cmd/gen's TestACellsPrimeIsWhatTheBodyLeaves).
var PlantPrimeIsBefore bool

var PlantCellLeftUnclaimed bool

// PlantSumComponentWhole numbers a sum among the results as one component (TestAnEnsureNamesAComponent).
var PlantSumComponentWhole bool

// leavesOut is whether a `case` of a definition leaves a constructor without an arm: that its values are never of it is a claim of the definition's, asked of it whoever calls it (core.decideArms). A constructor of a language that every program
// must answer for was refused where the arms are counted, and a definition nobody calls would otherwise compile without its arm. PlantLeftOutUnasked.
func (p *Program) leavesOut(name string) bool {
	d := p.Defs[name]
	if d == nil || d.Kind != core.KFn || PlantLeftOutUnasked {
		return false
	}
	var in func(t *core.Term) bool
	in = func(t *core.Term) bool {
		if t == nil {
			return false
		}
		if t.Kind == core.KStr && strings.HasPrefix(t.Str, core.CaseCoverDef+core.SaidSep) {
			return true
		}
		return slices.ContainsFunc(t.Kids, in)
	}
	return in(d)
}

// PlantLeftOutUnasked asks that a `case` covers its value of each call alone (TestACaseNeedsNoArmForWhatItsSetLeavesOut).
var PlantLeftOutUnasked bool

// Claims decides every definition's claim, its program's and its libraries', whether anything calls it or not (ADR 0204).
func (p *Program) Claims() (err error) {
	// A SET'S NAME DENOTES A SET (ADR 0073), on every header the program defines, called or not: the old checker asked it and the
	// compiler that ships did not, so `export fn g(x ∈ Nonesuch)`, `Array(Strng)` and Java's `double_array` on Go compiled
	// (emitstaged-2026-12-06). PlantSetNamesUnchecked.
	if !PlantSetNamesUnchecked {
		var hs []string
		for n := range p.Sigs {
			// the program's own: a target's definitions (its realizations, a theory's instances) name the host's sets, which it
			// declares, as the old checker never asked of them
			if _, host := p.Target.Prims.Get(n); !host && p.Defs[n] != nil && !p.theory && !p.Target.IsDefinition(n) {
				hs = append(hs, n)
			}
		}
		sort.Strings(hs)
		for _, n := range hs {
			sig := p.Sigs[n]
			if at := p.familyAt(n); len(at) > 0 { // a family's at a set, for its other names (family.go)
				sig = core.AtAnySet(sig, at, emit.InPlaceOf)
			}
			if err := p.Target.HeaderSets(n, sig, p.Resolved.Sums); err != nil {
				if !p.all.takes(err) {
					return err
				}
				// WHAT RESTS ON A HEADER THAT IS REFUSED IS NOT ASKED: its claims are over a set nothing is (the book's finding 356). PlantHeaderRefusedAsked.
				p.all.defs[n] = p.all.defs[n] || !PlantHeaderRefusedAsked
			}
		}
	}
	var ns []string
	for n, sig := range p.Sigs {
		if _, host := p.Target.Prims.Get(n); !host && p.Defs[n] != nil && (p.claimsOf(sig) || p.variantResult(sig) || p.leavesOut(n)) && len(p.familyAt(n)) == 0 && (!isMember(n) || PlantMemberForgottenAgain) {
			ns = append(ns, n)
		}
	}
	sort.Strings(ns)
	defer func() {
		switch x := recover().(type) {
		case nil:
		case refusal:
			if err = fmt.Errorf("%s", x.msg); x.line > 0 && !PlantHeaderLineUnsaid {
				err = fmt.Errorf("%s: %s", core.Where(x.line, ""), x.msg)
			}
		default:
			panic(x)
		}
	}()
	for _, n := range ns {
		if p.all != nil && p.all.defs[n] {
			continue
		}
		if stageOnly() && slices.Contains(p.Resolved.Exports, n) {
			if p.claimRefused(n) {
				p.unstaged[n] = true
			}
			continue
		}
		p.each(n, func() { p.claim(n) })
	}
	p.invariantsRun()
	// A DEFINITION OVER SETS THAT NOTHING CALLS is asked at texts, the program's own (family.go): a library's is where it is written
	var lost []string
	for n := range p.Sigs {
		if d := p.Defs[n]; d != nil && len(p.familyAt(n)) > 0 && p.saysSomething(n) && !strings.ContainsAny(n, ".#") {
			lost = append(lost, n)
		}
	}
	if sort.Strings(lost); len(lost) > 0 {
		seen := p.comeTo()
		for _, n := range lost {
			if k := p.Resolved.Logic[n]; !seen[n] && (k == "" || k == "lemma" && !PlantUncalledTheoremUnasked) { // and a theorem: `ensure x == y` of any two was compiled, where nothing used it
				p.each(n, func() { p.uncalledAtTexts(n) })
			}
		}
	}
	// A CLAIMED CONSTANT IS DECIDED WHERE IT IS WRITTEN (ADR 0072, 0204; the book's finding 45): `half ∈ 0..cap = cap * 2` is
	// false whether or not anything reads half. Its value is closed, so evaluating it decides it. PlantConstantClaimUnread
	// decides it only where it is read.
	if !PlantConstantClaimUnread {
		var cs []string
		for n, d := range p.Defs {
			if d != nil && d.Kind != core.KFn && (claimedConstant(d) || !PlantNotationUnreadUnasked && holdsNotation(d) && !p.reached(n)) {
				cs = append(cs, n)
			}
		}
		sort.Strings(cs)
		for _, n := range cs {
			p.each(n, func() {
				e := p.ev(nil)
				e.cur = &region{Region: &ir.Region{T: ir.TYield}}
				e.eval(p.rd.exp(p.Defs[n]), nil)
			})
		}
	}
	return nil
}

// PlantHeaderRefusedAsked asks a definition's claims where its header was refused, as before (TestEveryRefusalOfAProgram).
var PlantHeaderRefusedAsked bool

// stageOnly is whether the compiler is asked for each entry's IR_A and no more, an entry that is refused leaving its neighbours as they are: ir's properties of hundreds of
// programs ask them as functions of one module (ir/together_test.go), where a compiler was started for each.
func stageOnly() bool { return os.Getenv("ORO_STAGE_ONLY") != "" }

// claimRefused is whether an entry's own claim is refused, and it with it.
func (p *Program) claimRefused(n string) (refused bool) {
	defer func() {
		switch x := recover().(type) {
		case nil:
		case refusal:
			refused = true
		default:
			panic(x)
		}
	}()
	p.claim(n)
	return false
}

// holdsNotation is whether a constant is made of a notation's block, whose text its notation may refuse: refused where it is written, as a claim is, whoever reads it
// (pegplace-2026-12-19). One that an entry point reaches is computed there, and asked nothing here. PlantNotationUnreadUnasked.
func holdsNotation(t *core.Term) bool {
	if t == nil || t.Kind == core.KFn {
		return false
	}
	if t.Kind == core.KName && t.Name == core.NotationName {
		return true
	}
	return slices.ContainsFunc(t.Kids, holdsNotation)
}

// PlantNotationUnreadUnasked computes a notation's block only where it is read, as before (TestAnUnreadBlockIsRead).
var PlantNotationUnreadUnasked bool

// reached is whether an entry point names n, itself or through what it names.
func (p *Program) reached(n string) bool {
	if p.reach == nil {
		p.reach = map[string]bool{}
		var of func(n string)
		var walk func(t *core.Term)
		walk = func(t *core.Term) {
			if t == nil {
				return
			}
			if t.Kind == core.KName {
				of(t.Name)
			}
			for _, k := range t.Kids {
				walk(k)
			}
		}
		of = func(n string) {
			if d := p.Defs[n]; d != nil && !p.reach[n] {
				p.reach[n] = true
				walk(d)
			}
		}
		for _, q := range p.Resolved.Exports {
			of(q)
		}
	}
	return p.reach[n]
}

// claimedConstant says a constant's term is its claim: `the(S, #req("#claim", x, S, e))`, as the reader holds `x ∈ S = e`.
func claimedConstant(t *core.Term) bool {
	for t.Kind == core.KApp && len(t.Kids) > 0 && t.Kids[0].Kind == core.KName {
		switch t.Kids[0].Name {
		case core.ClaimName:
			return true
		case core.RequireName:
			return len(t.Kids) > 1 && t.Kids[1].Kind == core.KStr && t.Kids[1].Str == core.ClaimDef
		case core.AscribeName:
			// AN ASCRIPTION IS A CLAIM (ADR 0137, 0204): `s ∈ String = 3` at the top level is `the(String, 3)`, false whoever
			// reads s, and compiled unread. PlantAscribedConstantUnread.
			if !PlantAscribedConstantUnread {
				return true
			}
			t = t.Kids[len(t.Kids)-1]
			continue
		}
		return false
	}
	return false
}

// PlantAscribedConstantUnread decides an ascribed constant only where it is read (TestAnUnreadTypingClaimIsChecked).
var PlantAscribedConstantUnread bool

// PlantConstantClaimUnread decides a claimed constant only where it is read (TestAClaimSaysItsKind).
var PlantConstantClaimUnread bool

// A PURE ARROW'S PARAMETER IS A SYMBOL (ADR 0178): a function of integers nothing is known of but what the header says.
func arrowName(param string) string { return "#arrow:" + param }

// arrows gives a definition's pure arrows over the integers their symbols, until what it returns is called.
func (p *Program) arrows(name string) func() {
	// A SCOPE, ENTERED AND LEFT: a definition met in another's proof is proven inside it, and their functions may have one name. The outer's symbol
	// was unbound by the inner's end, and an inner function with no symbol of its own, one not of integers, was proven of the outer's, its purity with
	// it (base64-2026-12-19). PlantArrowUnscoped.
	type bound struct {
		name string
		was  emit.Prim
		had  bool // the outer's was bound
		own  bool // this definition's is
	}
	var outer []bound
	for _, q := range p.Sigs[name].Params {
		if q.Arrow == nil {
			continue
		}
		b := bound{name: arrowName(q.Name)}
		if b.was, b.had = p.Target.Prims.Get(b.name); b.had && !PlantArrowUnscoped {
			p.Target.DeletePrim(b.name)
		}
		outer = append(outer, b)
		sets, res, pure := core.ArrowParts(q.Arrow)
		sets, res = slices.Clone(sets), spelled(res)
		for i := range sets {
			sets[i] = spelled(sets[i])
		}
		// and a predicate, of truth values, a symbol of the logic as well (ADR 0319). PlantPredicateNoSymbol.
		truths := pure && arrowText(res) == "bool" && !PlantPredicateNoSymbol
		texts := pure && arrowText(res) == "string" && !PlantSpecOfNoText // and one whose values are texts, as a function of the logic's may be
		if !overInts(res) && !truths && !texts || !pure && PlantImpureArrowUndecided {
			continue
		}
		// an arrow without `pure` is a symbol too, of no law: each application an unknown of its own (logic.go), so a claim that
		// rests on its value is not proven at the definition, and one that does not is (the old compiler's IR route)
		pr := emit.Prim{Result: "int", Pure: pure, Form: "#"}
		if truths {
			pr.Result = "bool"
		} else if texts {
			pr.Result = "string"
		}
		ok := true
		owed := pure // each argument's set is a range, or ℤ, and so is owed where the function is applied (header)
		for _, s := range sets {
			_, of := core.ElemsOf(s) // a table's elements, whose set is the table's to say
			ty := p.arrowTakes(name, s)
			ok = ok && ty != ""
			pr.Args = append(pr.Args, ty)
			owed = owed && overInts(s) && !of
		}
		// ITS ANSWER IS IN THE ARROW'S SET, a fact as a host's declared result is: the ∀ of its codomain says so to the prover alone, and a table that keeps the
		// answers, `b[i] := op(x, b[i])` with b ∈ Array(0..100), is asked it of the intervals. PlantArrowAnswerUnknown.
		if ty := arrowText(res); owed && !PlantArrowAnswerUnknown {
			if lo, hi, ranged := core.RangeEnds(ty); ranged && (lo != nil && hi != nil || (lo != nil || hi != nil) && !ir.PlantCodomainTwoEnds) { // of one end too, as ℕ is
				pr.Result = ty
			}
		}
		if n := arrowName(q.Name); ok {
			pr.Name = n
			p.Target.SetPrim(n, pr)
			outer[len(outer)-1].own = true
		}
	}
	return func() {
		for i := len(outer) - 1; i >= 0; i-- {
			if b := outer[i]; b.had && !PlantArrowUnscoped {
				p.Target.SetPrim(b.name, b.was)
			} else if b.own {
				p.Target.DeletePrim(b.name)
			}
		}
	}
}

// spelled is a set as its text, where it is the one a definition over sets was given (core's SetNamed): a function over S had no symbol at any S, and what takes one was proven at each call. PlantGivenSetUnread.
func spelled(t *core.Term) *core.Term {
	if t.Kind == core.KName && !PlantGivenSetUnread {
		if s, ok := core.SetNamed(t.Name); ok {
			return core.Str(s)
		}
	}
	return t
}

// arrowText is a set of an arrow as its text, written in the header or given to a definition over sets, whose is a text already (spelled).
func arrowText(t *core.Term) string {
	if t.Kind == core.KStr && !PlantGivenRangeForgotten {
		return t.Str
	}
	return core.TypeTerm(t)
}

// PlantGivenRangeForgotten knows of what a function over a given set answers that it is an integer alone (TestAFunctionOverAGivenSetAnswersInIt).
var PlantGivenRangeForgotten bool

// PlantGivenSetUnread leaves it a name (TestASetWithAConditionIsGivenToACall).
var PlantGivenSetUnread bool

// arrowTakes is the sort of a function's argument at a definition's proof, "" where the logic has no term of it: an integer, or a text, which is a number to the prover (ir/textno.go). Of elems(t) it is that of t's
// elements: a table of texts and its order were never proven once, for elems(t) was taken for integers whatever t held (sortany-2026-12-29).
func (p *Program) arrowTakes(name string, s *core.Term) string {
	if t, of := core.ElemsOf(s); of && !PlantElementsAreIntegers {
		for _, q := range p.Sigs[name].Params {
			if q.Name == t && core.ArrayElem(q.Type) != "" {
				if el := p.denotes(core.ArrayElem(q.Type)); el == "string" {
					return el
				} else if _, _, z := core.RangeEnds(el); !z && el != "int" {
					return ""
				}
			}
		}
		return "int"
	} else if of || overInts(s) {
		return "int"
	} else if arrowText(s) == "string" && !PlantTextNoArgument {
		return "string"
	}
	return ""
}

// PlantTextNoArgument leaves a function of texts without a symbol, as before (TestASetWithAConditionIsGivenToACall).
var PlantTextNoArgument bool

// PlantElementsAreIntegers takes the elements of any table for integers where a definition over an order on them is proven, as before (TestASortIsOfAnySet).
var PlantElementsAreIntegers bool

// PlantArrowAnswerUnknown leaves a function's answer any integer where the definition is proven, but in a claim (TestATableKeepsAFunctionsAnswers).
var PlantArrowAnswerUnknown bool

// PlantArrowUnscoped binds a definition's functions over those of the definition whose proof it is met in, and unbinds both (TestAFunctionsNameIsItsDefinitions).
var PlantArrowUnscoped bool

// PlantImpureArrowUndecided leaves an arrow without `pure` no symbol, so its definition's claim is decided at each call's own λ
// (TestAnImpureArrowsClaimIsDecidedAtItsDefinition).
var PlantImpureArrowUndecided bool

// PlantPredicateNoSymbol leaves a parameter that answers a truth value without a symbol, so what takes one is proven at each call again (TestASetWithAConditionIsGivenToACall).
var PlantPredicateNoSymbol bool

func overInts(t *core.Term) bool {
	return t.Kind == core.KName && (t.Name == "Int" || t.Name == "int" || t.Name == core.NatSet) ||
		t.Kind == core.KApp && len(t.Kids) == 3 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "int" ||
		t.Kind == core.KStr && (t.Str == "int" || len(t.Str) > 4 && t.Str[:4] == "int ")
}

// PlantSetNamesUnchecked asks no header whether its names denote sets, as before (emit's TestASetsNameDenotesASetStaged).
var PlantSetNamesUnchecked bool

// PlantUnstatedAtUnknowns decides a definition with an unstated parameter at an unbounded unknown (TestAClaimOnARoundingIsDecided).
var PlantUnstatedAtUnknowns bool

// PlantMapResultUnclaimed decides no claim of a map result's values (TestATablesSetIsClaimedOfAResult).
var PlantMapResultUnclaimed bool

// PlantResultTagUnclaimed leaves a declared variant's result's tag unclaimed (TestAVariantsTagIsNoOthers).
var PlantResultTagUnclaimed bool

// PlantUnknownsSortLeft leaves a refusal of sort met at a definition's unknowns to each call (TestAVariantsTagIsNoOthers).
var PlantUnknownsSortLeft bool

// targetClaim keys a target definition's claim on its target's cache: its name, and the planted faults on.
type targetClaim struct{ name, plants string }

// targetAnswer is what is kept of one: its verdict, and which of its loops end.
type targetAnswer struct {
	is   status
	ends []byte
}

// TargetClaimsAnswered counts, for a test, the target definitions' claims a target's cache answered.
var TargetClaimsAnswered tally.N

// PlantTargetClaimEach decides a target definition's claim at every program staged, as before: the same verdicts, decided
// again by each program a compile stages (TestATargetsClaimIsDecidedOnce).
var PlantTargetClaimEach bool
