package ir

import (
	"fmt"
	"github.com/hamzamez/oroboros/tally"
	"math/big"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir/known"
	"github.com/hamzamez/oroboros/presburger"
)

// WHAT A TABLE HOLDS. A read is a variable, and the axioms relate the reads there are: one index, one value (Ackermann); a store's
// table at its index is what was stored and elsewhere what was there (McCarthy); a fresh table's element its zero, a literal's one of
// its entries, a join's an arm's. A ∀ over reads is instantiated at every index there is (the array property fragment, Bradley, Manna
// and Sipma 2006). Every axiom added is true, so a refutation from some of them is one.

// the element a candidate is of
const elemVar = "@"

// contents adds the axioms of the reads and the ∀s there are, and whether there was any to add.
func (q *query) contents() bool {
	x := q.x
	before := q.known.Len()
	var rs []*read
	if len(q.seen) < len(x.order) { // THE READS OF THE QUESTION, and not of the program: every question walked them all, a tenth of a program's compile (modular-2026-12-26)
		var at []int
		for n := range q.seen {
			if i, ok := x.at[n]; ok {
				at = append(at, i)
			}
		}
		sort.Ints(at)
		for _, i := range at {
			rs = append(rs, x.reads[x.order[i]])
		}
	} else {
		for _, n := range x.order {
			if q.seen[n] {
				rs = append(rs, x.reads[n])
			}
		}
	}
	// PAST SO MANY READS nothing more is read; at the last attempt more, and those there are are compared first, t[i] and t[j] one value where i = j: a claim
	// was refused by values that gave t two at one index (preorderlaw-2026-12-12). PlantPlacesFew.
	if len(rs) > 60 && x.places() == 24 {
		return false
	}
	full := len(rs) > mostReads
	if full { // compared in pairs, so as many as are compared: a claim of nine digits in twenty-seven lines read a thousand and had a million pairs
		rs = rs[:mostReads]
	}
	syms := q.symbols()
	old := q.early
	if q.round < 2 {
		old = syms
		q.early = syms
	}
	q.round++
	for _, r := range rs {
		if !q.read[r.name] {
			q.read[r.name] = true
			q.defined(r)
		}
	}
	for i, a := range rs {
		for _, b := range rs[:i] {
			if a.t != b.t {
				continue
			}
			k := a.name + "=" + b.name
			if d, ok := number(a.i.Add(b.i, -1)); q.read[k] || ok && d.Sign() != 0 {
				continue
			}
			q.read[k] = true
			same := presburger.EqF(presburger.Var(a.name).Add(presburger.Var(b.name), -1))
			q.add(known.Always(presburger.Or(presburger.Not(presburger.EqF(a.i.Add(b.i, -1))), same)))
		}
	}
	var ds []division
	for _, d := range x.divs {
		if q.seen[d.q] || q.seen[d.r] {
			ds = append(ds, d)
		}
	}
	for i, a := range ds {
		for _, b := range ds[:i] {
			k := a.q + "=" + b.q
			if a.kind != b.kind || a.k.Cmp(b.k) != 0 || q.read[k] || i > 12 {
				continue
			}
			q.read[k] = true
			q.add(known.Always(presburger.Or(presburger.Not(presburger.EqF(a.a.Add(b.a, -1))), presburger.And(
				presburger.EqF(presburger.Var(a.q).Add(presburger.Var(b.q), -1)), presburger.EqF(presburger.Var(a.r).Add(presburger.Var(b.r), -1))))))
		}
	}
	q.galois()
	q.grows()
	q.members()
	if full {
		return false
	}
	for _, s := range x.sch {
		if x.Trace != nil && q.seen["?"+s.proxy] {
			var rt []V
			for _, r := range rs {
				rt = append(rt, r.t)
			}
			x.Trace(fmt.Sprint("SCH ", s.proxy, " ", s.x, " args ", s.args, " reads of ", rt, " at ", x.matching(s, rs, syms, old, q.seen)))
		}
		// OF PAIRS, ∀ p ∀ q, is for a claim: a candidate of the invariants' search is a bound of one value, asked by the thousand, and `r` in order is
		// a fact of every two of its elements (a sort's promise kept in scope made freq 2.3 times slower to compile). PlantPairsSearched.
		if !q.seen[s.mark] || x.quick && !PlantPairsSearched && nested(s.body) || q.lawSchema(s) { // a licensed comparator's law: the rank makes its instances needless
			continue
		}
		var terms []askedAt
		few := false
		if q.whole {
			terms, few = x.wholeSides(s, q.written(syms), q.equations())
		} else if !q.lawed {
			vars, _, ok := x.lawPats(s) // one variable has no combinations
			q.lawed = ok && len(vars) > 1
		}
		if !few {
			terms = x.matching(s, rs, syms, old, q.seen)
		}
		for _, i := range terms {
			k := s.proxy + "@" + i.l.String()
			if q.read[k] || q.known.Len() > q.x.pool() || i.gen > SpecFuel && !PlantFuelRefilled {
				continue
			}
			q.read[k] = true
			e := extend(s.env, s.x, i.l)
			done := x.reading(s.state)
			deep := x.specDepth
			if !PlantFuelRefilled {
				x.specDepth = i.gen + 1
			}
			InstancesMade.Inc()
			dom := x.formula(s.dom, true, s.args, e)
			was := x.ofGoal
			x.ofGoal = s.goal
			body := x.formula(s.body, s.neg, s.args, e)
			x.ofGoal = was
			x.specDepth = deep
			done()
			if few {
				q.ofLaw(body)
			}
			q.add(known.Always(presburger.Or(presburger.Not(presburger.Prop(s.proxy)), dom, body))) // where ∀ is so, an instance is; the name of ∀ is known at its own place
		}
	}
	return q.known.Len() > before
}

// members is what a table's set of elements is, elems(t) = {t[k] : k ∈ 0..len(t) - 1} (ADR 0231): what is so of each of t's elements is so of a member, so that a sort's answer holds no element but what it was given bounds each of them.
//
//	∀ k ∈ D : P(t[k])   v ∈ elems(t[lo:hi])   gives   ∃ k ∈ lo..hi - 1 : k ∈ D ⇒ P(v)
//
// where P speaks of k by t[k] alone. The place is a number and no read of t is made: v = t[k] said as an equation is a read more, equal or not to each of the others, and each a member again, and sort.by's own proof went from 4 seconds to more than 100.
// So what ties an element to its place, t[k] = u[k], is not carried over: it is no property of the element. PlantMembersOpaque.
func (q *query) members() {
	x := q.x
	if PlantMembersOpaque {
		return
	}
	for _, n := range x.symOrder {
		t, ok := x.elemsOf[n]
		if !ok || !q.seen[n] {
			continue
		}
		as := x.syms[n].as
		v, lo, hi := as[0], presburger.Const(0), x.length(t) // elems(t), and elems(t[lo:hi])
		if len(as) == 3 {
			lo, hi, v = as[0], as[1], as[2]
		}
		if r := x.reads[only(v)]; r != nil && r.t == x.rep(t) && len(as) == 1 {
			continue // an element of t's own, of which each is known already
		}
		is := presburger.EqF(presburger.Var(n).Add(presburger.Const(1), -1))
		key := "∈" + n
		k := presburger.Var(key) // its place
		if !q.read[key] {
			q.read[key] = true
			x.vars[key] = &pvar{v: -1, free: true}
			q.said(t, presburger.Implies(is, presburger.And(append(ofTable(x.elements(t), v), presburger.Ge(k.Add(lo, -1)), presburger.Ge(hi.Add(k, -1).Add(presburger.Const(1), -1)))...)))
		}
		// WHAT IS KNOWN OF t BY HOW IT WAS MADE: a member of set(t, i, w) is w, or t's at another place; of a table written out, the one written there.
		var not []*presburger.Formula // the member is no element so far, k = i for a store at i
		for depth := 0; depth < 32; depth++ {
			t = x.rep(t)
			for _, s := range x.sch {
				at := key + "@" + strconv.Itoa(depth) + "@" + s.proxy
				// A FACT OF ONE VARIABLE, and no instance of a fact of several: an order's law, ∀ u ∀ v ∀ w, is met at each pair already, and said again of each member it was 11,000 formulas of sort.by's own proof and a second of every program that sorts by a
				// comparator, for no claim (postings-2026-12-22). PlantMembersOfPairs.
				if !q.seen[s.mark] || s.neg || q.read[at] || len(s.env) > 0 && !PlantMembersOfPairs {
					continue
				}
				body, ok := x.ofElement(s, t)
				if !ok {
					continue
				}
				q.read[at] = true
				MembersSaid.Inc()
				e := extend(extend(s.env, s.x, k), elementVar, v)
				done := x.reading(s.state)
				f := presburger.Or(append(slices.Clone(not), presburger.Not(is), presburger.Not(presburger.Prop(s.proxy)), x.formula(s.dom, true, s.args, e), x.formula(body, false, s.args, e))...)
				done()
				q.said(t, f)
			}
			d := x.def[t]
			if d == nil || PlantMembersUnmade {
				break
			}
			say := func(f *presburger.Formula) {
				if at := key + "@" + strconv.Itoa(depth); !q.read[at] {
					q.read[at] = true
					q.said(t, presburger.Or(append(slices.Clone(not), presburger.Not(is), f)...))
				}
			}
			eq := func(l presburger.Lin) *presburger.Formula { return presburger.EqF(v.Add(l, -1)) }
			if d.Op == OSet && len(d.Args) == 3 && asNumber(x.f.Types[d.Args[2]]) {
				if !x.f.spared[d] {
					here := presburger.EqF(k.Add(x.lin(d.Args[1]), -1))
					say(presburger.Implies(here, eq(x.lin(d.Args[2]))))
					not = append(not, here)
				}
				t = d.Args[0]
				continue
			}
			if d.Op == ONew {
				say(eq(presburger.Const(0)))
			}
			if d.Op == OArray && len(d.Args) <= 32 && len(d.Args) > 0 && asNumber(x.f.Types[d.Args[0]]) {
				var ds []*presburger.Formula
				for i, a := range d.Args {
					ds = append(ds, presburger.And(presburger.EqF(k.Add(presburger.Const(int64(i)), -1)), eq(x.lin(a))))
				}
				say(presburger.Or(ds...))
			}
			break
		}
	}
}

// PlantMembersOfPairs says of a member each instance of a fact of several variables too (TestASortedTableHoldsWhatItWasGiven).
var PlantMembersOfPairs bool

// MembersSaid counts what is said of members, for that test.
var MembersSaid tally.N

// InstancesMade counts what a ∀ was asked at, for a test of what a matcher's fault costs: some refuse nothing and take a hundred times the work.
var InstancesMade tally.N

// PlantMembersUnmade says of a member nothing its table's making says (TestASortedTableHoldsWhatItWasGiven).
var PlantMembersUnmade bool

