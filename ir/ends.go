package ir

import (
	"slices"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/tally"
)

// A LOOP'S END IS A CLAIM (ends-2027-01-01). The size-change theorem (sct.go) asks of each back edge which of a loop's numbers fall, and reads it off the intervals, which know no relation that the program states. Euclid's gcd goes from (x, y) to (y mod x, x):
// its own lemma says the remainder is below x, the prover proves the result by it, and the loop was not proven to end. So where the intervals have failed, each back edge is asked of the prover as a fit is (fit.go), with the claims for facts:
//
//	p' < p, or p' ≤ p, at the edge, and 0 ≤ p where the loop is entered and at every round.
//
// What is made of the answers is the lexicographic order (Dershowitz and Manna 1979): a number that falls on some edges and rises on none of those left takes the
// edges it falls on out, and where none is left the loop ends. For a run with no end takes some set of edges for ever; the first number chosen that falls on one of them rises on none of them, and falls for ever, and is at least 0.
// A number p that rises and has an end above it, N by its interval, is the number N − p that falls: `p' > p` and `p' ≥ p` are asked of it, and nothing of its end.
//
// Asked where the theorem has failed, so a loop that was proven pays nothing, and never searched for: an invariant it needs is one the program states.

// PlantEndsUnasked asks the prover of no loop's end, as before; PlantRiseForgotten takes a number that may rise on another edge, and PlantFloorUnasked one that may fall for ever (TestALoopsEndIsAClaim).
var PlantEndsUnasked, PlantRiseForgotten, PlantFloorUnasked bool

// PlantRisingUnasked asks of no number whether it rises to an end it has, and PlantCeilingUnread takes one that has none (TestALoopsEndIsAClaim).
var PlantRisingUnasked, PlantCeilingUnread bool

// EndsSought counts the loops whose end the prover was asked, for tests.
var EndsSought tally.N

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

// LoopsEnding is which loops of f, a definition's body at unknowns with its claims in it, proven after it was made, end: of each node of the text, whether every loop of it does. Of the nodes given alone is it asked, of every one where none is (eval/endsof.go).
func LoopsEnding(tg *emit.Target, f *Func, of []int) map[int]bool {
	if _, err := SelectNumbers(tg, f); err != nil {
		return nil
	}
	f.claimsProven()
	claimTables(tg, f)
	Decide(tg, f, false)
	askEndsOf(tg, f, func(s *Stmt) bool { return of == nil || slices.Contains(of, s.Node) })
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
func askEnds(tg *emit.Target, g *Func) { askEndsOf(tg, g, func(*Stmt) bool { return true }) }

// askEndsOf is askEnds of the loops that are wanted.
func askEndsOf(tg *emit.Target, g *Func, wanted func(*Stmt) bool) {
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
		loop     *Stmt
		edges    int
		down, up []number // what may fall to 0, and what may rise to an end it has
	}
	var loops []*asked
	how := func(op string) *Claim {
		return &Claim{Of: "a loop's end", What: "a loop's end", Asked: true, Unsought: true, P: Cmp(op, &Expr{K: EArg}, &Expr{K: EArg, I: 1})}
	}
	g.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OLoop || s.Halts || !wanted(s) || s.Node != 0 && slices.Contains(g.EndsAsked, s.Node) {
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
			n, l := 0, &asked{loop: s, edges: len(taken)}
			for j, p := range body.Params {
				if !isZ(g.Types[p]) || !slices.ContainsFunc(taken, func(cr *Region) bool { return same(cr.Args[j]) != p }) {
					continue
				}
				number := func(less, most string) number {
					of := number{head: body, is: p}
					for _, cr := range taken {
						if same(cr.Args[j]) == p {
							of.at = append(of.at, edge{kept: true})
							continue
						}
						n++
						of.at = append(of.at, edge{falls: how(less), stays: how(most), at: cr, args: []V{cr.Args[j], p}})
					}
					return of
				}
				down, v := number("lt", "le"), g.facts[p].v
				if v.nlo {
					down.floor = &Claim{Of: "a loop's end", What: "a loop's end", Asked: true, Unsought: true, P: Cmp("ge", &Expr{K: EArg}, Const(0))}
				}
				l.down = append(l.down, down)
				if !v.phi || PlantCeilingUnread { // an end of its own, if only its word's: how near it is to it falls
					l.up = append(l.up, number("gt", "ge"))
				}
			}
			if len(l.down) > 0 && n <= endsAsked {
				EndsSought.Inc()
				loops = append(loops, l)
			}
		}
	})
	yes := map[*Claim]bool{} // what was asked and proven, and nothing else
	fallsSomewhere := func(of number) bool {
		return slices.ContainsFunc(of.at, func(e edge) bool { return !e.kept && yes[e.falls] })
	}
	// WHAT FALLS IS ASKED FIRST: a way back on which no number falls has none to take it away, whatever else is so, and the rest of that loop's questions would be for nothing. And what rises only of a loop that falling has not
	// brought to an end.
	for _, rising := range []bool{false, true} {
		if rising && PlantRisingUnasked {
			break
		}
		first := &asking{}
		for _, l := range loops {
			of := l.down
			if rising {
				of = l.up
			}
			for _, of := range of {
				for _, e := range of.at {
					if !e.kept {
						first.at(e.at, e.falls, e.args...)
					}
				}
			}
		}
		first.answers(tg, g, yes)
		then, near, left := &asking{}, []*asked(nil), []*asked(nil)
		for _, l := range loops {
			if rising {
				l.down = append(l.down, l.up...)
			}
			falls := make([]bool, l.edges)
			for _, of := range l.down {
				for k, e := range of.at {
					falls[k] = falls[k] || !e.kept && yes[e.falls]
				}
			}
			if slices.Contains(falls, false) {
				left = append(left, l)
				continue
			}
			near = append(near, l)
			for _, of := range l.down {
				if !fallsSomewhere(of) {
					continue
				}
				if of.floor != nil {
					then.head(of.head, of.floor, of.is)
				}
				for _, e := range of.at {
					if l.edges > 1 && !e.kept && !yes[e.falls] {
						then.at(e.at, e.stays, e.args...)
					}
				}
			}
		}
		then.answers(tg, g, yes)
		for _, l := range near {
			out := make([]bool, l.edges) // the edges a run with no end does not take for ever
			open := l.edges
			for more := true; more && open > 0; {
				more = false
				for _, of := range l.down {
					if of.floor != nil && !yes[of.floor] && !PlantFloorUnasked {
						continue
					}
					rises, falls := false, false
					for k, e := range of.at {
						if !out[k] && !e.kept {
							falls = falls || yes[e.falls]
							rises = rises || !yes[e.stays] && !yes[e.falls]
						}
					}
					if !falls || rises && !PlantRiseForgotten {
						continue
					}
					for k, e := range of.at {
						if !out[k] && !e.kept && yes[e.falls] {
							out[k], more = true, true
							open--
						}
					}
				}
			}
			if open == 0 {
				l.loop.Halts, l.loop.HaltsAsked = true, true
			} else {
				left = append(left, l)
			}
		}
		if loops = left; len(loops) == 0 {
			break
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

// answers puts into yes which of them are proven.
func (a *asking) answers(tg *emit.Target, g *Func, yes map[*Claim]bool) {
	if len(a.heads)+len(a.ends) == 0 {
		return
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
	for _, m := range []map[*Region][]Stmt{a.heads, a.ends} {
		for _, ss := range m {
			for _, q := range ss {
				yes[q.Claim] = !no[q.Claim]
			}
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
