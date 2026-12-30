package ir

import (
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/presburger"
	"github.com/hamzamez/oroboros/tally"
)

// A LAW IS ASKED WHERE A WHOLE SIDE OF IT STANDS. ∀ a ∀ b ∀ c : op(op(a, b), c) = op(a, op(b, c)) has three variables, and each was given every argument of op there is by itself (matching), so eighteen terms had it said 18³ times, 6,000 facts where
// one was the proof, and `op(op(p, back(p)), q) == op(p, op(back(p), q))` of a group on 0..99 was not proven in forty seconds. An application of the law that has all its variables is a pattern, and the instances are the ways it is one of the terms
// there are: op(op(p, back(p)), q) is op(op(a, b), c) at one (a, b, c) alone. These are the triggers of Simplify (Detlefs, Nelson and Saxe 2005) and E-matching (de Moura and Bjørner 2007), by the terms' names and by the equations that are
// known outright, one at each place, so they find less than every combination does. They are asked first where the combinations are many, and those after.
//
// BY WHAT IS KNOWN EQUAL, since an induction's step is where a law is used of what the hypothesis says: folded(t, k + n - 1) == op(folded(t, k), folded_from(t, k, n - 1)) is known, op(folded(t, k + n - 1), t[k + n - 1]) stands, and op(op(a, b), c) is
// nowhere written. By names alone the one instance was not found, and of every combination it was the one left out (setofvalues-2026-12-30). PlantLawByNames.

// PlantLawByNames matches a law's sides with the terms as they are named (TestALawIsAskedByWhatIsKnownEqual).
var PlantLawByNames bool

// PlantLawsWithoutEnd asks a law of what a law made, and again of that (TestALawIsAskedByWhatIsKnownEqual).
var PlantLawsWithoutEnd bool

// written are the applications a law is asked at: those the claim and what is known are of, and none a law's instance made. Associativity asked of what associativity made has no end, and the few were as many as every combination.
func (q *query) written(syms []sym) []sym {
	if PlantLawsWithoutEnd || len(q.made) == 0 {
		return syms
	}
	return slices.DeleteFunc(slices.Clone(syms), func(s sym) bool { return q.made[s.n] })
}

// ofLaw marks what an instance is of and nothing before it was.
func (q *query) ofLaw(f *presburger.Formula) {
	var mark func(n string)
	mark = func(n string) {
		s, in := q.x.syms[n]
		if !in || q.seen[n] || q.made[n] {
			return
		}
		if q.made == nil {
			q.made = map[string]bool{}
		}
		q.made[n] = true
		for _, a := range s.as {
			for _, t := range a.Terms() {
				mark(t.X)
			}
		}
	}
	for n := range f.Free() {
		mark(n)
	}
}

// equations are the applications each is known equal to, outright: a = b, b an application.
func (q *query) equations() map[string][]string {
	if PlantLawByNames {
		return nil
	}
	is := map[string][]string{}
	var of func(f *presburger.Formula)
	of = func(f *presburger.Formula) {
		if f.Kind == presburger.FAnd {
			for _, g := range f.Xs {
				of(g)
			}
		}
		if f.Kind != presburger.FEq {
			return
		}
		ts := f.T.Terms()
		if len(ts) != 2 {
			return
		}
		a, b := ts[0].X, ts[1].X
		if u, v := presburger.Var(a), presburger.Var(b); f.T.String() != u.Add(v, -1).String() && f.T.String() != v.Add(u, -1).String() { // a − b = 0, and no 2a = b or a = b + 1
			return
		}
		if _, in := q.x.syms[a]; in {
			is[b] = append(is[b], a)
		}
		if _, in := q.x.syms[b]; in {
			is[a] = append(is[a], b)
		}
	}
	for _, f := range q.known.All() {
		of(f)
	}
	return is
}

// PlantLawEverywhere asks a law at every combination at once, as before (TestALawIsAskedWhereItStands).
var PlantLawEverywhere bool

// LawProofs counts the claims proven of the whole patterns alone, for a test.
var LawProofs tally.N

// mostFacts is how many facts an attempt gathers before the few are asked first.
const mostFacts = 300

