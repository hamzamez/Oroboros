package ir

import (
	"fmt"

	"github.com/hamzamez/oroboros/ir/known"
	"github.com/hamzamez/oroboros/presburger"
)

// A TOTAL PREORDER IS READ THROUGH ITS RANK (ADR 0180, 0181; preorder-research §1–2, sorted-research §3.1). A comparator c whose
// laws give a total preorder on S, (A′) c(u, v) <= 0 ⇔ c(v, u) >= 0 and (T) c(u, v) <= 0 ∧ c(v, w) <= 0 ⇒ c(u, w) <= 0, is on
// the finitely many values a query holds the pullback of ℤ's order along a rank ρ: sgn c(s, t) = sgn(ρ(s) − ρ(t)) for s, t ∈ S.
// So each application n = c(s, t) the query holds is given the axiom
//
//	(s ∈ S ∧ t ∈ S) ⇒ (n <= 0 ⇔ ρ(s) <= ρ(t)) ∧ (n >= 0 ⇔ ρ(s) >= ρ(t)),
//
// ρ a fresh symbol. Every model of the hypotheses extends to one of the axioms (the lemma gives ρ on the values there are), so a
// refutation with them is one without: they are conservative, and no polarity is read. Transitivity is then ℤ's, and c's laws
// need no instance: their schemas are dropped, which only weakens what is known. A chain of sixteen comparisons, whose (T) would
// be instantiated at 17³ triples, is proven at once.
//
// THE LICENSE is a proof that c's quantified laws alone give (A′) and (T) over their own domain S, read off the laws' quantifier:
// ground facts about particular arguments say nothing of whether c is a preorder. A comparator promising only antisymmetry is no
// preorder, and its chain of two is refused. Off S the lemma says nothing, hence the guard (ADR 0181).
type rankInfo struct {
	ok   bool
	x    string       // the domain's variable
	dom  *Prop        // the domain over x; nil is ℤ
	args []V          // the operands the domain is over
	by   []known.Fact // the laws it is found from
	// turned is that the laws say c(v, u) = −c(u, v), the numbers and not their signs alone
	turned bool
}

// A RANK KEEPS A COMPARATOR'S SIGNS AND FORGETS ITS NUMBERS, and the law that turning the arguments round turns the answer round is of the numbers. It went with the others, dropped as needless, so
// `c(t[i], t[j]) == -c(t[j], t[i])` was refused of an order that promises it, and `sort.places`, whose own comparator answers c's number, was proven again at every call, ten seconds each (sortany-2026-12-29).
// Where the laws give it, it is said of the applications that are there, each with its turned one: c itself is a model of both.

// PlantTurnedForgotten keeps the signs alone, as before (TestAnOrdersNumbersTurnRound).
var PlantTurnedForgotten bool

// PlantRankAxiomUnread gives no comparator its rank (TestAPreorderIsReadThroughItsRank, by the evaluator).
var PlantRankAxiomUnread bool

// PlantRankLicenseUnproven gives every comparator with laws its rank, its license unproven (TestAPreorderIsReadThroughItsRank).
var PlantRankLicenseUnproven bool

// PlantRankUnguardedIR reads the rank off its domain too (TestARankOverARangeIsGuarded).
var PlantRankUnguardedIR bool

// propConjuncts is p's conjuncts.
func propConjuncts(p *Prop) []*Prop {
	if p.K == PAnd {
		var out []*Prop
		for _, s := range p.Subs {
			out = append(out, propConjuncts(s)...)
		}
		return out
	}
	return []*Prop{p}
}

// lawOf is whether p is a law of f: a chain of ∀ whose body applies f to the chain's variables alone.
func lawOf(p *Prop, f string) bool {
	in := map[string]bool{}
	for p.K == PForall && len(p.Subs) == 2 {
		in[p.X] = true
		p = p.Subs[1]
	}
	if len(in) == 0 {
		return false
	}
	found, only := false, true
	p.exprs(func(e *Expr) {
		if e.K == ESym && e.X == f {
			found = true
			for _, a := range e.Args {
				only = only && a.K == EVar && in[a.X]
			}
		}
	})
	return found && only
}

