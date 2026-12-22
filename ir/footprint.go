package ir

import (
	"math/big"

	"github.com/hamzamez/oroboros/presburger"
)

// WHAT A LOOP LEAVES OF A BUFFER AS IT WAS (ADR 0261 item 3).
//
// The frame rule, {P} c {Q} gives {P ∗ R} c {Q ∗ R}, of a program's own buffer: what c writes it only at places of a set W leaves every element outside W. A loop's W is
// the union of its stores' ranges, each lo ≤ i ≤ hi of terms made before the loop, and each range is PROVEN at its store, where the loop's guards and what is known of its
// variables are. Then for every place t, at the head of every round and at the loop's end,
//
//	t ∈ W ∨ b[t] = b₀[t]
//
// by induction on the rounds: at the first b is b₀; and a round's stores are at places of W, so what is outside is what the round began with. It is one axiom of a read, of
// whatever t is read, a number, a term or a ∀'s variable, and nothing is asked of t.
//
// A store whose range is not found makes W every place, and the loop says nothing.

// footKey is a loop and one of its results, or of its variables.
type footKey struct {
	s     *Stmt
	k     int
	param bool
}

// foot is what is written of the buffer that came in as the loop's variable of.
type foot struct {
	of    int
	spans []footSpan
}

// footSpan is a store's places: at or above each of lo, at or below each of hi.
type footSpan struct{ lo, hi []presburger.Lin }

// writers is the stores between a buffer and the loop's variable it was, ok where that is all there is between them.
type writers struct {
	x     *prover
	s     *Stmt // the loop
	of    int   // the variable come to, −1 before one is
	seen  map[V]bool
	sites []*Stmt
}

func (c *writers) back(v V) bool {
	x := c.x
	for {
		v = x.rep(v)
		if c.seen[v] {
			return true
		}
		c.seen[v] = true
		if l := x.param[v]; l != nil {
			k := x.nth[v]
			if l == c.s {
				if c.of >= 0 && c.of != k {
					return false
				}
				c.of = k
				return true
			}
			// an inner loop's: what its rounds hand on, and what it was given
			for _, r := range leaves(l.Sub[0], TContinue) {
				if k >= len(r.Args) || !c.back(r.Args[k]) {
					return false
				}
			}
			v = l.Args[k]
			continue
		}
		d := x.def[v]
		if d == nil {
			return false
		}
		switch d.Op {
		case OSet:
			if !x.f.spared[d] {
				c.sites = append(c.sites, d)
			}
			v = d.Args[0]
		case OThe:
			if !x.f.spared[d] {
				return false
			}
			v = d.Args[0]
		case OIf, OLoop:
			ok, k := true, x.nth[v]
			x.exits(d, func(e, _ *Region) { ok = ok && k < len(e.Args) && c.back(e.Args[k]) })
			return ok
		default:
			return false
		}
	}
}

// footOf is the footprint of a loop's k-th result or variable, nil where one is not found.
func (x *prover) footOf(s *Stmt, k int, param bool) *foot {
	c := &writers{x: x, s: s, of: -1, seen: map[V]bool{}}
	if param {
		c.of = k
		c.seen[s.Sub[0].Params[k]] = true
	} else {
		for _, r := range leaves(s.Sub[0], TBreak) {
			if k >= len(r.Args) || !c.back(r.Args[k]) {
				return nil
			}
		}
	}
	if c.of < 0 {
		return nil
	}
	for _, r := range leaves(s.Sub[0], TContinue) { // and what the rounds before did
		if !c.back(r.Args[c.of]) {
			return nil
		}
	}
	out := &foot{of: c.of}
	for _, w := range c.sites {
		sp, ok := x.span(s, w)
		if !ok {
			return nil
		}
		out.spans = append(out.spans, sp)
	}
	if x.whole(out.spans, s.Args[c.of]) {
		return nil
	}
	return out
}

// span is the places of a store, by terms made before the loop s, each proven at the store.
func (x *prover) span(s, w *Stmt) (footSpan, bool) {
	var out footSpan
	r, at := x.home[w.Res[0]], x.pos[w.Res[0]]
	e := x.lin(w.Args[1])
	if lo, hi, ok := x.ends(e); ok {
		if lo != nil {
			out.lo = append(out.lo, presburger.ConstBig(lo))
		}
		if hi != nil {
			out.hi = append(out.hi, presburger.ConstBig(hi))
		}
	}
	lows, highs := 0, 0
	for _, t := range x.outside(s, e, r, at) {
		if lows < 1 && x.follows(r, at, presburger.Ge(e.Add(t, -1))) {
			out.lo, lows = append(out.lo, t), lows+1
			continue
		}
		if highs < 1 && x.follows(r, at, presburger.Ge(t.Add(e, -1))) {
			out.hi, highs = append(out.hi, t), highs+1
		}
	}
	if PlantFootprintUnproven && len(out.hi) > 0 {
		out.hi[len(out.hi)-1] = out.hi[len(out.hi)-1].Add(presburger.Const(1), -1)
	}
	return out, len(out.lo) > 0 || len(out.hi) > 0
}

