package ir

import (
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/presburger"
	"github.com/hamzamez/oroboros/tally"
)

// A LAW IS ASKED WHERE A WHOLE SIDE OF IT STANDS. ∀ a ∀ b ∀ c : op(op(a, b), c) = op(a, op(b, c)) has three variables, and each was given every argument of op there is by itself (matching), so eighteen terms had it said 18³ times, 6,000 facts where
// one was the proof, and `op(op(p, back(p)), q) == op(p, op(back(p), q))` of a group on 0..99 was not proven in forty seconds. An application of the law that has all its variables is a pattern, and the instances are the ways it is one of the terms
// there are: op(op(p, back(p)), q) is op(op(a, b), c) at one (a, b, c) alone. These are the triggers of Simplify (Detlefs, Nelson and Saxe 2005) and E-matching (de Moura and Bjørner 2007), by the terms' names and not modulo what is equal, so they
// find less than every combination does. They are asked first where the combinations are many, and those after.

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
func (x *prover) wholeSides(s *schema, syms []sym) (out []askedAt, ok bool) {
	vars, pats, ok := x.lawPats(s)
	if !ok {
		return nil, false
	}
	var match func(e *Expr, l presburger.Lin, at map[string]presburger.Lin) bool
	match = func(e *Expr, l presburger.Lin, at map[string]presburger.Lin) bool {
		if e.K == EVar && slices.Contains(vars, e.X) {
			if was, in := at[e.X]; in {
				return was.String() == l.String()
			}
			at[e.X] = l
			return true
		}
		if e.K == ESym {
			ts := l.Terms()
			if len(ts) != 1 || presburger.Var(ts[0].X).String() != l.String() {
				return false
			}
			f, in := x.syms[ts[0].X]
			if !in || f.f != e.X || len(f.as) != len(e.Args) {
				return false
			}
			for i, a := range e.Args {
				if !match(a, f.as[i], at) {
					return false
				}
			}
			return true
		}
		cs := x.term(e, s.args, s.env)
		return len(cs) == 1 && len(cs[0].when) == 0 && len(cs[0].ex) == 0 && cs[0].l.String() == l.String()
	}
	had := map[string]bool{}
	for _, e := range pats {
		for _, f := range syms {
			at := map[string]presburger.Lin{}
			if f.f != e.X || !match(e, presburger.Var(f.n), at) {
				continue
			}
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
	return out, true
}