// elementVar is the variable an element stands for in ofElement's formula, a name no program writes.
const elementVar = "∈"

// elements are the numbers t's elements are among, as far as its set says.
func (x *prover) elements(t V) iv {
	if e := x.fact(x.rep(t)); e.hasEl && !e.el.bot {
		return e.el
	}
	return ivTop
}

// ofElement is a ∀'s body as a property of t's element, each t[k] the element, where it speaks of k by t[k] alone and of no other quantifier's variable; ok is false where it is no such property, or says only that t's elements are t's.
func (x *prover) ofElement(s *schema, t V) (out *Prop, ok bool) {
	t = x.rep(t)
	met := false
	ok = true
	var ex func(e *Expr) *Expr
	var pr func(p *Prop) *Prop
	ex = func(e *Expr) *Expr {
		if e == nil {
			return nil
		}
		if e.K == EAt && e.L.K == EArg && e.R.K == EVar && e.R.X == s.x && x.rep(s.args[e.L.I]) == t {
			met = true
			return &Expr{K: EVar, X: elementVar}
		}
		if e.K == EVar && e.X == s.x || e.K == ESym && e.X == core.ElemsName {
			ok = false
		}
		c := *e
		c.L, c.R, c.Cond, c.Args = ex(e.L), ex(e.R), pr(e.Cond), nil
		for _, a := range e.Args {
			c.Args = append(c.Args, ex(a))
		}
		return &c
	}
	pr = func(p *Prop) *Prop {
		if p == nil {
			return nil
		}
		if nested(p) {
			ok = false
			return p
		}
		c := *p
		c.L, c.R, c.Subs = ex(p.L), ex(p.R), nil
		for _, q := range p.Subs {
			c.Subs = append(c.Subs, pr(q))
		}
		return &c
	}
	out = pr(s.body)
	return out, ok && met
}

// only is the variable a term is, "" where it is more.
func only(l presburger.Lin) string {
	if ts := l.Terms(); len(ts) == 1 && ts[0].C.Is1() && l.Konst().Zero() {
		return ts[0].X
	}
	return ""
}

// PlantMembersOpaque leaves elems(t) a symbol nothing is known of (TestASortedTableHoldsWhatItWasGiven).
var PlantMembersOpaque bool

// galois is the quotient's own law at the numbers a quotient by an unknown is compared with: for a ≥ 0 and b > 0, m ≤ a / b exactly where m·b ≤ a, ⌊· / b⌋ being the right adjoint of · b. A product of two unknowns is
// no linear term, but m is a number wherever the quotient is compared with one, and m·b is one: that a digit of a long division is a digit, (r·B + d) / k < B, is then r·B + d < B·k, which r < k and d < B give.
// PlantQuotientUnbounded.
func (q *query) galois() {
	x := q.x
	met := false
	for _, n := range x.quots {
		met = met || q.seen[n]
	}
	if !met || PlantQuotientUnbounded {
		return
	}
	for i := 0; i < q.known.Len(); i++ {
		if i > 200 {
			return
		}
		x.compared(q.known.All()[i], func(n string, m *big.Int) {
			s, ok := x.syms[n]
			if !ok || s.f != "#div" || len(s.as) != 2 || m.Sign() <= 0 {
				return
			}
			key := "galois@" + n + "@" + m.String()
			if q.read[key] {
				return
			}
			q.read[key] = true
			a, b, M := s.as[0], s.as[1], presburger.ZBig(m)
			least := presburger.Ge(presburger.Var(n).Add(presburger.ConstBig(m), -1))
			times := presburger.Ge(a.Plus(b, M.Neg()))
			q.add(known.Always(presburger.Implies(presburger.And(presburger.Ge(a), presburger.Ge(b.Add(presburger.Const(1), -1))), presburger.Iff(least, times))))
		})
	}
}

// galoisAt is the same law at the terms a quotient is compared with: t ≤ a / b exactly where t·b ≤ a, for t of unknowns, the product a symbol. h·m / w ≤ h, m ≤ w, is refuted from h + 1 ≤ h·m / w, that is (h + 1)·w ≤ h·m, by
// grows. Of a claim alone, and of so many terms: each brings a product, whose own facts are a dozen. PlantQuotientAgainstNumbers.
func (q *query) galoisAt() {
	x := q.x
	met := false
	for _, n := range x.quots {
		met = met || q.seen[n]
	}
	if !met || x.quick || PlantQuotientAgainstNumbers {
		return
	}
	ask := func(h *presburger.Formula, goal bool) {
		x.against(h, true, goal, func(n string, t presburger.Lin) {
			s, ok := x.syms[n]
			if !ok || s.f != "#div" || len(s.as) != 2 || q.met >= mostAgainst || s.as[0].Len() == 1 && t.Len() == 1 && s.as[0].Terms()[0].X == t.Terms()[0].X {
				return // or against its own dividend, which it is below
			}
			key := "galois@" + n + "@" + t.String()
			if q.read[key] {
				return
			}
			q.read[key] = true
			q.met++
			a, b := s.as[0], s.as[1]
			least := presburger.Ge(presburger.Var(n).Add(t, -1))
			p := x.arith(OMul, b, t)
			q.prod(p)
			times := presburger.Ge(a.Add(p, -1))
			q.add(known.Always(presburger.Implies(presburger.And(presburger.Ge(a), presburger.Ge(b.Add(presburger.Const(1), -1))), presburger.Iff(least, times))))
			// and of a quotient compared with another by the same divisor, what the other is: p·b ≤ c < p·b + b of p = c / b, the law at p itself
			for _, xc := range t.Terms() {
				o, key := x.syms[xc.X], "euclid@"+xc.X
				if o.f != "#div" || len(o.as) != 2 || o.as[1].String() != b.String() || q.read[key] {
					continue
				}
				q.read[key] = true
				pb := x.arith(OMul, b, presburger.Var(xc.X))
				q.prod(pb)
				rest := o.as[0].Add(pb, -1) // c − p·b
				q.add(known.Always(presburger.Implies(presburger.And(presburger.Ge(o.as[0]), presburger.Ge(b.Add(presburger.Const(1), -1))),
					presburger.And(presburger.Ge(rest), presburger.Ge(b.Add(rest, -1).Add(presburger.Const(1), -1))))))
			}
		})
	}
	for _, h := range q.goals {
		ask(h, true)
	}
	for i := 0; i < q.known.Len() && q.met < mostAgainst; i++ {
		ask(q.known.All()[i], false)
	}
}

// prod notes the products a term is of, and those its factors and a quotient's dividend are, as ones the question is about.
func (q *query) prod(l presburger.Lin) {
	for _, xc := range l.Terms() {
		s, ok := q.x.syms[xc.X]
		if !ok || s.f != "#mul" && s.f != "#div" || slices.Contains(q.prods, xc.X) || len(q.prods) > 4*mostProducts {
			continue
		}
		if s.f == "#mul" {
			q.prods = append(q.prods, xc.X)
			if p, ok := q.x.polys[xc.X]; ok { // and its monomials
				q.prod(p)
			}
		}
		for _, a := range s.as {
			q.prod(a)
		}
	}
}

// mostAgainst is how many terms a question's quotients are asked at.
const mostAgainst = 8

// against gives f each quotient a formula compares with a term of unknowns, and the least term the one side says it is at least: v ≥ t, or v ≤ t − 1. A goal is read whole; of what is known, what is so outright, and any equation, which a
// choice's arm gives its value by. The axioms are implications, and what their premises compare is no question of the program's: read, they brought a product for each, and each product its own axioms (shrink-2026-12-20).
func (x *prover) against(h *presburger.Formula, as, goal bool, f func(v string, t presburger.Lin)) {
	switch h.Kind {
	case presburger.FGe, presburger.FEq:
		if n := h.T.Len(); n < 2 || n > 4 {
			return
		}
		for _, xc := range h.T.Terms() {
			if !xc.C.Abs().Is1() || x.syms[xc.X].f != "#div" {
				continue
			}
			v := presburger.Var(xc.X)
			if xc.C.Sign() > 0 { // v + u ≥ 0
				f(xc.X, v.Add(h.T, -1))
			} else { // u − v ≥ 0
				f(xc.X, h.T.Add(v, 1).Add(presburger.Const(1), 1))
			}
		}
	case presburger.FNot:
		x.against(h.Xs[0], !as, goal, f)
	case presburger.FAnd, presburger.FOr:
		for _, g := range h.Xs {
			if goal || (h.Kind == presburger.FAnd) == as || g.Kind == presburger.FEq && as {
				x.against(g, as, goal, f)
			}
		}
	}
}

// PlantQuotientAgainstNumbers asks a quotient's law at numbers alone (TestAProductGrowsWithItsFactor).
var PlantQuotientAgainstNumbers bool

// grows is that a product grows with its factor: for c ≥ 0, a ≤ b gives c·a ≤ c·b, and a < b gives c·a + c ≤ c·b. It is the products of two known inequalities, c ≥ 0 with b − a ≥ 0 and with b − a − 1 ≥ 0, linear in the two
// products where both are in the question already (Handelman 1988's certificate at degree two; the reformulation of Sherali and Adams 1990, and `nlinarith`'s step), and so asked of those alone. A product is else a symbol, which
// knows its ends (envelope) and not what another product of its factor is. PlantProductsApart.
func (q *query) grows() {
	q.galoisAt()
	x := q.x
	if x.quick || PlantProductsApart {
		return
	}
	for _, h := range q.goals {
		for _, n := range x.symbols(h) {
			q.prod(presburger.Var(n))
		}
	}
	var ps []string // the question's own first
	for _, n := range q.prods {
		if q.seen[n] && len(ps) < mostProducts {
			ps = append(ps, n)
		}
	}
	for _, n := range x.symOrder {
		if q.seen[n] && x.syms[n].f == "#mul" && len(x.syms[n].as) == 2 && len(ps) < mostProducts && !slices.Contains(ps, n) {
			ps = append(ps, n)
		}
	}
	q.undone(ps)
	bound := q.bounded()
	q.within(ps, bound)
	natural := map[string]bool{} // the factors known to be no negative number: a law of another has a premise nothing gives, and is a case of the search and no more (the wrong cube's refusal made 20 times the rows)
	for _, p := range ps {
		for _, c := range x.syms[p].as {
			natural[c.String()] = x.natural(c, bound)
		}
	}
	for i, p := range ps {
		for _, r := range ps[:i] {
			key := "grows@" + p + "@" + r
			if q.read[key] {
				continue
			}
			q.read[key] = true
			s, t := x.syms[p].as, x.syms[r].as
			for j := 0; j < 4; j++ {
				c, a, b := s[j&1], s[1-j&1], t[1-j>>1]
				if c.String() != t[j>>1].String() || !natural[c.String()] {
					continue
				}
				d := b.Add(a, -1)
				if _, ok := number(d); ok { // the expansion says it
					continue
				}
				up := presburger.Var(r).Add(presburger.Var(p), -1) // c·b − c·a
				for _, w := range []struct{ d, up presburger.Lin }{{d, up}, {d.Scale(-1), up.Scale(-1)}} {
					q.add(known.Always(presburger.Implies(presburger.And(presburger.Ge(c), presburger.Ge(w.d)), presburger.Ge(w.up))))
					q.add(known.Always(presburger.Implies(presburger.And(presburger.Ge(c), presburger.Ge(w.d.Add(presburger.Const(1), -1))), presburger.Ge(w.up.Add(c, -1)))))
				}
				break
			}
		}
	}
}

