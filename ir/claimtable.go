package ir

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A TABLE A CLAIM NAMES IS A VALUE OF THE PROGRAM'S. `len(utf8_encode(s))` in a claim named a table by its term, and what the prover knows of a table, its length, its elements and what a ∀ says at each index
// it is read at, it knows of a value. So `a = utf8_encode(s); assert len(a) == len(utf8_encode(s))` was refused: of f(x) and f(x) one was a value and the other a name.
//
// So the call is made where the claim stands, of the same values, and the claim is of what it answers. IT IS THE PROOF'S AND NOT THE PROGRAM'S: a pure call that nothing but a claim reads is left out when the
// claims are (Prune), and f(x) is f(x) wherever it is, for f pure and x no object, which is another thing after what changes it (epoch.go). A call of a variable a quantifier binds has no place to stand, and is a
// term as before.

// PlantClaimsTableNamed leaves a claim's table its term (TestATableAClaimNamesIsTheCalls).
var PlantClaimsTableNamed bool

// claimTables makes each table f's claims name.
func claimTables(tg *emit.Target, f *Func) {
	if PlantClaimsTableNamed {
		return
	}
	f.Walk(func(r *Region) {
		var out []Stmt
		for i := range r.Stmts {
			s := r.Stmts[i]
			if s.Op == ORequire && s.Claim != nil && s.Claim.P != nil {
				if calls := claimCalls(tg, f, &s); len(calls) > 0 {
					if out == nil {
						out = append(out, r.Stmts[:i]...)
					}
					out = append(out, calls...)
				}
			}
			if out != nil {
				out = append(out, s)
			}
		}
		if out != nil {
			r.Stmts = out
		}
	})
}

// claimCalls is the calls of the tables s's claim names, the claim now of them.
func claimCalls(tg *emit.Target, f *Func, s *Stmt) (calls []Stmt) {
	made := map[string]int{} // a call's text, and which operand of the claim it is
	args := s.Args
	var expr func(e *Expr) *Expr
	var prop func(p *Prop) *Prop
	expr = func(e *Expr) *Expr {
		if e == nil {
			return nil
		}
		g := *e
		g.L, g.R, g.Cond = expr(e.L), expr(e.R), prop(e.Cond)
		g.Args = nil
		for _, a := range e.Args {
			g.Args = append(g.Args, expr(a))
		}
		if e.K != ESym || e.Spec != nil {
			return &g
		}
		p, ok := tg.Prims.Get(e.X)
		if !ok || !p.Pure || p.Spec || len(p.Results) > 1 || !isTable(p.Result) || len(p.Args) != len(g.Args) {
			return &g
		}
		c := Stmt{Op: OCall, Name: e.X, Src: s.Src}
		for _, a := range g.Args {
			if a.K != EArg || tg.Object(f.Types[args[a.I]]) || strings.HasPrefix(f.Types[args[a.I]], core.CallbackPrefix) {
				return &g
			}
			c.Args = append(c.Args, args[a.I])
		}
		key := c.Name + fmt.Sprint(c.Args)
		k, had := made[key]
		if !had {
			v := V(len(f.Types))
			f.Types = append(f.Types, p.Result)
			c.Res = []V{v}
			calls = append(calls, c)
			k = len(args)
			args, made[key] = append(args[:k:k], v), k
		}
		return &Expr{K: EArg, I: k}
	}
	prop = func(p *Prop) *Prop {
		if p == nil {
			return nil
		}
		q := *p
		q.L, q.R = expr(p.L), expr(p.R)
		q.Subs = nil
		for _, x := range p.Subs {
			q.Subs = append(q.Subs, prop(x))
		}
		return &q
	}
	p := prop(s.Claim.P)
	if len(calls) > 0 {
		c := *s.Claim
		c.P = p
		s.Claim, s.Args = &c, args
	}
	return calls
}
