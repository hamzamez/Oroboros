package ir

import (
	"github.com/hamzamez/oroboros/emit"
)

// A LOOP'S END IS A CLAIM (ends-2027-01-01). The size-change theorem (sct.go) asks of each back edge which of a loop's numbers fall, and reads it off the intervals, which know no relation that the program states. Euclid's gcd goes from (x, y) to (y mod x, x):
// its own lemma says the remainder is below x, the prover proves the result by it, and the loop was not proven to end. So where the intervals have failed, each back edge is asked of the prover as a fit is (fit.go), with the claims for facts:
//
//	p' < p, or p' ≤ p, at the edge, and 0 ≤ p where the loop is entered and at every round.
//
// What is made of the answers is the lexicographic order (Dershowitz and Manna 1979; complete for rankings of linear loops' variables taken one by one, Alias et al. 2010): a number that falls on some edges and rises on none of those left takes the
// edges it falls on out, and where none is left the loop ends. For a run with no end takes some set of edges for ever; the first number chosen that falls on one of them rises on none of them, and falls for ever, and is at least 0.
//
// Asked where the theorem has failed, so a loop that was proven pays nothing, and never searched for: an invariant it needs is one the program states.

// PlantEndsUnasked asks the prover of no loop's end, as before; PlantRiseForgotten takes a number that may rise on another edge, and PlantFloorUnasked one that may fall for ever (TestALoopsEndIsAClaim).
var PlantEndsUnasked, PlantRiseForgotten, PlantFloorUnasked bool

// endsAsked is how many questions one loop is worth: a parsing machine of twenty numbers and thirty edges is none of them proven, and would be asked 1,200.
const endsAsked = 64

// endsOfClaims asks of g, f with its claims, whether the loops of f not proven to end do, and says so in f: how many.
func endsOfClaims(tg *emit.Target, f, g *Func, checked bool) int {
	if PlantEndsUnasked {
		return 0
	}
	open := map[*sized]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OLoop && s.sized != nil && !s.Halts {
				open[s.sized] = true
			}
		}
	})
	if len(open) == 0 {
		return 0
	}
	if !checked {
		g.claimsProven()
	}
	claimTables(tg, g)
	Decide(tg, g, checked)
	askEnds(tg, g)
	ends := map[*sized]bool{}
	g.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OLoop && s.sized != nil && s.Halts {
				ends[s.sized] = true
			}
		}
	})
	n := 0
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OLoop && s.sized != nil && !s.Halts && ends[s.sized] {
				s.Halts, s.HaltsAsked = true, true
				n++
			}
		}
	})
	return n
}

// askEnds asks of each loop of g that its decision left not proven to end whether it does, what g claims being known at its point, and says so in g.
func askEnds(tg *emit.Target, g *Func) {
	if PlantEndsUnasked || len(g.facts) != g.NV() {
		return
	}
	same := throughPis(g)
	type edge struct {
		falls, stays *Claim // of one number across one edge: nil where it is the number itself
		kept         bool
	}
	type asked struct {
		loop  *Stmt
		edges int
		of    []struct {
			floor *Claim
			at    []edge
		}
	}
	var loops []asked
	type put struct {
		c    *Claim
		args []V
	}
	puts := map[*Region][]put{}
	heads := map[*Region][]put{}
	less := func(op string) *Claim {
		return &Claim{Of: "a loop's end", What: "a loop's end", Asked: true, Unsought: true, P: Cmp(op, &Expr{K: EArg}, &Expr{K: EArg, I: 1})}
	}
	g.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OLoop || s.Halts {
				continue
			}
			body := s.Sub[0]
			steps := stepEdges(body)
			var taken []*Region
			for _, cr := range exitRegions(body, TContinue) {
				if !steps[cr] {
					taken = append(taken, cr)
				}
			}
			var numbers []int
			n := 0
			for j, p := range body.Params {
				if !isZ(g.Types[p]) {
					continue
				}
				moves := 0
				for _, cr := range taken {
					if same(cr.Args[j]) != p {
						moves++
					}
				}
				if moves > 0 {
					numbers = append(numbers, j)
					n += 2*moves + 1
				}
			}
			if len(taken) == 0 || len(numbers) == 0 || n > endsAsked {
				continue
			}
			l := asked{loop: s, edges: len(taken)}
			for _, j := range numbers {
				p := body.Params[j]
				var of struct {
					floor *Claim
					at    []edge
				}
				if v := g.facts[p].v; v.nlo {
					of.floor = &Claim{Of: "a loop's end", What: "a loop's end", Asked: true, Unsought: true, P: Cmp("ge", &Expr{K: EArg}, Const(0))}
					heads[body] = append(heads[body], put{of.floor, []V{p}})
				}
				for _, cr := range taken {
					if same(cr.Args[j]) == p {
						of.at = append(of.at, edge{kept: true})
						continue
					}
					e := edge{falls: less("lt"), stays: less("le")}
					puts[cr] = append(puts[cr], put{e.falls, []V{cr.Args[j], p}}, put{e.stays, []V{cr.Args[j], p}})
					of.at = append(of.at, e)
				}
				l.of = append(l.of, of)
			}
			loops = append(loops, l)
		}
	})
	if len(loops) == 0 {
		return
	}
	stood := map[*Region][]Stmt{}
	for _, m := range []map[*Region][]put{heads, puts} {
		for r := range m {
			if _, had := stood[r]; had {
				continue
			}
			stood[r] = r.Stmts
			var out []Stmt
			for _, p := range heads[r] {
				out = append(out, Stmt{Op: ORequire, Claim: p.c, Args: p.args})
			}
			out = append(out, r.Stmts...)
			for _, p := range puts[r] {
				out = append(out, Stmt{Op: ORequire, Claim: p.c, Args: p.args})
			}
			r.Stmts = out
		}
	}
	no := fitsOpen(tg, g)
	for r, ss := range stood {
		r.Stmts = ss
	}
	for _, l := range loops {
		out := make([]bool, l.edges) // the edges a run with no end does not take for ever
		left := l.edges
		for more := true; more && left > 0; {
			more = false
			for _, of := range l.of {
				if of.floor != nil && no[of.floor] && !PlantFloorUnasked {
					continue
				}
				rises, falls := false, false
				for k, e := range of.at {
					if !out[k] && !e.kept {
						falls = falls || !no[e.falls]
						rises = rises || no[e.stays] && no[e.falls]
					}
				}
				if !falls || rises && !PlantRiseForgotten {
					continue
				}
				for k, e := range of.at {
					if !out[k] && !e.kept && !no[e.falls] {
						out[k], more = true, true
						left--
					}
				}
			}
		}
		if left == 0 {
			l.loop.Halts, l.loop.HaltsAsked = true, true
		}
	}
}

// throughPis is each value of f through its πs and its ascriptions, which are the value.
func throughPis(f *Func) func(V) V {
	from := map[V]V{}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			from[pi.V] = pi.Of
		}
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OThe && len(s.Args) == 1 && len(s.Res) == 1 {
				from[s.Res[0]] = s.Args[0]
			}
		}
	})
	return func(v V) V {
		for of, ok := from[v]; ok; of, ok = from[v] {
			v = of
		}
		return v
	}
}
