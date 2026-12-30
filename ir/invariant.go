package ir

import (
	"fmt"
	"math/big"
	"slices"

	"github.com/hamzamez/oroboros/presburger"
	"github.com/hamzamez/oroboros/tally"
)

// A LOOP'S INVARIANTS ARE FOUND, NOT STATED (Houdini, Flanagan and Leino 2001): every candidate of every loop is assumed at its head,
// and one that a first state or a next one does not prove is dropped, with all it helped prove asked again, until none is. What is left
// is the greatest set that is inductive.

// cand is a candidate of a loop's: l ≥ 0, or l = 0, over its variables at the head.
type cand struct {
	loop     *Stmt
	l        presburger.Lin
	eq       bool
	head     *presburger.Formula
	first    *presburger.Lin // 0 at the first state alone
	dead     bool
	tab      V         // the table it is of, where it is of what one holds
	mod, res int64     // at the indices ≡ res (mod mod) alone, where mod > 1
	row      *rowShape // of the rows a loop has written, (R) (rows.go), where it is of a row
	whole    *Stmt     // a claim not proven in the loop, asked whole of its variables (claimed)
	vars     []int     // which of the loop's variables each of its arguments is, -1 where it is none
	// phi is φ of an element, 1 where it holds, and stands in l by a name of its own: what a claim says of an element by a truth value and no bound.
	phi     func(presburger.Lin) presburger.Lin
	phiName string
}

// claimed are the claims not proven in a loop that are of its variables alone, each a candidate WHOLE. What a body calls requires of the state what its header
// says, `where !(s.a == 'critical && s.b == 'critical) && s.locked == …`, and a header that ensures it of the next state gives the loop its invariant, written
// already. Only its terms were tried, each a number's bound, so one that is an equation was found and one that is two sentences about three fields was not
// (the book's finding 338). It is asked of the first state and of each next one as any candidate is, so a claim that is no invariant is dropped.
func (x *prover) claimed(s *Stmt, open []*Stmt) []*cand {
	if PlantClaimNotWhole {
		return nil
	}
	var plain func(p *Prop) bool
	plain = func(p *Prop) bool {
		switch p.K {
		case PCmp, PBool:
			return true
		case PNot, PAnd, POr:
			for _, q := range p.Subs {
				if !plain(q) {
					return false
				}
			}
			return true
		}
		return false
	}
	var out []*cand
	seen := map[string]bool{}
	for _, o := range open {
		if o.Claim == nil || !plain(o.Claim.P) || len(out) == 8 {
			continue
		}
		for _, args := range x.leaving(s, o.Args) {
			at, ok := make([]int, len(args)), make([]bool, len(args)) // which variable, and whether it is one or the same at every state
			for i, a := range args {
				at[i] = x.varOf(s, a)
				ok[i] = at[i] >= 0 || x.apartFrom(s, a)
			}
			try := func(p *Prop, all bool) bool {
				its, able := false, true
				of := func(i int) { its, able = its || at[i] >= 0, able && ok[i] }
				if all {
					for i := range at {
						of(i)
					}
				} else {
					p.argsOf(of)
				}
				if !its || !able {
					return able
				}
				w := o
				if !all || !slices.Equal(args, o.Args) {
					w = &Stmt{Op: o.Op, Args: args, Claim: &Claim{P: p}}
				}
				c := &cand{loop: s, whole: w, vars: at}
				c.head = x.candAt(c, s.Sub[0].Params)
				if k := fmt.Sprint(c.head); !seen[k] {
					seen[k] = true
					out = append(out, c)
				}
				return true
			}
			// ONE THAT SPEAKS OF ANOTHER VALUE TOO IS TRIED BY ITS SENTENCES: `VarAdd(s, x)` asks one thing of the loop's s and one of x, and what it asks of s was tried of no one (winvar-2026-12-28)
			if whole := try(o.Claim.P, true); !whole && !PlantClaimOfTwoUntried {
				for _, p := range conjunctsOf(o.Claim.P) {
					if len(out) < 8 {
						try(p, false)
					}
				}
			}
		}
	}
	return out
}

// leaving is a claim's arguments as a loop has them: as they are, and, of a claim of what the loop answers, as each way out of it gives them. What is asked of the answer is asked there of the loop's own
// variables, so a definition that ends in a loop and ensures of its answer what its steps ensure of theirs has its invariant written already (winvar-2026-12-28).
func (x *prover) leaving(s *Stmt, args []V) [][]V {
	out := [][]V{args}
	if PlantAnswersClaimNoInvariant {
		return out
	}
	through := func(as []V, d *Stmt) { // as at each of d's exits
		x.exits(d, func(e, _ *Region) {
			if len(out) >= 8 {
				return
			}
			bs := slices.Clone(as)
			for i, a := range bs {
				if x.def[a] == d && x.nth[a] < len(e.Args) {
					bs[i] = e.Args[x.nth[a]]
				}
			}
			out = append(out, bs)
		})
	}
	if slices.ContainsFunc(args, func(a V) bool { return x.def[a] == s }) {
		through(args, s)
	}
	for k := 1; k < len(out); k++ { // a choice in a way out is two ways out
		if i := slices.IndexFunc(out[k], func(a V) bool { return x.def[a] != nil && x.def[a].Op == OIf }); i >= 0 {
			through(out[k], x.def[out[k][i]])
		}
	}
	return out
}

// PlantAnswersClaimNoInvariant tries a claim of what a loop answers as no invariant of it, as before (TestAnAnswersClaimIsTheLoopsInvariant).
var PlantAnswersClaimNoInvariant bool

// PlantClaimOfTwoUntried drops a claim one of whose values is neither the loop's nor the same at every state, as before (TestACallOfTwoValuesSaysTheLoopsInvariant).
var PlantClaimOfTwoUntried bool

