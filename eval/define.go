package eval

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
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
func claims(sig *core.Sig) bool {
	if sig == nil || sig.Derived {
		return false
	}
	if sig.Stated() != nil || sig.ResultRange != nil {
		return true
	}
	for _, p := range sig.Params {
		if strings.HasPrefix(p.Type, "buffer ") && saysOf(p.Type) {
			return true
		}
	}
	says := func(ty string) bool { return saysOf(ty) }
	for _, r := range sig.Results {
		if says(r) {
			return true
		}
	}
	return says(sig.Result)
}

// saysOf is whether being in a set says more than its kind: a range, or a product, a record or a table of one.
func saysOf(ty string) bool {
	if lo, hi, ok := core.RangeEnds(ty); ok {
		return lo != nil || hi != nil
	}
	if core.IsRecord(ty) {
		_, ts := core.RecordFields(ty)
		for _, t := range ts {
			if saysOf(t) {
				return true
			}
		}
		return false
	}
	for _, c := range core.ProdTypes(ty) {
		if saysOf(c) {
			return true
		}
	}
	if el := core.ArrayElem(ty); el != "" {
		return saysOf(el)
	}
	return false
}

// claim decides a definition's, once.
func (p *Program) claim(name string) status {
	if s := p.claimed[name]; s != unasked {
		return s
	}
	p.claimed[name] = each
	defer p.arrows(name)()
	f, err := p.atUnknowns(name)
	if err != nil && os.Getenv("ORO_DEF") != "" {
		fmt.Println("DEF", name, err)
	}
	if err == nil {
		if why := ir.ProveDefinition(p.Target, f); why != nil {
			// the definition's name, once: the claim's function is its own (claim-f), which the message need not name again
			panic(refusal{msg: fmt.Sprintf("%s: %s", core.ShowLifted(name), strings.TrimPrefix(why.Error(), f.Name+": "))})
		}
		p.claimed[name] = proven
	}
	return p.claimed[name]
}

