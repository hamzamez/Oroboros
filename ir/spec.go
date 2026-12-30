package ir

import (
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/presburger"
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
	// In is its parameters' sets, over the same, nil where they say nothing. ITS EQUATION IS OF THEM (sieve): the descent that makes it define a function is proven there alone, and
	// past them it may be a contradiction, many(n, k) = many(n − k, k) + 1 at k = 0 says x = x + 1, from which `10 / k` was proven never to divide by zero, since 2026-12-12. Outside
	// them f is some function no one says anything of, so x̄ ∈ S̄ ⇒ f(x̄) = e is a true hypothesis at every x̄.
	In *Prop
	// Of is the set its values lie in, over the same and core.ResultName, nil where that says nothing. It is proven once by the induction its descent gives (eval's specFunction), and is told with the equation, of its parameters' sets as that is.
	Of *Prop
	// Laws is what its header's sets ask past In, over the same, nil where nothing: the laws of the functions it is given, a set that ends at another parameter. Of is so where that is.
	Laws *Prop
	// Falls is the parameter every application inside e gives a smaller value of, -1 where e applies it nowhere
	Falls int
	// Below is, for a table parameter's place, the place of the count it is read below (footprint).
	Below map[int]int
}

// A SPEC'S FOOTPRINT (ADR 0233): f(t, n, x̄) reads t below n alone where its equation does: each read is t(n − c), c > 0, and t goes on only to f itself at n − c, c ≥ 0.
// By induction on n, which its descent has proven to end, two tables that agree below n have one value of f: a read of the equation is at a place below n, and an application
// in it is at a count no larger. So a store at k ≥ n changes no f(t, n, x̄), the frame of a count, a sum, a fold over a prefix. Footprint finds each table's count.
func (s *Spec) Footprint() {
	s.Below = map[int]int{}
	for i, t := range s.Params {
		for j, n := range s.Params {
			if i != j && readsBelow(s.Body, s.Name, t, n, i, j) {
				s.Below[i] = j
				break
			}
		}
	}
}

// offsetOf is c where e is x + c.
func offsetOf(e *Expr, x string) (int64, bool) {
	switch {
	case e == nil:
	case e.K == EVar:
		return 0, e.X == x
	case (e.K == EAdd || e.K == ESub) && e.R != nil && e.R.K == EConst && e.R.N.IsInt64():
		c, ok := offsetOf(e.L, x)
		k := e.R.N.Int64()
		if k > 1<<30 || k < -1<<30 {
			return 0, false
		}
		if e.K == ESub {
			k = -k
		}
		return c + k, ok
	}
	return 0, false
}

func readsBelow(e *Expr, f, t, n string, i, j int) bool {
	if e == nil {
		return true
	}
	isT := func(x *Expr) bool { return x != nil && x.K == EVar && x.X == t }
	ok := true
	switch {
	case isT(e):
		return false // the table itself, its length, or given to something else
	case e.K == EAt && isT(e.L):
		c, is := offsetOf(e.R, n)
		return is && c < 0
	case e.K == ESym && e.X == f && i < len(e.Args) && j < len(e.Args) && isT(e.Args[i]):
		c, is := offsetOf(e.Args[j], n)
		ok = is && c <= 0
		for k, a := range e.Args {
			ok = ok && (k == i || readsBelow(a, f, t, n, i, j))
		}
		return ok
	}
	for _, a := range append([]*Expr{e.L, e.R}, e.Args...) {
		ok = ok && readsBelow(a, f, t, n, i, j)
	}
	return ok && readsBelowP(e.Cond, f, t, n, i, j)
}

func readsBelowP(p *Prop, f, t, n string, i, j int) bool {
	if p == nil {
		return true
	}
	ok := readsBelow(p.L, f, t, n, i, j) && readsBelow(p.R, f, t, n, i, j)
	for _, s := range p.Subs {
		ok = ok && readsBelowP(s, f, t, n, i, j)
	}
	return ok
}

