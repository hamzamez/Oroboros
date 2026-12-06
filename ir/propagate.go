package ir

// AN ASSUMED CONJUNCTION IS PROPAGATED TO ITS FIXED POINT (the book's finding 300). An invariant assumed at its loop's head, or
// a `where`, is a conjunction of comparisons over terms: `0 <= lo && lo <= hi && hi <= len(a) && m == lo + (hi - lo) / 2`. Each
// comparison x ⋈ y narrows x by y's interval and y by x's, and that is all the intervals did, one comparison at a time, in the
// order written: lo <= hi read before hi <= len(a) bounded hi left lo above unbounded, and m == lo + (hi − lo) / 2, its right side
// computed before any conjunct narrowed lo or hi, left m at ⊤, so the binary search's m + 1 was refused.
//
// The set the conjunction denotes is a polyhedron (with integer division by constants); its projection on each variable is what
// the intervals want. Bounds propagation over its constraints (HC4-revise: Benhamou, Goualard, Granvilliers and Puget 1999) is
// a sound over-approximation of that projection: for each comparison, evaluate both sides forward through their terms on the
// current intervals, narrow each side by the other, and narrow each term's operands backward through the inverse operations;
// repeat over the comparisons while anything shrinks. Every step meets a fact with a superset of the true values, so the result
// contains them, and the sequence decreases, so it ends (bounded here at four rounds).
//
// The comparisons propagated together are those assumed in one region, in the pass of it being evaluated: each holds of the values
// it reads wherever they are read (narrowAssumed's premise: an assumption sits where its values are made, and they are
// immutable), and its terms' facts are this pass's. Kept from a loop's earlier round, a comparison read its terms' facts of that
// round, and the binary search's lo, hi and m stayed at their first state, the loop's result [3, 3] for every search.

// assumedCmp is a comparison assumed to hold: x rel y.
type assumedCmp struct {
	x, y V
	rel  string
}

// PlantAssumedOneAtATime narrows by each assumed comparison once, alone, as before (TestAnInvariantsTermsBoundEachOther).
var PlantAssumedOneAtATime bool

// propagateAssumed records c in the region being evaluated, and propagates every comparison assumed there to its fixed point.
func (a *intervals) propagateAssumed(c assumedCmp) {
	if PlantAssumedOneAtATime || a.cur == nil {
		return
	}
	if a.cmps == nil {
		a.cmps = map[*Region][]assumedCmp{}
	}
	cs := a.cmps[a.cur]
	for _, d := range cs {
		if d == c {
			goto run
		}
	}
	cs = append(cs, c)
	a.cmps[a.cur] = cs
run:
	for round := 0; round < 4; round++ {
		changed := false
		for _, d := range cs {
			fx, fy := a.forward(d.x, 4), a.forward(d.y, 4)
			// an empty side is a point the assumption makes unreachable: left to the decision, which reads its guards
			if nx := narrowIV(fx, d.rel, fy); !nx.bot && a.revise(d.x, nx, 4) {
				changed = true
			}
			fx = a.fs[d.x].v
			if ny := narrowIV(fy, flip(d.rel), fx); !ny.bot && a.revise(d.y, ny, 4) {
				changed = true
			}
		}
		if !changed {
			return
		}
	}
}

// forward is v's interval evaluated through its term on its operands' current intervals, met with what v's fact says, and kept.
func (a *intervals) forward(v V, depth int) iv {
	if v < 0 || int(v) >= len(a.fs) {
		return ivTop
	}
	cur := a.fs[v].v
	d := a.def[v]
	if depth <= 0 || d == nil || len(d.Res) != 1 || d.Name != "" || d.Mode != MExact && d.Mode != MNone {
		return cur
	}
	var got iv
	switch d.Op {
	case OAdd:
		got = addIV(a.forward(d.Args[0], depth-1), a.forward(d.Args[1], depth-1))
	case OSub:
		got = subIV(a.forward(d.Args[0], depth-1), a.forward(d.Args[1], depth-1))
	case ONeg:
		got = negIV(a.forward(d.Args[0], depth-1))
	case OMul:
		got = mulIV(a.forward(d.Args[0], depth-1), a.forward(d.Args[1], depth-1))
	case ODiv:
		got = divIV(a.forward(d.Args[0], depth-1), a.forward(d.Args[1], depth-1))
	default:
		return cur
	}
	m := meetIV(cur, got)
	if m.bot {
		return cur // the assumption makes this point unreachable: left to the decision, which reads its guards
	}
	a.fs[v].v = m
	return m
}

// revise narrows v to z and its term's operands backward through the inverse operations (HC4-revise), whether or not v's own
// fact shrinks: an assumption has narrowed it already (narrowAssumed), and what it says of the operands is still to be said. It
// says whether any fact shrank.
func (a *intervals) revise(v V, z iv, depth int) bool {
	if depth < 0 || v < 0 || int(v) >= len(a.fs) {
		return false
	}
	cur := a.fs[v].v
	m := meetIV(cur, z)
	if m.bot {
		return false
	}
	changed := m != cur
	if changed {
		a.fs[v].v = m
		if src, ok := a.piOf[v]; ok {
			a.revise(src, m, depth)
		}
	}
	d := a.def[v]
	if d == nil || len(d.Res) != 1 || d.Name != "" || d.Mode != MExact && d.Mode != MNone {
		return changed
	}
	arg := func(i int) iv { return a.fs[d.Args[i]].v }
	switch d.Op {
	case OAdd:
		changed = a.revise(d.Args[0], subIV(m, arg(1)), depth-1) || changed
		changed = a.revise(d.Args[1], subIV(m, arg(0)), depth-1) || changed
	case OSub:
		changed = a.revise(d.Args[0], addIV(m, arg(1)), depth-1) || changed
		changed = a.revise(d.Args[1], subIV(arg(0), m), depth-1) || changed
	case ONeg:
		changed = a.revise(d.Args[0], negIV(m), depth-1) || changed
	case OMul:
		x, y := d.Args[0], d.Args[1]
		if a.pl(x) == a.pl(y) {
			if r, ok := invSquare(m); ok {
				changed = a.revise(x, r, depth-1) || changed
			}
			break
		}
		for _, pair := range [][2]V{{x, y}, {y, x}} {
			if c, ok := a.constOf(pair[1]); ok {
				if r, ok := invMulConst(m, c); ok {
					changed = a.revise(pair[0], r, depth-1) || changed
				}
			}
		}
	case ODiv:
		// q = a / c by a constant c > 0, truncated or floored: a lies within c − 1 of q·c
		if c, ok := a.constOf(d.Args[1]); ok && c > 0 {
			w := exactIV(c - 1)
			changed = a.revise(d.Args[0], addIV(mulIV(m, exactIV(c)), iv{lo: w.lo.neg(), hi: w.hi}), depth-1) || changed
		}
	}
	return changed
}
