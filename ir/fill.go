package ir

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A TABLE BORN FULL NEEDS NO ZERO FILL (ADR 0084's U3, fill-2026-11-09).
//
// A `build` makes the zero table of n elements, which a region realizes by its
// zeroed bytes: region = zero ∘ region_raw. When every element is written
// before any is read, the zero is never observed, and zeroing is a dead store.
// A rule (`tabulate`) and an array literal write every element by
// construction. A `build` is proven by one theorem:
//
// THE WRITTEN PREFIX. Let the build's body run a loop carrying its buffer b
// and a counter i from 0 by +1, writing b[i] on every continuing path without
// reading b, and leaving only by a branch on i ≥ n. Then at each iteration's
// start [0, i) is written (induction: [0, 0) = ∅; an iteration writes i and
// passes i + 1), so at the exit [0, n) is, before any read of b. Reads in the
// exit arm come after. The descending counter, from n − 1 by −1 leaving on
// i < 0, is the same theorem on the suffix (i, n).
//
// AND WITH A TAIL (alloc-2026-11-17). The loop may leave on i ≥ k with the
// build's count n = k + c, c a constant, when the exit arm stores b[k + j] for
// every j < c, with values that do not read b, before any read of b. Then the
// written set is W = [0, k) ∪ {k + j : j < c} = [0, k + c) = [0, n): for k ≥ 0
// the prefix and the tail meet, and for k < 0 the loop writes nothing and the
// tail alone covers [k, n) ⊇ [0, n). This is mul_small's shape, whose loop
// writes the digits and whose exit writes the carry and the header. Counts
// and indices are compared as affine forms, base + offset, the base by
// congruence.
//
// AND BY SEVERAL PLACES A TURN (strides-2026-12-31). Let the counter i go from 0 by +s, let each continuing path write b[k·i + j] for every j < k·s, and let the loop leave only where k·i ≥ n: on i ≥ e with n = k·e, k and s constants of 1 or more.
// Then at each iteration's start [0, k·i) is written, since an iteration writes [k·i, k·i + k·s) and passes i + s; so [0, n) is at the exit. The first theorem is k = s = 1. A byte written as its two letters at 2·i and 2·i + 1 is k = 2, and four
// colours at i … i + 3 with i + 4 passed are s = 4. That n is a multiple of s is not asked: a turn whose places do not all lie in the table is refused by what is owed of a store.
//
// Nothing else is proven, and a build the theorem does not cover keeps its
// zeroed region: a fill not proven dead is a cost, never a wrong answer.

// PlantFillTailOne checks only the tail's first store: TestTheWrittenPrefixTheorem
// must see a tail missing a slot taken as born full.
var PlantFillTailOne bool

// PlantFillLenApart reads two lengths of one table as two counts, as before
// (TestTheWrittenPrefixTheorem).
var PlantFillLenApart bool

// PlantFillDead takes every build as born full: TestAZeroFillIsKeptWhereItIsRead
// must see a table that reads its fill answer wrongly.
var PlantFillDead bool

// FillDead is fillDead, for the printers of a host whose fresh table of references is null:
// the zero of ℤ stored at every index is a dead store in a table born full (ztable.go).
func FillDead(f *Func, s *Stmt) bool { return fillDead(f, s) }

// fillDead reports a build statement whose zero fill the theorem proves dead.
func fillDead(f *Func, s *Stmt) bool { return PlantFillDead || fillLoop(f, s) != nil }

// fillLoop is the loop that the theorem finds to write every element of what s builds, nil where it finds none.
func fillLoop(f *Func, s *Stmt) *Stmt { return loopThatFills(f, s, false, nil) }

// loopThatFills is fillLoop, and with undecided it passes over what is claimed of the buffer: before the decision each store stands behind its own `require`, which reads the length and stores nothing.
func loopThatFills(f *Func, s *Stmt, undecided bool, def map[V]*Stmt) *Stmt {
	claims := func(st *Stmt) bool { return undecided && st.Op == ORequire }
	var stmts []Stmt
	var b0 V
	switch {
	case s.Op == ONew && len(s.Args) == 1 && len(s.Res) == 1:
		stmts, b0 = after(f, s), s.Res[0]
	default:
		return nil
	}
	if def == nil { // what makes each value, where who asks has not found it
		def = map[V]*Stmt{}
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				for _, v := range r.Stmts[i].Res {
					def[v] = &r.Stmts[i]
				}
			}
		})
	}
	konst := func(v V) (int64, bool) {
		if d := def[v]; d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KInt {
			return d.Lit.Int, true
		}
		return 0, false
	}
	// a π of a table is the table, renamed on an arm
	var root func(V) V
	table := func(v V) V {
		if root == nil {
			root = namesOf(f).root
		}
		return root(v)
	}
	// n and m denote the same count: one value, two equal constants, or by
	// CONGRUENCE one pure arithmetic operation on the same counts (in SSA an
	// operation is a function, so equal arguments give equal results): the
	// count n + 1 and a guard's own n + 1
	var same func(a, b V) bool
	same = func(a, b V) bool {
		if a == b {
			return true
		}
		x, ok1 := konst(a)
		y, ok2 := konst(b)
		if ok1 || ok2 {
			return ok1 && ok2 && x == y
		}
		da, db := def[a], def[b]
		if da == nil || db == nil || da.Op != db.Op {
			return false
		}
		// a table's length no store changes: the length of one table is one number, read
		// before the build and again in its loop's guard
		if da.Op == OLen && len(da.Args) == 1 && len(db.Args) == 1 && !PlantFillLenApart {
			return table(da.Args[0]) == table(db.Args[0]) && !strings.HasPrefix(f.Types[da.Args[0]], "map ")
		}
		if len(da.Args) != 2 || len(db.Args) != 2 {
			return false
		}
		switch da.Op {
		case OAdd, OSub, OMul:
			return same(da.Args[0], db.Args[0]) && same(da.Args[1], db.Args[1])
		}
		return false
	}
	// affine is v as base + offset, through additions and subtractions of
	// constants: `ma + 1 + 1` is (ma, 2)
	affine := func(v V) (V, int64) {
		var c int64
		for {
			d := def[v]
			if d == nil || len(d.Args) != 2 {
				return v, c
			}
			if x, ok := konst(d.Args[1]); ok && (d.Op == OAdd || d.Op == OSub) {
				if d.Op == OAdd {
					c += x
				} else {
					c -= x
				}
				v = d.Args[0]
				continue
			}
			if x, ok := konst(d.Args[0]); ok && d.Op == OAdd {
				c += x
				v = d.Args[1]
				continue
			}
			return v, c
		}
	}
	n := s.Args[0]
	// the buffer chain: b0, and every `set` result and loop result made from it
	chain := map[V]bool{b0: true}
	reads := func(st *Stmt) bool {
		if claims(st) {
			return false
		}
		for _, a := range st.Args {
			if chain[a] && st.Op != OSet && st.Op != OLoop && st.Op != OLen {
				return true
			}
		}
		return within(st, chain)
	}
	// Before the loop: no read of the buffer. The loop must be the body's one
	// statement that carries it.
	for i := range stmts {
		st := &stmts[i]
		if st.Op != OLoop {
			if reads(st) {
				return nil
			}
			continue
		}
		if within(st, chain) {
			return nil // a loop that reads it and does not carry it, or by its name outside
		}
		k := -1
		for j, a := range st.Args {
			if chain[a] {
				k = j
			}
		}
		if k < 0 {
			continue
		}
		if !loopWritesAll(st, k, n, same, konst, def, affine, claims) {
			return nil
		}
		// after the loop every element is written; reads are free
		return st
	}
	return nil
}