// specTables adds what an application of a spec at a table that was written, or that a choice or a loop answers, has to do with one at the table before: the frame of a store past
// its count, and at each exit the value at what that exit gives. A read's own rules (defined), of a function of the table's prefix.
func (q *query) specTables(v string) {
	x := q.x
	u := x.specs[v]
	if u == nil || PlantSpecFrameless {
		return
	}
	for i, a := range u.e.Args {
		if a.K != EArg || a.I >= len(u.args) || ElemOf(x.tg, unbuffer(x.f.Types[u.args[a.I]])) == "" {
			continue
		}
		t := x.rep(u.args[a.I])
		d := x.def[t]
		if d == nil {
			continue
		}
		// the same application at table w
		at := func(w V) (presburger.Lin, bool) {
			e := *u.e
			e.Args = append([]*Expr(nil), u.e.Args...)
			e.Args[i] = &Expr{K: EArg, I: len(u.args)}
			cs := x.term(&e, append(append([]V(nil), u.args...), w), u.env)
			if len(cs) != 1 || len(cs[0].when) > 0 || len(cs[0].ex) > 0 {
				return presburger.Lin{}, false
			}
			return cs[0].l, true
		}
		eq := func(l presburger.Lin) *presburger.Formula { return presburger.EqF(presburger.Var(v).Add(l, -1)) }
		switch d.Op {
		case OSet:
			j, ok := u.e.Spec.Below[i]
			if !ok {
				continue
			}
			n := x.term(u.e.Args[j], u.args, u.env)
			if len(n) != 1 || len(n[0].when) > 0 || len(n[0].ex) > 0 {
				continue
			}
			if l, ok := at(d.Args[0]); ok {
				past := presburger.Ge(x.lin(d.Args[1]).Add(n[0].l, -1)) // the store's place is at or past the count
				if PlantSpecFrameWide {
					past = presburger.And()
				}
				q.said(t, presburger.Or(presburger.Not(past), eq(l)))
			}
		case OIf, OLoop:
			if q.withinLoop(d) {
				continue
			}
			q.joined(d)
			k, n := x.nth[t], 0
			x.exits(d, func(e *Region, _ *Region) {
				p := presburger.Prop(exitName(d, n))
				n++
				if k < len(e.Args) {
					if l, ok := at(e.Args[k]); ok {
						q.said(t, presburger.Or(presburger.Not(p), eq(l)))
					}
				}
			})
		}
	}
}

// PlantSpecFrameless has an application at a written table be no other's. PlantSpecFrameWide takes every store for one past the count (TestASpecReadsBelowItsCount).
var PlantSpecFrameless, PlantSpecFrameWide bool

// SpecFuel is how many times a spec's equation is taken along one chain of applications.
var SpecFuel = 2

// PlantSpecNoEquation leaves a spec a symbol of congruence alone (TestASpecIsItsEquation).
var PlantSpecNoEquation bool

// PlantSpecWrongArgument takes a spec's equation at its own argument for every application inside it (TestASpecIsItsEquation).
var PlantSpecWrongArgument bool

// A LAW IS WHAT A HOST'S PURE FUNCTION PROMISES OF ITS VALUE, OF ITS SYMBOL (nearbits-2026-12-22): F declared with `ensure ψ(x̄, r)` has ψ(x̄, F(x̄)) at every x̄ in its sets and its `where`, so in a claim F(ā) is a value with that known of it, as a spec's
// application has its equation. It had its set alone (codomain), so `d = F(a); assert ψ(a, d)` was proven and `assert ψ(a, F(a))` was not, and of a table sorted by F nothing followed about what F counts. Said where ā is known to be in F's sets and not elsewhere: past them F
// is some function no one says anything of.
type Law struct {
	Params []string
	Says   *Prop // over EVar of Params and of core.ResultName
	In     *Prop
}

// lawMet records an application of a function with a law, but for one under a quantifier.
func (x *prover) lawMet(n string, e *Expr, args []V, env map[string]presburger.Lin) {
	if e.Law == nil || len(e.Args) != len(e.Law.Params) || x.ofReals(e, args) {
		return
	}
	for _, l := range env {
		if bvars(l) {
			return
		}
	}
	if x.laws[n] == nil {
		if x.laws == nil {
			x.laws, x.lawSaid = map[string]*specUse{}, map[string]*presburger.Formula{}
		}
		x.laws[n] = &specUse{e: e, args: args, env: env}
	}
}

