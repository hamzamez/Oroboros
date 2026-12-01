package ir

import (
	"fmt"
	"math/big"
	"strings"

	"oroboros/presburger"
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
	before := len(q.hyps)
	var rs []*read
	for _, n := range x.order {
		if q.seen[n] {
			rs = append(rs, x.reads[n])
		}
	}
	if len(rs) == 0 || len(rs) > 60 {
		return false
	}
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
			q.add(presburger.Or(presburger.Not(presburger.EqF(a.i.Add(b.i, -1))), same))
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
			if a.kind != b.kind || a.k != b.k || q.read[k] || i > 12 {
				continue
			}
			q.read[k] = true
			q.add(presburger.Or(presburger.Not(presburger.EqF(a.a.Add(b.a, -1))), presburger.And(
				presburger.EqF(presburger.Var(a.q).Add(presburger.Var(b.q), -1)), presburger.EqF(presburger.Var(a.r).Add(presburger.Var(b.r), -1)))))
		}
	}
	for _, s := range x.sch {
		if !q.seen["?"+s.proxy] {
			continue
		}
		for _, i := range x.indices(rs, q.seen) {
			k := s.proxy + "@" + i.String()
			if q.read[k] || len(q.hyps) > 600 {
				continue
			}
			q.read[k] = true
			e := extend(s.env, s.x, i)
			dom := x.formula(s.dom, true, s.args, e)
			body := x.formula(s.body, s.neg, s.args, e)
			q.add(presburger.Or(presburger.Not(presburger.Prop(s.proxy)), dom, body))
		}
	}
	return len(q.hyps) > before
}

// indices are the terms a ∀ is instantiated at: what is read at, and what a hypothesis's own variable is.
func (x *prover) indices(rs []*read, seen map[string]bool) []presburger.Lin {
	var out []presburger.Lin
	had := map[string]bool{}
	add := func(l presburger.Lin) {
		if k := l.String(); !had[k] && len(out) < 24 {
			had[k] = true
			out = append(out, l)
		}
	}
	for _, r := range rs {
		add(r.i)
	}
	for _, n := range x.skolems {
		if seen[n] {
			add(presburger.Var(n))
		}
	}
	return out
}