// undone is what a quotient times its own divisor is: for a ≥ 0 and b > 0, 0 ≤ a − (a / b)·b < b, Euclid's division. galoisAt asks a quotient at the terms it is compared with, and `m = x / n; m * n <= x` compares the product and never the quotient.
// So it is asked where a product of the question has a quotient for one factor and that quotient's divisor for the other. PlantQuotientNotUndone.
func (q *query) undone(ps []string) {
	x := q.x
	if PlantQuotientNotUndone {
		return
	}
	for _, p := range ps {
		s := x.syms[p].as
		if len(s) != 2 {
			continue
		}
		for j, l := range s {
			if l.Len() != 1 || l.String() != presburger.Var(l.Terms()[0].X).String() {
				continue
			}
			n := l.Terms()[0].X
			d, key := x.syms[n], "euclid@"+n
			if d.f != "#div" || len(d.as) != 2 || d.as[1].String() != s[1-j].String() || q.read[key] {
				continue
			}
			q.read[key] = true
			a, b := d.as[0], d.as[1]
			rest := a.Add(presburger.Var(p), -1)
			q.add(known.Always(presburger.Implies(presburger.And(presburger.Ge(a), presburger.Ge(b.Add(presburger.Const(1), -1))),
				presburger.And(presburger.Ge(rest), presburger.Ge(b.Add(rest, -1).Add(presburger.Const(1), -1))))))
		}
	}
}

// PlantQuotientNotUndone says nothing of a quotient times its divisor (TestAProductGrowsWithItsFactor).
var PlantQuotientNotUndone bool

// within is grows where the other factor is a number: for c ≥ 0, a ≤ N gives c·a ≤ N·c, of each bound N of a factor the question states. The envelope has it of the bounds the intervals know, which are of a value where it is made; a guard's
// is the question's, `w > 2^16 -> … else` (shrink-2026-12-20). PlantGuardsBoundNoProduct.
func (q *query) within(ps []string, bound map[string]*[2]*big.Int) {
	x := q.x
	if PlantGuardsBoundNoProduct {
		return
	}
	for _, p := range ps {
		s := x.syms[p].as
		for j := range s {
			a, c := s[j], s[1-j]
			if a.Len() != 1 || a.String() != presburger.Var(a.Terms()[0].X).String() || !x.natural(c, bound) {
				continue
			}
			b := bound[a.Terms()[0].X]
			if b == nil {
				continue
			}
			for side, n := range b {
				key := fmt.Sprint("within@", p, "@", j, "@", n, side)
				if n == nil || q.read[key] {
					continue
				}
				q.read[key] = true
				in, up := presburger.ConstBig(n).Add(a, -1), presburger.Const(0).Plus(c, presburger.ZBig(n)).Add(presburger.Var(p), -1) // N − a, N·c − a·c
				if side == 0 {
					in, up = in.Scale(-1), up.Scale(-1)
				}
				q.add(known.Always(presburger.Implies(presburger.And(presburger.Ge(c), presburger.Ge(in)), presburger.Ge(up))))
			}
		}
	}
}

// bounded is the numbers the question's variables are known outright to be at least and at most.
func (q *query) bounded() map[string]*[2]*big.Int {
	of := map[string]*[2]*big.Int{}
	for _, h := range q.known.All() { // each looked at, a program's guard being anywhere among them, and most put by at a glance
		q.x.bounds(h, true, func(v string, n *big.Int, upper bool) {
			b := of[v]
			if b == nil {
				b = &[2]*big.Int{}
				of[v] = b
			}
			switch {
			case upper && (b[1] == nil || n.Cmp(b[1]) < 0):
				b[1] = n
			case !upper && (b[0] == nil || n.Cmp(b[0]) > 0):
				b[0] = n
			}
		})
	}
	return of
}

// natural is whether a linear term is known to be no negative number: by the intervals of its variables and the bounds the question states.
func (x *prover) natural(c presburger.Lin, bound map[string]*[2]*big.Int) bool {
	least := new(big.Int).Set(presburger.KOf(c))
	for _, xc := range c.Terms() {
		side := 0 // a coefficient above 0 takes the variable's least
		if xc.C.Sign() < 0 {
			side = 1
		}
		var end *big.Int
		if lo, hi, ok := x.ends(presburger.Var(xc.X)); ok {
			end = []*big.Int{lo, hi}[side]
		}
		if b := bound[xc.X]; b != nil && b[side] != nil && (end == nil || (b[side].Cmp(end) > 0) == (side == 0)) {
			end = b[side]
		}
		k := xc.C.Big()
		if end == nil || k == nil {
			return false
		}
		least.Add(least, new(big.Int).Mul(k, end))
	}
	return least.Sign() >= 0
}

// bounds gives f each number a variable is known to be at most or at least by a formula, taken as it is or negated: a bound inside a disjunction is known of nothing.
func (x *prover) bounds(h *presburger.Formula, as bool, f func(v string, n *big.Int, upper bool)) {
	switch h.Kind {
	case presburger.FGe, presburger.FEq:
		if h.T.Len() != 1 || h.Kind == presburger.FEq && !as {
			return
		}
		one := big.NewInt(1)
		for _, xc := range h.T.Terms() {
			if !xc.C.Abs().Is1() {
				return
			}
			k := presburger.KOf(h.T)
			up := xc.C.Sign() < 0 // k − v ≥ 0, or v + k ≥ 0
			n := new(big.Int).Set(k)
			if !up {
				n.Neg(n)
			}
			if h.Kind == presburger.FEq {
				f(xc.X, n, true)
				f(xc.X, n, false)
				return
			}
			if !as { // ¬(v ≤ n) is v ≥ n + 1
				if up {
					n.Add(n, one)
				} else {
					n.Sub(n, one)
				}
				up = !up
			}
			f(xc.X, n, up)
		}
	case presburger.FNot:
		for _, g := range h.Xs {
			x.bounds(g, !as, f)
		}
	case presburger.FAnd, presburger.FOr:
		if (h.Kind == presburger.FOr) == as {
			return
		}
		for _, g := range h.Xs {
			x.bounds(g, as, f)
		}
	}
}

// PlantGuardsBoundNoProduct bounds a product by its factors' intervals alone (TestAProductGrowsWithItsFactor).
var PlantGuardsBoundNoProduct bool

// mostProducts is how many of a question's products are compared.
const mostProducts = 12

// PlantProductsApart compares no two products (TestAProductGrowsWithItsFactor).
var PlantProductsApart bool

// PlantQuotientUnbounded keeps a quotient by an unknown between 0 and its dividend, and no more (TestADigitOfALongDivisionIsADigit).
var PlantQuotientUnbounded bool

// compared gives f each variable a formula compares with a number, and the least number the one side says it is at least: v ≥ m, or v ≤ m − 1.
func (x *prover) compared(h *presburger.Formula, f func(v string, m *big.Int)) {
	switch h.Kind {
	case presburger.FGe, presburger.FEq:
		if h.T.Len() != 1 {
			return
		}
		one := big.NewInt(1)
		for _, xc := range h.T.Terms() {
			v, c := xc.X, xc.C
			k := presburger.KOf(h.T)
			if !c.Abs().Is1() {
				return
			}
			if c.Sign() < 0 || h.Kind == presburger.FEq { // v ≤ k, or v = ±k
				f(v, new(big.Int).Add(new(big.Int).Abs(k), one))
			}
			if c.Sign() > 0 || h.Kind == presburger.FEq {
				f(v, new(big.Int).Abs(k))
			}
		}
	case presburger.FNot, presburger.FAnd, presburger.FOr:
		for _, g := range h.Xs {
			x.compared(g, f)
		}
	}
}

// indices are the terms a ∀ is instantiated at: what is read at, and what a hypothesis's own variable is.
func (x *prover) indices(rs []*read, syms []sym, seen map[string]bool) []presburger.Lin {
	var out []presburger.Lin
	had := map[string]bool{}
	add := func(l presburger.Lin) {
		if k := l.String(); !had[k] && len(out) < x.places() {
			had[k] = true
			out = append(out, l)
		}
	}
	for _, r := range rs {
		add(r.i)
	}
	for _, s := range syms {
		for _, a := range s.as {
			add(a)
		}
	}
	for _, n := range x.skolems {
		if seen[n] {
			add(presburger.Var(n))
		}
	}
	return out
}

