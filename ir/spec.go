package ir

import (
	"sort"
	"strings"

	"oroboros/presburger"
)

// A SPEC IS A SYMBOL WITH AN EQUATION (ADR 0145 L3, ADR 0230): f(x̄) = e, e a term over x̄ that may apply f again. In a claim f(ā) is one value for
// each ā, as any pure function's is, and its equation at ā is a true hypothesis. The prover takes it at the applications a decision speaks of, and at
// those its right side makes, SpecFuel deep (limited functions, Amin, Leino and Rompf 2014): a chain as long as an argument is a lemma's to
// follow. The equation defines a function because every application inside e is at a smaller argument, owed where the spec is defined
// (eval/lemma.go), so no hypothesis here is an axiom.
type Spec struct {
	Name   string
	Params []string
	Body   *Expr // over EVar of Params
}

// SpecFuel is how many times a spec's equation is taken along one chain of applications.
var SpecFuel = 2

// PlantSpecNoEquation leaves a spec a symbol of congruence alone (TestASpecIsItsEquation).
var PlantSpecNoEquation bool

// PlantSpecWrongArgument takes a spec's equation at its own argument for every application inside it (TestASpecIsItsEquation).
var PlantSpecWrongArgument bool

// specUse is an application a decision has met: its value's variable is the key.
type specUse struct {
	e     *Expr
	args  []V
	env   map[string]presburger.Lin
	depth int
}

// at is e with its parameters replaced.
func (e *Expr) at(m map[string]*Expr) *Expr {
	if e == nil {
		return nil
	}
	if e.K == EVar {
		if x, ok := m[e.X]; ok {
			return x
		}
		return e
	}
	out := *e
	out.L, out.R = e.L.at(m), e.R.at(m)
	if len(e.Args) > 0 {
		out.Args = make([]*Expr, len(e.Args))
		for i, a := range e.Args {
			out.Args[i] = a.at(m)
		}
	}
	if e.Cond != nil {
		out.Cond = e.Cond.at(m)
	}
	return &out
}

func (p *Prop) at(m map[string]*Expr) *Prop {
	if p == nil {
		return nil
	}
	out := *p
	if p.X != "" && (p.K == PForall || p.K == PExists) {
		in := map[string]*Expr{}
		for k, v := range m {
			if k != p.X {
				in[k] = v
			}
		}
		m = in
	}
	out.L, out.R = p.L.at(m), p.R.at(m)
	if len(p.Subs) > 0 {
		out.Subs = make([]*Prop, len(p.Subs))
		for i, s := range p.Subs {
			out.Subs[i] = s.at(m)
		}
	}
	return &out
}