// varOf is which of s's variables v is, under whatever name: a claim's argument is a name its binder gave the variable, `x ∈ S = v`, or one an arm did.
func (x *prover) varOf(s *Stmt, v V) int {
	for k, p := range s.Sub[0].Params {
		if v == p || isZ(x.f.Types[v]) && isZ(x.f.Types[p]) && !PlantVariableByName && fmt.Sprint(x.lin(v)) == fmt.Sprint(x.lin(p)) {
			return k
		}
	}
	return -1
}

// apartFrom says a value is made before s and is nothing of its variables, so it is the same at every state. One that is of them and is none of them, i + 1,
// is of the state it was made in: left as it is in what is asked of the next state, the next would be asked partly of the last.
func (x *prover) apartFrom(s *Stmt, v V) bool {
	if !isZ(x.f.Types[v]) || !x.headed(s, x.lin(v)) {
		return false
	}
	own := x.state(s, s.Args)
	for _, xc := range x.lin(v).Terms() {
		if _, mine := own[xc.X]; mine && !PlantVariableByName {
			return false
		}
	}
	return true
}

// PlantVariableByName knows a loop's variable by its name alone, and takes another name of it for a value of no state (TestACalleesWhereIsALoopsInvariant).
var PlantVariableByName bool

// candAt is a candidate at a state: its loop's variables at vs.
func (x *prover) candAt(c *cand, vs []V) *presburger.Formula {
	if c.whole == nil {
		return c.at(x.state(c.loop, vs))
	}
	as := append([]V(nil), c.whole.Args...)
	for i, k := range c.vars {
		if k >= 0 {
			as[i] = vs[k]
		}
	}
	return x.formula(c.whole.Claim.P, false, as, nil)
}

// PlantClaimNotWhole tries a claim by its terms alone (TestACalleesWhereIsALoopsInvariant).
var PlantClaimNotWhole bool

func (c *cand) at(sub map[string]presburger.Lin) *presburger.Formula {
	l := presburger.ConstBig(presburger.KOf(c.l))
	for _, xc := range c.l.Terms() {
		v, k := xc.X, xc.C
		if w, ok := sub[v]; ok {
			l = l.Plus(w, k)
		} else {
			l = l.Plus(presburger.Var(v), k)
		}
	}
	f := presburger.Ge(l)
	if c.eq {
		f = presburger.EqF(l)
	}
	if c.first != nil { // at the first state, or after it
		z := presburger.ConstBig(presburger.KOf(*c.first))
		for _, xc := range c.first.Terms() {
			v, k := xc.X, xc.C
			if w, ok := sub[v]; ok {
				z = z.Plus(w, k)
			} else {
				z = z.Plus(presburger.Var(v), k)
			}
		}
		f = presburger.Or(presburger.EqF(z), f)
	}
	return f
}

// state is a loop's variables as a state's values.
func (x *prover) state(s *Stmt, vs []V) map[string]presburger.Lin {
	out := map[string]presburger.Lin{}
	for k, p := range s.Sub[0].Params {
		switch {
		case isZ(x.f.Types[p]):
			out[fmt.Sprintf("v%d", p)] = x.lin(vs[k])
		case isSized(x.f.Types[p]) && x.lroot(p) == p:
			out[fmt.Sprintf("n%d", p)] = x.length(vs[k])
		}
	}
	return out
}

// headed is whether a term is over what is seen at a loop's head.
func (x *prover) headed(s *Stmt, l presburger.Lin) bool {
	g := x.up[s.Sub[0]]
	on := map[*Region]bool{}
	pos := map[*Region]int{} // where the way to the loop's head passes each region: the statement it is at
	for _, st := range x.way(g.in, g.at, nil) {
		on[st.r] = true
		pos[st.r] = st.at
	}
	own := x.state(s, s.Args)
	// A NAME IS AT THE LOOP'S HEAD ONLY IF IT IS MADE BEFORE THE LOOP on the way to it: a later statement's value, the loop's own
	// results among them, is in a region on the way and is not there yet. A candidate over one spoke of a value the loop has not
	// made, `col0[i] ≤ col1′[0]` with col1′ a later loop's result, and two such kept beside each other were ⊥: every later
	// candidate was kept by it, and a table of pairs stored (w + 1, w) proved src[col1[0] − col0[0]] in range, a read of
	// src[−1] compiled, while the same table stored (w, w + 1) was refuted (emitstaged-2026-12-06). PlantHeadedLoopResult.
	before := func(v V) bool {
		if PlantHeadedLoopResult {
			return true
		}
		home := x.home[v]
		at, ok := pos[home]
		d := x.def[v]
		if !ok || d == nil {
			return ok || home == nil
		}
		for i := range home.Stmts {
			if &home.Stmts[i] == d {
				return i < at
			}
		}
		return true // a region's parameter or π
	}
	for _, xc := range l.Terms() {
		v := xc.X
		p := x.vars[v]
		if p == nil {
			return false
		}
		if _, mine := own[v]; !mine && p.v >= 0 && !before(p.v) {
			return false
		}
		if r := x.reads[v]; r != nil && !before(r.t) {
			return false
		}
		_, mine := own[v]
		if !mine && p.home != nil && !on[p.home] {
			return false
		}
		if p.home == nil && p.of == nil && (p.v < 0 || !on[x.home[p.v]]) {
			return false
		}
		if r := x.reads[v]; r != nil && !on[x.home[r.t]] {
			return false
		}
		// what is computed of a variable is another thing at each turn, which its name does not say
		for _, w := range p.of {
			if _, mine := own[w]; mine {
				return false
			}
			if r := x.vars[w]; r != nil && r.home != nil && !on[r.home] {
				return false
			}
			// AND WHAT IT IS COMPUTED OF IS MADE BEFORE THE LOOP TOO: x mod 4 has no place, and x, a later loop's result named by its text, none either, so t0's elements were taken to be at most
			// x mod 4 of an x computed from t0 after it, and `t2[1] == t0[1]` was proven of a 5 and a 7 (rules-2026-12-13). PlantHeadedOfLater.
			if r := x.vars[w]; r != nil && r.v >= 0 && (!before(r.v) || !on[x.home[r.v]]) && !PlantHeadedOfLater {
				return false
			}
			if r := x.reads[w]; r != nil && !before(r.t) && !PlantHeadedOfLater {
				return false
			}
		}
	}
	return true
}