// defined is what a read's table says of it, each thing where the table was made (said).
func (q *query) defined(r *read) {
	x := q.x
	v := presburger.Var(r.name)
	say := func(f *presburger.Formula) { q.said(r.t, f) }
	for _, c := range x.tabs[r.t] {
		if !c.dead && !q.off[c] {
			if c.row != nil {
				q.rowAt(c, r)
				continue
			}
			x.assumes(c)
			say(c.of(r.i, v, x.length(r.t), nil))
		}
	}
	if l := x.param[r.t]; l != nil {
		q.framed(l, r, true)
	}
	s := x.def[r.t]
	if s == nil {
		return
	}
	eq := func(l presburger.Lin) *presburger.Formula { return presburger.EqF(v.Add(l, -1)) }
	bits := isBits(x.f.Types[r.t]) && !PlantTruthReadOpaque
	holds := func(a V) bool { return asNumber(x.f.Types[a]) || bits && x.f.Types[a] == "bool" }
	// is says the element is the value a: a number's equation, and for a truth value that it is 1 where a is true
	is := func(a V) *presburger.Formula {
		if asNumber(x.f.Types[a]) {
			return eq(x.lin(a))
		}
		return presburger.Iff(presburger.Ge(v.Add(presburger.Const(1), -1)), x.truthOf(a))
	}
	switch s.Op {
	case OSet:
		if x.f.spared[s] {
			say(eq(x.read(s.Args[0], r.i)))
			return
		}
		if !holds(s.Args[2]) {
			return
		}
		j := x.lin(s.Args[1])
		d := r.i.Add(j, -1)
		if n, ok := number(d); ok {
			if n.Sign() == 0 {
				say(is(s.Args[2]))
				return
			}
			// every store of the chain is then a constant away from i: the one at i, or none, is known now, not a round a store
			if chain, below := x.storeChain(s); len(chain) > 1 && !PlantStoresOneAtATime {
				for _, c := range chain[1:] {
					if m, ok := number(r.i.Add(x.lin(c.Args[1]), -1)); ok && m.Sign() == 0 {
						say(is(c.Args[2]))
						return
					}
				}
				say(eq(x.read(below, r.i)))
				return
			}
			say(eq(x.read(s.Args[0], r.i)))
			return
		}
		// A CHAIN OF STORES TO DISTINCT PLACES IS ONE STORE OF SEVERAL (McCarthy's axiom, read through at once): where the stores
		// below this one write indices that differ from each other by nonzero constants, at most one is i, so the read is the value
		// stored there or, at none, the table below them all, one disjunction of n + 1 cases. Read one store at a time, each level was a
		// disjunction asked in a round of its own, and eight letters a group written to 8h, …, 8h + 7 were eight rounds deep, past
		// what an attempt spreads (base32's encoder, storechain-2026-12-21). PlantStoresOneAtATime.
		if chain, below := x.storeChain(s); len(chain) > 1 && !PlantStoresOneAtATime {
			var cases, none []*presburger.Formula
			for _, c := range chain {
				at := presburger.EqF(r.i.Add(x.lin(c.Args[1]), -1))
				cases = append(cases, presburger.And(at, is(c.Args[2])))
				none = append(none, presburger.Not(at))
			}
			cases = append(cases, presburger.And(append(none, eq(x.read(below, r.i)))...))
			say(presburger.Or(cases...))
			return
		}
		at := presburger.EqF(d)
		say(presburger.Or(presburger.And(at, is(s.Args[2])), presburger.And(presburger.Not(at), eq(x.read(s.Args[0], r.i)))))
	case OInsert:
		q.inserted(s, r)
	case OCopyMap:
		say(eq(x.read(s.Args[0], r.i)))
	case OTabulate:
		b := s.Sub[0]
		if b.T != TYield || len(b.Args) != 1 || !holds(b.Args[0]) {
			return
		}
		if !asNumber(x.f.Types[b.Args[0]]) {
			f, ok := x.truthOf(b.Args[0]).Terms(func(l presburger.Lin) (presburger.Lin, bool) { return x.instance(l, b, r.i) })
			if PlantTruthOfAnyIndex {
				f, ok = x.truthOf(b.Args[0]), true
			}
			if ok {
				out := presburger.Or(presburger.Ge(r.i.Scale(-1).Add(presburger.Const(1), -1)), presburger.Ge(r.i.Add(x.lin(s.Args[0]), -1)))
				say(presburger.Or(out, presburger.Iff(presburger.Ge(v.Add(presburger.Const(1), -1)), f)))
			}
			return
		}
		x.made = &[]madeAt{}
		l, ok := x.instance(x.lin(b.Args[0]), b, r.i)
		out := presburger.Or(presburger.Ge(r.i.Scale(-1).Add(presburger.Const(1), -1)), presburger.Ge(r.i.Add(x.lin(s.Args[0]), -1)))
		if ok {
			say(presburger.Or(out, eq(l)))
			for _, f := range x.promisesAt(b, r.i) {
				if PlantPromisePastTheTable {
					out = presburger.Or()
				}
				say(presburger.Or(out, f))
			}
		}
		x.made = nil
	case OThe:
		if x.f.spared[s] {
			say(eq(x.read(s.Args[0], r.i)))
		}
	case ONew:
		say(eq(presburger.Const(0)))
	case OZero:
		if PlantUnchosenSaid {
			say(eq(presburger.Const(0)))
		}
	case OArray:
		if len(s.Args) == 0 || len(s.Args) > 32 || !holds(s.Args[0]) {
			return
		}
		var ds []*presburger.Formula
		for k, a := range s.Args {
			ds = append(ds, presburger.And(presburger.EqF(r.i.Add(presburger.Const(int64(k)), -1)), is(a)))
		}
		out := presburger.Or(presburger.Ge(r.i.Scale(-1).Add(presburger.Const(1), -1)), presburger.Ge(r.i.Add(presburger.Const(int64(len(s.Args))), -1)))
		say(presburger.Or(append(ds, out)...))
	case OGlobal:
		// a table of constants as static data reads as the `array` of its constants does (consttables-research)
		xs, ok := GlobalInts(s)
		if !ok || len(xs) == 0 || len(xs) > 32 || PlantGlobalFactsDeclared {
			return
		}
		var ds []*presburger.Formula
		for k, c := range xs {
			ds = append(ds, presburger.And(presburger.EqF(r.i.Add(presburger.Const(int64(k)), -1)), eq(presburger.ConstZ(presburger.ZBig(c)))))
		}
		out := presburger.Or(presburger.Ge(r.i.Scale(-1).Add(presburger.Const(1), -1)), presburger.Ge(r.i.Add(presburger.Const(int64(len(xs))), -1)))
		say(presburger.Or(append(ds, out)...))
	case OIf, OLoop:
		if q.withinLoop(s) { // a loop's exit is not read inside its body (withinLoop)
			return
		}
		if s.Op == OLoop {
			q.framed(s, r, false)
		}
		q.joined(s)
		n := 0
		x.exits(s, func(e *Region, _ *Region) {
			p := presburger.Prop(exitName(s, n))
			n++
			if k := x.nth[r.t]; k < len(e.Args) && !x.unchosen(e.Args[k]) {
				say(presburger.Or(presburger.Not(p), eq(x.read(e.Args[k], r.i))))
			}
		})
	}
}

// joined adds what a choice or a loop ended with, WHERE IT WAS COME TO (ADR 0239, carried-research §2.3: a fact holds where its derivation does). On the way to the point it was. A table or a truth value may be from either arm
// of a choice, and a question of it speaks of what each arm did: the loop in the arm not taken ended with nothing, and what it would have ended with, its invariants and all they say of what stands outside it, is no fact here.
// Taken as one, `t = if q > 5 { … loop … i < q … } else { … }; assert t[0] < 0 || q > 0` was accepted, and a division by the q it was not true of, from 2026-12-01 (reached-2026-12-14).
func (q *query) joined(s *Stmt) {
	f := q.x.joined(s, q.depth)
	if PlantJoinAnywhere {
		q.add(known.Always(f))
		return
	}
	q.add(q.x.of(s.Res[0], f))
}

// said is f of what table t holds, known where t was made. A table had no place, and what the loop of an arm not taken had kept of its table's elements was known of them anywhere: they are no one's elements there, and two things said of them that no table can be, one more than 5 and less than a length, made anything true (holds-2026-12-14).
func (q *query) said(t V, f *presburger.Formula) {
	if PlantTableAnywhere {
		q.add(known.Always(f))
		return
	}
	q.add(q.x.of(t, f))
}

// PlantJoinAnywhere takes what a statement ended with as known whether it was come to or not (TestALoopNotComeToSaysNothing). PlantTableAnywhere, what a table holds (TestATableNotMadeSaysNothing).
var PlantJoinAnywhere, PlantTableAnywhere bool

// came is region r's being come to, where its statement s was: that s was left by an exit that is in it; never, where s has no exits or no name for them.
func (x *prover) came(s *Stmt, r *Region) func() *presburger.Formula {
	return func() *presburger.Formula {
		var ways []*presburger.Formula
		if s != nil && (s.Op == OIf || s.Op == OLoop) && len(s.Res) > 0 {
			n := 0
			x.exits(s, func(e, sub *Region) {
				p := presburger.Prop(exitName(s, n))
				n++
				for at := e; at != nil; at = x.up[at].in {
					if at == r {
						ways = append(ways, p)
						break
					}
					if at == sub {
						break
					}
				}
			})
		}
		return presburger.Or(ways...)
	}
}

func exitName(s *Stmt, n int) string { return fmt.Sprintf("exit%d.%d", s.Res[0], n) }

// exits visits where a conditional's or a loop's results are from, each with the region it leaves.
func (x *prover) exits(s *Stmt, f func(r, sub *Region)) {
	term := TYield
	if s.Op == OLoop {
		term = TBreak
	}
	for _, sub := range s.Sub {
		var walk func(r *Region)
		walk = func(r *Region) {
			if r.T == TBranch {
				walk(r.Then)
				walk(r.Else)
			} else if r.T == term {
				f(r, sub)
			}
		}
		walk(sub)
	}
}

// of is a table's candidate at an index: i in the table ⇒ φ(element).
func (c *cand) of(i, elem, n presburger.Lin, sub map[string]presburger.Lin) *presburger.Formula {
	l := presburger.ConstBig(presburger.KOf(c.l))
	for _, xc := range c.l.Terms() {
		v, k := xc.X, xc.C
		switch w, ok := sub[v]; {
		case v == elemVar:
			l = l.Plus(elem, k)
		case c.phi != nil && v == c.phiName:
			l = l.Plus(c.phi(elem), k)
		case ok:
			l = l.Plus(w, k)
		default:
			l = l.Plus(presburger.Var(v), k)
		}
	}
	is := presburger.Ge(l)
	if c.phi != nil { // φ is 1 where it holds, and no more is known of it than that
		is = presburger.EqF(l)
	}
	f := presburger.Or(presburger.Ge(i.Scale(-1).Add(presburger.Const(1), -1)), presburger.Ge(i.Add(n, -1)), is)
	if c.mod > 1 {
		f = presburger.Or(presburger.Not(presburger.Div(c.mod, i.Add(presburger.Const(c.res), -1))), f)
	}
	return f
}

// tableCands are the candidates of what a loop's tables hold, from what the open claims read and how the loop's variables bound it.
func (x *prover) tableCands(s *Stmt, goals []presburger.Lin, elems []elemGoal, root func(V) V) []*cand {
	var out []*cand
	seen := map[string]bool{}
	body := s.Sub[0]
	for k, p := range body.Params {
		if !isTable(x.f.Types[p]) || k >= len(s.Args) {
			continue
		}
		for _, g := range elems { // a condition, of integers or of texts
			if key := g.phiName + fmt.Sprint(p); g.phi != nil && root(g.t) == root(p) && !seen[key] {
				seen[key] = true
				out = append(out, &cand{loop: s, l: g.l, tab: p, phi: g.phi, phiName: g.phiName})
			}
		}
		if !strings.HasPrefix(elemOf(x.f.Types[p]), "int") {
			continue
		}
		add := func(l presburger.Lin, mod, res int64) {
			key := fmt.Sprint(p, l, mod, res)
			c := l.Coef(elemVar)
			rest := l.Plus(presburger.Var(elemVar), c.Neg())
			if c.Zero() || seen[key] || len(out) > 60 || !x.headed(s, rest) {
				return
			}
			seen[key] = true
			out = append(out, &cand{loop: s, l: l, tab: p, mod: mod, res: res})
		}
		one := presburger.Const(1)
		e := presburger.Var(elemVar)
		for _, g := range goals { // the length or the bound the claim is under
			for _, xc := range g.Terms() {
				v, k := xc.X, xc.C
				if k.Sign() > 0 && x.reads[v] == nil && v != elemVar {
					add(presburger.Var(v).Add(e, -1), 0, 0)
				}
			}
		}
		for _, g := range elems {
			if root(g.t) == root(p) && g.phi == nil {
				add(g.l, 0, 0)
			}
		}
		read := false
		for _, g := range goals {
			for _, xc := range g.Terms() {
				v := xc.X
				if r := x.reads[v]; r != nil && root(r.t) == root(p) {
					read = true
					l := g.Plus(presburger.Var(v), g.Coef(v).Neg()).Plus(e, g.Coef(v))
					m, k := stride(r.i)
					add(l, 0, 0)
					if m > 1 {
						add(l, m, k)
					}
				}
			}
		}
		if !read {
			continue
		}
		add(e, 0, 0)
		add(e.Add(one, 1), 0, 0)
		for j, w := range body.Params {
			if j < len(s.Args) && isZ(x.f.Types[w]) {
				add(x.lin(w).Add(e, -1), 0, 0)
				add(x.lin(w).Add(e, -1).Add(one, -1), 0, 0)
			}
		}
	}
	// and what each row the loop writes holds (tablerows.go, docs/rows-research.md)
	return append(out, x.rowCands(s, root)...)
}