// PlantFillGtShort takes a loop that leaves on i > n − 2 for one that writes n entries (TestTheWrittenPrefixTheorem).
var PlantFillGtShort bool

// within is whether a region of s names one of vs. An element made by an `if` whose arm reads the buffer read the zeros of a buffer taken for one whose zeros nobody reads, and on windows what was in the memory before
// (fillwithin-2026-12-29). PlantFillWithinUnseen looks at a statement's own arguments alone.
func within(s *Stmt, vs map[V]bool) bool {
	if PlantFillWithinUnseen {
		return false
	}
	var names func(r *Region) bool
	any := func(as []V) bool { return slices.ContainsFunc(as, func(v V) bool { return vs[v] }) }
	names = func(r *Region) bool {
		if r == nil {
			return false
		}
		if any(r.Args) || slices.ContainsFunc(r.Pis, func(p Pi) bool { return vs[p.Of] || vs[p.Other] }) || names(r.Then) || names(r.Else) {
			return true
		}
		return slices.ContainsFunc(r.Stmts, func(q Stmt) bool { return any(q.Args) || slices.ContainsFunc(q.Sub, names) })
	}
	return slices.ContainsFunc(s.Sub, names)
}

// PlantFillWithinUnseen is the fault (TestTheWrittenPrefixTheorem, TestAnEntryMadeByAnIfReadsZeros).
var PlantFillWithinUnseen bool

