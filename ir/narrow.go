package ir

import (
	"fmt"
	"maps"
	"slices"

	"github.com/hamzamez/oroboros/presburger"
)

// THE VALUES A CLAIM RESTS ON, one at a time. A loop's variable is made by its first value, its next values and the conditions on the ways to them, and by nothing else of the loop: so the invariants a claim can use are
// of the variables come to from it, and not of every variable of a loop one of them is in, nor of every loop inside it. `sliced` takes a loop whole, and a parser's nine loops of a grammar were searched for a claim of one position: 99 loops and
// 6,800 obligations for the eight claims of a program (modular-2026-12-26). What is known of two values by one sentence joins them, a claim's conjunct as the program wrote it. It decides nothing: a claim still open is sought in the whole of `sliced`.

// PlantVariablesSliceUnread searches every variable of every loop `sliced` takes at once, as before (TestAClaimsVariablesAreSought).
var PlantVariablesSliceUnread bool

// restWays is what each value is made by: the statement it is a result of, the loop it is a variable of, what a rule's index is below, and what is said of it.
type restWays struct {
	def, param map[V]restAt
	pi         map[V]Pi
	bound      map[V]*Stmt
	said       map[V][]*sentence
}

type restAt struct {
	s *Stmt
	j int
}

type sentence struct{ args, lens []V }

func (x *prover) restWays() *restWays {
	def, param, pi := map[V]restAt{}, map[V]restAt{}, map[V]Pi{}
	bound := map[V]*Stmt{}
	said := map[V][]*sentence{} // what is known of a value
	x.f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			pi[p.V] = p
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for j, v := range s.Res {
				def[v] = restAt{s, j}
			}
			if s.Op == OLoop && len(s.Sub) == 1 {
				for j, p := range s.Sub[0].Params {
					param[p] = restAt{s, j}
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
	return &restWays{def, param, pi, bound, said}
}

// resting is the values a claim rests on, and the loops they are variables of: the nearest first, and no more of them once there are `most` loops, where it says there are others.
func (x *prover) resting(s *Stmt, most int, ways *restWays) (map[V]bool, map[*Stmt]bool, bool) {
	def, param, pi, bound, said := ways.def, ways.param, ways.pi, ways.bound, ways.said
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
	defer func(was bool) { x.quick = was }(x.quick)
	x.quick = true // a part that wants more than the arithmetic is sought with the others, and its whole budget is not spent here
	for _, s := range open {
		at := x.claimAt[s]
		cs := conjunctsOf(s.Claim.P)
		if len(cs) == 1 || PlantConjunctsTogether {
			parts, of[s] = append(parts, s), s
			continue
		}
		for _, c := range cs {
			if x.proveTo(at.r, at.at, c, s.Args, 2) > 0 { // by all but what tables hold, which is the most of a question's cost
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

// near is what the claims rest on, the nearest loops of each: `most` for each claim and not for all, since a claim beside others of other loops was left none of its own (examples/containers/schedule.oro, 1.9 s for 18.3). more
// is whether one of them rests on loops that are not there.
func (x *prover) near(open []*Stmt, most int, ways *restWays) (vars map[V]bool, loops map[*Stmt]bool, more bool) {
	vars, loops = map[V]bool{}, map[*Stmt]bool{}
	for _, s := range open {
		v, l, others := x.resting(s, most, ways)
		maps.Copy(vars, v)
		maps.Copy(loops, l)
		more = more || others
	}
	return vars, loops, more
}

// keptBy names a candidate by what it says and of which loop: of numbers, of what a table holds, of a table's rows, or a claim whole.
func (c *cand) keptBy() string {
	if c.whole != nil {
		return fmt.Sprintf("%p whole %s", c.loop, c.head)
	}
	first := ""
	if c.row != nil {
		first = fmt.Sprintf("row %d %d %s %s", c.row.s, c.row.b, c.row.w, c.row.lo)
	}
	if c.first != nil {
		first = c.first.String()
	}
	return fmt.Sprintf("%p %d %s %t %s %d %d", c.loop, c.tab, c.l, c.eq, first, c.mod, c.res)
}

// keep takes what a search kept for known: what it keeps is so of every state by itself, whatever is sought beside it later, so a wider search asks nothing of it again.
func (x *prover) keep() {
	if PlantKeptAskedAgain {
		return
	}
	if x.sure == nil {
		x.sure = map[string]bool{}
	}
	note := func(cs []*cand) {
		for _, c := range cs {
			if !c.dead || PlantDroppedTakenForKept {
				x.sure[c.keptBy()] = true
			}
		}
	}
	for _, cs := range x.inv {
		note(cs)
	}
	for _, cs := range x.tabs {
		note(cs)
	}
}

// PlantQuestionsInRounds seeks a question's answer of the nearest loops first, as a claim's proof. Most answers are no, so each round's was asked for nothing: a program's hundred questions of which word holds a number
// were put to the whole of the prover three times (examples/num/balance.oro, 18.0 s for 14.5; TestAQuestionIsAskedOnceOfAll).
var PlantQuestionsInRounds bool

// PlantKeptAskedAgain asks a wider search of what the one before it kept, and PlantDroppedTakenForKept takes for known what was dropped too (TestTheNearestLoopsAreSearchedFirst).
var PlantKeptAskedAgain, PlantDroppedTakenForKept bool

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
