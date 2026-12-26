package ir

import (
	"github.com/hamzamez/oroboros/tally"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// TERMINATION ON THE IR: size-change termination over integer measures
// (Lee, Jones and Ben-Amram, "The size-change principle for program
// termination", POPL 2001), with the floor the integers lack supplied by the
// interval domain. It is the term analysis's argument (emit/sct.go), read off
// the IR's steps.
//
// THE GRAPHS. For a loop with parameters p₁…pₙ, each back edge e (a continue
// that some execution takes) gives a graph G_e over {1…n}. With an
// ORIENTATION σᵢ ∈ {+1, −1} per parameter, the measure μᵢ = σᵢ·pᵢ, an arc
// i → j is
//   - STRICT (↓) when μⱼ after e < μᵢ before e, on every execution of e;
//   - WEAK (↓=) when μⱼ after ≤ μᵢ before.
//
// Each label is read from one quantity, the step Δ ∋ aⱼ − pᵢ at e (delta
// against base pᵢ, met with the difference of the two facts there): for
// σ = +1 the arc is strict when Δ.hi ≤ −1 and weak when Δ.hi ≤ 0; for σ = −1,
// strict when Δ.lo ≥ 1 and weak when Δ.lo ≥ 0. Only σᵢ = σⱼ is related.
//
// THEOREM (size-change termination, integer form). Let C be the closure of
// {G_e} under composition, where (G;H)(i,k) is the best arc over j of
// G(i,j) then H(j,k), strict if either is. If every IDEMPOTENT G ∈ C (G;G = G)
// has an arc j → j that is strict and whose measure μⱼ has a lower bound at the
// loop head, the loop terminates.
//
// Proof. An infinite run is an infinite sequence of back edges. By Ramsey's
// theorem it splits, after a prefix, into segments whose composed graphs are
// one idempotent G. G's strict arc j → j says μⱼ falls by at least 1 across
// each segment, so it falls without bound; but μⱼ is bounded below at every
// loop head (the interval domain's post-fixpoint is an invariant there). ∎
//
// The floor is demanded of the WITNESS only: a loop that counts into an
// unbounded accumulator still terminates, since the accumulator is not what
// carries the argument. The closure is finite (3^(n²) graphs at most); it is
// cut at 4096, and a cut closure proves nothing.

type scArc uint8

const (
	scNone scArc = iota
	scWeak
	scStrict
)

type scGraph struct {
	n int
	a []scArc
}

func newSCGraph(n int) scGraph { return scGraph{n: n, a: make([]scArc, n*n)} }

func (g scGraph) at(i, j int) scArc { return g.a[i*g.n+j] }

func (g *scGraph) set(i, j int, v scArc) {
	if v > g.a[i*g.n+j] {
		g.a[i*g.n+j] = v
	}
}

func (g scGraph) key() string {
	var b strings.Builder
	for _, v := range g.a {
		b.WriteByte('0' + byte(v))
	}
	return b.String()
}

func composeSC(g, h scGraph) scGraph {
	out := newSCGraph(g.n)
	for i := 0; i < g.n; i++ {
		for j := 0; j < g.n; j++ {
			x := g.at(i, j)
			if x == scNone {
				continue
			}
			for k := 0; k < g.n; k++ {
				y := h.at(j, k)
				if y == scNone {
					continue
				}
				v := scWeak
				if x == scStrict || y == scStrict {
					v = scStrict
				}
				out.set(i, k, v)
			}
		}
	}
	return out
}

// sizeChangeTerminates decides the theorem's premise over the back edges'
// graphs, with floored(j) saying μⱼ is bounded below at the loop head.
func sizeChangeTerminates(edges []scGraph, floored func(int) bool) bool {
	if len(edges) == 0 {
		return true // no back edge is taken: the loop runs its body once
	}
	// one idempotent graph with no strict floored arc decides it, whatever the rest of the closure is, so each is asked as it is found (sctfail-2026-12-20): the closure of a parser's loop, which is proven nothing of, was
	// made whole, 4,096 graphs, at each decision, and then read. PlantClosureWhole reads it at the end.
	bad := func(g scGraph, k string) bool {
		for j := 0; j < g.n; j++ {
			if g.at(j, j) == scStrict && floored(j) {
				return false
			}
		}
		return composeSC(g, g).key() == k
	}
	seen := map[string]scGraph{}
	var work []scGraph
	add := func(g scGraph) bool {
		k := g.key()
		if _, dup := seen[k]; dup {
			return true
		}
		if !PlantClosureWhole && bad(g, k) {
			return false
		}
		seen[k] = g
		work = append(work, g)
		return true
	}
	for _, e := range edges {
		if !add(e) {
			return false
		}
	}
	for len(work) > 0 {
		if len(seen) >= 4096 {
			return false // a cut closure proves nothing
		}
		g := work[len(work)-1]
		work = work[:len(work)-1]
		for _, e := range edges {
			ClosureMade.Inc()
			if !add(composeSC(g, e)) {
				return false
			}
		}
	}
	if PlantClosureWhole {
		for k, g := range seen {
			if bad(g, k) {
				return false
			}
		}
	}
	return true
}

// ClosureMade counts the compositions made, for a test; PlantClosureWhole makes the closure before it is asked, as before (TestAClosureIsAskedAsItIsMade).
var (
	ClosureMade       tally.N
	PlantClosureWhole bool
)

// terminates is the theorem applied to one loop, after its last evaluation:
// s the loop, cur its parameters' facts at the head, lc its exits' records.
// plThe is v's place through its πs and its ascriptions, each the identity
// on its value: a loop's variable that the rung's ascription renamed (q, then
// p = the(q)) is the same variable for its steps (pairsel-2026-11-21).
func (a *intervals) plThe(v V) V {
	for {
		v = a.pl(v)
		d := a.def[v]
		if d == nil || d.Op != OThe || len(d.Args) != 1 {
			return v
		}
		v = d.Args[0]
	}
}

func (a *intervals) terminates(s *Stmt, cur []fact, lc *exitFacts) bool {
	body := s.Sub[0]
	n := len(body.Params)
	var taken []*Region
	steps := stepEdges(body)
	for _, cr := range exitRegions(body, TContinue) {
		if _, ok := lc.at[cr]; ok && !steps[cr] {
			taken = append(taken, cr)
		}
	}
	if len(taken) == 0 {
		return true
	}
	if a.measures(s, cur, lc, taken, nil) {
		return true
	}
	// A ROUND THAT IS NOT THE LAST GOES ON (goeson-2026-12-20): a run with no end is made of rounds that each take a continue, so each back edge's
	// arguments, the next round's variables, are in what the variables are where a continue is taken. A count of bytes written that stops the
	// NEXT round where it is 0 is at least 1 on every edge of such a run. What ends is then any loop the theorem finds to end with this assumed.
	// PlantNextRoundUnread.
	if PlantNextRoundUnread {
		return false
	}
	on := make([]iv, n)
	gives := false
	for q := range on {
		on[q] = ivBot
		for _, cr := range taken {
			on[q] = joinIV(on[q], lc.at[cr][1][q].v)
		}
		for _, cr := range taken {
			x := lc.at[cr][0][q].v
			gives = gives || meetIV(x, on[q]) != x
		}
	}
	return gives && a.measures(s, cur, lc, taken, on)
}

// stepDepth is how many definitions a loop's step is followed through: a heap's child, 2·i + 1 or 2·i + 2, comes through a choice and two claims, and at 4 the sift of the maps' keys was not proven to end (goeson-2026-12-20).
const stepDepth = 9

// PlantNextRoundUnread asks each back edge alone (TestARoundThatGoesOnIsReadBefore).
var PlantNextRoundUnread bool

// measures is the theorem asked of the loop, on the back edges whose arguments are in the sets on where they are given.
func (a *intervals) measures(s *Stmt, cur []fact, lc *exitFacts, taken []*Region, on []iv) bool {
	body := s.Sub[0]
	n := len(body.Params)
	// Each step aⱼ − pᵢ at each taken continue: the symbolic step against
	// base pᵢ, met with the facts' difference there (tripRefine's reading).
	type edge struct {
		cr   *Region
		i, j int
	}
	known := map[edge]iv{}
	var ask func(cr *Region, i, j int) iv
	step := func(cr *Region, i, j int) iv { // a function of the back edge and the pair, while the facts stand: asked again for the second orientation
		k := edge{cr, i, j}
		d, ok := known[k]
		if !ok {
			d = ask(cr, i, j)
			known[k] = d
		}
		return d
	}
	// WHAT IS KNOWN AT A BACK EDGE IS SET UP ONCE FOR IT, and every pair of variables is asked there: set up and undone for each pair, it was a third of the compile of a grammar's
	// program, whose loops carry a dozen variables over a dozen edges (nextrepairs-2026-12-26). So the pairs are asked edge by edge, and what was set up is undone when another is come to.
	var here *Region
	var leave []func()
	left := func() {
		for k := len(leave) - 1; k >= 0; k-- {
			leave[k]()
		}
		here, leave = nil, nil
	}
	defer left()
	come := func(cr *Region) {
		if here == cr {
			return
		}
		left()
		here = cr
		if on != nil { // an argument's value is what its name is of, and so is every other use of it
			was := map[V]fact{}
			for q, v := range cr.Args {
				for x := v; x >= 0; {
					f := a.fs[x]
					if _, had := was[x]; !had {
						was[x] = f
					}
					f.v = meetIV(f.v, on[q])
					a.fs[x] = f
					y := a.plThe(x)
					if y == x {
						break
					}
					x = y
				}
			}
			leave = append(leave, func() {
				for x, f := range was {
					a.fs[x] = f
				}
			})
		}
		leave = append(leave, a.atContinue(body.Params, lc.at[cr][1]))
		a.stepAt = cr
		leave = append(leave, func() { a.stepAt = nil })
	}
	ask = func(cr *Region, i, j int) iv {
		rec := lc.at[cr]
		come(cr)
		pi := a.plThe(body.Params[i])
		base := func(x V) bool { return a.plThe(x) == pi }
		d := a.deltaFrom(cr.Args[j], base, stepDepth)
		if d == ivTop {
			d = a.orderedAt(cr, cr.Args[j], base)
		}
		to := rec[0][j].v
		if on != nil {
			to = meetIV(to, on[j])
		}
		return meetIV(d, subIV(to, rec[1][i].v))
	}
	// ORIENTATION: +1 where a parameter never rises across a back edge, −1
	// where it never falls, and +1 as the guess otherwise (a division's step
	// is read by the descent laws, which ask for +1).
	orient := make([]int, n)
	wavers := make([]bool, n) // it rises across one back edge and falls across another
	any := false
	across := make([]iv, n)
	for j := range across {
		across[j] = ivBot
	}
	for _, cr := range taken {
		for j := range across {
			across[j] = joinIV(across[j], step(cr, j, j))
		}
	}
	for j, joined := range across {
		switch {
		case !joined.bot && !joined.nlo && joined.lo.sign() >= 0 && (joined.phi || joined.hi.sign() > 0):
			orient[j] = -1
		default:
			orient[j] = +1
			wavers[j] = !joined.bot && (joined.phi || joined.hi.sign() > 0)
			any = any || wavers[j]
		}
	}
	if a.changesSize(body, cur, taken, step, orient, nil) {
		return true
	}
	// A VARIABLE THAT GOES BOTH WAYS HAS TWO MEASURES, p and −p (nested-2026-12-12): the theorem is of any finite set of measures, and the one
	// orientation above is a guess for it. `k` of a scan inside a scan rises to its end and is set to 0 as the outer one moves, so −k is
	// what falls within a round; guessed +1, no loop over rows and cells written as one was proven to end. PlantOneOrientation guesses.
	return any && !PlantOneOrientation && a.changesSize(body, cur, taken, step, orient, wavers)
}

// PlantOneOrientation gives a variable that rises and falls one measure, as before (TestARestartedCounterEnds).
var PlantOneOrientation bool

// changesSize is the theorem over a loop's measures: σⱼ·pⱼ for each parameter, and both signs for one that wavers.
func (a *intervals) changesSize(body *Region, cur []fact, taken []*Region, step func(*Region, int, int) iv, orient []int, wavers []bool) bool {
	type measure struct{ p, sign int }
	var ms []measure
	for j, o := range orient {
		ms = append(ms, measure{j, o})
		if wavers != nil && wavers[j] {
			ms = append(ms, measure{j, -o})
		}
	}
	n := len(ms)
	var edges []scGraph
	for _, cr := range taken {
		g := newSCGraph(n)
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if ms[i].sign != ms[j].sign {
					continue
				}
				d := step(cr, ms[i].p, ms[j].p)
				if d.bot {
					continue
				}
				if ms[j].sign > 0 {
					switch {
					case !d.phi && d.hi.lt(ep{}):
						g.set(i, j, scStrict)
					case !d.phi && d.hi.sign() <= 0:
						g.set(i, j, scWeak)
					}
				} else {
					switch {
					case !d.nlo && d.lo.sign() > 0:
						g.set(i, j, scStrict)
					case !d.nlo && d.lo.sign() >= 0:
						g.set(i, j, scWeak)
					}
				}
			}
		}
		edges = append(edges, g)
	}
	return sizeChangeTerminates(edges, func(j int) bool {
		v := cur[ms[j].p].v
		if ms[j].sign > 0 {
			return !v.nlo && !v.bot
		}
		return !v.phi && !v.bot
	})
}

// stepEdges is the back edges a `receive` stands before: what must end is a process's step, from one message to the next, so a round that took one owes no descent (spec/processes.md §5).
func stepEdges(body *Region) map[*Region]bool {
	out := map[*Region]bool{}
	var walk func(r *Region, took bool)
	walk = func(r *Region, took bool) {
		for i := range r.Stmts {
			took = took || r.Stmts[i].Op == OCall && (strings.HasPrefix(r.Stmts[i].Name, core.ReceiveName+":"))
		}
		if r.T == TContinue && (took || PlantAnyRoundAStep && r != body) {
			out[r] = true
		}
		if r.T == TBranch {
			walk(r.Then, took)
			walk(r.Else, took)
		}
	}
	walk(body, false)
	return out
}

// PlantAnyRoundAStep takes every round for a step of a process's (TestAProcesssStepEnds).
var PlantAnyRoundAStep bool