// loopWritesAll is the written-prefix theorem on loop l, whose k-th parameter
// carries the buffer: some parameter j is a counter from 0 by +1 leaving on
// j ≥ n, or from n − 1 by −1 leaving on j < 0, and every continuing path
// writes the buffer at the counter without reading it.
func loopWritesAll(l *Stmt, k int, n V, same func(a, b V) bool, konst func(V) (int64, bool), def map[V]*Stmt,
	affine func(V) (V, int64), claims func(*Stmt) bool) bool {
	body := l.Sub[0]
	bp := body.Params[k]
	if body.T != TBranch {
		return false
	}
	cond := def[body.Cond]
	if cond == nil || len(cond.Args) != 2 {
		return false
	}
	op, leaves, goesOn := leavesOn(body, cond.Op)
	// the exit breaks on (ge i n) or (lt i 0)
	var ip V = -1
	asc := false
	tail := int64(0)  // c, the stores the exit arm owes past the loop's bound
	times := int64(1) // k, the places that one step of the counter is
	switch {
	case op == OGe && same(cond.Args[1], n):
		ip, asc = cond.Args[0], true
	case op == OGe && timesOf(n, cond.Args[1], same, konst, def) > 1:
		ip, asc, times = cond.Args[0], true, timesOf(n, cond.Args[1], same, konst, def)
	case op == OGe:
		bk, ck := affine(cond.Args[1])
		bn, cn := affine(n)
		if same(bk, bn) && cn > ck && cn-ck <= 8 {
			ip, asc, tail = cond.Args[0], true, cn-ck
		}
	case op == OGt: // i > n − 1
		x, ok1 := konst(cond.Args[1])
		y, ok2 := konst(n)
		if !ok1 || !ok2 {
			var bk, bn V
			bk, x = affine(cond.Args[1])
			bn, y = affine(n)
			ok1 = same(bk, bn)
			ok2 = ok1
		}
		if ok1 && ok2 && (x+1 == y || PlantFillGtShort && x+2 == y) {
			ip, asc = cond.Args[0], true
		}
	case op == OLt:
		if z, ok := konst(cond.Args[1]); ok && z == 0 {
			ip = cond.Args[0]
		}
	case op == OLe: // i <= −1
		if z, ok := konst(cond.Args[1]); ok && z == -1 {
			ip = cond.Args[0]
		}
	}
	j := -1
	for x, p := range body.Params {
		if p == ip {
			j = x
		}
	}
	if j < 0 || leaves.T != TBreak {
		return false
	}
	if tail > 0 && !exitWritesTail(leaves, bp, cond.Args[1], tail, same, affine, claims) {
		return false
	}
	// the counter starts at 0 ascending, at n − 1 descending
	init := l.Args[j]
	if asc {
		if z, ok := konst(init); !ok || z != 0 {
			return false
		}
	} else {
		d := def[init]
		one := d != nil && d.Op == OSub && len(d.Args) == 2 && same(d.Args[0], n)
		if one {
			c, ok := konst(d.Args[1])
			one = ok && c == 1
		}
		if !one {
			return false
		}
	}
	// THE CONTINUING SIDE IS A TERMINATOR TREE, and the induction step holds
	// on each of its paths: every leaf continues (or is unreachable), and on
	// the path to it the buffer is written at the counter, not read, and the
	// counter stepped by one; a π names the counter within the path.
	var path []*Region
	var walk func(r *Region) bool
	walk = func(r *Region) bool {
		path = append(path, r)
		defer func() { path = path[:len(path)-1] }()
		switch r.T {
		case TBranch:
			return walk(r.Then) && walk(r.Else)
		case TUnreachable:
			return true
		case TContinue:
			return pathWritesAt(path, bp, k, j, ip, asc, times, konst, def, claims)
		}
		return false // a second exit could leave before [0, n) is written
	}
	return walk(goesOn)
}