// defined is what a read's table says of it.
func (q *query) defined(r *read) {
	x := q.x
	v := presburger.Var(r.name)
	for _, c := range x.tabs[r.t] {
		if !c.dead && !q.off[c] {
			x.assumes(c)
			q.add(c.of(r.i, v, x.length(r.t), nil))
		}
	}
	s := x.def[r.t]
	if s == nil {
		return
	}
	eq := func(l presburger.Lin) *presburger.Formula { return presburger.EqF(v.Add(l, -1)) }
	switch s.Op {
	case OSet:
		if !isInt(x.f.Types[s.Args[2]]) {
			return
		}
		j := x.lin(s.Args[1])
		d := r.i.Add(j, -1)
		if n, ok := number(d); ok {
			if n.Sign() == 0 {
				q.add(eq(x.lin(s.Args[2])))
			} else {
				q.add(eq(x.read(s.Args[0], r.i)))
			}
			return
		}
		at := presburger.EqF(d)
		q.add(presburger.Or(presburger.And(at, eq(x.lin(s.Args[2]))), presburger.And(presburger.Not(at), eq(x.read(s.Args[0], r.i)))))
	case OTabulate:
		b := s.Sub[0]
		if b.T != TYield || len(b.Args) != 1 || !isInt(x.f.Types[b.Args[0]]) {
			return
		}
		if l, ok := x.instance(x.lin(b.Args[0]), b, r.i); ok {
			out := presburger.Or(presburger.Ge(r.i.Scale(-1).Add(presburger.Const(1), -1)), presburger.Ge(r.i.Add(x.lin(s.Args[0]), -1)))
			q.add(presburger.Or(out, eq(l)))
		}
	case ONew, OZero:
		q.add(eq(presburger.Const(0)))
	case OArray:
		if len(s.Args) == 0 || len(s.Args) > 32 || !isInt(x.f.Types[s.Args[0]]) {
			return
		}
		var ds []*presburger.Formula
		for k, a := range s.Args {
			ds = append(ds, presburger.And(presburger.EqF(r.i.Add(presburger.Const(int64(k)), -1)), eq(x.lin(a))))
		}
		out := presburger.Or(presburger.Ge(r.i.Scale(-1).Add(presburger.Const(1), -1)), presburger.Ge(r.i.Add(presburger.Const(int64(len(s.Args))), -1)))
		q.add(presburger.Or(append(ds, out)...))
	case OIf, OLoop:
		q.add(x.joined(s, q.depth))
		n := 0
		x.exits(s, func(e *Region, _ *Region) {
			p := presburger.Prop(exitName(s, n))
			n++
			if k := x.nth[r.t]; k < len(e.Args) {
				q.add(presburger.Or(presburger.Not(p), eq(x.read(e.Args[k], r.i))))
			}
		})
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
	for v, k := range c.l.Coef {
		switch w, ok := sub[v]; {
		case v == elemVar:
			l = l.Add(elem, k)
		case ok:
			l = l.Add(w, k)
		default:
			l = l.Add(presburger.Var(v), k)
		}
	}
	f := presburger.Or(presburger.Ge(i.Scale(-1).Add(presburger.Const(1), -1)), presburger.Ge(i.Add(n, -1)), presburger.Ge(l))
	if c.mod > 1 {
		f = presburger.Or(presburger.Not(presburger.Div(c.mod, i.Add(presburger.Const(c.res), -1))), f)
	}
	return f
}

// tableCands are the candidates of what a loop's tables hold, from what the open claims read and how the loop's variables bound it.
func (x *prover) tableCands(s *Stmt, goals []presburger.Lin, root func(V) V) []*cand {
	var out []*cand
	seen := map[string]bool{}
	body := s.Sub[0]
	for k, p := range body.Params {
		if !isTable(x.f.Types[p]) || k >= len(s.Args) || !strings.HasPrefix(elemOf(x.f.Types[p]), "int") {
			continue
		}
		add := func(l presburger.Lin, mod, res int64) {
			key := fmt.Sprint(p, l, mod, res)
			c := l.Coef[elemVar]
			rest := l.Add(presburger.Var(elemVar), -c)
			if c == 0 || seen[key] || len(out) > 60 || !x.headed(s, rest) {
				return
			}
			seen[key] = true
			out = append(out, &cand{loop: s, l: l, tab: p, mod: mod, res: res})
		}
		one := presburger.Const(1)
		e := presburger.Var(elemVar)
		for _, g := range goals { // the length or the bound the claim is under
			for v, k := range g.Coef {
				if k > 0 && x.reads[v] == nil && v != elemVar {
					add(presburger.Var(v).Add(e, -1), 0, 0)
				}
			}
		}
		read := false
		for _, g := range goals {
			for v := range g.Coef {
				if r := x.reads[v]; r != nil && root(r.t) == root(p) {
					read = true
					l := g.Add(presburger.Var(v), -g.Coef[v]).Add(e, g.Coef[v])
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
			if j < len(s.Args) && isInt(x.f.Types[w]) {
				add(x.lin(w).Add(e, -1), 0, 0)
				add(x.lin(w).Add(e, -1).Add(one, -1), 0, 0)
			}
		}
	}
	return out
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
	for _, c := range l.Coef {
		if c < 0 {
			c = -c
		}
		for c != 0 {
			m, c = c, m%c
		}
	}
	if m <= 1 || m > 64 {
		return 0, 0
	}
	return m, new(big.Int).Mod(presburger.KOf(l), big.NewInt(m)).Int64()
}

// instance is a term of a region of one index, at another: its own index and the reads at it; false where it is of more.
func (x *prover) instance(l presburger.Lin, b *Region, i presburger.Lin) (presburger.Lin, bool) {
	out := presburger.ConstBig(presburger.KOf(l))
	p := fmt.Sprintf("v%d", b.Params[0])
	in := map[*Region]bool{b: true}
	for k := range b.Stmts {
		below(&b.Stmts[k], in)
	}
	for v, k := range l.Coef {
		switch r := x.reads[v]; {
		case v == p:
			out = out.Add(i, k)
		case r != nil && !in[x.home[r.t]]:
			j, ok := x.instance(r.i, b, i)
			if !ok {
				return l, false
			}
			out = out.Add(x.read(r.t, j), k)
		case x.vars[v] != nil && in[x.vars[v].home]:
			return l, false
		default:
			out = out.Add(presburger.Var(v), k)
		}
	}
	return out, true
}

// division is a quotient by a constant and its remainder, a function of what it divides.
type division struct {
	kind string
	k    int64
	a    presburger.Lin
	q, r string
}