type move struct {
	p, z  presburger.Lin
	known bool
	d     []*big.Int
}

// candidates are the loop's, from how its variables move, what its arms ask and what is claimed in it.
func (x *prover) candidates(s *Stmt, goals, exits []presburger.Lin) []*cand {
	var out []*cand
	seen := map[string]bool{}
	own := x.state(s, s.Args)
	var first *presburger.Lin
	add := func(l presburger.Lin, eq bool) {
		if l.Len() == 0 || l.Len() > 5 || len(out) > 80 || !x.headed(s, l) {
			return
		}
		moves := false
		for _, xc := range l.Terms() {
			v := xc.X
			if _, mine := own[v]; mine {
				moves = true
			}
		}
		k := fmt.Sprint(l, eq, first != nil)
		if !moves || seen[k] {
			return
		}
		seen[k] = true
		c := &cand{loop: s, l: l, eq: eq, first: first}
		c.head = c.at(nil)
		out = append(out, c)
	}
	one := presburger.Const(1)
	body := s.Sub[0]
	nexts := exitsOf(body, TContinue)
	var ms []move
	for k, p := range body.Params {
		if !isZ(x.f.Types[p]) || k >= len(s.Args) {
			continue
		}
		m := move{p: x.lin(p), z: x.lin(s.Args[k]), known: true}
		up, down := true, true
		for _, e := range nexts {
			d, ok := number(x.lin(e[k]).Add(m.p, -1))
			if !ok {
				m.known = false
				continue
			}
			m.d = append(m.d, d)
			up, down = up && d.Sign() >= 0, down && d.Sign() <= 0
		}
		if up {
			add(m.p.Add(m.z, -1), false)
		}
		if down {
			add(m.z.Add(m.p, -1), false)
		}
		ms = append(ms, m)
	}
	for i, a := range ms {
		for j, b := range ms {
			if i == j {
				continue
			}
			da, db := a.p.Add(a.z, -1), b.p.Add(b.z, -1)
			// ONE AT MOST ANOTHER, where a turn sets either to more than itself and a number (the differences, Miné 2006): `ns` counts what ends the k written, and is 0 again, so ns ≤ k. Of two that move by numbers their ratio says it.
			if !(a.known && b.known) && !PlantDifferenceUnasked {
				add(a.p.Add(b.p, -1), false)
			}
			if a.known != b.known {
				add(db.Add(da, -1), false)
				continue
			}
			if !a.known {
				continue
			}
			if c, eq, ok := ratio(a.d, b.d); ok && eq {
				if i < j || c != 1 {
					add(db.Scale(c).Add(da, -1), true)
				}
			} else if ok && c > 0 {
				add(db.Scale(c).Add(da, -1), false)
			}
		}
	}
	for k, p := range body.Params {
		if isSized(x.f.Types[p]) && x.lroot(p) == p && k < len(s.Args) && !x.unchosen(s.Args[k]) {
			n, z := x.length(p), x.length(s.Args[k])
			add(n.Add(z, -1), true)
			if !isTable(x.f.Types[p]) { // a map gains at most as fast as what moves
				add(n.Add(z, -1), false)
				for _, m := range ms {
					if up, ok := moving(m); ok && up {
						add(m.p.Add(m.z, -1).Add(n.Add(z, -1), -1), false)
					}
				}
			}
		}
	}
	var steady []move
	for _, m := range ms {
		if m.known {
			steady = append(steady, m)
		}
	}
	for _, c := range kernel(steady) {
		l := presburger.Const(0)
		for i, k := range c {
			l = l.Add(steady[i].p.Add(steady[i].z, -1), k)
		}
		add(l, true)
	}
	x.guardBounds(s, func(l presburger.Lin) { add(l, false) })
	for _, g := range goals {
		add(g, false)
		for _, m := range ms { // what the first turn makes true
			if up, ok := moving(m); ok && up {
				z := m.p.Add(m.z, -1)
				first = &z
				add(g, false)
				first = nil
				break
			}
		}
	}
	// A VARIABLE BOUNDED BY AN ARM OF ITS START: p = z at the head, z a choice; each arm's yield y, a term of what stands
	// before the loop, gives y − p ≥ 0 and p − y ≥ 0, which Houdini keeps where every back edge does. render2's jq starts at
	// kst(sz, 0, k) = min(k − 1, s) and steps to jq, jq − 1 or kst again, so jq ≤ k − 1, the window's index inside the
	// buffer, which the reducer's refinement layer inferred and this search did not (theoryentry-2026-12-04, `render`).
	// PlantArmBoundUnproposed.
	for k, p := range body.Params {
		if k >= len(s.Args) || !isZ(x.f.Types[p]) || PlantArmBoundUnproposed {
			continue
		}
		z := x.rep(s.Args[k])
		d := x.def[z]
		if d == nil || d.Op != OIf {
			continue
		}
		for _, r := range d.Sub {
			if r.T != TYield || x.nth[z] >= len(r.Args) || !isZ(x.f.Types[r.Args[x.nth[z]]]) {
				continue
			}
			y := x.lin(r.Args[x.nth[z]])
			add(y.Add(x.lin(p), -1), false)
			add(x.lin(p).Add(y, -1), false)
		}
	}
	// WHAT FLOWS IN IS IN ITS OPERATION'S RANGE: a variable that is given a remainder by d at each turn is below d, d any term of what stands before the loop, as r is in a long division. By a number the intervals say it.
	for k, p := range body.Params {
		if !isZ(x.f.Types[p]) || PlantRemainderUnproposed {
			continue
		}
		for _, e := range nexts {
			d := x.def[x.rep(e[k])]
			if d == nil || len(d.Args) != 2 || d.Op != ORem && d.Op != OMod {
				continue
			}
			by := x.lin(d.Args[1])
			if _, n := number(by); n {
				continue
			}
			add(by.Add(x.lin(p), -1).Add(one, -1), false)
			if d.Op == ORem {
				add(by.Add(x.lin(p), 1).Add(one, -1), false)
			}
		}
	}
	for _, g := range exits { // last, so that none of the others is crowded out
		add(g, false)
	}
	return out
}