// laws are what is known of f for every argument where q is: A LAW IS A FACT AS ANY, known past the statement that states it. Those of the whole body licensed a rank for every claim of it, the law's own among them, so a body that promised an order of any function given it was believed, and by a call with one that is
// no order (core-2026-12-14). PlantLawsAnywhere.
func (q *query) laws(f string) (laws []*stated) {
	if l, ok := q.lawsOf[f]; ok {
		return l
	}
	if q.lawsOf == nil {
		q.lawsOf = map[string][]*stated{}
	}
	defer func() { q.lawsOf[f] = laws }()
	body := q.x.place[q.x.f.Body]
	for _, ft := range q.x.facts[q.x.f.Body] {
		if ft.p == nil || ft.p.no || !q.known.Here(body.Past(ft.at)) && !PlantLawsAnywhere {
			continue
		}
		for _, c := range propConjuncts(ft.p.p) {
			if lawOf(c, f) {
				laws = append(laws, &stated{p: c, args: ft.p.args, at: body.Past(ft.at), state: ft.p.state})
			}
		}
	}
	return laws
}

// PlantLawsAnywhere takes a law wherever in the body it is stated (TestALawIsNotItsOwnProof).
var PlantLawsAnywhere bool

// ranked is f's rank as it was found for as many laws, which are the first so many of the body's; nil where it was not asked.
func (q *query) ranked(f string) *rankInfo {
	return q.x.ranks[fmt.Sprintf("%s@%d", f, len(q.laws(f)))]
}

// rank is f's rank where q is, licensed or not, proven once for the laws there are.
func (q *query) rank(f string) *rankInfo {
	if r := q.ranked(f); r != nil {
		return r
	}
	x, laws := q.x, q.laws(f)
	r := &rankInfo{}
	x.ranks[fmt.Sprintf("%s@%d", f, len(laws))] = r // not licensed while it is proven
	if PlantRankAxiomUnread || len(laws) == 0 {
		return r
	}
	// the domain, the same in every law's every quantifier
	d := laws[0].p
	r.x, r.dom, r.args = d.X, d.Subs[0], laws[0].args
	show := func(p *Prop, x string) string { return p.Show(func(i int) string { return fmt.Sprint(i) }) + "@" + x }
	want := show(r.dom, r.x)
	for _, l := range laws {
		for p := l.p; p.K == PForall && len(p.Subs) == 2; p = p.Subs[1] {
			if dom := p.Subs[0]; dom.K != r.dom.K || show(renameVar(dom, p.X, r.x), r.x) != want {
				return r
			}
		}
	}
	if r.dom.K == PTrue {
		r.dom = nil
	}
	if PlantRankLicenseUnproven {
		r.ok = true
		return r
	}
	by := x.query(nil, true)
	for _, l := range laws {
		done := x.reading(l.state)
		f := x.formula(l.p, false, l.args, nil)
		done()
		by.suppose(f)
		if !PlantLawsAnywhere {
			r.by = append(r.by, known.Said(l.at, f))
		}
	}
	sk := func() string { k := x.newVar(nil); x.skolems = append(x.skolems, k); return k }
	u, v, w := sk(), sk(), sk()
	app := func(a, b string) presburger.Lin {
		n := fmt.Sprintf("s%s(%s,%s)", f, a, b)
		x.symAt(n, f, []presburger.Lin{presburger.Var(a), presburger.Var(b)})
		return x.variable(n, nil, nil)
	}
	le0 := func(l presburger.Lin) *presburger.Formula { return presburger.Ge(l.Scale(-1)) }
	ge0 := func(l presburger.Lin) *presburger.Formula { return presburger.Ge(l) }
	uv, vu, vw, uw := app(u, v), app(v, u), app(v, w), app(u, w)
	if !PlantTurnedForgotten {
		of := x.query(nil, true)
		for _, h := range by.known.All() {
			of.suppose(h)
		}
		of.suppose(presburger.And(x.inDom(r, presburger.Var(u)), x.inDom(r, presburger.Var(v)), presburger.Not(presburger.EqF(uv.Add(vu, 1)))))
		for n := 0; n < 8 && of.contents(); n++ {
		}
		r.turned = quickOrExact(x.ctx, of.known.All())
	}
	neg := presburger.And(x.inDom(r, presburger.Var(u)), x.inDom(r, presburger.Var(v)), x.inDom(r, presburger.Var(w)), presburger.Or(
		presburger.And(le0(uv), presburger.Not(ge0(vu))),
		presburger.And(presburger.Not(le0(uv)), ge0(vu)),
		presburger.And(le0(uv), le0(vw), presburger.Not(le0(uw)))))
	by.suppose(neg)
	for n := 0; n < 8 && by.contents(); n++ {
	}
	if hyps := by.known.All(); quickOrExact(x.ctx, hyps) {
		r.ok = true
	}
	return r
}

