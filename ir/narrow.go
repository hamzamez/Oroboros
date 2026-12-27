package ir

import (
	"fmt"
	"slices"

	"github.com/hamzamez/oroboros/presburger"
)

// THE VALUES A CLAIM RESTS ON, one at a time. A loop's variable is made by its first value, its next values and the conditions on the ways to them, and by nothing else of the loop: so the invariants a claim can use are
// of the variables come to from it, and not of every variable of a loop one of them is in, nor of every loop inside it. `sliced` takes a loop whole, and a parser's nine loops of a grammar were searched for a claim of one position: 99 loops and
// 6,800 obligations for the eight claims of a program (modular-2026-12-26). What is known of two values by one sentence joins them, a claim's conjunct as the program wrote it. It decides nothing: a claim still open is sought in the whole of `sliced`.

// PlantVariablesSliceUnread searches every variable of every loop `sliced` takes at once, as before (TestAClaimsVariablesAreSought).
var PlantVariablesSliceUnread bool

// resting is the values open rests on, and the loops they are variables of: the nearest first, and no more of them once there are `most` loops, where it says there are others.
func (x *prover) resting(open []*Stmt, most int) (map[V]bool, map[*Stmt]bool, bool) {
	type at struct {
		s *Stmt
		j int
	}
	type sentence struct{ args, lens []V }
	def, param, pi := map[V]at{}, map[V]at{}, map[V]Pi{}
	bound := map[V]*Stmt{}
	said := map[V][]*sentence{} // what is known of a value
	x.f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			pi[p.V] = p
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for j, v := range s.Res {
				def[v] = at{s, j}
			}
			if s.Op == OLoop && len(s.Sub) == 1 {
				for j, p := range s.Sub[0].Params {
					param[p] = at{s, j}
				}
			} else { // a rule's index, below the length it is given
				for _, sub := range s.Sub {
					for _, p := range sub.Params {
						bound[p] = s
					}
				}
			}
			if s.Op == ORequire && s.Claim != nil && s.Claim.P != nil && !s.Claim.Asked {
				for _, c := range conjunctsOf(s.Claim.P) {
					args, lens := argumentsOf(c, s.Args)
					n := &sentence{args, lens}
					for _, a := range args {
						said[a] = append(said[a], n)
					}
				}
			}
		}
	})
	vars, need := map[V]bool{}, map[*Stmt]bool{}
	seenOf := map[*sentence]bool{}
	var work []V
	visit := func(v V) {
		if v >= 0 && !vars[v] {
			vars[v] = true
			work = append(work, v)
		}
	}
	// long visits what a table's length is made of, which is no element of it
	long := func(t V) {
		t = x.lroot(t)
		if d, ok := def[t]; ok && d.s.Op != OLoop && d.s.Op != OIf && d.s.Op != OSet {
			for _, a := range d.s.Args {
				visit(a)
			}
			return
		}
		visit(t)
	}
	// way visits the conditions on the way to a region, up to one
	way := func(r, to *Region) {
		for r != nil && r != to {
			g, ok := x.up[r]
			if !ok {
				return
			}
			if g.sense != 0 {
				visit(g.cond)
			}
			r = g.in
		}
	}
	exits := func(s *Stmt, j int, t Term) {
		for _, q := range s.Sub {
			for _, l := range leaves(q, t) {
				if j < len(l.Args) {
					visit(l.Args[j])
					way(l, q)
				}
			}
		}
	}
	for _, s := range open {
		args, lens := argumentsOf(s.Claim.P, s.Args)
		for _, a := range args {
			visit(a)
		}
		for _, t := range lens {
			long(t)
		}
		if at, ok := x.claimAt[s]; ok {
			way(at.r, nil)
		}
	}
	for len(work) > 0 {
		if most > 0 && len(need) >= most {
			return vars, need, true
		}
		v := work[0] // the one met first, so that what is near is reached before what is far
		work = work[1:]
		for _, n := range said[v] {
			if !seenOf[n] {
				seenOf[n] = true
				for _, a := range n.args {
					visit(a)
				}
				for _, t := range n.lens {
					long(t)
				}
			}
		}
		if p, ok := pi[v]; ok {
			visit(p.Of)
			visit(p.Other)
		}
		if p, ok := param[v]; ok {
			if p.j < len(p.s.Args) {
				visit(p.s.Args[p.j])
			}
			exits(p.s, p.j, TContinue)
			if !need[p.s] {
				need[p.s] = true
				way(x.up[p.s.Sub[0]].in, nil)
			}
			continue
		}
		if s := bound[v]; s != nil {
			for _, a := range s.Args {
				visit(a)
			}
		}
		d, ok := def[v]
		if !ok {
			continue
		}
		switch d.s.Op {
		case OLoop:
			exits(d.s, d.j, TBreak)
		case OIf:
			exits(d.s, d.j, TYield)
		default:
			for _, a := range d.s.Args {
				visit(a)
			}
			for _, sub := range d.s.Sub {
				for _, w := range freeIn(sub) {
					visit(w)
				}
				(&Func{Body: sub}).Walk(func(r *Region) {
					for i := range r.Stmts {
						for _, w := range r.Stmts[i].Res {
							visit(w)
						}
					}
				})
			}
		}
	}
	return vars, need, false
}