// multiplied takes each equation known of a factor, by the rest of the product it is in: from v = l, and v·w met, v·w = l·w. An induction over a
// product needs it, pow(x, i) = pow(x, i − 1)·x making r·pow(x, i) the r·pow(x, i − 1)·x of the step before, which no linear combination of
// the two gives. True of any equation and any factor, it is taken at the factors met and where the program has specs, and 48 times at most: this is
// one round of a completion, not a decision of ℤ[v̄]'s ideals. PlantEquationUnmultiplied.
func (q *query) multiplied() bool {
	x := q.x
	if x.specs == nil || PlantEquationUnmultiplied || q.times >= 48 {
		return false
	}
	// the products met, each a factor with the rest
	type part struct {
		v    string
		rest []string
	}
	var parts []part
	var names []string
	for n := range x.monos {
		if q.seen[n] {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		fs := x.monos[n]
		for i, f := range fs {
			if i > 0 && fs[i-1] == f {
				continue
			}
			parts = append(parts, part{f, append(append([]string(nil), fs[:i]...), fs[i+1:]...)})
		}
	}
	grew := false
	for _, h := range append([]*presburger.Formula(nil), q.hyps[1:]...) {
		for _, p := range parts {
			if q.times >= 48 {
				return grew
			}
			key := "times@" + p.v + "@" + strings.Join(p.rest, "·") + "@" + h.String()
			if q.read[key] {
				continue
			}
			q.read[key] = true
			var f *presburger.Formula
			ok := false
			if !fits(func() { f, ok = x.timesEquation(h, p.v, p.rest) }) || !ok {
				continue
			}
			q.times++
			q.add(f)
			grew = true
		}
	}
	return grew
}

// PlantEquationUnmultiplied multiplies no equation (TestALoopComputesItsSpec).
var PlantEquationUnmultiplied bool

// timesEquation is h with each equation of v in it multiplied by the rest, ok false where there is none: φ ⇒ v = l gives φ ⇒ v·w = l·w.
func (x *prover) timesEquation(h *presburger.Formula, v string, rest []string) (*presburger.Formula, bool) {
	switch h.Kind {
	case presburger.FEq:
		if h.T.Coef[v] == 0 {
			return nil, false
		}
		out := presburger.Const(0)
		k := presburger.KOf(h.T)
		w := presburger.Var(rest[0])
		for _, f := range rest[1:] {
			w = x.product(w, f)
		}
		if k.Sign() != 0 {
			if !k.IsInt64() {
				return nil, false
			}
			s, ok := times(w, k.Int64())
			if !ok {
				return nil, false
			}
			out = out.Add(s, 1)
		}
		m, ok := alone(w)
		if !ok {
			return nil, false
		}
		for u, c := range h.T.Coef {
			s, ok := times(x.monomial(u, m), c)
			if !ok {
				return nil, false
			}
			out = out.Add(s, 1)
		}
		return presburger.EqF(out), true
	case presburger.FAnd:
		var fs []*presburger.Formula
		for _, g := range h.Xs {
			if f, ok := x.timesEquation(g, v, rest); ok {
				fs = append(fs, f)
			}
		}
		return presburger.And(fs...), len(fs) > 0
	case presburger.FOr: // ¬φ ∨ v = l, the equation its one disjunct that is one
		at := -1
		for i, g := range h.Xs {
			if g.Kind == presburger.FEq || g.Kind == presburger.FAnd {
				if at >= 0 {
					return nil, false
				}
				at = i
			}
		}
		if at < 0 {
			return nil, false
		}
		f, ok := x.timesEquation(h.Xs[at], v, rest)
		if !ok {
			return nil, false
		}
		fs := append([]*presburger.Formula(nil), h.Xs...)
		fs[at] = f
		return presburger.Or(fs...), true
	}
	return nil, false
}

// product is w·f, w a monomial.
func (x *prover) product(w presburger.Lin, f string) presburger.Lin {
	v, _ := alone(w)
	return x.monomial(v, f)
}

// SpecUse is an application of a spec inside its own equation, and the choices on the way to it.
type SpecUse struct {
	Args []*Expr
	When []*Prop
}

// Uses are a spec's applications of itself.
func (s *Spec) Uses() []SpecUse {
	var out []SpecUse
	var of func(e *Expr, when []*Prop)
	of = func(e *Expr, when []*Prop) {
		if e == nil {
			return
		}
		if e.K == ESym && e.Spec == s {
			out = append(out, SpecUse{e.Args, append([]*Prop(nil), when...)})
		}
		for _, a := range e.Args {
			of(a, when)
		}
		if e.K == EIte {
			e.Cond.exprs(func(c *Expr) {
				if c.K == ESym && c.Spec == s {
					out = append(out, SpecUse{c.Args, append([]*Prop(nil), when...)})
				}
			})
			of(e.L, append(append([]*Prop(nil), when...), e.Cond))
			of(e.R, append(append([]*Prop(nil), when...), Neg(e.Cond)))
			return
		}
		of(e.L, when)
		of(e.R, when)
	}
	of(s.Body, nil)
	return out
}

// At is e, and p, with variables replaced.
func (e *Expr) At(m map[string]*Expr) *Expr { return e.at(m) }
func (p *Prop) At(m map[string]*Expr) *Prop { return p.at(m) }

// specMet records an application of a spec, its value l, at the depth its chain has reached; nothing where it is under a quantifier, whose
// variable the equation would let out.
func (x *prover) specMet(n string, e *Expr, args []V, env map[string]presburger.Lin) {
	if e.Spec == nil || PlantSpecNoEquation {
		return
	}
	for _, l := range env {
		if bvars(l) {
			return
		}
	}
	if u, ok := x.specs[n]; ok {
		if x.specDepth < u.depth {
			u.depth = x.specDepth
		}
		return
	}
	if x.specs == nil {
		x.specs = map[string]*specUse{}
		x.specEq = map[string]*presburger.Formula{}
	}
	x.specs[n] = &specUse{e: e, args: args, env: env, depth: x.specDepth}
}

// specEquation is the equation of the application whose value is the variable v, nil where v is none or its chain is spent.
func (x *prover) specEquation(v string) *presburger.Formula {
	u := x.specs[v]
	if u == nil || u.depth >= SpecFuel {
		return nil
	}
	if f, ok := x.specEq[v]; ok {
		return f
	}
	m := map[string]*Expr{}
	for i, p := range u.e.Spec.Params {
		if i < len(u.e.Args) {
			m[p] = u.e.Args[i]
		}
	}
	body := u.e.Spec.Body.at(m)
	if PlantSpecWrongArgument {
		body = u.e.Spec.Body.at(nil).self(u.e)
	}
	was := x.specDepth
	x.specDepth = u.depth + 1
	cases := x.term(body, u.args, u.env)
	x.specDepth = was
	var fs []*presburger.Formula
	for _, c := range cases {
		if len(c.ex) > 0 {
			x.specEq[v] = nil
			return nil
		}
		eq := presburger.EqF(presburger.Var(v).Add(c.l, -1))
		fs = append(fs, presburger.Implies(presburger.And(c.when...), presburger.And(append(append([]*presburger.Formula(nil), c.def...), eq)...)))
	}
	f := presburger.And(fs...)
	x.specEq[v] = f
	return f
}

// self is the wrong equation of PlantSpecWrongArgument: each application inside e read at the whole's own arguments.
func (e *Expr) self(of *Expr) *Expr {
	if e == nil {
		return nil
	}
	if e.K == ESym && e.Spec == of.Spec {
		return of
	}
	m := map[string]*Expr{}
	for i, p := range of.Spec.Params {
		m[p] = of.Args[i]
	}
	out := *e
	out.L, out.R = e.L.self(of), e.R.self(of)
	out.Cond = e.Cond.at(m)
	if e.K == EVar {
		return e.at(m)
	}
	return &out
}