func elemOf(t string) string {
	for _, p := range []string{"buffer ", "array ", "segment "} {
		if strings.HasPrefix(t, p) {
			return strings.TrimPrefix(t, p)
		}
	}
	if i := strings.IndexByte(t, '('); i >= 0 {
		return strings.TrimSuffix(t[i+1:], ")")
	}
	return ""
}

// keeps decides a table's candidate of a state: at an index of no name, of the table the state has.
func (x *prover) keeps(c *cand, r *Region, at int, vs []V) (ok bool) {
	defer func() {
		if e := recover(); e != nil {
			if !presburger.Overflowed(e) {
				panic(e)
			}
			ok = false
		}
	}()
	if c.row != nil {
		return x.keepsRow(c, r, at, vs)
	}
	k := x.newVar(nil)
	x.skolems = append(x.skolems, k)
	i := presburger.Var(k)
	if c.mod > 1 { // every index of its class
		i = i.Scale(c.mod).Add(presburger.Const(c.res), 1)
	}
	t := vs[x.nth[c.tab]]
	goal := c.of(i, x.read(t, i), x.length(t), x.state(c.loop, vs))
	return x.decide(x.way(r, at, nil), presburger.Not(goal), 4) > 0
}

// stride is the residue class an index is in: every variable's coefficient a multiple of m.
func stride(l presburger.Lin) (m, res int64) {
	var g presburger.Z
	for _, xc := range l.Terms() {
		c := xc.C
		g = presburger.Gcd(g, c)
	}
	if n, ok := g.Int64(); ok {
		m = n
	}
	if m <= 1 || m > 64 {
		return 0, 0
	}
	return m, new(big.Int).Mod(presburger.KOf(l), big.NewInt(m)).Int64()
}

// ofConstants says t is a table of constants, WHICH HAS NO PLACE: made in a rule's body, once for each index, it is one table for all of them, and the same as any other of those constants. A table written out in
// the program is staged where it is read, so a rule over it, `array { t[k] : … }`, makes it in its body, and what stands there at one index was asked of nobody: a sum over a table written out was refused and
// over the same table given to a function proven.
func (x *prover) ofConstants(t V) bool {
	s := x.def[t]
	return s != nil && !PlantConstantsHaveAPlace && (s.Op == OArray || s.Op == OGlobal) && x.tableText(t) != ""
}

// PlantConstantsHaveAPlace takes a table of constants made in a rule's body for one that may differ at each index, as before (TestAFoldOfATableWrittenOut).
var PlantConstantsHaveAPlace bool

// PlantConstantsKnownWhereMade knows what a table of constants holds where the one that stands for it is made, and nowhere else (TestAConstantIsKnownEverywhere).
var PlantConstantsKnownWhereMade bool

// instance is a term of a region of one index, at another: its own index and the reads at it; false where it is of more.
func (x *prover) instance(l presburger.Lin, b *Region, i presburger.Lin) (presburger.Lin, bool) {
	out := presburger.ConstBig(presburger.KOf(l))
	p := fmt.Sprintf("v%d", b.Params[0])
	in := map[*Region]bool{b: true}
	for k := range b.Stmts {
		below(&b.Stmts[k], in)
	}
	for _, xc := range l.Terms() {
		v, k := xc.X, xc.C
		switch r := x.reads[v]; {
		case v == p:
			out = out.Plus(i, k)
		case r != nil && (!in[x.home[r.t]] || x.ofConstants(r.t)):
			j, ok := x.instance(r.i, b, i)
			if !ok {
				return l, false
			}
			out = out.Plus(x.read(r.t, j), k)
		case !PlantInstanceOfSumsAlone && x.composed(v):
			w, ok := x.composedAt(v, b, i)
			if !ok {
				return l, false
			}
			out = out.Plus(w, k)
		case !x.fixed(v, p, in, map[string]bool{}):
			w, ok := x.chosenAt(v, b, i)
			if !ok {
				w, ok = x.madeBy(v, b, i)
			}
			if !ok {
				return l, false
			}
			out = out.Plus(w, k)
		default:
			out = out.Plus(presburger.Var(v), k)
		}
	}
	return out, true
}

// madeAt is a value a rule's body makes by what has no form at another index, a loop's or a call's result, and its name at one.
type madeAt struct {
	v string
	l presburger.Lin
}

// madeBy is the value the rule's body makes at i where it is the result of a loop, a call's among them: a name of its own, of which promisesAt says what is known.
func (x *prover) madeBy(v string, b *Region, i presburger.Lin) (presburger.Lin, bool) {
	d := x.vars[v]
	if x.made == nil || PlantPromiseOfAnElementUnread || d == nil || d.v < 0 || !isZ(x.f.Types[d.v]) || x.home[x.rep(d.v)] != b || len(*x.made) > 12 {
		return presburger.Lin{}, false
	}
	at := i.String()
	if PlantMadeOnceForAll {
		at = ""
	}
	l := x.compound("m:"+v+"["+at+"]", []presburger.Lin{i}, func(presburger.Lin) []*presburger.Formula { return nil })
	for _, m := range *x.made {
		if m.v == v {
			return l, true
		}
	}
	*x.made = append(*x.made, madeAt{v, l})
	return l, true
}

// promisesAt is what is so of the values madeBy named at i, where i is an index of the table: a rule's body is run at each, whole, so each thing assumed in it, a
// called function's promise of its result, is so at each, of that index's values. `at = array { column(head, names[i]) : … }` was a table of which nothing was known
// but its hull, where column promises r < len(head), and at[i] was no index of a row as wide as head (csvcut-2026-12-19). A promise that says something of every element
// is left out. Past the table nothing is made and nothing promised: `0 <= r && r <= i` at −1 is false, and anything follows. PlantPromisePastTheTable.
func (x *prover) promisesAt(b *Region, i presburger.Lin) []*presburger.Formula {
	var out []*presburger.Formula
	if len(*x.made) == 0 {
		return nil
	}
	at := func(l presburger.Lin) (presburger.Lin, bool) { return x.instance(l, b, i) }
	var say func(p *Prop, args []V)
	say = func(p *Prop, args []V) {
		if p.K == PAnd {
			for _, q := range p.Subs {
				say(q, args)
			}
			return
		}
		if Quantified(p) {
			return
		}
		if f, ok := x.formula(p, false, args, nil).Terms(at); ok {
			out = append(out, f)
		}
	}
	for k := range b.Stmts {
		if s := &b.Stmts[k]; s.Op == ORequire && s.Claim != nil && s.Claim.Assumed {
			say(s.Claim.P, s.Args)
		}
	}
	for _, m := range *x.made {
		out = append(out, boundsOf(x.fact(x.vars[m.v].v).v, m.l)...)
	}
	return out
}

// PlantMadeOnceForAll names what a rule's body makes the same at every index: two elements are then one (TestTheSearchFindsAFalseClaim).
var PlantMadeOnceForAll bool

// PlantPromiseOfAnElementUnread reads no promise of a called function at another index, as before (TestAnElementHasItsCallsPromise).
var PlantPromiseOfAnElementUnread bool

// PlantPromisePastTheTable has a rule's promises where there is no element (TestAnElementHasItsCallsPromise).
var PlantPromisePastTheTable bool

// fixed is whether a name is the same at every index of a rule: SHOWN to be of nothing its body makes, by where it is and what it is computed from, all the way down. Asked the other way, whether it is seen to be of the rule's index, every kind of name not thought of was the same at every index: a choice or a loop, named by its
// text, and a | b, named by its parts, have no place of their own, and `h = alloc(array { if a[i] > 5 { 1 } else { 0 } : … })` had h[0] == h[1], a false claim accepted since 2026-12-01 (rules-2026-12-13). A name of which nothing here is known has no instance. PlantPlacelessIsConstant, PlantUnknownIsConstant.
func (x *prover) fixed(v, p string, in map[*Region]bool, seen map[string]bool) bool {
	if v == p {
		return false
	}
	if seen[v] {
		return true // asked already, and what else it is of is asked where it was
	}
	seen[v] = true
	d := x.vars[v]
	if d == nil {
		return PlantUnknownIsConstant
	}
	if d.home != nil && in[d.home] {
		return false
	}
	if PlantPlacelessIsConstant {
		return true
	}
	shown := d.home != nil || d.free
	outside := func(r *Region) bool { shown = shown || r != nil; return !in[r] }
	of := func(l presburger.Lin) bool {
		shown = true
		for _, xc := range l.Terms() {
			w := xc.X
			if !x.fixed(w, p, in, seen) {
				return false
			}
		}
		return true
	}
	if d.v >= 0 && !outside(x.home[x.rep(d.v)]) {
		return false
	}
	for _, s := range d.ss {
		if !outside(x.home[s.Res[0]]) {
			return false
		}
	}
	if r := x.reads[v]; r != nil && !(outside(x.home[r.t]) && of(r.i)) {
		return false
	}
	if s, ok := x.syms[v]; ok {
		for _, a := range s.as {
			if !of(a) {
				return false
			}
		}
	}
	for _, w := range d.of {
		if shown = true; !x.fixed(w, p, in, seen) {
			return false
		}
	}
	if !shown && UnknownName != nil {
		UnknownName(v)
	}
	return shown || PlantUnknownIsConstant
}

// UnknownName, when a test sets it, is given a name of which nothing says where it is from.
var UnknownName func(v string)

// PlantUnknownIsConstant has a name of which nothing is known be the same at every index, as before.
var PlantUnknownIsConstant bool