// joinGoals are the claims' bounds carried back over every join: a bound of what a choice or a loop made is one of what each way out of it hands over, and a bound of a loop's variable one of what each next round gives it (the weakest precondition
// of a join, a conjunction of its ways in). There it is of the variables of the loops inside, and a candidate of theirs. In
//
//	loop k = 0, b = base + 1 { k == rows -> b; else -> again(k + 1, loop i = 0, a = b { i == len(t) -> a; … base + t[i] … }) }
//
// `r >= base` asks b ≥ base of the outer loop, that asks the inner one's result, and that a ≥ base, which nothing in either loop compares.
func (x *prover) joinGoals(goals []presburger.Lin) []presburger.Lin {
	if PlantResultGoalKept || len(goals) == 0 {
		return nil
	}
	ways := map[string][]presburger.Lin{}
	join := func(vs []V, outs [][]V) {
		for k, v := range vs {
			if !isZ(x.f.Types[v]) {
				continue
			}
			ts := x.lin(v).Terms()
			if len(ts) != 1 || ts[0].C.Big().Cmp(big.NewInt(1)) != 0 || x.lin(v).Len() != 1 || presburger.KOf(x.lin(v)).Sign() != 0 {
				continue // it is known by what it is made of
			}
			for _, o := range outs {
				ways[ts[0].X] = append(ways[ts[0].X], x.lin(o[k]))
			}
		}
	}
	x.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			switch s := &r.Stmts[i]; s.Op {
			case OLoop:
				join(s.Res, exitsOf(s.Sub[0], TBreak))
				join(s.Sub[0].Params, exitsOf(s.Sub[0], TContinue))
			case OIf:
				join(s.Res, append(exitsOf(s.Sub[0], TYield), exitsOf(s.Sub[1], TYield)...))
			}
		}
	})
	var out []presburger.Lin
	seen := map[string]bool{}
	all := append([]presburger.Lin{}, goals...)
	for _, g := range goals {
		seen[g.String()] = true
	}
	for i := 0; i < len(all) && len(out) < mostJoinGoals; i++ {
		for _, t := range all[i].Terms() {
			for _, to := range ways[t.X] {
				l := all[i].Without(t.X).Plus(to, t.C)
				if k := l.String(); !seen[k] && l.Len() > 0 && l.Len() < 6 {
					seen[k] = true
					out, all = append(out, l), append(all, l)
				}
			}
		}
	}
	return out
}

// mostJoinGoals bounds the bounds carried back.
const mostJoinGoals = 32

// PlantResultGoalKept leaves a claim's bound at the result it is of, as before (TestAResultsBoundIsAskedOfWhatTheLoopLeavesWith).
var PlantResultGoalKept bool

// PlantRemainderUnproposed proposes no bound of a variable that is given a remainder (TestADigitOfALongDivisionIsADigit).
var PlantRemainderUnproposed bool

// ratio is the least c for which a gains at most c for each 1 that b gains, b never falling; eq where it is exactly that.
func ratio(a, b []*big.Int) (c int64, eq, ok bool) {
	eq = true
	for n := range a {
		x, y := a[n], b[n]
		if !x.IsInt64() || !y.IsInt64() || y.Sign() < 0 || y.Sign() == 0 && x.Sign() > 0 {
			return 0, false, false
		}
		if x.Sign() > 0 {
			c = max(c, (x.Int64()+y.Int64()-1)/y.Int64())
		}
	}
	for n := range a {
		if new(big.Int).Mul(big.NewInt(c), b[n]).Cmp(a[n]) != 0 {
			eq = false
		}
	}
	return c, eq && c > 0, true
}

