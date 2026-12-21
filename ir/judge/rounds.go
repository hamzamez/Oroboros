package judge

import (
	"math/big"
	"strconv"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/presburger"
)

// WHAT A LOOP'S VARIABLES ARE TO EACH OTHER. A loop's state is where it began and, for each way round, what that way adds as many times as it was taken: v = v₀ + Σ Δ(v, e)·rₑ, rₑ ≥ 0, the state equation of a vector addition system (Karp and Miller 1969; Murata 1989). It holds at every head, whatever the order the ways were taken in, by
// induction on the rounds and with no fixed point. What a way adds is read off its statements; where it is a range and no number, the equation is two inequalities. A count of matches is then no more than the index it goes with, and an index into what is written is what was read of each side, with no line of text to say so.

// from is where a value comes from, read off the function once.
type from struct {
	pi   map[ir.V]ir.V
	made map[ir.V]*ir.Stmt
	loop map[ir.V]*ir.Stmt // the loop whose variable it is
	at   map[ir.V]int      // which of its loop's variables, or of its statement's results
}

func fromOf(f *ir.Func) *from {
	w := &from{pi: map[ir.V]ir.V{}, made: map[ir.V]*ir.Stmt{}, loop: map[ir.V]*ir.Stmt{}, at: map[ir.V]int{}}
	f.Walk(func(r *ir.Region) {
		for _, p := range r.Pis {
			w.pi[p.V] = p.Of
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for k, v := range s.Res {
				w.made[v], w.at[v] = s, k
			}
			if s.Op == ir.OLoop {
				for k, v := range s.Sub[0].Params {
					w.loop[v], w.at[v] = s, k
				}
			}
		}
	})
	return w
}

// exits are the arguments of each end of kind t that r comes to, an inner loop's and an inner choice's yields not its own.
func exits(r *ir.Region, t ir.Term) [][]ir.V {
	var out [][]ir.V
	var in func(r *ir.Region)
	in = func(r *ir.Region) {
		if r == nil {
			return
		}
		if r.T == t {
			out = append(out, r.Args)
		}
		if t != ir.TYield { // a jump out of a choice's arm is the loop's
			for i := range r.Stmts {
				if r.Stmts[i].Op == ir.OIf {
					for _, sub := range r.Stmts[i].Sub {
						in(sub)
					}
				}
			}
		}
		in(r.Then)
		in(r.Else)
	}
	in(r)
	return out
}

// adds is the range of x − v, v a loop's variable, at a place in its loop: what was added to v on the way to x.
func (j *reader) adds(x, v ir.V, deep int, busy map[ir.V]bool) rng {
	w := j.where
	wide := add(j.at(x), neg(j.at(v)))
	if x == v {
		return point(new(big.Int))
	}
	if deep == 0 || busy[x] {
		return wide
	}
	if of, ok := w.pi[x]; ok {
		return both(wide, j.adds(of, v, deep-1, busy))
	}
	all := func(xs []ir.V) rng { // of one of several
		out := rng{none: true}
		for _, y := range xs {
			out = hull(out, j.adds(y, v, deep-1, busy))
		}
		return out
	}
	if s := w.loop[x]; s != nil { // an inner loop's variable: where it began, and what its rounds add to it
		k := w.at[x]
		began := j.adds(s.Args[k], v, deep-1, busy)
		busy[x] = true
		defer delete(busy, x)
		for _, args := range exits(s.Sub[0], ir.TContinue) {
			d := j.adds(args[k], x, deep-1, busy)
			if d.none {
				continue
			}
			if d.lo == nil || d.lo.Sign() < 0 {
				began.lo = nil
			}
			if d.hi == nil || d.hi.Sign() > 0 {
				began.hi = nil
			}
		}
		return both(wide, began)
	}
	s := w.made[x]
	if s == nil {
		return wide
	}
	switch op := j.opOf(s); op {
	case ir.OIf, ir.OLoop:
		t := ir.TYield
		if op == ir.OLoop {
			t = ir.TBreak
		}
		var xs []ir.V
		for _, sub := range s.Sub {
			for _, args := range exits(sub, t) {
				if k := w.at[x]; k < len(args) {
					xs = append(xs, args[k])
				}
			}
		}
		if len(xs) == 0 {
			return wide
		}
		return both(wide, all(xs))
	case ir.OAdd:
		if j.exact(s) {
			a, b := s.Args[0], s.Args[1]
			return both(wide, both(add(j.adds(a, v, deep-1, busy), j.at(b)), add(j.adds(b, v, deep-1, busy), j.at(a))))
		}
	case ir.OSub:
		if j.exact(s) {
			return both(wide, add(j.adds(s.Args[0], v, deep-1, busy), neg(j.at(s.Args[1]))))
		}
	}
	return wide
}

// exact is whether s is computed as ℤ has it.
func (j *reader) exact(s *ir.Stmt) bool {
	return s.Op != ir.OCall && s.Mode != ir.MWrap && s.Mode != ir.MWrapPair
}

// mostWays is how many ways round are counted apart.
const mostWays = 5

// rounds takes the state equation of loop s as known at its head.
func (j *reader) rounds(s *ir.Stmt) {
	ways := exits(s.Sub[0], ir.TContinue)
	if len(ways) == 0 || len(s.Sub[0].Params) == 0 {
		return
	}
	ps := s.Sub[0].Params
	var delta [][]rng // of each way, what it adds to each variable
	seen := map[string]bool{}
	for _, args := range ways {
		row, key := make([]rng, len(ps)), ""
		for k, p := range ps {
			if j.isInt(p) && k < len(args) {
				row[k] = j.adds(args[k], p, 12, map[ir.V]bool{})
			}
			key += row[k].String() + " "
		}
		if !seen[key] {
			seen[key] = true
			delta = append(delta, row)
		}
	}
	for len(delta) > mostWays { // the last two as one
		n := len(delta)
		for k := range ps {
			delta[n-2][k] = hull(delta[n-2][k], delta[n-1][k])
		}
		delta = delta[:n-1]
	}
	name := func(e int) lin { return presburger.Var("q" + strconv.Itoa(int(ps[0])) + "r" + strconv.Itoa(e)) }
	for k, p := range ps {
		if !j.isInt(p) {
			continue
		}
		lo, hi := val(p).Add(val(s.Args[k]), -1), val(s.Args[k]).Add(val(p), -1) // p − p₀ − Σ lo·r ≥ 0, p₀ + Σ hi·r − p ≥ 0
		hasLo, hasHi, same := true, true, true
		for e, row := range delta {
			d := row[k]
			if d.none {
				continue
			}
			if d.lo == nil {
				hasLo = false
			} else {
				lo = lo.Plus(name(e), presburger.ZBig(new(big.Int).Neg(d.lo)))
			}
			if d.hi == nil {
				hasHi = false
			} else {
				hi = hi.Plus(name(e), presburger.ZBig(d.hi))
			}
			same = same && d.point()
		}
		switch {
		case same:
			j.rel = append(j.rel, relation{t: lo, eq: true})
		default:
			if hasLo {
				j.rel = append(j.rel, relation{t: lo})
			}
			if hasHi {
				j.rel = append(j.rel, relation{t: hi})
			}
		}
	}
}