// partsOf is the open claims by their conjuncts, those that do not follow already: a conjunction is what its parts are, and what one of them wants searched is no matter of the others'. A part is a claim of its
// own at the same place; of is the one it is of.
func (x *prover) partsOf(open []*Stmt) (parts []*Stmt, of map[*Stmt]*Stmt) {
	of = map[*Stmt]*Stmt{}
	for _, s := range open {
		at := x.claimAt[s]
		cs := conjunctsOf(s.Claim.P)
		if len(cs) == 1 || PlantConjunctsTogether {
			parts, of[s] = append(parts, s), s
			continue
		}
		for _, c := range cs {
			if x.prove(at.r, at.at, c, s.Args) > 0 {
				continue
			}
			claim, part := *s.Claim, *s
			claim.P, part.Claim = c, &claim
			x.claimAt[&part] = at
			parts, of[&part] = append(parts, &part), s
		}
	}
	return parts, of
}

// PlantConjunctsTogether seeks a claim whole, as before (TestTheNearestLoopsAreSearchedFirst).
var PlantConjunctsTogether bool

// NEAREST FIRST. What makes a fact of a table true is, nearly always, the loops that write it; but a value rests on the conditions on its way, those on their values, and so on, and in a `main` with ninety loops inlined
// that is all of them: 119 loops and 17,000 questions for three facts of one hash table (nearfirst-2026-12-27). A search is sound whatever loops it is of, for what it keeps is inductive by itself. So it is of the
// nearest first, and of four times as many where a claim is open still: iterative deepening (Korf 1985), whose failures cost a third of the last search at most, where a search's cost is the loops'.
const nearLoops = 8

// PlantAllLoopsAtOnce searches every loop the claims rest on at the first, as before (TestTheNearestLoopsAreSearchedFirst).
var PlantAllLoopsAtOnce bool

// argumentsOf is the values a formula names, and the tables it names the length of alone.
func argumentsOf(p *Prop, as []V) (args, lens []V) {
	of := map[*Expr]bool{} // a table whose length is said
	p.exprs(func(e *Expr) {
		if e.K == ELen && e.L != nil && e.L.K == EArg && e.L.I < len(as) {
			of[e.L] = true
			lens = append(lens, as[e.L.I])
		}
		if e.K == EArg && !of[e] && e.I < len(as) {
			args = append(args, as[e.I])
		}
	})
	return args, lens
}

// ofResting is the candidates of a loop's that are of the variables sought alone.
func (x *prover) ofResting(s *Stmt, cs []*cand) []*cand {
	if x.rests == nil {
		return cs
	}
	other := map[string]bool{} // its variables a claim does not rest on
	for _, p := range s.Sub[0].Params {
		if !x.rests[p] {
			other[fmt.Sprintf("v%d", p)] = true
		}
	}
	out := cs[:0:0]
	for _, c := range cs {
		ok := c.whole != nil || !slices.ContainsFunc(c.l.Terms(), func(t presburger.Term) bool { return other[t.X] })
		if ok && c.whole == nil && c.first != nil {
			ok = !slices.ContainsFunc(c.first.Terms(), func(t presburger.Term) bool { return other[t.X] })
		}
		if ok {
			out = append(out, c)
		}
	}
	return out
}