// PlantPlacelessIsConstant: see fixed (TestTwoElementsOfARuleAreTwo).
var PlantPlacelessIsConstant bool

// chosenAt is the instance of a choice: (c ? a : b)[i] = c[i] ? a[i] : b[i]. A table made by a rule with a choice in it, `h = alloc(array { if a[i] > 5 { 1 } else { 0 } : … })`, was one of which
// nothing was known but its elements' hull. The instance is a value of its own, equal to each arm's where the condition, at i too, is that arm's. PlantInstanceOfNoChoice.
func (x *prover) chosenAt(v string, b *Region, i presburger.Lin) (presburger.Lin, bool) {
	p := x.vars[v]
	if PlantInstanceOfNoChoice || p.v < 0 || !asNumber(x.f.Types[p.v]) {
		return presburger.Lin{}, false
	}
	s := x.def[x.rep(p.v)]
	if s == nil || s.Op != OIf || len(s.Sub) != 2 || s.Sub[0].T != TYield || s.Sub[1].T != TYield {
		return presburger.Lin{}, false
	}
	at := func(l presburger.Lin) (presburger.Lin, bool) { return x.instance(l, b, i) }
	c, ok := x.truth(s.Args[0], 0).Terms(at)
	if !ok {
		return presburger.Lin{}, false
	}
	var arms [2]presburger.Lin
	k := x.nth[x.rep(p.v)]
	for j, r := range s.Sub {
		if arms[j], ok = at(x.lin(r.Args[k])); !ok {
			return presburger.Lin{}, false
		}
	}
	of := []presburger.Lin{arms[0], arms[1]}
	for n := range c.Free() {
		of = append(of, presburger.Var(n))
	}
	// A CHOICE OF FACTS IS TAKEN LAST, as a join's is for a claim of one element: one for each read of such a table, they made freq's order on windows, which needs none, a search with no end
	n := "c:" + v + "[" + i.String() + "]"
	// ITS DEFINITION IS ALL THAT IS SO EVERYWHERE. What is known of the choice in the rule is known where the rule came to it: in `if a[i] > 5 { (if c { a[i] } else { 7 }) } else { 0 }` the inner one is
	// above 5 at the indices that arrive there, and said of every index it contradicts a[i] == 2, from which anything follows (a false claim of 139 in the check's own search). PlantChoiceBoundsEverywhere.
	l := x.compound(n, of, func(l presburger.Lin) []*presburger.Formula {
		if PlantChoiceBoundsEverywhere {
			return boundsOf(x.fact(p.v).v, l)
		}
		return nil
	})
	if d := x.vars[n]; d.late == nil {
		d.late = []*presburger.Formula{presburger.Or(
			presburger.And(c, presburger.EqF(l.Add(arms[0], -1))),
			presburger.And(presburger.Not(c), presburger.EqF(l.Add(arms[1], -1))))}
		// A CHOICE IN AN ARM IS SAID WITH IT, `case { … }` being one function however many ways it has: each was a value more to be reached, a round each, and a question's rounds end where a table's element adds nothing. So a table of a function of three cases was the function's and of four was not.
		if !PlantInnerChoiceApart {
			for _, a := range arms {
				for _, xc := range a.Terms() {
					if w := x.vars[xc.X]; strings.HasPrefix(xc.X, "c:") && w != nil {
						for _, f := range w.late {
							if !slices.Contains(d.late, f) {
								d.late = append(d.late, f)
							}
						}
					}
				}
			}
		}
	}
	return l, true
}

// PlantInnerChoiceApart says a choice in an arm where it is reached, as before (TestATableOfAFunctionOfManyCases).
var PlantInnerChoiceApart bool

// PlantChoiceBoundsEverywhere: see chosenAt (TestTwoElementsOfARuleAreTwo).
var PlantChoiceBoundsEverywhere bool

// PlantInstanceOfNoChoice instantiates no choice (TestATableMadeByARuleIsTheRule).
var PlantInstanceOfNoChoice bool

// composed says v is an operation of terms: a quotient or a remainder by a constant, or a pure function at its arguments.
func (x *prover) composed(v string) bool {
	if _, ok := x.syms[v]; ok {
		return true
	}
	return x.divided(v) != nil
}

func (x *prover) divided(v string) *division {
	if v == "" || v[0] != 'q' && v[0] != 'r' {
		return nil
	}
	for i := range x.divs {
		if d := &x.divs[i]; d.q == v || d.r == v {
			return d
		}
	}
	return nil
}

// composedAt is v's instance: substitution is a homomorphism, (a / k)[i] = a[i] / k and f(a)[i] = f(a[i]). It stopped at a sum, so a table made by a rule with a quotient, a remainder or
// a function in it was a table of which nothing was known: `h = alloc(array { a[i] % 10 : … })`, and h[i] == a[i] % 10 not (stablesort-2026-12-13).
func (x *prover) composedAt(v string, b *Region, i presburger.Lin) (presburger.Lin, bool) {
	if d := x.divided(v); d != nil {
		a, ok := x.instance(d.a, b, i)
		if !ok {
			return a, false
		}
		op := map[string]Op{"tq": ODiv, "tr": ORem, "fq": OShr, "fr": OMod}[d.kind+v[:1]]
		return x.divide(op, a, d.k), true
	}
	s := x.syms[v]
	as, n := make([]presburger.Lin, len(s.as)), "s:"+s.f
	for j, a := range s.as {
		w, ok := x.instance(a, b, i)
		if !ok {
			return w, false
		}
		as[j], n = w, n+","+w.String()
	}
	l := x.compound(n, as, func(presburger.Lin) []*presburger.Formula { return nil })
	x.symAt(n, s.f, as)
	return l, true
}

// PlantInstanceOfSumsAlone instantiates no quotient, remainder or function (TestATableMadeByARuleIsTheRule).
var PlantInstanceOfSumsAlone bool

// division is a quotient by a constant and its remainder, a function of what it divides.
type division struct {
	kind string
	k    presburger.Z
	a    presburger.Lin
	q, r string
}

// sym is a pure function the logic knows nothing of, at integers.
type sym struct {
	f  string
	as []presburger.Lin
	n  string // its variable's name, where symbols lists it
}

func (x *prover) symbol(n, f string, args []V) {
	var as []presburger.Lin
	for _, a := range args {
		if !asNumber(x.f.Types[a]) {
			return
		}
		as = append(as, x.lin(a))
	}
	x.symAt(n, f, as)
}

// PlantTableAfterABar puts a `|` between a function and the table it is of, as before: a function made for `fn(a, b) { a | b }` has one in its name, which was cut there, so what a ∀ says of it was
// tried nowhere, and next/fenwick refused `|` and took `&` (TestTheTreeTakesOr).
var PlantTableAfterABar bool

// ofItsTable parts a function's name from the table it is of, in what no name has in it.
func ofItsTable() string {
	if PlantTableAfterABar {
		return "|"
	}
	return "\x1f"
}

func (x *prover) symbolOf(n string, e *Expr, args []V, env map[string]presburger.Lin) {
	var as []presburger.Lin
	f, of := e.X, V(-1)
	for _, a := range e.Args {
		// A SPEC OF A TABLE is a function for each table: sum(t, i) and sum(t, j) are one value where i = j, and t is one (ADR 0230)
		if (e.Spec != nil || e.X == core.ElemsName) && a.K == EArg && !asNumber(x.f.Types[args[a.I]]) && !PlantSpecTableIncongruent {
			f += ofItsTable() + x.valueName(args[a.I])
			if e.X == core.ElemsName {
				of = args[a.I]
			}
			continue
		}
		if _, text := x.writtenText(a); !text && (a.K == EArg && !asNumber(x.f.Types[args[a.I]]) || a.K == ESym && len(a.Args) == 0) {
			return
		}
		cs := x.term(a, args, env)
		if len(cs) != 1 || len(cs[0].ex) > 0 || len(cs[0].when) > 0 {
			return
		}
		as = append(as, cs[0].l)
	}
	x.symAt(n, f, as)
	if of >= 0 && (len(as) == 1 || len(as) == 3) && isZ(core.ArrayElem(x.f.Types[of])) {
		if x.elemsOf == nil {
			x.elemsOf = map[string]V{}
		}
		x.elemsOf[n] = of
	}
}

// PlantProductSided compares two products' factors side by side, as before (TestALoopComputesItsSpec).
var PlantProductSided bool

// PlantElemsUnmatched matches a ∀ over a table's elements by the table among its arguments (TestAClaimOfALiteralTable).
var PlantElemsUnmatched bool

// PlantSpecTableIncongruent leaves a spec of a table out of congruence (TestASpecIsItsEquation).
var PlantSpecTableIncongruent bool

func (x *prover) symAt(n, f string, as []presburger.Lin) {
	if _, ok := x.syms[n]; !ok && len(as) > 0 {
		x.syms[n] = sym{f: f, as: as}
		if f == "#div" {
			x.quots = append(x.quots, n)
		}
		x.symOrder = append(x.symOrder, n)
	}
}

// symbols adds the congruence of the symbols there are: one function at equal arguments is one value.
func (q *query) symbols() []sym {
	x := q.x
	var ns []string
	var out []sym
	for _, n := range x.symOrder {
		if q.seen[n] {
			s := x.syms[n]
			s.n = n
			ns, out = append(ns, n), append(out, s)
		}
	}
	// of each function so many; of a comparator read through its rank the rank's are what decides, and its own cost (the sort's proof 7.5 s with all of
	// them compared, 2.9 s with the first few)
	of := map[string]int{}
	for i, a := range ns {
		f := x.syms[a].f
		nth, most := of[f], x.places()
		of[f]++
		if r := q.ranked(f); r != nil && r.ok {
			most = 8
		}
		for j := 0; j < i && nth < most; j++ {
			b := ns[j]
			s, t := x.syms[a], x.syms[b]
			if s.f != t.f || len(s.as) != len(t.as) || q.read[a+"="+b] {
				continue
			}
			q.read[a+"="+b] = true
			// A PRODUCT COMMUTES: p·x and x·r are compared by the factor they share, whichever side each has it, or p = r is never asked
			// (Horner's step, lemma-2026-12-12). PlantProductSided compares them side by side.
			if s.f == "#mul" && len(s.as) == 2 && !PlantProductSided {
				same := func(i, j int) bool { return s.as[i].String() == t.as[j].String() }
				if !same(0, 0) && !same(1, 1) && (same(0, 1) || same(1, 0)) {
					t.as = []presburger.Lin{t.as[1], t.as[0]}
				}
			}
			or := []*presburger.Formula{presburger.EqF(presburger.Var(a).Add(presburger.Var(b), -1))}
			for k := range s.as {
				or = append(or, presburger.Not(presburger.EqF(s.as[k].Add(t.as[k], -1))))
			}
			q.add(known.Always(presburger.Or(or...)))
		}
	}
	// a comparator's rank (rank.go): each of its applications there is given the axiom, once
	for _, n := range ns {
		s := x.syms[n]
		if len(s.as) != 2 || q.read["rank@"+n] {
			continue
		}
		q.read["rank@"+n] = true
		if r := q.rank(s.f); r.ok {
			q.add(known.From(x.rankAxiom(r, s.f, n, s.as[0], s.as[1]), r.by...))
		}
	}
	round := map[string]string{} // an application by its function and arguments
	for _, n := range ns {
		if s := x.syms[n]; len(s.as) == 2 {
			if r := q.ranked(s.f); r != nil && r.ok && r.turned {
				a, b := s.as[0].String(), s.as[1].String()
				round[s.f+"("+a+","+b+")"] = n
				if m, ok := round[s.f+"("+b+","+a+")"]; ok && !q.read["turned@"+n] {
					q.read["turned@"+n] = true
					ax := presburger.EqF(presburger.Var(n).Add(presburger.Var(m), 1))
					if r.dom != nil {
						ax = presburger.Or(presburger.Not(x.inDom(r, s.as[0])), presburger.Not(x.inDom(r, s.as[1])), ax)
					}
					q.add(known.From(ax, r.by...))
				}
			}
		}
	}
	return out
}

