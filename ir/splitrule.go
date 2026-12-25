package ir

import (
	"slices"

	"github.com/hamzamez/oroboros/core"
)

// A RULE ON A SPLIT DOMAIN IS TWO RULES (ADR 0108): `array { if k < c { f(k) } else { g(k) } : k ∈ 0..n-1 }`, c one value for all of them, is f on [0, m) beside
// g on [m, n), m = min(max(c, 0), n), a function out of a sum being the pair of its parts. A printer that makes a loop of a rule makes two, the entries in
// the same order, and neither asks which side it is on: a join of two texts was a byte at a time, and is two copies the host's compiler knows
// (concat-2026-12-25).

// SplitRules is f with each such rule given its two bodies: Sub[0] below c, Sub[1] from c on, and Args[1] is c. It is a printer's, made of its own copy, and f
// where there is none.
func SplitRules(f *Func) *Func {
	if PlantRuleUnsplit {
		return f
	}
	any := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OTabulate {
				_, at := splitOf(s)
				any = any || at >= 0
			}
		}
	})
	if !any {
		return f
	}
	g := f.Clone()
	g.Walk(func(r *Region) {
		for i := 0; i < len(r.Stmts); i++ {
			s := r.Stmts[i]
			if s.Op != OTabulate || len(s.Sub) != 1 {
				continue
			}
			c, at := splitOf(&s)
			if at < 0 {
				continue
			}
			body, below := s.Sub[0], s.Sub[0].Stmts[at].Op == OLt || s.Sub[0].Stmts[at].Op == OGt
			if c.made != nil { // of the rule's body, and made before it
				d := *c.made
				d.Args, d.Res = slices.Clone(d.Args), []V{g.fresh(g.Types[c.v])}
				c.v = d.Res[0]
				r.Stmts = slices.Insert(r.Stmts, i, d)
				i++
			}
			if as := sameLength(body, c); !PlantSplitLengthAsked { // so that neither part asks the length again at every entry
				body = copyRegion(body, as)
				undefine(body, c.v)
				_, at = splitOf(&Stmt{Sub: []*Region{body}})
			}
			own := map[V]bool{}
			defined(body, own)
			to := map[V]V{}
			from := copyRegion(body, func(v V) V {
				if !own[v] {
					return v
				}
				if _, ok := to[v]; !ok {
					to[v] = g.fresh(g.Types[v])
				}
				return to[v]
			})
			settled := func(b *Region, yes bool) {
				x := &b.Stmts[at]
				q := x.Res[0]
				yes = yes != PlantRuleSidesSwapped
				*x = Stmt{Op: OConst, Res: x.Res, Lit: core.Bool(yes)}
				for j := range b.Stmts { // the side that is not taken is nothing
					if d := &b.Stmts[j]; d.Op == OIf && d.Args[0] == q {
						if yes {
							d.Sub[1] = &Region{T: TUnreachable, Pis: d.Sub[1].Pis}
						} else {
							d.Sub[0] = &Region{T: TUnreachable, Pis: d.Sub[0].Pis}
						}
					}
				}
			}
			settled(body, below)
			settled(from, !below)
			t := &r.Stmts[i]
			t.Args, t.Sub = append(slices.Clone(t.Args), c.v), []*Region{body, from}
		}
	})
	return g
}

// PlantRuleUnsplit prints a rule as one loop, and PlantRuleSidesSwapped settles each half's question as the other's (TestAJoinIsTwoCopies, TestARuleOnASplitDomainIsTwoLoops).
var PlantRuleUnsplit, PlantRuleSidesSwapped bool

// PlantSplitLengthAsked leaves the length the domain is split at to be read again by each entry (TestAJoinIsTwoCopies).
var PlantSplitLengthAsked bool

// splitEnd is where a rule's domain is split: a value of outside it, or what a statement of its body makes of values of outside.
type splitEnd struct {
	v    V
	made *Stmt
}

// splitOf is the first comparison of a rule's index with one value for all its entries that a branch of its body asks, k < c, c > k and their contraries, and where in the
// body it stands, -1 where there is none.
func splitOf(s *Stmt) (splitEnd, int) {
	b := s.Sub[0]
	k, own, asked := b.Params[0], map[V]bool{}, map[V]bool{}
	defined(b, own)
	for i := range b.Stmts {
		if d := &b.Stmts[i]; d.Op == OIf {
			asked[d.Args[0]] = true
		}
	}
	if b.T == TBranch {
		asked[b.Cond] = true
	}
	for i := range b.Stmts {
		d := &b.Stmts[i]
		var c V
		switch {
		case len(d.Args) != 2 || len(d.Res) != 1 || !asked[d.Res[0]]:
			continue
		case (d.Op == OLt || d.Op == OGe) && d.Args[0] == k:
			c = d.Args[1]
		case (d.Op == OGt || d.Op == OLe) && d.Args[1] == k:
			c = d.Args[0]
		default:
			continue
		}
		if !own[c] {
			return splitEnd{v: c}, i
		}
		for j := range b.Stmts[:i] {
			if m := &b.Stmts[j]; len(m.Res) == 1 && m.Res[0] == c && (m.Op == OLen && !own[m.Args[0]] || m.Op == OConst && m.Lit.Kind == core.KInt && m.Lit.Int > 0) {
				return splitEnd{v: c, made: m}, i
			}
		}
	}
	return splitEnd{}, -1
}

// sameLength reads as c every length in b of the table whose length c is.
func sameLength(b *Region, c splitEnd) func(V) V {
	of := map[V]V{}
	base := func(v V) V {
		for {
			w, ok := of[v]
			if !ok {
				return v
			}
			v = w
		}
	}
	is := map[V]bool{}
	var walk func(r *Region)
	walk = func(r *Region) {
		if r == nil {
			return
		}
		for _, p := range r.Pis {
			of[p.V] = p.Of
		}
		for i := range r.Stmts {
			d := &r.Stmts[i]
			if c.made != nil && c.made.Op == OLen && d.Op == OLen && base(d.Args[0]) == base(c.made.Args[0]) {
				is[d.Res[0]] = true
			}
			for _, sub := range d.Sub {
				walk(sub)
			}
		}
		walk(r.Then)
		walk(r.Else)
	}
	walk(b)
	return func(v V) V {
		if is[v] {
			return c.v
		}
		return v
	}
}

// undefine takes out of r what defines v.
func undefine(r *Region, v V) {
	if r == nil {
		return
	}
	r.Stmts = slices.DeleteFunc(r.Stmts, func(s Stmt) bool { return len(s.Res) == 1 && s.Res[0] == v })
	for i := range r.Stmts {
		for _, sub := range r.Stmts[i].Sub {
			undefine(sub, v)
		}
	}
	undefine(r.Then, v)
	undefine(r.Else, v)
}

// defined puts what r and the regions in it define into own.
func defined(r *Region, own map[V]bool) {
	if r == nil {
		return
	}
	for _, v := range r.Params {
		own[v] = true
	}
	for _, p := range r.Pis {
		own[p.V] = true
	}
	for i := range r.Stmts {
		for _, v := range r.Stmts[i].Res {
			own[v] = true
		}
		for _, sub := range r.Stmts[i].Sub {
			defined(sub, own)
		}
	}
	defined(r.Then, own)
	defined(r.Else, own)
}