// guardBounds gives keep the bounds that a comparison asked in a turn of s's loop leaves true at the next turn (the image of a guard by a turn, Cousot and Halbwachs 1978; its constant computed, where each bound was tried at three). A turn that
// goes on after `i < n` with i + 1 leaves n − i ≥ 0. Of a comparison and of its negation, each a bound l ≥ 0 where it is so, a turn that takes d of l leaves l + d ≥ 0, and d is the most that any turn takes: where each says its next
// state by a number more or less, it is that number. Where one does not, as `again(word_end(src, i))`, the next state is within the same bound or at its end, and both are asked. Of i ≠ n nothing is taken: n − i ≥ 0 and n − i ≠ 0 is n − i ≥ 1.
//
// Each is a candidate still, and is kept where the first state and every next one prove it.
func (x *prover) guardBounds(s *Stmt, keep func(presburger.Lin)) {
	body, one := s.Sub[0], presburger.Const(1)
	var next []map[string]presburger.Lin
	for _, e := range exitsOf(body, TContinue) {
		next = append(next, x.state(s, e))
	}
	bound := func(l presburger.Lin) {
		most, said := new(big.Int), true
		for _, st := range next {
			to := presburger.ConstBig(presburger.KOf(l))
			for _, xc := range l.Terms() {
				t, moves := st[xc.X]
				if !moves {
					t = presburger.Var(xc.X)
				}
				to = to.Plus(t, xc.C)
			}
			took, ok := number(l.Add(to, -1))
			if !ok {
				said = false
			} else if took.Cmp(most) > 0 {
				most = took
			}
		}
		if most.Sign() > 0 && !PlantGuardUnmoved {
			keep(l.Plus(one, presburger.ZBig(most)))
			return
		}
		keep(l)
		if !said {
			keep(l.Add(one, 1))
		}
	}
	var asked func(v V, depth int)
	asked = func(v V, depth int) {
		v = x.rep(v)
		c := x.def[v]
		if c == nil || depth > 4 {
			return
		}
		if c.Op == OIf {
			asked(c.Args[0], depth+1)
			for _, r := range c.Sub {
				if r.T == TYield && x.nth[v] < len(r.Args) {
					asked(r.Args[x.nth[v]], depth+1)
				}
			}
			return
		}
		if len(c.Args) != 2 || !isZ(x.f.Types[c.Args[0]]) || !isZ(x.f.Types[c.Args[1]]) {
			return
		}
		up := x.lin(c.Args[1]).Add(x.lin(c.Args[0]), -1)
		down := up.Scale(-1)
		switch c.Op {
		case OLt, OGe:
			bound(up.Add(one, -1))
			bound(down)
		case OLe, OGt:
			bound(up)
			bound(down.Add(one, -1))
		case OEq, ONe:
			keep(up)
			keep(down)
		}
	}
	var arms func(r *Region)
	arms = func(r *Region) {
		for i := range r.Stmts {
			q := &r.Stmts[i]
			if q.Op == OIf {
				asked(q.Args[0], 0)
			}
			for _, sub := range q.Sub {
				arms(sub)
			}
		}
		if r.T == TBranch {
			asked(r.Cond, 0)
			arms(r.Then)
			arms(r.Else)
		}
	}
	arms(body)
}

// PlantDifferenceUnasked asks nothing of the difference of two variables that a turn sets (TestOneThatIsSetIsAtMostAnother).
var PlantDifferenceUnasked bool

// PlantGuardUnmoved keeps of a guard what it says before the turn, though the turn takes from it (TestAGuardIsWhatATurnLeavesOfIt).
var PlantGuardUnmoved bool

// sides are the differences of the comparisons a truth value is made of.
func (x *prover) sides(v V, depth int, f func(presburger.Lin)) {
	v = x.rep(v)
	s := x.def[v]
	if s == nil || depth > 4 {
		return
	}
	switch s.Op {
	case OEq, ONe, OLt, OLe, OGt, OGe:
		if isZ(x.f.Types[s.Args[0]]) && isZ(x.f.Types[s.Args[1]]) {
			f(x.lin(s.Args[1]).Add(x.lin(s.Args[0]), -1))
		}
	case OIf:
		x.sides(s.Args[0], depth+1, f)
		for _, r := range s.Sub {
			if r.T == TYield && x.nth[v] < len(r.Args) {
				x.sides(r.Args[x.nth[v]], depth+1, f)
			}
		}
	}
}

// terms are the differences of the comparisons a formula is made of.
func (x *prover) terms(p *Prop, args []V, f func(presburger.Lin)) {
	if p.K == PCmp && x.same(p.Rel, p.L, p.R, args, nil) == nil && !hasReads(p) {
		a, b := x.term(p.L, args, nil), x.term(p.R, args, nil)
		if len(a) == 1 && len(b) == 1 {
			up, down := b[0].l.Add(a[0].l, -1), a[0].l.Add(b[0].l, -1)
			one := presburger.Const(1)
			switch p.Rel {
			case "lt":
				f(up.Add(one, -1))
			case "le":
				f(up)
			case "gt":
				f(down.Add(one, -1))
			case "ge":
				f(down)
			default:
				f(up)
				f(down)
			}
		}
		return
	}
	for _, s := range p.Subs {
		x.terms(s, args, f)
	}
}

// elemGoal is what an open claim says of every element of a table: l(@) ≥ 0.
type elemGoal struct {
	t V
	l presburger.Lin

	phi     func(presburger.Lin) presburger.Lin // φ of the element, where the claim is φ(t[i]) (cand)
	phiName string
}