// sidesTried is how often in a row the few are asked first and prove nothing before they are asked first no more in that function: some laws, the triangle's of a distance, are used at terms nobody wrote as a whole side.
const sidesTried = 1

// lawPats are the variables of s, a law, and its applications that have them all; ok is false where it has none.
func (x *prover) lawPats(s *schema) (vars []string, pats []*Expr, ok bool) {
	if s.neg || PlantLawEverywhere {
		return nil, nil, false
	}
	var matrix []*Prop
	vars, matrix = []string{s.x}, []*Prop{s.dom}
	body := s.body
	for body != nil && body.K == PForall && len(body.Subs) == 2 {
		vars, matrix, body = append(vars, body.X), append(matrix, body.Subs[0]), body.Subs[1]
	}
	matrix = append(matrix, body)
	plain := true
	var free func(e *Expr) bool // it is of the law's variables, of what is known, and of functions alone
	free = func(e *Expr) bool {
		switch e.K {
		case EConst, EArg:
			return true
		case EVar:
			_, in := s.env[e.X]
			return in || slices.Contains(vars, e.X)
		case ESym:
			if e.Spec != nil || e.X == core.ElemsName || strName[e.X] {
				return false
			}
			for _, a := range e.Args {
				if !free(a) {
					return false
				}
			}
			return true
		}
		return false
	}
	for _, p := range matrix {
		if p == nil {
			continue
		}
		p.exprs(func(e *Expr) {
			plain = plain && e.K != EAt
			if e.K != ESym || !free(e) {
				return
			}
			for _, v := range vars {
				if !e.mentions(v) {
					return
				}
			}
			pats = append(pats, e)
		})
	}
	return vars, pats, plain && len(pats) > 0
}

// wholeSides are the terms the first variable of s, a law, is asked at by its whole patterns; ok is false where it has none, and is asked as any ∀ is.
func (x *prover) wholeSides(s *schema, syms []sym, is map[string][]string) (out []askedAt, ok bool) {
	vars, pats, ok := x.lawPats(s)
	if !ok {
		return nil, false
	}
	// each way e is l, as what its variables are then
	var match func(e *Expr, l presburger.Lin, at map[string]presburger.Lin, equal bool) []map[string]presburger.Lin
	match = func(e *Expr, l presburger.Lin, at map[string]presburger.Lin, equal bool) (ways []map[string]presburger.Lin) {
		if e.K == EVar && slices.Contains(vars, e.X) {
			if was, in := at[e.X]; !in {
				return []map[string]presburger.Lin{extend(at, e.X, l)}
			} else if was.String() == l.String() {
				return []map[string]presburger.Lin{at}
			}
			return nil
		}
		if e.K == ESym {
			ts := l.Terms()
			if len(ts) != 1 || presburger.Var(ts[0].X).String() != l.String() {
				return nil
			}
			names := []string{ts[0].X}
			if equal {
				names = append(names, is[ts[0].X]...)
			}
			for _, n := range names {
				f, in := x.syms[n]
				if !in || f.f != e.X || len(f.as) != len(e.Args) {
					continue
				}
				found := []map[string]presburger.Lin{at}
				for i, a := range e.Args {
					var next []map[string]presburger.Lin
					for _, w := range found {
						next = append(next, match(a, f.as[i], w, true)...)
					}
					found = next
				}
				ways = append(ways, found...)
			}
			return ways
		}
		cs := x.term(e, s.args, s.env)
		if len(cs) == 1 && len(cs[0].when) == 0 && len(cs[0].ex) == 0 && cs[0].l.String() == l.String() {
			return []map[string]presburger.Lin{at}
		}
		return nil
	}
	had := map[string]bool{}
	for _, e := range pats {
		for _, f := range syms {
			if f.f != e.X {
				continue
			}
			for _, at := range match(e, presburger.Var(f.n), map[string]presburger.Lin{}, false) { // f itself: what it equals is a term of its own
				if l := at[s.x]; !had[l.String()] {
					had[l.String()] = true
					gen := x.generation(l, 0)
					if u := x.specs[f.n]; u != nil {
						gen = max(gen, u.depth)
					}
					out = append(out, askedAt{l, gen})
				}
			}
		}
	}
	return out, true
}