// WHAT AN INSTANCE MAKES IS AS DEEP AS WHAT ASKED FOR IT (reversal-2026-12-22), a term's generation (de Moura and Bjørner 2007). A spec's equation is taken SpecFuel deep along a chain, and a term an instance made was at depth 0 again whatever asked for it, so f(n − 2),
// a chain's end, asked ∀ x : g(f(x), f(x − 1)) for f(n − 3), whose equation gave f(n − 5): eleven deep, and f(−7). PlantFuelRefilled.
var PlantFuelRefilled bool

// generation is how deep the applications l is of were made.
func (x *prover) generation(l presburger.Lin, n int) int {
	d := 0
	for _, xc := range l.Terms() {
		if u := x.specs[xc.X]; u != nil {
			d = max(d, u.depth)
		}
		if r := x.reads[xc.X]; r != nil && n < 4 {
			d = max(d, x.generation(r.i, n+1))
		}
	}
	return d
}

// askedAt is a term a ∀ is instantiated at, and its generation.
type askedAt struct {
	l   presburger.Lin
	gen int
}

// matching are the terms a ∀ is instantiated at: what its variable indexes, the tables' reads there are, and what it is an argument of,
// the function's arguments there are; every index where neither is seen.
func (x *prover) matching(s *schema, rs []*read, syms, old []sym, seen map[string]bool) []askedAt {
	tables := map[V]bool{}
	// A READ AT AN OFFSET, a(c + x) or a(x − c): the instance a read a(t) asks for is x := t − c or t + c, Bradley and Manna's
	// fragment with its offsets, each still a term of the read set's. Only x := t was made, so a host's claim on a segment
	// lent at b[4:7], b'(4 + i) == s(i), never met b(4) (TestTwoSegmentsOfOneBuffer). PlantOffsetUninstantiated.
	//
	// AND AT A MULTIPLE, a(k·x + c), a table of pairs' at 2·x and 2·x + 1: an index is an affine function of x, and the instances a read a(t) asks for are
	// its solutions, x := (t − c) / k where k divides every part of t − c, none where it does not. A fact about every row said nothing of a
	// row chosen, ∀ i : sp[i][0] <= sp[i][1] at u (preorderlaw-2026-12-12). PlantStrideUninstantiated.
	type offset struct {
		k int64
		c *Expr
	}
	offs := map[V][]offset{}
	// A READ'S OWN INDEX IS AN INSTANCE WHERE THE BODY READS THE TABLE AT x ITSELF (E-matching's trigger, Simplify's): a table read only
	// at 2·x gives the instance t / 2 of a read at t, and not t, which read at 2·t is another index, so k, 2k, 4k, … each an instance,
	// and the search gave up on t[i] == u[2i]·4 + w[i] % 4 (base32's law, storechain-2026-12-21). PlantEveryIndexAnInstance.
	plain := map[V]bool{}
	fs := map[string]map[int]bool{}
	// A FUNCTION'S ARGUMENT IS A PATTERN AS AN INDEX IS (reversal-2026-12-22): f(x − 1) met at f(t) is x := t + 1. Without it a ∀ that says f(x) and f(x − 1), as a list's links do, was asked at every index and argument there is, 24,603 facts in a round.
	// And a table read at f(x) is no pattern of x: its read at t says t = f(x), which f's own argument answers, and t taken for x gave f(f(x)). PlantArgumentUnsolved, PlantReadAtItsValue.
	argOffs := map[string]map[int][]offset{}
	other := false
	var ex func(e *Expr)
	var pr func(p *Prop)
	mentions := func(e *Expr) bool { return e.mentions(s.x) }
	ex = func(e *Expr) {
		if e == nil {
			return
		}
		switch e.K {
		case EAt:
			if mentions(e.R) && !(e.R.within(s.x) && !PlantReadAtItsValue) {
				if e.L.K == EArg {
					t := x.rep(s.args[e.L.I])
					tables[t] = true
					if k, c, ok := e.R.affine(s.x); ok && (k != 1 || c != nil) && !PlantOffsetUninstantiated && !(PlantStrideUninstantiated && k != 1 && k != -1) {
						offs[t] = append(offs[t], offset{k, c})
					} else {
						plain[t] = true
					}
				} else {
					other = true
				}
			}
		case ESym:
			nth := -1
			// what symbolOf names a function for each table of, elems among them: ∀ x : x ∈ elems(t) ⇒ φ was asked at nothing (litelem-2026-12-20). PlantElemsUnmatched.
			byTable := e.Spec != nil || e.X == core.ElemsName && !PlantElemsUnmatched
			for i, a := range e.Args {
				// a spec of a table is a function for each table, its arguments the rest (symbolOf): ∀ x : count(a, n, x) == count(b, n, x) is asked at each x a count of
				// any table is taken of. PlantSpecUnmatched counts the table among them, and the ∀ was asked at nothing.
				if byTable && a.K == EArg && !asNumber(x.f.Types[s.args[a.I]]) && !PlantSpecUnmatched {
					continue
				}
				nth++
				if !byTable || PlantSpecUnmatched {
					nth = i
				}
				if a.K == EVar && a.X == s.x {
					if fs[e.X] == nil {
						fs[e.X] = map[int]bool{}
					}
					fs[e.X][nth] = true
				} else if mentions(a) && a.K != EAt && a.K != EVar {
					if k, c, ok := a.affine(s.x); ok && !PlantArgumentUnsolved {
						if argOffs[e.X] == nil {
							argOffs[e.X] = map[int][]offset{}
						}
						argOffs[e.X][nth] = append(argOffs[e.X][nth], offset{k, c})
					} else if !a.within(s.x) || PlantReadAtItsValue {
						other = true
					}
				}
			}
		}
		ex(e.L)
		ex(e.R)
		for _, a := range e.Args {
			ex(a)
		}
		if e.Cond != nil {
			pr(e.Cond)
		}
	}
	pr = func(p *Prop) {
		ex(p.L)
		ex(p.R)
		for _, q := range p.Subs {
			pr(q)
		}
	}
	pr(s.dom)
	pr(s.body)
	if other || len(tables) == 0 && len(fs) == 0 && len(argOffs) == 0 {
		var out []askedAt
		for _, l := range x.indices(rs, syms, seen) {
			out = append(out, askedAt{l, x.generation(l, 0)})
		}
		return out
	}
	var out []askedAt
	had := map[string]int{}
	made := 0 // the generation of the application whose argument is read
	add := func(l presburger.Lin) {
		gen := max(made, x.generation(l, 0))
		if k, in := had[l.String()]; in {
			out[k].gen = min(out[k].gen, gen)
		} else if len(out) < x.places() || !PlantFuelRefilled {
			had[l.String()] = len(out)
			out = append(out, askedAt{l, gen})
		}
	}
	// A TABLE OF CONSTANTS OF KNOWN LENGTH is read at each of its indices (consttables-research; ADR 0168's witness): its entries
	// are facts at a read, and a ∀ over it, an ∃ goal's negation among them, has every index 0..n − 1 for its instances. With
	// none read, a literal path holding its 0 did not prove ∃ i : p(i) == 0 at CreateFileA (TinyRetroPad's load_file).
	// PlantConstantIndicesUnread.
	constants := func() {
		for t := range tables {
			if d := x.def[t]; d != nil && !PlantConstantIndicesUnread {
				n := 0
				switch d.Op {
				case OGlobal:
					if xs, ok := GlobalInts(d); ok {
						n = len(xs)
					}
				case OArray:
					n = len(d.Args)
				}
				for k := 0; k < n && k < 32; k++ {
					add(presburger.Const(int64(k)))
				}
			}
		}
	}
	if PlantArmConstantsUnread {
		constants()
	}
	solved := func(at presburger.Lin, os []offset) { // the x of k·x + c = at
		for _, o := range os {
			at := at
			if o.c != nil {
				cs := x.term(o.c, s.args, s.env)
				if len(cs) != 1 || len(cs[0].when) > 0 || len(cs[0].ex) > 0 {
					continue
				}
				at = at.Add(cs[0].l, -1)
			}
			if l, ok := divided(at, o.k); ok {
				add(l)
			}
		}
	}
	for _, r := range rs {
		if tables[r.t] {
			if plain[r.t] || PlantEveryIndexAnInstance {
				add(r.i)
			}
			solved(r.i, offs[r.t])
		}
	}
	var from func(t V, n int) // what a join's table is
	from = func(t V, n int) {
		d := x.def[t]
		if d == nil || n > 4 {
			return
		}
		switch d.Op {
		case OIf, OLoop:
			k := x.nth[t]
			x.exits(d, func(r, _ *Region) {
				if k < len(r.Args) {
					if w := x.rep(r.Args[k]); !tables[w] {
						tables[w] = true
						plain[w] = plain[w] || plain[t] || len(offs[t]) == 0
						offs[w] = append(offs[w], offs[t]...)
						from(w, n+1)
					}
				}
			})
		}
	}
	var ts []V
	for t := range tables {
		ts = append(ts, t)
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i] < ts[j] })
	for _, t := range ts {
		from(t, 0)
	}
	// AND A JOIN'S ARMS' CONSTANTS: a join's table is one of its arms', so the index set of a ∀ over it is the union over the arms,
	// a constant arm's every index among them. Taken before the arms were found, a literal arm holding its 0 was never read at its
	// index, and `p = case … { 'some(q) -> q; 'none -> array { 65, 0 } }` did not prove ∃ i : p(i) == 0 at CreateFileA
	// (reducerdel-2026-12-06 §4c's owed program). PlantArmConstantsUnread takes them before the arms, as before.
	if !PlantArmConstantsUnread {
		constants()
	}
	for _, r := range rs {
		if tables[r.t] && (plain[r.t] || PlantEveryIndexAnInstance) {
			add(r.i)
		}
	}
	ts = ts[:0]
	for t := range tables {
		ts = append(ts, t)
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i] < ts[j] })
	for _, t := range ts { // and where it was written
		for k := 0; k < 8; k++ {
			d := x.def[t]
			if d == nil || d.Op != OSet {
				break
			}
			add(x.lin(d.Args[1]))
			t = x.rep(d.Args[0])
		}
	}
	if len(tables) == 0 { // a law of the function alone: what it gives rise to does not ask it again
		syms = old
	}
	for _, f := range syms {
		name, _, _ := strings.Cut(f.f, ofItsTable())
		if PlantSpecUnmatched {
			name = f.f
		}
		made = 0
		if u := x.specs[f.n]; u != nil {
			made = u.depth
		}
		for i, a := range f.as {
			if fs[name][i] {
				add(a)
			}
			solved(a, argOffs[name][i])
		}
	}
	made = 0
	// AN EXISTENTIAL TO PROVE IS TRIED AT ITS SET'S ENDS where nothing is read yet: the index set is never empty, the guards' own ends
	// being in it (Bradley, Manna and Sipma 2006). `∃ k ∈ 0..len(t) - 1 : t[k] == t[0]`, negated, reads t(0) only under its own
	// binder, so no instance was ever made and the claim was refused (specj-2026-12-12). A hypothesis's ∀ is left to the reads there
	// are: at its ends too the procedure would be complete, and merge's and msort's sequents pass their budget (both refused,
	// measured). PlantGuardEndsUntried.
	// Which it is, is where the ∀ comes from and not how it is written: ¬∀k. φ to prove is ∃k. ¬φ, and assumed it is a ∀ with no sign on it. Taken by its sign, `!(∀ k ∈ 0..1 : t[k] < 10)` was not proven of a t of tens, and a claim false at a refusal's values was said not to be decided there
	// (goalends-2026-12-22). PlantEndsByTheSign.
	if len(out) == 0 && (s.neg || s.goal && !PlantEndsByTheSign) && !PlantGuardEndsUntried {
		var ends func(p *Prop)
		ends = func(p *Prop) {
			if p.K == PAnd {
				for _, q := range p.Subs {
					ends(q)
				}
			}
			if p.K != PCmp {
				return
			}
			for _, e := range []struct{ v, at *Expr }{{p.L, p.R}, {p.R, p.L}} {
				if e.v.K == EVar && e.v.X == s.x && !e.at.mentions(s.x) && (p.Rel == "le" || p.Rel == "ge") {
					if cs := x.term(e.at, s.args, s.env); len(cs) == 1 && len(cs[0].when) == 0 && len(cs[0].ex) == 0 {
						add(cs[0].l)
					}
				}
			}
		}
		ends(s.dom)
	}
	if len(out) > x.places() { // the earliest of them
		slices.SortStableFunc(out, func(a, b askedAt) int { return a.gen - b.gen })
		out = out[:x.places()]
	}
	return out
}