// elemGoals are the bounds the open claims put on every element of a table, ∀ i : t[i] ≤ e where e is of no i, each a candidate of every loop that makes t. What
// a claim read at an index was one already, and what it said of each was not, so a table filled by a loop had a result's set by its interval alone: `var t :=
// array { 1 : _ }`, filled with 1 + i / 20, was not in Array(1..9), its storage being made of zeros.
func (x *prover) elemGoals(open []*Stmt) []elemGoal {
	if PlantElementsClaimUntried {
		return nil
	}
	var out []elemGoal
	one := presburger.Const(1)
	for _, s := range open {
		var walk func(p *Prop, bound map[string]bool)
		walk = func(p *Prop, bound map[string]bool) {
			if p.K == PForall {
				in := map[string]bool{p.X: true}
				for v := range bound {
					in[v] = true
				}
				bound = in
			}
			for _, q := range p.Subs {
				walk(q, bound)
			}
			if p.K == PBool && !PlantConditionUntried {
				if g, ok := x.phiGoal(p.L, s.Args); ok {
					out = append(out, g)
				}
			}
			if p.K != PCmp {
				return
			}
			side := func(at, e *Expr, rel string) {
				if at.K != EAt || at.L.K != EArg || at.R.K != EVar || !bound[at.R.X] || mentionsVar(e) || hasReads(Cmp("eq", e, e)) {
					return
				}
				cs := x.term(e, s.Args, nil)
				if len(cs) != 1 {
					return
				}
				t, el := s.Args[at.L.I], presburger.Var(elemVar)
				up, down := cs[0].l.Add(el, -1), el.Add(cs[0].l, -1)
				switch rel {
				case "lt":
					out = append(out, elemGoal{t: t, l: up.Add(one, -1)})
				case "le":
					out = append(out, elemGoal{t: t, l: up})
				case "gt":
					out = append(out, elemGoal{t: t, l: down.Add(one, -1)})
				case "ge":
					out = append(out, elemGoal{t: t, l: down})
				case "eq":
					out = append(out, elemGoal{t: t, l: up}, elemGoal{t: t, l: down})
				}
			}
			side(p.L, p.R, p.Rel)
			side(p.R, p.L, map[string]string{"lt": "gt", "le": "ge", "gt": "lt", "ge": "le", "eq": "eq"}[p.Rel])
		}
		if s.Claim != nil {
			walk(s.Claim.P, nil)
		}
	}
	return out
}

// phiGoal is a claim φ(t[i]) as a candidate of the loops that make t, φ a truth-valued function the definition is given: AN ELEMENT OF A SET WITH A CONDITION IS ONE STILL WHERE THE TABLE'S ELEMENTS CHANGE PLACES. A sort's swaps, a heap's
// and a list's put in a table what is in it or what they are given, so each keeps φ of every element, and nothing had proposed it: the loop's table had a set by its bounds and its condition was lost.
func (x *prover) phiGoal(e *Expr, args []V) (elemGoal, bool) {
	if e == nil || e.K != ESym || !x.givenTruth(e.X) || len(e.Args) != 1 {
		return elemGoal{}, false
	}
	var tab V
	switch at := e.Args[0]; {
	case at.K == EAt && at.L.K == EArg:
		tab = args[at.L.I]
	case at.K == EArg: // one element, read out: `t[0]`
		s := x.def[x.rep(args[at.I])]
		if s == nil || s.Op != OIndex {
			return elemGoal{}, false
		}
		tab = s.Args[0]
	default:
		return elemGoal{}, false
	}
	if !isTable(x.f.Types[tab]) {
		return elemGoal{}, false
	}
	of := &Expr{K: ESym, X: e.X, Args: []*Expr{{K: EVar, X: elemVar}}}
	name := "φ" + e.X
	phi := func(el presburger.Lin) presburger.Lin {
		cs := x.term(of, nil, map[string]presburger.Lin{elemVar: el})
		if len(cs) != 1 || len(cs[0].when) > 0 || len(cs[0].ex) > 0 {
			return presburger.Var(name) // not said
		}
		return cs[0].l
	}
	return elemGoal{tab, presburger.Var(name).Add(presburger.Const(1), -1), phi, name}, true
}

// PlantConditionUntried proposes no condition of a table's elements, as before (TestATableTurnedIsInItsSet).
var PlantConditionUntried bool

// PlantElementsClaimUntried tries nothing of what a claim says of every element (TestATableFilledHasItsClaimedSet).
var PlantElementsClaimUntried bool

