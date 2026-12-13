package eval

import (
	"fmt"
	"sort"
	"strings"

	"oroboros/core"
	"oroboros/ir"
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
		for _, u := range uses {
			if i >= len(u) || u[i].Kind == core.KName && u[i].Name == def.Params[i] {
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
			"`n ∈ Nat`, given a smaller one at each (ADR 0230)", core.ShowName(name), "a "+e.prog.logicKind(name))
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
	sig := e.p.Sigs[e.proving]
	e.ofResult(e.proving, sig, sig.Stated(), e.provingAt, e.provingAt, tup{}, false)
}

// useLemma is `assert L(ā)`.
func (e *ev) useLemma(name string, as []Val) {
	sig := e.p.Sigs[name]
	if sig == nil || len(sig.Params) != len(as) {
		e.refuse("%s is a lemma of %d parameter(s), and is used at %d", core.ShowName(name), len(sig.Params), len(as))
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
		panic(refusal{msg: fmt.Sprintf("%s rests on itself through another lemma, which is no induction (ADR 0230)", core.ShowName(name))})
	}
	if p.inProof == nil {
		p.inProof = map[string]bool{}
	}
	p.inProof[name] = true
	defer delete(p.inProof, name)
	for _, q := range p.Sigs[name].Params {
		if q.Type == "" || q.Type == "any" || q.Type == core.UnstatedResult {
			panic(refusal{msg: fmt.Sprintf("lemma %s says nothing of %s: a theorem is of every element of a set, so its parameters state theirs, `%s ∈ S` (ADR 0230)",
				core.ShowName(name), core.ShowName(q.Name), core.ShowName(q.Name))})
		}
	}
	if p.claim(name) != proven && !p.normal {
		_, err := p.atUnknowns(name)
		if u, ok := err.(unknowns); ok {
			panic(u.refusal)
		}
		panic(refusal{msg: fmt.Sprintf("lemma %s is not proven: %v", core.ShowName(name), err)})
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
		ns = append(ns, n)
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
func (p *Program) spec(name string) *ir.Spec {
	if s, ok := p.specs[name]; ok {
		return s
	}
	if p.specs == nil {
		p.specs = map[string]*ir.Spec{}
	}
	def, sig := p.Defs[name], p.Sigs[name]
	s := &ir.Spec{Name: name}
	p.specs[name] = s
	if r := p.denotes(sig.Result); r != "int" {
		panic(refusal{msg: fmt.Sprintf("spec %s is in %s: a spec's values are integers, `(Int)`, and what set they lie in is a lemma's to prove; one of another sort is "+
			"not built (ADR 0230)", core.ShowName(name), core.ShowSet(sig.Result))})
	}
	e := p.ev(&core.Sig{Params: sig.Params, Result: "any", Unstated: true})
	var as []Val
	for _, q := range def.Params {
		s.Params = append(s.Params, q)
		as = append(as, term{&ir.Expr{K: ir.EVar, X: q}})
	}
	body := &region{Region: &ir.Region{T: ir.TYield}}
	e.cur = body
	c := e.eval(p.rd.exp(def), nil).(clo)
	q, args, why := e.formula(func() Val {
		return prop{ir.Cmp("eq", e.termOf(e.eval(c.lam.Body, &env{as, c.env})), ir.Const(0))}
	})
	if q == nil || len(args) > 0 {
		panic(refusal{msg: fmt.Sprintf("spec %s is no term of the logic: %s", core.ShowName(name), why)})
	}
	s.Body = q.L
	s.Footprint()
	return s
}

// specFunction proves that a spec's equation defines one function: every application of itself is at a smaller argument.
func (p *Program) specFunction(name string) {
	s := p.spec(name)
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
		as = append(as, e.unknown(q.Type, &params))
	}
	lo, _, _ := core.RangeEnds(p.denotes(sig.Params[i].Type))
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
			x := u.Args[i].At(at)
			ps := []*ir.Prop{ir.Cmp("lt", x, at[s.Params[i]])}
			if lo != nil {
				ps = append(ps, ir.Cmp("ge", x, ir.ConstBig(lo)))
			}
			var when []*ir.Prop
			for _, c := range u.When {
				when = append(when, c.At(at))
			}
			return prop{ir.Implies(ir.All(when...), ir.All(ps...))}
		})
		if q == nil {
			panic(refusal{msg: fmt.Sprintf("spec %s's use of itself is not decided: %s", core.ShowName(name), why)})
		}
		at := ir.Cmp("lt", u.Args[i], &ir.Expr{K: ir.EVar, X: core.ShowName(s.Params[i])})
		say := fmt.Sprintf("spec %s uses itself where %s does not fall to a smaller one of its set: %s", core.ShowName(name), core.ShowName(s.Params[i]),
			at.Show(func(int) string { return "…" }))
		e.requireSaying(q, args, name, e.what(q, args), say+" does not follow, so its equation may define nothing (ADR 0230)", say+" is false, so its equation defines nothing (ADR 0230)")
	}
	if PlantInductionUngrounded {
		return
	}
	e.top(body.Region)
	ir.Prune(p.Target, body.Region, params)
	f, err := e.b.Finish("claim-"+name, params, body.Region)
	if err == nil {
		err = ir.ProveDefinition(p.Target, f)
	}
	if err != nil {
		panic(refusal{msg: strings.TrimPrefix(err.Error(), "claim-"+name+": ")})
	}
}