// inDom is l ∈ S, the rank's domain; ⊤ where it is ℤ.
func (x *prover) inDom(r *rankInfo, l presburger.Lin) *presburger.Formula {
	if r.dom == nil {
		return presburger.And()
	}
	return x.native(r.dom, r.args, extend(nil, r.x, l))
}

// renameVar is p with the quantifier variable a named b.
func renameVar(p *Prop, a, b string) *Prop {
	if a == b {
		return p
	}
	var ex func(e *Expr) *Expr
	ex = func(e *Expr) *Expr {
		if e == nil {
			return nil
		}
		c := *e
		if c.K == EVar && c.X == a {
			c.X = b
		}
		c.L, c.R = ex(e.L), ex(e.R)
		if e.Args != nil {
			c.Args = make([]*Expr, len(e.Args))
			for i, x := range e.Args {
				c.Args[i] = ex(x)
			}
		}
		if e.Cond != nil {
			c.Cond = renameVar(e.Cond, a, b)
		}
		return &c
	}
	c := *p
	c.L, c.R = ex(p.L), ex(p.R)
	if p.Subs != nil {
		c.Subs = make([]*Prop, len(p.Subs))
		for i, s := range p.Subs {
			c.Subs[i] = renameVar(s, a, b)
		}
	}
	return &c
}

// rankName names the rank of a place under a comparator.
func rankName(f string, a presburger.Lin) string { return fmt.Sprintf("ρ%s(%s)", f, a.String()) }

// rankAxiom is the rank's axiom at the application n = f(s, t).
func (x *prover) rankAxiom(r *rankInfo, f, n string, s, t presburger.Lin) *presburger.Formula {
	rho := func(a presburger.Lin) presburger.Lin {
		m := rankName(f, a)
		x.symAt(m, "#rank:"+f, []presburger.Lin{a})
		return x.variable(m, nil, nil)
	}
	nv := presburger.Var(n)
	rs, rt := rho(s), rho(t)
	ax := presburger.And(
		presburger.Iff(presburger.Ge(nv.Scale(-1)), presburger.Ge(rt.Add(rs, -1))),
		presburger.Iff(presburger.Ge(nv), presburger.Ge(rs.Add(rt, -1))))
	if r.dom == nil || PlantRankUnguardedIR {
		return ax
	}
	return presburger.Or(presburger.Not(x.inDom(r, s)), presburger.Not(x.inDom(r, t)), ax)
}

// lawSchema is whether a schema is a law of a licensed comparator, whose instances the rank makes needless.
func (q *query) lawSchema(s *schema) bool {
	if s.neg {
		return false
	}
	p := &Prop{K: PForall, X: s.x, Subs: []*Prop{s.dom, s.body}}
	of := ""
	s.body.exprs(func(e *Expr) {
		if e.K == ESym && of == "" && lawOf(p, e.X) {
			of = e.X
		}
	})
	if of == "" {
		return false
	}
	r := q.ranked(of)
	return r != nil && r.ok
}