// sliced is the loops whose invariants an open claim can use: those its backward slice reaches (a loop variable, a result, a value
// made in a body), and the loops nested in them, whose results make their state. A hypothesis over variables none of the sequent's,
// and satisfiable, as an invariant that holds is, changes no verdict (Γ₁ ∪ Γ₂ ⊢ φ iff Γ₁ ⊢ φ when vars(Γ₂) ∩ vars(Γ₁, φ) = ∅), so
// the other loops' candidates are work and memory alone: the JSON tree's 20 loops, 950 of its compile's 1,500 MB, for an open claim
// in one of them (step 5(d)'s item 4). nil is every loop (PlantEveryLoopSearched).
func (x *prover) sliced(open []*Stmt) map[*Stmt]bool {
	if PlantEveryLoopSearched {
		return nil
	}
	def := map[V]*Stmt{}
	type at struct {
		s *Stmt
		j int
	}
	param := map[V]at{}
	pi := map[V][2]V{}
	x.f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			pi[p.V] = [2]V{p.Of, p.Other}
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range s.Res {
				def[v] = s
			}
			if s.Op == OLoop && len(s.Sub) == 1 {
				for j, p := range s.Sub[0].Params {
					param[p] = at{s, j}
				}
			}
		}
	})
	need := map[*Stmt]bool{}
	seen := map[V]bool{}
	var work []V
	visit := func(v V) {
		if v >= 0 && !seen[v] {
			seen[v] = true
			work = append(work, v)
		}
	}
	nested := func(l *Stmt) {
		(&Func{Body: l.Sub[0]}).Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == OLoop && !need[s] {
					need[s] = true
					for _, a := range s.Args {
						visit(a)
					}
				}
			}
		})
		for _, v := range freeIn(l.Sub[0]) {
			visit(v)
		}
	}
	take := func(l *Stmt) {
		if !need[l] {
			need[l] = true
			for _, a := range l.Args {
				visit(a)
			}
			nested(l)
		}
	}
	for _, s := range open {
		for _, a := range s.Args {
			visit(a)
		}
		// and the conditions on its way, which the query takes whatever they touch (prove.go's spread)
		if at, ok := x.claimAt[s]; ok && !PlantConditionByTouch {
			for r := at.r; r != nil; {
				g, ok := x.up[r]
				if !ok {
					break
				}
				if g.sense != 0 {
					visit(g.cond)
				}
				r = g.in
			}
		}
	}
	for len(work) > 0 {
		v := work[len(work)-1]
		work = work[:len(work)-1]
		if p, ok := pi[v]; ok {
			visit(p[0])
			visit(p[1])
		}
		if p, ok := param[v]; ok {
			take(p.s)
			continue
		}
		d := def[v]
		if d == nil {
			continue
		}
		switch d.Op {
		case OLoop:
			take(d)
		default:
			for _, a := range d.Args {
				visit(a)
			}
			for _, sub := range d.Sub {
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
	return need
}

// PlantEveryLoopSearched searches every loop's invariants for every open claim, as before (TestTheSearchIsTheClaimsSlice).
var PlantEveryLoopSearched bool

// houdini keeps of every loop's candidates the greatest inductive set.
func (x *prover) houdini(open []*Stmt) {
	var goals []presburger.Lin
	for _, s := range open {
		x.terms(s.Claim.P, s.Args, func(l presburger.Lin) { goals = append(goals, l) })
	}
	elems := x.elemGoals(open)
	var loops []*Stmt
	var need map[*Stmt]bool
	if need = x.restLoops; need == nil {
		need = x.sliced(open)
	}
	x.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OLoop && (need == nil || need[s]) {
				loops = append(loops, s)
			}
		}
	})
	x.tabs = map[V][]*cand{}
	var tabs []*cand
	exits := x.joinGoals(goals)
	root := bufRoots(x.f)
	for _, s := range loops {
		x.inv[s] = x.ofResting(s, append(x.candidates(s, goals, exits), x.claimed(s, open)...))
	}
	for round := 0; round < 3; round++ {
		had := map[string]bool{}
		for _, c := range tabs {
			had[fmt.Sprint(c.tab, c.l, c.mod, c.res)] = true
		}
		n := len(tabs)
		for _, s := range loops {
			for _, c := range x.tableCands(s, goals, elems, root) {
				if had[fmt.Sprint(c.tab, c.l, c.mod, c.res)] || x.rests != nil && !x.rests[c.tab] {
					continue
				}
				x.tabs[c.tab] = append(x.tabs[c.tab], c)
				tabs = append(tabs, c)
			}
		}
		if len(tabs) == n {
			break
		}
		// what a table must hold, what is stored in it must be
		x.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if s.Op != OSet || !isZ(x.f.Types[s.Args[2]]) {
					continue
				}
				for _, c := range tabs[n:] {
					if root(c.tab) == root(s.Args[0]) && c.phi == nil {
						k := c.l.Coef(elemVar)
						goals = append(goals, c.l.Plus(presburger.Var(elemVar), k.Neg()).Plus(x.lin(s.Args[2]), k))
					}
				}
			}
		})
	}
	// each candidate is owed of the first state and of every next one: what proves an obligation is kept, and it is asked again
	// only where a candidate that proved it is dropped
	type owed struct {
		c   *cand
		ask func() bool
		by  map[*cand]bool
	}
	var todo, next []*owed
	owe := func(c *cand, ask func() bool) { todo = append(todo, &owed{c: c, ask: ask}) }
	// THE FIRST STATE BEFORE THE NEXT: a candidate false where its loop is entered is dropped before any next state's obligation
	// leans on it, so none is asked again for it; the greatest fixed point is the same in whatever order (Flanagan and Leino 2001)
	oweNext := func(c *cand, ask func() bool) { next = append(next, &owed{c: c, ask: ask}) }
	for _, s := range loops {
		body, in := s.Sub[0], x.up[s.Sub[0]]
		for _, c := range x.inv[s] {
			if x.sure[c.keptBy()] {
				continue
			}
			c, s := c, s
			owe(c, func() bool { return x.follows(in.in, in.at, x.candAt(c, s.Args)) })
			for _, r := range leaves(body, TContinue) {
				r := r
				if x.unmoved(c, r.Args) {
					continue
				}
				oweNext(c, func() bool { return x.follows(r, len(r.Stmts), x.candAt(c, r.Args)) })
			}
		}
	}
	for _, c := range tabs {
		if x.sure[c.keptBy()] {
			continue
		}
		c := c
		body, in := c.loop.Sub[0], x.up[c.loop.Sub[0]]
		owe(c, func() bool { return x.keeps(c, in.in, in.at, c.loop.Args) })
		for _, r := range leaves(body, TContinue) {
			r := r
			if x.unmoved(c, r.Args) {
				continue
			}
			oweNext(c, func() bool { return x.keeps(c, r, len(r.Stmts), r.Args) })
		}
	}
	todo = append(todo, next...)
	StatesAsked.Add(len(todo))
	x.joins = nil
	done := todo[:0:0]
	for len(todo) > 0 {
		o := todo[0]
		todo = todo[1:]
		if o.c.dead {
			continue
		}
		x.by = map[*cand]bool{}
		x.quick = o.c.whole == nil // a claim whole is one of a few, and may rest on a choice's arms
		ok := o.ask()
		x.quick = false
		o.by, x.by = x.by, nil
		if ok {
			done = append(done, o)
			continue
		}
		o.c.dead = true
		if ProveWhy != nil {
			ProveWhy(fmt.Sprint("DROP ", o.c.loop.Res, " table ", o.c.tab, " ", o.c.l, " mod ", o.c.mod))
		}
		for k, j := range x.joins {
			if j.by[o.c] {
				delete(x.joins, k)
			}
		}
		kept := done[:0]
		for _, d := range done {
			if d.by[o.c] {
				todo = append(todo, d)
			} else {
				kept = append(kept, d)
			}
		}
		done = kept
	}
	if ProveWhy != nil {
		for _, c := range tabs {
			if !c.dead {
				ProveWhy(fmt.Sprint("KEPT ", c.loop.Res, " table ", c.tab, " ", c.l, " mod ", c.mod))
			}
		}
	}
}