// lawOf is what is promised of the application whose value is the variable v, nil where v is none.
func (x *prover) lawOf(v string) *presburger.Formula {
	u := x.laws[v]
	if u == nil {
		return nil
	}
	if f, ok := x.lawSaid[v]; ok {
		return f
	}
	x.lawSaid[v] = nil // of itself, nothing more
	m := map[string]*Expr{core.ResultName: u.e}
	for i, p := range u.e.Law.Params {
		m[p] = u.e.Args[i]
	}
	out := []*presburger.Formula{x.formula(u.e.Law.Says.at(m), false, u.args, u.env)}
	if !PlantLawPastItsSets {
		for _, c := range conjunctsOf(u.e.Law.In) {
			if !x.inSetByFact(c, m, u.args) {
				out = append(out, x.formula(c.at(m), true, u.args, u.env))
			}
		}
	}
	f := presburger.Or(out...)
	x.lawSaid[v] = f
	return f
}

// PlantLawPastItsSets takes a host's promise at every argument, its own or not (TestAHostsPromiseIsOfALibrarysFunction).
var PlantLawPastItsSets bool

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
//
// WHERE IT HAS NONE, AN EQUATION THAT IS SO WITH NO CONDITION IS TAKEN BY THE PRODUCTS OF THE CLAIM ITSELF, at the last attempt: `a == -p` and p·r == a·s, whose r is -s, are p·s = p·s once a is written out, and a claim of a product was refused for a name its
// factor has (kernel-2026-12-29). PlantNameInAProduct.
func (q *query) multiplied() bool {
	x := q.x
	plain := x.specs == nil
	most := 48
	if plain {
		most = 8
	}
	if plain && (PlantNameInAProduct || !q.last || x.quick) || PlantEquationUnmultiplied || q.times >= most {
		return false
	}
	ofClaim := map[string]bool{}
	if plain {
		for _, g := range q.goals {
			for n := range g.Free() {
				ofClaim[n] = true
			}
		}
	}
	// the products met, each a factor with the rest
	type part struct {
		v    string
		rest []string
	}
	var parts []part
	var names []string
	for n := range x.monos {
		if q.seen[n] && (!plain || ofClaim[n]) {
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
	for _, h := range append([]*presburger.Formula(nil), q.known.All()[1:]...) {
		if plain && h.Kind != presburger.FEq {
			continue
		}
		for _, p := range parts {
			if q.times >= most {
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
			q.known.Follows(f)
			q.sees(f)
			grew = true
		}
	}
	return grew
}

// PlantNameInAProduct multiplies none where the program has no spec, as before (TestANameInAProductIsWhatItNames).
var PlantNameInAProduct bool

// PlantEquationUnmultiplied multiplies no equation (TestALoopComputesItsSpec).
var PlantEquationUnmultiplied bool

// timesEquation is h with each equation of v in it multiplied by the rest, ok false where there is none: φ ⇒ v = l gives φ ⇒ v·w = l·w.
func (x *prover) timesEquation(h *presburger.Formula, v string, rest []string) (*presburger.Formula, bool) {
	switch h.Kind {
	case presburger.FEq:
		if h.T.Coef(v).Zero() {
			return nil, false
		}
		out := presburger.Const(0)
		k := presburger.KOf(h.T)
		w := presburger.Var(rest[0])
		for _, f := range rest[1:] {
			w = x.product(w, f)
		}
		if k.Sign() != 0 {
			out = out.Plus(w, presburger.ZBig(k))
		}
		m, ok := alone(w)
		if !ok {
			return nil, false
		}
		for _, xc := range h.T.Terms() {
			u, c := xc.X, xc.C
			out = out.Plus(x.monomial(u, m), c)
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

// SpecUse is an application of a spec inside its own equation, and the choices on the way to it, a quantifier's variable among them: one with only its first part, the domain, is for every such value.
type SpecUse struct {
	Args []*Expr
	When []*Prop
}

// Uses are a spec's applications of itself.
func (s *Spec) Uses() []SpecUse {
	var out []SpecUse
	var of func(e *Expr, when []*Prop)
	// A CONDITION IS READ FROM THE LEFT, as it is computed: in `n >= 2 && f(n - 1)` f is asked where n >= 2, for the whole is false elsewhere whatever f is there. One order for both, never b under a and a under b.
	var ofP func(p *Prop, when []*Prop)
	ofP = func(p *Prop, when []*Prop) {
		of(p.L, when)
		of(p.R, when)
		if (p.K == PForall || p.K == PExists) && !PlantConditionUnread { // an instance at each value of its domain, asked at them all
			ofP(p.Subs[0], append(slices.Clip(when), &Prop{K: PForall, X: p.X, Subs: []*Prop{True}}))
			ofP(p.Subs[1], append(slices.Clip(when), &Prop{K: PForall, X: p.X, Subs: []*Prop{p.Subs[0]}}))
			return
		}
		for i, q := range p.Subs {
			w := when
			switch {
			case PlantConditionUnread:
			case p.K == PAnd:
				w = append(slices.Clip(when), p.Subs[:i]...)
			case p.K == POr:
				w = slices.Clip(when)
				for _, b := range p.Subs[:i] {
					w = append(w, Neg(b))
				}
			}
			ofP(q, w)
		}
	}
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
			ofP(e.Cond, when)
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

// Asked is ψ under all that is on the way to the application.
func (u SpecUse) Asked(psi *Prop) *Prop {
	for i := len(u.When) - 1; i >= 0; i-- {
		if w := u.When[i]; w.K == PForall && len(w.Subs) == 1 {
			psi = &Prop{K: PForall, X: w.X, Subs: []*Prop{w.Subs[0], psi}}
		} else {
			psi = Implies(w, psi)
		}
	}
	return psi
}

// PlantConditionUnread asks a use of itself in a condition wherever the condition is (TestAFunctionOfTheLogicIsATruth).
var PlantConditionUnread bool

// At is e, and p, with variables replaced.
func (e *Expr) At(m map[string]*Expr) *Expr { return e.at(m) }
func (p *Prop) At(m map[string]*Expr) *Prop { return p.at(m) }

// specMet records an application of a spec, its value l, at the depth its chain has reached; nothing where it is under a quantifier, whose
// variable the equation would let out.
func (x *prover) specMet(n string, e *Expr, args []V, env map[string]presburger.Lin) {
	if e.Spec == nil || PlantSpecNoEquation || x.ofReals(e, args) {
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
	if u == nil || u.depth >= SpecFuel && !x.counted(u) {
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
	if of := u.e.Spec.Of; of != nil {
		m[core.ResultName] = u.e
		p := x.formula(of.at(m), false, u.args, u.env)
		if l := u.e.Spec.Laws; l != nil {
			p = presburger.Or(x.formula(l.at(m), true, u.args, u.env), p)
		}
		f = presburger.And(f, p)
	}
	if in := u.e.Spec.In; in != nil && !PlantSpecPastItsSets {
		out := []*presburger.Formula{f}
		for _, c := range conjunctsOf(in) {
			if !x.inSetByFact(c, m, u.args) {
				out = append(out, x.formula(c.at(m), true, u.args, u.env))
			}
		}
		f = presburger.Or(out...)
	}
	x.specEq[v] = f
	return f
}

// SpecCounts is the longest chain a constant argument is followed down.
const SpecCounts = 32

// counted is whether an application's falling argument is a constant near its set's least: its chain is as long as the constant and no longer, so it is followed to its end, count(t, 2, 87) its own value. Where the
// argument is a name the chain is a lemma's to follow (litspec-2026-12-19). PlantSpecFuelOfConstants stops it as any.
func (x *prover) counted(u *specUse) bool {
	i := u.e.Spec.Falls
	if i < 0 || i >= len(u.e.Args) || PlantSpecFuelOfConstants {
		return false
	}
	n, ok := x.constant(u.e.Args[i], u.args)
	return ok && n >= 0 && n <= SpecCounts
}

// constant is a term's value where it is of constants.
func (x *prover) constant(e *Expr, args []V) (int64, bool) {
	switch {
	case e == nil:
	case e.K == EConst:
		return e.N.Int64(), e.N.IsInt64()
	case e.K == EArg && e.I < len(args):
		if d := x.def[x.rep(args[e.I])]; d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KInt {
			return d.Lit.Int, true
		}
	case e.K == EAdd || e.K == ESub:
		l, ok := x.constant(e.L, args)
		r, ok2 := x.constant(e.R, args)
		if !ok || !ok2 || l > 1<<40 || l < -1<<40 || r > 1<<40 || r < -1<<40 {
			return 0, false
		}
		if e.K == ESub {
			r = -r
		}
		return l + r, true
	}
	return 0, false
}

// PlantSpecFuelOfConstants follows a constant's chain as far as a name's, as before (TestAClaimOfALiteralTable).
var PlantSpecFuelOfConstants bool

// PlantSpecPastItsSets takes a spec's equation wherever it is applied, in its parameters' sets or not (TestASpecsEquationIsOfItsSets).
var PlantSpecPastItsSets bool

func conjunctsOf(p *Prop) []*Prop {
	if p.K == PAnd {
		var out []*Prop
		for _, s := range p.Subs {
			out = append(out, conjunctsOf(s)...)
		}
		return out
	}
	return []*Prop{p}
}

// inSetByFact is whether what is known of an argument by its interval puts it in its set's end c, x >= k or x <= k, m the arguments by their parameters' names.
func (x *prover) inSetByFact(c *Prop, m map[string]*Expr, args []V) bool {
	if c.K == PForall && !PlantElementsByFactUnread {
		return x.elementsByFact(c, m, args)
	}
	if c.K != PCmp || c.L.K != EVar || c.R.K != EConst {
		return false
	}
	a := m[c.L.X]
	if a == nil {
		return false
	}
	lo, hi := a.N, a.N
	if a.K == EArg && a.I < len(args) {
		f := x.fact(args[a.I]).v
		if f.bot {
			return false
		}
		if !f.nlo {
			lo = f.lo.big()
		}
		if !f.phi {
			hi = f.hi.big()
		}
	} else if a.K != EConst {
		return false
	}
	return c.Rel == "ge" && lo != nil && lo.Cmp(c.R.N) >= 0 || c.Rel == "le" && hi != nil && hi.Cmp(c.R.N) <= 0
}

// elementsByFact is whether each entry of a table is known by what it holds to lie in the set c says, ∀ i, 0 <= i && i < len(t) : lo <= t[i] <= hi. The equation stood under that otherwise, and each
// use of it, of which a proof by the parts of a table has several, was one more case the table's own type had settled.
func (x *prover) elementsByFact(c *Prop, m map[string]*Expr, args []V) bool {
	var of string
	for _, e := range conjunctsOf(c.Subs[1]) {
		if e.K != PCmp || e.L.K != EAt || e.L.L.K != EVar || e.L.R.K != EVar || e.L.R.X != c.X || e.R.K != EConst || of != "" && of != e.L.L.X {
			return false
		}
		of = e.L.L.X
	}
	a := m[of]
	if a == nil || a.K != EArg || a.I >= len(args) {
		return false
	}
	from, below := false, false
	for _, d := range conjunctsOf(c.Subs[0]) { // of its own places, all it says anything of
		isX := func(e *Expr) bool { return e.K == EVar && e.X == c.X }
		from = from || d.K == PCmp && d.Rel == "le" && d.L.K == EConst && d.L.N.Sign() == 0 && isX(d.R) || d.K == PCmp && d.Rel == "ge" && isX(d.L) && d.R.K == EConst && d.R.N.Sign() == 0
		below = below || d.K == PCmp && d.Rel == "lt" && isX(d.L) && d.R.K == ELen && d.R.L.K == EVar && d.R.L.X == of
	}
	f := x.fact(args[a.I])
	if !from || !below || !f.hasEl || f.el.bot {
		return false
	}
	for _, e := range conjunctsOf(c.Subs[1]) {
		if e.Rel == "ge" && !f.el.nlo && f.el.lo.big().Cmp(e.R.N) >= 0 || e.Rel == "le" && !f.el.phi && f.el.hi.big().Cmp(e.R.N) <= 0 {
			continue
		}
		return false
	}
	return true
}

// PlantElementsByFactUnread asks of a table's entries what its type says each time an equation is used (TestAFunctionOfTheLogicSaysTheSetOfItsValues).
var PlantElementsByFactUnread bool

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