// atUnknowns is a definition's body at unknowns of its sets, owing its claim and nothing else: what its body owes is each call's.
func (p *Program) atUnknowns(name string) (f *ir.Func, err error) {
	def, sig := p.Defs[name], p.Sigs[name]
	if def == nil || def.Kind != core.KFn || sig == nil || len(def.Params) != len(sig.Params) {
		return nil, fmt.Errorf("no body")
	}
	for _, q := range sig.Params {
		if q.Arrow != nil && p.Target.Prims[arrowName(q.Name)].Form == "" {
			return nil, fmt.Errorf("a function")
		}
	}
	e := p.ev(&core.Sig{Params: sig.Params, Result: "any", Unstated: true})
	e.given_ = true
	defer func() {
		switch x := recover().(type) {
		case nil:
		case refusal:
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
		as = append(as, e.unknown(q.Type, &params))
	}
	e.places(name, v, as)
	e.given(name, as)
	as = e.header(c, as)
	before := e.reads(as)
	r := e.eval(c.lam.Body, &env{as, c.env})
	if !e.cur.closed {
		e.given_ = false
		e.owesOwn(name, sig, as, before, r)
	}
	if body.closed {
		body.T = ir.TUnreachable
	}
	e.top(body.Region)
	ir.Prune(p.Target, body.Region, params)
	return e.b.Finish("claim-"+name, params, body.Region)
}

// unknowns is a refusal a definition's body met at unknowns.
type unknowns struct{ refusal }

func (u unknowns) Error() string { return u.msg }

// Kinds refuses a definition nothing calls whose body takes a value of one kind for another: every value of its sets does (ADR 0204).
func (p *Program) Kinds() error {
	var ns []string
	for n, sig := range p.Sigs {
		d := p.Defs[n]
		if _, host := p.Target.Prims[n]; host || d == nil || sig == nil || p.applied[n] || d.Kind != core.KFn || len(d.Params) != len(sig.Params) {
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
		if _, err := p.atUnknowns(n); err != nil {
			if u, ok := err.(unknowns); ok && u.sort {
				return fmt.Errorf("%s: %s", core.ShowName(n), u.msg)
			}
		}
	}
	return nil
}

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
	if len(sig.Results) > 1 {
		if t, ok := r.(tup); ok && len(t.vs) == len(sig.Results) {
			for i, x := range t.vs {
				e.claimPart = i + 1
				e.owesSet(name, x, sig.Results[i])
			}
			e.claimPart = 0
		}
	} else {
		e.owesSet(name, r, sig.Result)
	}
	for i, p := range sig.Params { // what is left in what it was lent
		if _, ok := as[i].(place); ok && core.ArrayElem(p.Type) != "" && saysOf(p.Type) {
			e.owesSet(name, as[i], p.Type)
		}
	}
	if t := sig.Stated(); t != nil {
		e.ofResult(name, sig, t, as, before, r, false)
	}
}

func (e *ev) owesSet(name string, v Val, ty string) {
	if !saysOf(ty) {
		return
	}
	p, args, why := e.formula(func() Val { return prop{e.inSet(e.read(v), ty)} })
	if p == nil {
		e.refuse("%s's result in %s is not decided: %s", core.ShowName(name), core.ShowSet(ty), why)
	}
	e.requireSaying(p, args, name, e.what(p, args)+" of its result", "the body does not establish "+resultIn(ty, e.claimPart), "")
}

// ofResult owes or assumes a header's `ensure`: over its parameters, each a lent one's value before it, and what it gives.
func (e *ev) ofResult(name string, sig *core.Sig, t *core.Term, as, before []Val, r Val, assumed bool) {
	ns, vs := names(sig), append([]Val(nil), before...)
	for i, a := range as {
		if _, ok := a.(place); ok {
			ns, vs = append(ns, sig.Params[i].Name+"'"), append(vs, e.read(a))
		}
	}
	ns, vs = append(ns, core.ResultName), append(vs, r)
	if t, ok := r.(tup); ok {
		// A SUM AMONG THE RESULTS IS ITS TAG AND ITS SLOTS (the book's finding 150): the signature's results are flattened so
		// (core/reduce.go), its `ensure` naming the places, and the value, a sum one component of it, is flattened to match
		comps := t.vs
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
	e.holds(e.over(name+"#ensure", t, ns), vs, name, assumed)
}

// resultIn is a result's set as a formula over `result`, as the checker says it: `0 <= result && result <= 9`, or, for a
// component of several results, `that component 2 of its result is in 0..9`.
func resultIn(ty string, component int) string {
	if component > 0 {
		return fmt.Sprintf("that component %d of its result is in %s", component, core.ShowSet(ty))
	}
	lo, hi, ok := core.RangeEnds(ty)
	if !ok {
		return "its result in " + core.ShowSet(ty)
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

// PlantSumComponentWhole numbers a sum among the results as one component (TestAnEnsureNamesAComponent).
var PlantSumComponentWhole bool

// Claims decides every definition's claim, its program's and its libraries', whether anything calls it or not (ADR 0204).
func (p *Program) Claims() (err error) {
	var ns []string
	for n, sig := range p.Sigs {
		if _, host := p.Target.Prims[n]; !host && p.Defs[n] != nil && claims(sig) {
			ns = append(ns, n)
		}
	}
	sort.Strings(ns)
	defer func() {
		switch x := recover().(type) {
		case nil:
		case refusal:
			err = fmt.Errorf("%s", x.msg)
		default:
			panic(x)
		}
	}()
	for _, n := range ns {
		p.claim(n)
	}
	// A CLAIMED CONSTANT IS DECIDED WHERE IT IS WRITTEN (ADR 0072, 0204; the book's finding 45): `half ∈ 0..cap = cap * 2` is
	// false whether or not anything reads half. Its value is closed, so evaluating it decides it. PlantConstantClaimUnread
	// decides it only where it is read.
	if !PlantConstantClaimUnread {
		var cs []string
		for n, d := range p.Defs {
			if d != nil && d.Kind != core.KFn && claimedConstant(d) {
				cs = append(cs, n)
			}
		}
		sort.Strings(cs)
		for _, n := range cs {
			e := p.ev(nil)
			e.cur = &region{Region: &ir.Region{T: ir.TYield}}
			e.eval(p.rd.exp(p.Defs[n]), nil)
		}
	}
	return nil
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
			t = t.Kids[len(t.Kids)-1]
			continue
		}
		return false
	}
	return false
}

// PlantConstantClaimUnread decides a claimed constant only where it is read (TestAClaimSaysItsKind).
var PlantConstantClaimUnread bool

// A PURE ARROW'S PARAMETER IS A SYMBOL (ADR 0178): a function of integers nothing is known of but what the header says.
func arrowName(param string) string { return "#arrow:" + param }

// arrows gives a definition's pure arrows over the integers their symbols, until what it returns is called.
func (p *Program) arrows(name string) func() {
	var ns []string
	for _, q := range p.Sigs[name].Params {
		if q.Arrow == nil {
			continue
		}
		sets, res, pure := core.ArrowParts(q.Arrow)
		if !overInts(res) || !pure && PlantImpureArrowUndecided {
			continue
		}
		// an arrow without `pure` is a symbol too, of no law: each application an unknown of its own (logic.go), so a claim that
		// rests on its value is not proven at the definition, and one that does not is (the old compiler's IR route)
		pr := emit.Prim{Result: "int", Pure: pure, Form: "#"}
		ok := true
		for range sets {
			pr.Args = append(pr.Args, "int")
		}
		for _, s := range sets {
			ok = ok && overInts(s)
		}
		if n := arrowName(q.Name); ok {
			pr.Name = n
			p.Target.Prims[n] = pr
			ns = append(ns, n)
		}
	}
	return func() {
		for _, n := range ns {
			delete(p.Target.Prims, n)
		}
	}
}

// PlantImpureArrowUndecided leaves an arrow without `pure` no symbol, so its definition's claim is decided at each call's own λ
// (TestAnImpureArrowsClaimIsDecidedAtItsDefinition).
var PlantImpureArrowUndecided bool

func overInts(t *core.Term) bool {
	return t.Kind == core.KName && (t.Name == "Int" || t.Name == "int" || t.Name == core.NatSet) ||
		t.Kind == core.KApp && len(t.Kids) == 3 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "int" ||
		t.Kind == core.KStr && (t.Str == "int" || len(t.Str) > 4 && t.Str[:4] == "int ")
}