// unmoved says a next state has c's variables, and its table, as this one has them, so c is so of it because it is so here, and nothing is asked. A machine's loop has a way round for each thing it does, thirty in
// `next/prolog`, and each moves two or three of its twenty variables: every candidate was asked of every way (modular-2026-12-26).
func (x *prover) unmoved(c *cand, vs []V) bool {
	if PlantMovedTaken {
		return true
	}
	if PlantUnmovedAsked || c.whole != nil || c.first != nil {
		return false
	}
	st := x.state(c.loop, vs)
	same := func(v string) bool {
		w, ok := st[v]
		return !ok || w.String() == presburger.Var(v).String()
	}
	if c.tab != 0 || c.row != nil || c.mod != 0 {
		if k, ok := x.nth[c.tab]; !ok || x.rep(vs[k]) != x.rep(c.tab) {
			return false
		}
	}
	if c.row != nil {
		return same(c.row.w)
	}
	for _, xc := range c.l.Terms() {
		if !same(xc.X) {
			return false
		}
	}
	return true
}

// PlantUnmovedAsked asks a candidate of every next state, and PlantMovedTaken of none, as if no way moved anything (TestAWayThatMovesNothingIsNotAsked).
var PlantUnmovedAsked, PlantMovedTaken bool

// StatesAsked counts the first and next states the loops' candidates are owed of, for tests.
var StatesAsked tally.N

// Rounds counts the searches made, of however many loops, for tests.
var Rounds tally.N

// leaves are the regions below r that end in t.
func leaves(r *Region, t Term) []*Region {
	if r.T == TBranch {
		return append(leaves(r.Then, t), leaves(r.Else, t)...)
	}
	if r.T == t {
		return []*Region{r}
	}
	return nil
}

// follows decides a formula of the arithmetic at a point.
func (x *prover) follows(r *Region, at int, goal *presburger.Formula) (ok bool) {
	defer func() {
		if e := recover(); e != nil {
			if !presburger.Overflowed(e) {
				panic(e)
			}
			ok = false
		}
	}()
	return x.decide(x.way(r, at, nil), presburger.Not(goal), 3) > 0
}

// kernel is a basis of the combinations that no step moves (Karr 1976): Σ cᵢ·dᵢ = 0 on every back edge.
func kernel(ms []move) [][]int64 {
	n := len(ms)
	if n == 0 || n > 12 {
		return nil
	}
	edges := len(ms[0].d)
	var rows [][]*big.Rat
	for e := 0; e < edges; e++ {
		row := make([]*big.Rat, n)
		for i := range ms {
			row[i] = new(big.Rat).SetInt(ms[i].d[e])
		}
		rows = append(rows, row)
	}
	pivot := make([]int, 0, n)
	at := 0
	for c := 0; c < n && at < len(rows); c++ {
		k := -1
		for r := at; r < len(rows); r++ {
			if rows[r][c].Sign() != 0 {
				k = r
				break
			}
		}
		if k < 0 {
			continue
		}
		rows[at], rows[k] = rows[k], rows[at]
		inv := new(big.Rat).Inv(rows[at][c])
		for j := range rows[at] {
			rows[at][j] = new(big.Rat).Mul(rows[at][j], inv)
		}
		for r := range rows {
			if r == at || rows[r][c].Sign() == 0 {
				continue
			}
			f := rows[r][c]
			for j := range rows[r] {
				rows[r][j] = new(big.Rat).Sub(rows[r][j], new(big.Rat).Mul(f, rows[at][j]))
			}
		}
		pivot = append(pivot, c)
		at++
	}
	is := map[int]int{}
	for r, c := range pivot {
		is[c] = r
	}
	var out [][]int64
	for c := 0; c < n; c++ {
		if _, p := is[c]; p {
			continue
		}
		v := make([]*big.Rat, n)
		lcm := big.NewInt(1)
		for j := range v {
			v[j] = new(big.Rat)
			if j == c {
				v[j].SetInt64(1)
			} else if r, p := is[j]; p {
				v[j].Neg(rows[r][c])
			}
			d := v[j].Denom()
			lcm.Div(new(big.Int).Mul(lcm, d), new(big.Int).GCD(nil, nil, lcm, d))
		}
		ks := make([]int64, n)
		ok := true
		for j := range v {
			k := new(big.Rat).Mul(v[j], new(big.Rat).SetInt(lcm))
			if !k.Num().IsInt64() || !k.IsInt() {
				ok = false
				break
			}
			ks[j] = k.Num().Int64()
		}
		if ok {
			out = append(out, ks)
		}
	}
	return out
}

// moving is whether every turn moves a variable one way.
func moving(m move) (up, ok bool) {
	for i, d := range m.d {
		if d.Sign() == 0 || i > 0 && (d.Sign() > 0) != up {
			return false, false
		}
		up = d.Sign() > 0
	}
	return up, m.known && len(m.d) > 0
}

// PlantArmBoundUnproposed proposes no bound of a loop variable by an arm of its start (TestKNStarsInstancesByTheEvaluator's render).
var PlantArmBoundUnproposed bool

// PlantHeadedLoopResult lets a loop's candidate speak of the loop's own results at its head, as before (emit's
// TestRecordFactsStaged).
var PlantHeadedLoopResult bool

// PlantHeadedOfLater: see headed (TestAnInvariantIsOfWhatIsMadeBefore).
var PlantHeadedOfLater bool