// leavesOn is a loop's first test read as the one it leaves on, with the arm that leaves and the one that goes round: `i >= n -> t; else -> { …; again(i + 1) }` and `i < n -> { …; again(i + 1) }; else -> t` are one loop, and
// of the second a table was made of zeros and then written whole (found by writing the compiler's book, 2026-12-30). PlantLeavingArmFirst.
func leavesOn(body *Region, test Op) (op Op, leaves, goesOn *Region) {
	not := map[Op]Op{OLt: OGe, OGe: OLt, OGt: OLe, OLe: OGt}
	if n, ok := not[test]; ok && body.Then.T != TBreak && body.Else.T == TBreak && !PlantLeavingArmFirst {
		return n, body.Else, body.Then
	}
	return test, body.Then, body.Else
}

// PlantLeavingArmFirst knows a loop that fills a table by its leaving arm written first, as before (TestTheWrittenPrefixTheorem).
var PlantLeavingArmFirst bool

// pathWritesAt is the induction step on one path through the continuing
// side, ending in a continue: the buffer (parameter bp, the k-th) written at
// every place from times·ip up to times·(ip + the step), without being read, and the counter (the j-th) stepped, down by one alone.
func pathWritesAt(path []*Region, bp V, k, j int, ip V, asc bool, times int64, konst func(V) (int64, bool), def map[V]*Stmt, claims func(*Stmt) bool) bool {
	is := names{}
	for _, r := range path {
		is.say(r)
	}
	root := is.root
	chain := map[V]bool{bp: true}
	wrote := map[int64]bool{}
	for _, r := range path {
		for i := range r.Stmts {
			st := &r.Stmts[i]
			if claims(st) {
				continue
			}
			touches := false
			for _, a := range st.Args {
				touches = touches || chain[a]
			}
			if within(st, chain) {
				return false // read or written in a region of its own, an arm of the `if` that makes an element
			}
			if !touches {
				continue
			}
			switch {
			case st.Op == OSet && chain[st.Args[0]] && !chain[st.Args[2]]:
				if c, d, ok := ofCounter(st.Args[1], ip, root, konst, def); ok && c == times {
					wrote[d] = true
				}
				chain[st.Res[0]] = true
			case st.Op == OLen:
			default:
				return false // a read of the buffer, or a write we do not model
			}
		}
	}
	arm := path[len(path)-1]
	if len(arm.Args) <= j || !chain[arm.Args[k]] {
		return false
	}
	step := def[arm.Args[j]]
	if step == nil || len(step.Args) != 2 || root(step.Args[0]) != ip {
		return false
	}
	c, ok := konst(step.Args[1])
	if !ok || c < 1 || c > mostStride || !asc && c != 1 || (asc && step.Op != OAdd) || (!asc && step.Op != OSub) {
		return false
	}
	owed := times * c
	if PlantStrideOneShort && owed > 1 {
		owed--
	}
	for d := range owed {
		if !wrote[d] {
			return false
		}
	}
	return true
}

// mostStride is the most places a turn is read for, and the most that one step of the counter may be.
const mostStride = 64

// PlantStrideOneShort asks one place fewer of a turn that writes several (TestTheWrittenPrefixTheorem).
var PlantStrideOneShort bool

// timesOf is the constant k of n = k·e, and 0 where n is not said to be one.
func timesOf(n, e V, same func(a, b V) bool, konst func(V) (int64, bool), def map[V]*Stmt) int64 {
	k := int64(0)
	if x, ok := konst(n); ok {
		if y, ok := konst(e); ok && y > 0 && x%y == 0 {
			k = x / y
		}
	} else if d := def[n]; d != nil && d.Op == OMul && d.Mode != MWrap && len(d.Args) == 2 {
		if c, ok := konst(d.Args[1]); ok && same(d.Args[0], e) {
			k = c
		} else if c, ok := konst(d.Args[0]); ok && same(d.Args[1], e) {
			k = c
		}
	}
	if k < 1 || k > mostStride {
		return 0
	}
	return k
}

// ofCounter reads v as c·ip + d, c and d constants, through sums, differences and products by a constant.
func ofCounter(v, ip V, root func(V) V, konst func(V) (int64, bool), def map[V]*Stmt) (c, d int64, ok bool) {
	if v = root(v); v == ip {
		return 1, 0, true
	}
	s := def[v]
	if s == nil || len(s.Args) != 2 || s.Mode == MWrap {
		return 0, 0, false
	}
	x, k := s.Args[0], int64(0)
	if n, is := konst(s.Args[1]); is {
		k = n
	} else if n, is := konst(s.Args[0]); is && s.Op != OSub {
		x, k = s.Args[1], n
	} else {
		return 0, 0, false
	}
	if k < -1<<20 || k > 1<<20 {
		return 0, 0, false
	}
	if c, d, ok = ofCounter(x, ip, root, konst, def); !ok || c > 1<<20 || d > 1<<20 || d < -1<<20 {
		return 0, 0, false
	}
	switch s.Op {
	case OAdd:
		return c, d + k, true
	case OSub:
		return c, d - k, true
	case OMul:
		return c * k, d * k, true
	}
	return 0, 0, false
}