// whole reports that the spans between them are every place of the table t, so that a loop writing them leaves nothing: t ∈ W is so of each place, and the axiom, true and saying nothing, is a case split at every read. The spans whose ends
// are numbers, or the table's last place, are laid end to end from 0.
func (x *prover) whole(spans []footSpan, t V) bool {
	last := x.length(t).Add(presburger.Const(1), -1)
	next := big.NewInt(0) // every place before it is covered
	for range spans {
		on := false
		for _, sp := range spans {
			from, to := big.NewInt(0), new(big.Int).Set(mostPlaces)
			known := true
			for _, lo := range sp.lo {
				if known = known && lo.Len() == 0; known && lo.Konst().Big().Cmp(from) > 0 {
					from = lo.Konst().Big()
				}
			}
			for _, hi := range sp.hi {
				past := hi.Add(last, -1)
				switch {
				case past.Len() == 0 && past.Konst().Sign() >= 0: // at or past the last
				case hi.Len() > 0:
					known = false
				case hi.Konst().Big().Cmp(to) < 0:
					to = hi.Konst().Big()
				}
			}
			if !known || from.Cmp(next) > 0 || to.Cmp(next) < 0 {
				continue
			}
			if to.Cmp(mostPlaces) == 0 {
				return true
			}
			next, on = new(big.Int).Add(to, big.NewInt(1)), true
		}
		if past := presburger.ConstBig(next).Add(last, -1); past.Len() == 0 && past.Konst().Sign() > 0 {
			return true
		}
		if !on {
			return false
		}
	}
	return false
}

// mostPlaces is past the last place of any table.
var mostPlaces = big.NewInt(1<<63 - 2)

// outside are terms made before the loop s that the place e may be bounded by: e with each variable of the loop's inside replaced by what it was given, or by what a
// guard on the way compares it with, that and the place before it. They are candidates: each is proven, or not taken.
func (x *prover) outside(s *Stmt, e presburger.Lin, r *Region, at int) []presburger.Lin {
	own := x.state(s, s.Args)
	outer := func(l presburger.Lin) bool {
		for _, xc := range l.Terms() {
			if _, mine := own[xc.X]; mine {
				return false
			}
		}
		return x.headed(s, l)
	}
	var guards []presburger.Lin
	for _, st := range x.way(r, at, s.Sub[0]) {
		if g, ok := x.up[st.r]; ok && g.sense != 0 {
			x.sides(g.cond, 0, func(d presburger.Lin) { guards = append(guards, d) })
		}
	}
	var out []presburger.Lin
	seen := map[string]bool{}
	todo := []presburger.Lin{e}
	for n := 0; len(todo) > 0 && n < 40; n++ {
		l := todo[0]
		todo = todo[1:]
		if seen[l.String()] {
			continue
		}
		seen[l.String()] = true
		if outer(l) {
			out = append(out, l)
			continue
		}
		for _, xc := range l.Terms() {
			v := presburger.Var(xc.X)
			with := func(t presburger.Lin) { todo = append(todo, l.Plus(v, xc.C.Neg()).Plus(t, xc.C)) }
			p := x.vars[xc.X]
			if p == nil || p.v < 0 || outer(v) {
				continue
			}
			if in := x.param[p.v]; in != nil {
				with(x.lin(in.Args[x.nth[p.v]]))
			}
			for _, d := range guards { // v against t, where d is ±(t − v)
				switch c := d.Coef(xc.X); {
				case c.Is1(): // d = v − t
					t := v.Add(d, -1)
					with(t.Add(presburger.Const(1), -1))
					with(t)
				case c.Neg().Is1():
					t := v.Add(d, 1)
					with(t.Add(presburger.Const(1), -1))
					with(t)
				}
			}
			break // one variable at a time, the others in the terms that come of it
		}
	}
	return out
}

// frames finds the footprints of the loops the open claims can use: before the invariants are sought, by what the arithmetic knows, and after, by the invariants too, `i ≥ lo` of an i that begins at lo.
func (x *prover) frames(open []*Stmt) {
	if PlantNoFrame {
		return
	}
	if x.feet == nil {
		x.feet = map[footKey]*foot{}
	}
	need := x.sliced(open)
	defer func(was bool) { x.quick = was }(x.quick)
	x.quick = true
	x.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OLoop || need != nil && !need[s] {
				continue
			}
			ask := func(k int, v V, param bool) {
				key := footKey{s, k, param}
				if !isTable(x.f.Types[v]) {
					return
				}
				if f := x.footOf(s, k, param); f != nil {
					x.feet[key] = f
				}
			}
			for k, v := range s.Sub[0].Params {
				ask(k, v, true)
			}
			for k, v := range s.Res {
				ask(k, v, false)
			}
		}
	})
}

// framed is what the loop s left of the table r reads, its result or its variable: outside every range, what the loop was given.
func (q *query) framed(s *Stmt, r *read, param bool) {
	x := q.x
	f := x.feet[footKey{s, x.nth[r.t], param}]
	if f == nil {
		return
	}
	var ways []*presburger.Formula
	for _, sp := range f.spans {
		var in []*presburger.Formula
		for _, lo := range sp.lo {
			in = append(in, presburger.Ge(r.i.Add(lo, -1)))
		}
		for _, hi := range sp.hi {
			in = append(in, presburger.Ge(hi.Add(r.i, -1)))
		}
		ways = append(ways, presburger.And(in...))
	}
	q.said(r.t, presburger.Or(append(ways, presburger.EqF(presburger.Var(r.name).Add(x.read(s.Args[f.of], r.i), -1)))...))
}

// PlantNoFrame has a loop say nothing of what it does not write (TestALoopLeavesWhatItDoesNotWrite).
var PlantNoFrame bool

// PlantFootprintUnproven takes a range one place short of the one proven (TestALoopLeavesWhatItDoesNotWrite).
var PlantFootprintUnproven bool