// PlantArgumentUnsolved asks a ∀ over f(x − 1) at every term there is, and PlantReadAtItsValue takes the index of a read at f(x) for an x (TestAListIsReversedInPlace).
var PlantArgumentUnsolved, PlantReadAtItsValue bool

// within is whether x is met in e, and only inside an application's arguments or a read's index, which are patterns of their own.
func (e *Expr) within(x string) bool {
	if e == nil || !e.mentions(x) {
		return false
	}
	var bare func(e *Expr) bool // x met outside them
	var said func(p *Prop) bool // and in a condition
	bare = func(e *Expr) bool {
		if e == nil || e.K == ESym || e.K == EAt {
			return false
		}
		if e.K == EVar && e.X == x {
			return true
		}
		return bare(e.L) || bare(e.R) || slices.ContainsFunc(e.Args, bare) || !PlantConditionUnmentioned && said(e.Cond)
	}
	said = func(p *Prop) bool {
		return p != nil && (bare(p.L) || bare(p.R) || slices.ContainsFunc(p.Subs, said))
	}
	return !bare(e)
}

// PlantSpecUnmatched instantiates no ∀ at what a spec of a table is applied to (TestASpecReadsBelowItsCount).
var PlantSpecUnmatched bool

// PlantEndsByTheSign tries the ends of an ∃ to prove and not of a ¬∀ (TestAnExistentialIsTriedAtItsEnds).
var PlantEndsByTheSign bool

// PlantGuardEndsUntried instantiates a ∀ at nothing where nothing is read, as before (TestAnExistentialIsTriedAtItsEnds).
var PlantGuardEndsUntried bool

// Mentions is whether a term has the variable v in it.
func (e *Expr) Mentions(v string) bool { return e.mentions(v) }

func (e *Expr) mentions(v string) bool {
	if e == nil {
		return false
	}
	if e.K == EVar && e.X == v || e.L.mentions(v) || e.R.mentions(v) {
		return true
	}
	for _, a := range e.Args {
		if a.mentions(v) {
			return true
		}
	}
	// a choice's condition is a part of it: `if x < 3 { 1 } else { 2 }` was no x's, a constant to whoever asked (fillrule-2026-12-22). PlantConditionUnmentioned.
	found := false
	if e.Cond != nil && !PlantConditionUnmentioned {
		e.Cond.exprs(func(a *Expr) { found = found || a.K == EVar && a.X == v })
	}
	return found
}

// PlantConditionUnmentioned has a choice mention what its arms do and not what its condition does, as before (TestABufferIsItsRule).
var PlantConditionUnmentioned bool

// affine is e as k·x + c, k a constant other than 0 and c of no x, nil for 0.
func (e *Expr) affine(x string) (k int64, c *Expr, ok bool) {
	if e == nil {
		return 0, nil, false
	}
	if !e.mentions(x) {
		return 0, e, true
	}
	sum := func(l, r *Expr, op ExprKind) *Expr {
		switch {
		case r == nil:
			return l
		case l == nil && op == EAdd:
			return r
		case l == nil:
			l = Const(0)
		}
		return Binary(op, l, r)
	}
	switch e.K {
	case EVar:
		return 1, nil, true
	case EAdd, ESub:
		i, a, ok1 := e.L.affine(x)
		j, b, ok2 := e.R.affine(x)
		if e.K == ESub {
			j = -j
		}
		return i + j, sum(a, b, e.K), ok1 && ok2 && i+j != 0
	case EMul:
		l, r := e.L, e.R
		if r.K == EConst {
			l, r = r, l
		}
		if l.K != EConst || !l.N.IsInt64() || l.N.Sign() == 0 || l.N.BitLen() > 20 {
			return 0, nil, false
		}
		i, a, ok := r.affine(x)
		if a != nil {
			a = Binary(EMul, l, a)
		}
		return i * l.N.Int64(), a, ok && i > -1<<20 && i < 1<<20
	}
	return 0, nil, false
}

// divided is l / k where k divides every coefficient of l and its constant.
func divided(l presburger.Lin, k int64) (presburger.Lin, bool) {
	if k == 1 {
		return l, true
	}
	q, r := new(big.Int).QuoRem(presburger.KOf(l), big.NewInt(k), new(big.Int))
	if r.Sign() != 0 {
		return l, false
	}
	out := presburger.ConstBig(q)
	for _, xc := range l.Terms() {
		v, c := xc.X, xc.C
		if !presburger.ZOf(k).Divides(c) {
			return l, false
		}
		out = out.Plus(presburger.Var(v), c.Over(presburger.ZOf(k)))
	}
	return out, true
}

// PlantStrideUninstantiated instantiates nothing at a read of an index that is a multiple of the variable (TestAFactOfEveryRowIsOfARow).
var PlantStrideUninstantiated bool

// PlantOffsetUninstantiated instantiates a quantified hypothesis read at an offset only at the read indices themselves
// (TestTwoSegmentsOfOneBuffer's claim on what is handed back).
var PlantOffsetUninstantiated bool

// PlantConstantIndicesUnread instantiates a ∀ over a table of constants only at the indices read (TestEveryConstantIsTried).
var PlantConstantIndicesUnread bool

// PlantArmConstantsUnread reads a table of constants' indices before a join's arms are found, as before
// (TestAJoinsConstantArmIsReadAtItsIndices).
var PlantArmConstantsUnread bool

// mostReads is how many reads a claim's last attempt compares.
const mostReads = 240

// places is how many indices a ∀ is instantiated at: at the last attempt more, where what is asked of the instances is chosen. Cut at 24, what was left out
// hung on the order of their names, so a claim proven alone was refused after another (preorderlaw-2026-12-12). PlantPlacesFew.
func (x *prover) places() int {
	if x.final && !x.quick && !PlantPlacesFew {
		return 96
	}
	return 24
}

// PlantPlacesFew instantiates a ∀ at 24 indices at every attempt (TestAClaimMayCallWhatLoops).
var PlantPlacesFew bool

// PoolBound is how many facts a claim's decision gathers at most, where what is asked of them is chosen (presburger's Lazily); 600 where all are asked;
// and 300 of a candidate of the invariants' search, of which there are thousands, each a small question.
var PoolBound = 4000

func (x *prover) pool() int {
	switch {
	case x.quick:
		return 300
	case x.final && !PlantNoLazy:
		return PoolBound
	}
	return 600
}

// PlantPairsSearched gives the invariants' search the facts of pairs (TestACallHasASortsPromise).
var PlantPairsSearched bool

// nested is whether p is a quantified formula itself.
func nested(p *Prop) bool { return p != nil && (p.K == PForall || p.K == PExists) }

// storeChain is the stores s stands on, s first, while each writes an integer at an index that differs from every other's by a
// nonzero constant, and the table below the last: places pairwise distinct, so at most one of them is any index.
func (x *prover) storeChain(s *Stmt) ([]*Stmt, V) {
	chain := []*Stmt{s}
	below := s.Args[0]
	for {
		d := x.def[below]
		if d == nil || d.Op != OSet || x.f.spared[d] || len(d.Args) != 3 || !asNumber(x.f.Types[d.Args[2]]) {
			break
		}
		j := x.lin(d.Args[1])
		apart := true
		for _, c := range chain {
			if n, ok := number(j.Add(x.lin(c.Args[1]), -1)); !ok || n.Sign() == 0 {
				apart = false
				break
			}
		}
		if !apart {
			break
		}
		chain = append(chain, d)
		below = d.Args[0]
	}
	return chain, below
}

// PlantStoresOneAtATime reads through one store a round, as before (TestAChainOfStoresIsReadAtOnce).
var PlantStoresOneAtATime bool

// PlantEveryIndexAnInstance takes every read's index for an instance, whatever index the body reads its table at, as before
// (TestAnInstanceIsWhatAReadAsksFor).
var PlantEveryIndexAnInstance bool