// exitWritesTail is the tail's half of the theorem: the exit arm r stores the
// buffer (parameter bp) at k + j for every j < c, each value not read from the
// buffer, before any read of it. A π of the arm names a value within it.
func exitWritesTail(r *Region, bp, k V, c int64, same func(a, b V) bool, affine func(V) (V, int64), claims func(*Stmt) bool) bool {
	is := names{}
	is.say(r)
	root := is.root
	bk, ck := affine(root(k))
	need := map[int64]bool{}
	for j := int64(0); j < c; j++ {
		need[j] = true
		if PlantFillTailOne {
			break
		}
	}
	chain := map[V]bool{bp: true}
	for i := range r.Stmts {
		if len(need) == 0 {
			return true // full; reads of it are free
		}
		st := &r.Stmts[i]
		if claims(st) {
			continue
		}
		touches := false
		for _, a := range st.Args {
			touches = touches || chain[a]
		}
		if within(st, chain) {
			return false
		}
		if !touches {
			continue
		}
		switch {
		case st.Op == OSet && chain[st.Args[0]] && !chain[st.Args[2]]:
			bi, ci := affine(root(st.Args[1]))
			if same(root(bi), bk) {
				delete(need, ci-ck)
			}
			chain[st.Res[0]] = true
		case st.Op == OLen:
		default:
			return false // a read of the buffer before the tail is written
		}
	}
	return len(need) == 0
}

// writtenWhole takes from what loop s leaves the zeros its buffers were made with: where the loop writes every entry (the theorem above), each entry after it is one of the values stored, and the range of those is the entries'.
// A row of two parts whose sets have no 0 was refused without it, `array { (num(i), num(j)) : … }`, for a table of one column is a rule whose entries are its body's, and one of two is filled by a loop (fillwithin-2026-12-29).
func (a *intervals) writtenWhole(s *Stmt, left []fact) {
	if PlantZerosStayWritten || len(s.Sub) != 1 || s.Sub[0].T != TBranch {
		return
	}
	body := s.Sub[0]
	_, leaves, _ := leavesOn(body, OGe)
	if leaves.T != TBreak {
		return
	}
	for k, x := range s.Args {
		made := a.def[x]
		if made == nil || made.Op != ONew || made.Res[0] != x {
			continue
		}
		if _, host := a.hostWritesTo(x); host {
			continue
		}
		// what is stored, on every path, the exit's too
		chain, held := map[V]bool{body.Params[k]: true}, ivBot
		var walk func(r *Region)
		walk = func(r *Region) {
			if r == nil {
				return
			}
			for _, p := range r.Pis {
				if chain[p.Of] {
					chain[p.V] = true
				}
			}
			for i := range r.Stmts {
				if t := &r.Stmts[i]; t.Op == OSet && chain[t.Args[0]] {
					chain[t.Res[0]] = true
					held = joinIV(held, a.cells(t.Args[0], t.Args[2], a.fs[t.Args[2]]))
				}
			}
			walk(r.Then)
			walk(r.Else)
		}
		walk(body)
		for i, y := range leaves.Args {
			if f := &left[i]; chain[y] && f.hasEl && f.cols == (columns{}) && meetIV(f.el, held) != f.el && a.fillOf(made) == s {
				f.el = meetIV(f.el, held)
			}
		}
	}
}

// fillOf is fillLoop asked once of each buffer: it reads the whole function, and a loop inside another is come to at each round of it.
func (a *intervals) fillOf(made *Stmt) *Stmt {
	l, ok := a.fills[made]
	if !ok {
		if a.fills == nil {
			a.fills = map[*Stmt]*Stmt{}
		}
		l = loopThatFills(a.f, made, true, a.def)
		a.fills[made] = l
	}
	return l
}

// PlantZerosStayWritten leaves the zeros in what is known of the entries, as before (TestATableWrittenWholeHoldsWhatWasStored).
var PlantZerosStayWritten bool
