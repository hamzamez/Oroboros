package eval

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// THE LOGIC'S DEFINITIONS (ADR 0062 item 5, 0145 L3 and L4, 0230).
//
// A LEMMA IS A DEFINITION THAT IS NEVER RUN: its header a premise and a conclusion over its parameters' sets, its block the proof. It is proven once at
// unknowns, as any definition's claim is (atUnknowns), and `assert L(ā)` is the rule of a call (ADR 0028) in the logic: the sets and the
// premise are owed at ā, and the conclusion is a fact after it. Inside its own proof it may be used, which is induction: the conclusion is assumed at ā
// where ā is smaller.
//
// A SPEC IS A FUNCTION OF THE LOGIC, a symbol with its equation (ir/spec.go). It may apply itself where the argument is smaller.
//
// SMALLER is one order for both: the natural order of one integer parameter whose set has a least element, the first whose argument at every mention of
// itself is another term than the parameter. A mention owes that its argument there is below the parameter, and the parameter's set, owed as any
// argument's is, keeps it above the least. An order with no infinite descent is what makes an induction a proof and a recursive equation a function.

// logicKind is "spec", "lemma" or "".
func (p *Program) logicKind(name string) string { return p.Logic[name] }

// speaksOfSpec is whether a definition's claims or its body name a spec or a lemma, its own or through another's.
func (p *Program) speaksOfSpec(name string) bool {
	if len(p.Logic) == 0 || name == "" {
		return false
	}
	if v, ok := p.speaks[name]; ok {
		return v
	}
	if p.speaks == nil {
		p.speaks = map[string]bool{}
	}
	p.speaks[name] = false // through itself it says nothing more
	found := false
	var walk func(t *core.Term)
	walk = func(t *core.Term) {
		if t == nil || found {
			return
		}
		if t.Kind == core.KName && (p.Logic[t.Name] != "" || p.Defs[t.Name] != nil && p.speaksOfSpec(t.Name)) {
			found = true
			return
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	walk(p.Defs[name])
	if sig := p.Sigs[name]; sig != nil {
		walk(sig.Written)
		walk(sig.Stated())
	}
	p.speaks[name] = found
	return found
}

// descends is the parameter by which a spec's or a lemma's mentions of itself fall, −1 where it has none and none is needed, −2 where none will do.
func (p *Program) descends(name string) int {
	def, sig := p.Defs[name], p.Sigs[name]
	if def == nil || sig == nil || def.Kind != core.KFn {
		return -1
	}
	var uses [][]*core.Term
	var walk func(t *core.Term)
	walk = func(t *core.Term) {
		if t.Kind == core.KApp && t.Kids[0].Kind == core.KName && t.Kids[0].Name == name {
			uses = append(uses, t.Kids[1:])
		}
		if t.Kind == core.KFn {
			walk(t.Body())
			return
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	walk(def.Body())
	if len(uses) == 0 {
		return -1
	}
	for i, q := range sig.Params {
		lo, _, ok := core.RangeEnds(p.denotes(q.Type))
		if !ok || lo == nil {
			continue
		}
		moves := true
		w := amongWritten(sig, i)
		for _, u := range uses {
			if w < 0 || w >= len(u) || u[w].Kind == core.KName && u[w].Name == def.Params[i] {
				moves = false
			}
		}
		if moves {
			return i
		}
	}
	return -2
}

// smaller owes that a mention of name at as, inside its own body at the parameters in, is at a smaller argument.
func (e *ev) smaller(name string, as, in []Val) {
	i := e.prog.descends(name)
	if i == -2 {
		e.refuse("%s is %s defined by itself, and no parameter of it falls at every mention: an induction is on an integer parameter with a least value, "+
			"`n ∈ Nat`, given a smaller one at each (ADR 0230)", core.ShowName(name), map[string]string{"spec": "a function of the logic", "lemma": "a theorem"}[e.prog.logicKind(name)])
	}
	if i < 0 || PlantInductionUngrounded {
		return
	}
	q := e.p.Sigs[name].Params[i].Name
	p, args, why := e.formula(func() Val { return prop{ir.Cmp("lt", e.termOf(e.read(as[i])), e.termOf(e.read(in[i])))} })
	if p == nil {
		e.refuse("%s's use of itself at %s is not decided: %s", core.ShowName(name), core.ShowName(q), why)
	}
	say := fmt.Sprintf("%s uses itself where %s does not fall: %s", core.ShowName(name), core.ShowName(q), e.what(p, args))
	e.requireSaying(p, args, name, e.what(p, args), say+" does not follow here, so this is no induction (ADR 0230)", say+" is false, so this is no induction (ADR 0230)")
}

// PlantInductionUngrounded owes nothing of a mention's argument: a lemma then proves itself by itself (TestALemmaIsAnInduction).
var PlantInductionUngrounded bool

// concludes owes the lemma in hand what it concludes, at the end of its proof or of one of its cases.
func (e *ev) concludes() {
	if e.proving == "" { // the steps of a definition that runs (core's ProofsThatRun)
		return
	}
	sig := e.p.Sigs[e.proving]
	e.ofResult(e.proving, sig, sig.Stated(), e.provingAt, e.provingAt, tup{}, false)
}

// A PROOF MAY BE BY CASES OF WHAT NO MACHINE DECIDES. A lemma is never run, so its choice asks nothing of its condition but that it is a formula: φ ∨ ¬φ, and what follows in each case
// follows. `if left(p, k) == 0 { assert through(i, p, k) } else { assert passes(i, p, k - 1) }`, left a spec, was refused as a spec in a computation (sieve). The condition is an unknown
// truth value b, one more of the proof's, with φ assumed in the first arm and ¬φ in the second: an instance of b ⇔ φ, which some b satisfies at every value of φ's variables.
// b is one value, so φ must be one too: in a loop's round it is another each time, and one b of two rounds where φ differs would be a contradiction, from which anything follows. There it
// is refused. PlantCaseWithoutItsNegation leaves the second arm unsaid, PlantCaseInALoop takes a loop's.
func (e *ev) cases(t If, en *env, a, b func() Val) (Val, bool) {
	if e.proving == "" || e.logic != nil || e.unknowns == nil {
		return nil, false
	}
	if !e.ofLogic(t.C) {
		return nil, false
	}
	if e.rounds > 0 && !PlantCaseInALoop {
		e.refuse("a choice by a claim inside a proof's loop: the claim is another at each round, and a proof by cases is of one. Prove it by a function of its own (claims.md §7)")
	}
	p, args, why := e.formula(func() Val { return e.eval(t.C, en) })
	if p == nil {
		e.refuse("a proof's choice is by a claim that is not decided: %s", why)
	}
	c := e.unknown("Bool", e.unknowns)
	not := ir.Neg(p)
	return e.branch(c, func() Val {
		e.assumeThat(p, args, e.proving)
		return a()
	}, func() Val {
		if !PlantCaseWithoutItsNegation {
			e.assumeThat(not, args, e.proving)
		}
		return b()
	}), true
}

// ofLogic is whether x is a term or a claim no machine computes: a spec, or a quantifier, is in it.
func (e *ev) ofLogic(x Exp) bool {
	is := false
	walkExp(x, 0, func(x Exp, _ int) bool {
		if g, ok := x.(Glob); ok && (e.prog.logicKind(g.Name) == "spec" || core.IsFormulaHead(g.Name)) {
			is = true
		}
		return !is
	})
	return is
}

// terms is a lemma's arguments. A LEMMA IS OF EVERY ELEMENT OF ITS SETS, the logic's own terms among them: in a proof `assert turn(many(n, k), k)` names the integer many(n, k), an
// unknown of the proof with what it is for a fact, and the lemma is used at it. One name is one value, so in a loop's round it is refused, as a case is.
func (e *ev) terms(xs []Exp, en *env) []Val {
	if e.proving == "" || e.unknowns == nil {
		return e.evalsBy(xs, en, (*ev).argOrSet)
	}
	out := make([]Val, len(xs))
	for i, x := range xs {
		if writesSet(x) || !e.ofLogic(x) {
			out[i] = e.argOrSet(x, en)
			continue
		}
		if e.rounds > 0 {
			e.refuse("a theorem used at a value of the logic inside a proof's loop: the value is another at each round, and its name is of one. Prove it by a function of its own (claims.md §7)")
		}
		u := e.unknown("int", e.unknowns)
		p, args, why := e.formula(func() Val { return prop{ir.Cmp("eq", e.termOf(u), e.termOf(e.eval(x, en)))} })
		if p == nil {
			e.refuse("a theorem is used at what is no term of the logic: %s", why)
		}
		e.assumeThat(p, args, e.proving)
		out[i] = u
	}
	return out
}

// PlantCaseWithoutItsNegation and PlantCaseInALoop: see cases (TestALemmaIsProvenByCases).
var PlantCaseWithoutItsNegation, PlantCaseInALoop bool

// useLemma is `assert L(ā)`.
func (e *ev) useLemma(name string, as []Val) {
	if len(e.prog.familyAt(name)) > 0 { // a theorem of every set, at the one it is used at (family.go)
		var m Val
		m, as, _ = e.memberOf(clo{def: name}, e.parts(clo{def: name}, e.withGaps(clo{def: name, lam: Lam{Params: e.p.Defs[name].Params}}, as)))
		name = m.(glob).name
	} else {
		as = e.parts(clo{def: name}, as)
	}
	sig := e.p.Sigs[name]
	if sig == nil || len(sig.Params) != len(as) {
		e.refuse("%s is a theorem of %d parameter(s), and is used at %d", core.ShowName(name), len(sig.Params), len(as))
	}
	if e.proving == name {
		e.smaller(name, as, e.provingAt)
	} else if e.prog.proveLemma(name); e.logic != nil {
		return
	}
	c := clo{def: name}
	as = e.header(c, as)
	e.ofResult(name, sig, sig.Stated(), as, as, tup{}, true)
}

// proveLemma proves a lemma once, or refuses.
func (p *Program) proveLemma(name string) {
	if p.claimed[name] == proven {
		return
	}
	if p.inProof[name] { // met through another: the two would each rest on the other
		panic(refusal{msg: fmt.Sprintf("%s rests on itself through another theorem, which is no induction (ADR 0230)", core.ShowName(name))})
	}
	if p.inProof == nil {
		p.inProof = map[string]bool{}
	}
	p.inProof[name] = true
	defer delete(p.inProof, name)
	for _, q := range p.Sigs[name].Params {
		if q.Arrow == nil && (q.Type == "" || q.Type == "any" || q.Type == core.UnstatedResult) {
			panic(refusal{msg: fmt.Sprintf("%s says nothing of %s: a theorem is of every element of a set, so its parameters state theirs, `%s ∈ S` (ADR 0230)",
				core.ShowName(name), core.ShowName(q.Name), core.ShowName(q.Name))})
		}
	}
	if p.claim(name) != proven && !p.normal {
		if r, ok := p.notProven[name]; ok {
			panic(r)
		}
		_, err := p.atUnknowns(name)
		if u, ok := err.(unknowns); ok {
			panic(u.refusal)
		}
		panic(refusal{msg: fmt.Sprintf("%s is not proven: %v", core.ShowName(name), err)})
	}
}

// Logic proves every lemma of the program, used or not, and that every spec is a function.
func (p *Program) proveLogic() (err error) {
	defer func() {
		switch x := recover().(type) {
		case nil:
		case refusal:
			err = fmt.Errorf("%s", x.msg)
		case ir.Refused:
			err = fmt.Errorf("%s", x.Msg)
		default:
			panic(x)
		}
	}()
	var ns []string
	for n := range p.Logic {
		if len(p.familyAt(n)) == 0 { // a family is of the sets it is used at, each member's asked there (family.go)
			ns = append(ns, n)
		}
	}
	sort.Strings(ns)
	for _, n := range ns {
		if p.Logic[n] == "spec" {
			p.specFunction(n)
		}
	}
	for _, n := range ns {
		if p.Logic[n] == "lemma" {
			p.proveLemma(n)
		}
	}
	return nil
}

// spec is a spec's equation, its right side a term over its parameters.
func (p *Program) spec(name, sym string, fns []Val) *ir.Spec {
	if s, ok := p.specs[sym]; ok {
		return s
	}
	if p.specs == nil {
		p.specs = map[string]*ir.Spec{}
	}
	def, sig := p.Defs[name], p.Sigs[name]
	s := &ir.Spec{Name: sym, Falls: p.descends(name)}
	if s.Falls >= 0 {
		s.Falls = amongFirst(sig, s.Falls)
	}
	if n := 0; len(fns) > 0 {
		for k, open := range p.specs {
			if strings.HasPrefix(k, name+"⟨") && open.Body == nil {
				n++
			}
		}
		if n > 8 {
			panic(refusal{msg: fmt.Sprintf("%s calls itself, so it is a function of the logic, and gives itself a new function at each use: what it hands on is the function it is given (ADR 0299)", core.ShowName(name))})
		}
	}
	p.specs[sym] = s // while its own right side is read, which names it
	defer func() {
		if x := recover(); x != nil { // refused: no equation, so whoever asks again is told why, and not of a function of no parameters (the book's finding 347)
			if !PlantRefusedSpecKept {
				delete(p.specs, sym)
			}
			panic(x)
		}
	}()
	// ONE THAT IS TRUE OR FALSE IS ITS CHARACTERISTIC FUNCTION χ, 1 where it holds and 0 where not: f(x̄) ⇔ φ is χ(x̄) = (if φ { 1 } else { 0 }), and what applies it reads χ(x̄) as a truth (symbolAt)
	truth := p.denotes(sig.Result) == "bool"
	if r := p.denotes(sig.Result); r != "int" && !truth {
		panic(refusal{msg: fmt.Sprintf("%s calls itself and is in %s: such a function's values are integers or truths, `(Int)` or `(Bool)`, and what set they lie in is a theorem's to prove; one of another sort is "+
			"not built (ADR 0230)", core.ShowName(name), core.ShowSet(sig.Result))})
	}
	e := p.ev(&core.Sig{Params: sig.Params, Result: "any", Unstated: true})
	defer func(was map[string]string) { p.ofVar = was }(p.ofVar)
	p.ofVar = map[string]string{}
	var as []Val
	for i, q := range def.Params {
		if sig.Params[i].Arrow != nil {
			as = append(as, fns[i-amongFirst(sig, i)])
			continue
		}
		q = ownVariable(q)
		s.Params = append(s.Params, q)
		p.ofVar[q] = p.denotes(sig.Params[i].Type)
		as = append(as, term{&ir.Expr{K: ir.EVar, X: q}})
	}
	body := &region{Region: &ir.Region{T: ir.TYield}}
	e.cur = body
	c := e.eval(p.rd.exp(def), nil).(clo)
	q, args, why := e.formula(func() Val {
		v := e.eval(c.lam.Body, &env{as, c.env})
		if truth {
			v = prop{e.propOf(v)}
		}
		return prop{ir.Cmp("eq", e.termOf(v), ir.Const(0))}
	})
	if q == nil && strings.HasPrefix(why, core.ShowName(name)+" calls itself") { // said already, of a use of itself inside it
		panic(refusal{msg: why})
	}
	if q == nil || len(args) > 0 {
		panic(refusal{msg: fmt.Sprintf("%s calls itself, so it is a function of the logic, and it is no term of it: %s", core.ShowName(name), why)})
	}
	in, args, why := e.formula(func() Val {
		var ps []*ir.Prop
		for i, q := range sig.Params {
			if q.Arrow == nil && p.saysOf(p.denotes(q.Type)) {
				ps = append(ps, e.inSet(as[i], q.Type))
			}
		}
		return prop{ir.All(ps...)}
	})
	if in == nil || len(args) > 0 {
		panic(refusal{msg: fmt.Sprintf("%s's sets are no formula of the logic: %s", core.ShowName(name), why)})
	}
	s.Body = q.L
	if in.K != ir.PTrue {
		s.In = in
	}
	s.Footprint()
	return s
}

// specFunction proves that a spec's equation defines one function: every application of itself is at a smaller argument.
func (p *Program) specFunction(name string) {
	if p.free(name) != "" { // at texts it is one, and so at every sort (family.go)
		return
	}
	defer p.arrows(name)()
	fns := p.ownFns(name)
	s := p.spec(name, p.ev(&core.Sig{Result: "any", Unstated: true}).symbolOf(name, fns), fns)
	i := p.descends(name)
	if i == -1 {
		return
	}
	sig := p.Sigs[name]
	e := p.ev(&core.Sig{Params: sig.Params, Result: "any", Unstated: true})
	if i == -2 {
		e.smaller(name, nil, nil)
	}
	body := &region{Region: &ir.Region{T: ir.TYield}}
	e.cur = body
	var params []ir.V
	var as []Val
	for _, q := range sig.Params {
		if q.Arrow == nil {
			as = append(as, e.unknown(q.Type, &params))
		}
	}
	lo, _, _ := core.RangeEnds(p.denotes(sig.Params[i].Type))
	i = amongFirst(sig, i)
	m := map[string]Val{}
	for k, q := range s.Params {
		m[q] = as[k]
	}
	for _, u := range s.Uses() {
		q, args, why := e.formula(func() Val {
			at := map[string]*ir.Expr{}
			for k, v := range m {
				at[k] = e.termOf(v)
			}
			ps := []*ir.Prop{ir.Cmp("lt", u.Args[i], &ir.Expr{K: ir.EVar, X: s.Params[i]})}
			if lo != nil {
				ps = append(ps, ir.Cmp("ge", u.Args[i], ir.ConstBig(lo)))
			}
			return prop{u.Asked(ir.All(ps...)).At(at)}
		})
		if q == nil {
			panic(refusal{msg: fmt.Sprintf("%s's use of itself is not decided: %s", core.ShowName(name), why)})
		}
		at := ir.Cmp("lt", u.Args[i], &ir.Expr{K: ir.EVar, X: core.ShowName(s.Params[i])})
		say := fmt.Sprintf("%s uses itself where %s does not fall to a smaller one of its set: %s", core.ShowName(name), core.ShowName(s.Params[i]),
			at.Show(func(int) string { return "…" }))
		e.requireSaying(q, args, name, e.what(q, args), say+" does not follow, so its equation may define nothing (ADR 0230)", say+" is false, so its equation defines nothing (ADR 0230)")
	}
	if PlantInductionUngrounded {
		return
	}
	e.top(body.Region)
	ir.Prune(p.Target, body.Region, params)
	e.tellCopies()
	f, err := e.b.Finish("claim-"+name, params, body.Region)
	if err == nil {
		err = ir.ProveDefinition(p.Target, f)
	}
	if err != nil {
		panic(refusal{msg: strings.TrimPrefix(err.Error(), "claim-"+name+": ")})
	}
}

// ownVariable names a parameter in its definition's equation, or its host's law. A QUANTIFIER'S VARIABLE IS NAMED x1, x2 AS IT IS MET, and a program may call a parameter x1: `∀ k ∈ 0..3 : k < x1` was
// ∀ x1 : x1 < x1, false of itself, and a claim that is false was proven of a function whose parameter was named so. The two are of two alphabets: no quantifier's has `~`, and what is shown is without it.
func ownVariable(q string) string {
	if PlantParameterCaptured {
		return q
	}
	return core.ShorterName(q, 0)
}

// PlantParameterCaptured names a parameter as the program did (TestAParameterNamedAsAQuantifiersVariable).
var PlantParameterCaptured bool

// PlantRefusedSpecKept keeps the equation of a function of the logic that was refused, half read (TestARefusedFunctionOfTheLogicSaysWhyAgain).
var PlantRefusedSpecKept bool
