package ir

import (
	"slices"

	"github.com/hamzamez/oroboros/emit"
)

// A LOOP'S END IS A CLAIM (ends-2027-01-01). The size-change theorem (sct.go) asks of each back edge which of a loop's numbers fall, and reads it off the intervals, which know no relation that the program states. Euclid's gcd goes from (x, y) to (y mod x, x):
// its own lemma says the remainder is below x, the prover proves the result by it, and the loop was not proven to end. So where the intervals have failed, each back edge is asked of the prover as a fit is (fit.go), with the claims for facts:
//
//	p' < p, or p' ≤ p, at the edge, and 0 ≤ p where the loop is entered and at every round.
//
// What is made of the answers is the lexicographic order (Dershowitz and Manna 1979): a number that falls on some edges and rises on none of those left takes the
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

// LoopsEnding is which loops of f, a definition's body at unknowns with its claims in it, proven after it was made, end: of each node of the text, whether every loop of it does (eval/endsof.go).
func LoopsEnding(tg *emit.Target, f *Func) map[int]bool {
	if _, err := SelectNumbers(tg, f); err != nil {
		return nil
	}
	f.claimsProven()
	claimTables(tg, f)
	Decide(tg, f, false)
	askEnds(tg, f)
	ends := map[int]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OLoop && s.Node != 0 {
				was, met := ends[s.Node]
				ends[s.Node] = s.Halts && (was || !met)
			}
		}
	})
	return ends
}

// askEnds asks of each loop of g that its decision left not proven to end whether it does, what g claims being known at its point, and says so in g.
func askEnds(tg *emit.Target, g *Func) {
	if PlantEndsUnasked || len(g.facts) != g.NV() {
		return
	}
	same := throughPis(g)
	type edge struct { // of one number across one way back
		falls, stays *Claim
		kept         bool // it is the number itself
		at           *Region
		args         []V
	}
	type number struct {
		floor *Claim
		at    []edge
		head  *Region
		is    V
	}
	type asked struct {
		loop  *Stmt
		edges int
		of    []number
	}
	var loops []asked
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
				of := number{head: body, is: p}
				if v := g.facts[p].v; v.nlo {
					of.floor = &Claim{Of: "a loop's end", What: "a loop's end", Asked: true, Unsought: true, P: Cmp("ge", &Expr{K: EArg}, Const(0))}
				}
				for _, cr := range taken {
					if same(cr.Args[j]) == p {
						of.at = append(of.at, edge{kept: true})
						continue
					}
					of.at = append(of.at, edge{falls: less("lt"), stays: less("le"), at: cr, args: []V{cr.Args[j], p}})
				}
				l.of = append(l.of, of)
			}
			loops = append(loops, l)
		}
	})
	if len(loops) == 0 {
		return
	}
	// WHAT FALLS IS ASKED FIRST: a way back on which no number falls has none to take it away, whatever else is so, and the rest of that loop's questions would be for nothing.
	first := &asking{}
	for _, l := range loops {
		for _, of := range l.of {
			for _, e := range of.at {
				if !e.kept {
					first.at(e.at, e.falls, e.args...)
				}
			}
		}
	}
	no := first.answers(tg, g)
	then, open := &asking{}, loops[:0]
	for _, l := range loops {
		falls := make([]bool, l.edges)
		for _, of := range l.of {
			for k, e := range of.at {
				falls[k] = falls[k] || !e.kept && !no[e.falls]
			}
		}
		if slices.Contains(falls, false) {
			continue
		}
		open = append(open, l)
		for _, of := range l.of {
			if !slices.ContainsFunc(of.at, func(e edge) bool { return !e.kept && !no[e.falls] }) {
				continue
			}
			if of.floor != nil {
				then.head(of.head, of.floor, of.is)
			}
			if l.edges > 1 {
				for _, e := range of.at {
					if !e.kept && no[e.falls] {
						then.at(e.at, e.stays, e.args...)
					}
				}
			}
		}
	}
	loops = open
	for c := range then.answers(tg, g) {
		no[c] = true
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

// asking is questions put into a function, at a region's head or its end, and taken out again.
type asking struct{ heads, ends map[*Region][]Stmt }

func (a *asking) head(r *Region, c *Claim, vs ...V) {
	if a.heads == nil {
		a.heads = map[*Region][]Stmt{}
	}
	a.heads[r] = append(a.heads[r], Stmt{Op: ORequire, Claim: c, Args: vs})
}

func (a *asking) at(r *Region, c *Claim, vs ...V) {
	if a.ends == nil {
		a.ends = map[*Region][]Stmt{}
	}
	a.ends[r] = append(a.ends[r], Stmt{Op: ORequire, Claim: c, Args: vs})
}

// answers is which of them are not answered yes.
func (a *asking) answers(tg *emit.Target, g *Func) map[*Claim]bool {
	if len(a.heads)+len(a.ends) == 0 {
		return nil
	}
	stood := map[*Region][]Stmt{}
	for _, m := range []map[*Region][]Stmt{a.heads, a.ends} {
		for r := range m {
			if _, had := stood[r]; !had {
				stood[r] = r.Stmts
				r.Stmts = slices.Concat(a.heads[r], r.Stmts, a.ends[r])
			}
		}
	}
	no := fitsOpen(tg, g)
	for r, ss := range stood {
		r.Stmts = ss
	}
	return no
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
