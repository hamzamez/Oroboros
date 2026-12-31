package ir

import (
	"encoding/binary"
	"hash/maphash"
	"maps"
	"math/big"
	"slices"
	"sort"
)

// A LOOP BODY'S ABSTRACT TRANSFORMER IS TABULATED (docs/rendercost-research.md,
// proposal A; bodymemo-2026-11-28).
//
// The interval analysis abstracts a loop as the Elgot iterate of its body, and
// each round evaluates the body whole, an inner loop to its own post-fixpoint
// every time, so a nest of depth d costs about R^d evaluations of its innermost
// body (Bourdoncle 1993's recursive strategy): one render build made 361,883.
// But an evaluation of a body B is a function
//
//	F_B : (the facts of the values B can read, the zone, the pending conditions,
//	       the held cells and lent buffers) → (the facts of the values B defines,
//	       B's exit record, its inner loops' trips and halting, the held and lent
//	       after, and what B learned of what is outside it)
//
// and 81% of render's evaluations repeated an argument already seen at the same
// loop. So F_B is tabulated (Sharir and Pnueli 1981; Reps, Horwitz and Sagiv 1995):
// keyed on its argument, an evaluation's writes are recorded, and a repeated
// argument replays them.
//
// WHAT IT LEARNED OF OUTSIDE IS LEARNED AGAIN, NOT WRITTEN BACK (loops-2026-12-25). An
// assumption at a loop's head narrows values and differences from outside the body, until
// a region is left (holds.go). The difference was written back with nothing to take it
// away, so `invariant x <= y` of a loop in an arm was believed past the arm; the value's
// fact was not said again at all. A record holds each as it was learned (said), and a
// replay learns it where it stands. PlantZoneReplayedStays, PlantNothingSaidAgain.
//
// THE ARGUMENT IS THE CONE. In structured SSA a region reads only values that
// dominate it, so the scope (the function's parameters, and in each enclosing
// region its parameters, π-parameters and the results of the statements before
// it) is a sound argument, and the first build keyed on it: every fact equal,
// and 4,254 hits in a corpus where 81% of evaluations repeat, since a scope
// holds values that move every outer round while the body never reads them.
// The analysis reads a fact three ways: of a value the body uses (its free
// values); of a value it was computed from, walking definitions upward (the
// backward narrowing, `back`; the relational difference, `relate`; a
// condition's structure, `cond`); and of a π-parameter's source. `a.def` holds
// statement results only, so the upward walk stops at parameters. The CONE of
// B is therefore its free values and the lossy pending conditions it may apply
// again (Granger's step; a lossless one is never applied again), closed under v ↦ def(v)'s arguments and v ↦ its π's source
// and other side, stopping at parameters: a subset of the scope and a superset
// of what is read. The zone, the held cells and the lent buffers enter the key
// at the entries whose places lie in the cone or among B's own values. The
// values B defines are outputs: their facts from an earlier evaluation are
// stale and are overwritten before they are read. That the cone covers every
// read is a claim about the analysis's procedures; TestTheBodyMemoChangesNoFact
// checks it on a corpus, every fact, with a planted fault in the key.
//
// The key is a 128-bit hash, maphash under two independent seeds, of that
// argument; two arguments that differ collide with probability 2⁻¹²⁸ each, so
// a false hit among n entries has probability below n²·2⁻¹²⁹ (n = 10⁵: below
// 10⁻²⁸). An evaluation is exact otherwise: the analysis's every fact is the
// one it computes without the memo, which TestTheBodyMemoChangesNoFact checks.

// PlantBodyMemoOff evaluates every body, as before the memo.
var PlantBodyMemoOff bool

// PlantPendingAllRoots puts every pending condition's operands in the key, a
// lossless one's too, which is never applied again: only hits are lost, so this
// plant is a measure (bodymemo-2026-11-28).
var PlantPendingAllRoots bool

// PlantBodyKeyNoZone keys an evaluation on every zone entry, as the scope's key
// did, the restriction to the cone's places undone: only hits are lost, so this
// plant is a measure, not a fault.
var PlantBodyKeyNoZone bool

// PlantBodyKeyNoParams keys an evaluation without its loop's parameters: two
// rounds of one loop then share a record (TestTheBodyMemoChangesNoFact).
var PlantBodyKeyNoParams bool

var bodySeeds = [2]maphash.Seed{maphash.MakeSeed(), maphash.MakeSeed()}

type bodyKey [2]uint64

// bodyRecord is what one evaluation of a body wrote.
type bodyRecord struct {
	defs             []factNo // the facts of the values the body defines, in defsOf's order, by their numbers (factTable)
	lc               exitFacts
	trips            map[*Stmt]tripRec // the inner loops'
	halts            map[*Stmt]haltRec
	said             []learned // what it learned of what is outside it
	held             map[V]iv
	lentOut          map[V][]fact
	heldSet, lentSet bool // whether it changed them, to nothing too
	left             int  // the depth of the outermost region it looked at past its body (carried.go)
}

// factNo is a fact's number in its analysis's table.
type factNo uint32

// A FACT IS KEPT ONCE. Records are many and what they hold is not: round after round most values of a body have the fact they had, and an outer loop's record holds its inner loops' values again. Written out, 280 bytes a value, the records were three quarters of what a compile of
// 2,700 lines held at its most (ownkit-2026-12-23); numbered, four bytes each. A number is asked first of what the value had when last asked, most often the same, and of the table after. The argument is hashed by its facts' numbers.
type factTable struct {
	at []fact
	no map[fact]factNo
}

func (t *factTable) number(f fact) factNo {
	if n, ok := t.no[f]; ok {
		return n
	}
	if t.no == nil {
		t.no = map[fact]factNo{}
	}
	n := factNo(len(t.at))
	t.at, t.no[f] = append(t.at, f), n
	return n
}

// noOf is the number of v's fact, asked first of the number it last had, for between two askings most facts stand.
func (a *intervals) noOf(v V) factNo {
	if a.nos == nil {
		a.nos = make([]factNo, len(a.fs))
	}
	if n := a.nos[v]; int(n) < len(a.numbered.at) && a.numbered.at[n] == a.fs[v] {
		return n
	}
	n := a.numbered.number(a.fs[v])
	a.nos[v] = n
	return n
}

// putNo appends the number of v's fact: two facts are equal where their numbers are.
func (a *intervals) putNo(b []byte, v V) []byte {
	return binary.LittleEndian.AppendUint32(b, uint32(a.noOf(v)))
}

// PlantFactOfTheLast takes each fact for the one of the loop's last record (TestAFactIsKeptOnce).
var PlantFactOfTheLast bool

type tripRec struct {
	n  *big.Int
	ok bool
}

type haltRec struct{ h, ok bool }

// bodyInfo is a loop's static data for the memo: its scope, the values its
// body defines, the loops inside it, and its table.
type bodyInfo struct {
	parts  []*Region // the body, or a conditional's arms
	arms   bool      // they are a conditional's
	cone   []V       // the static cone: B's free values closed upward
	own    map[V]bool
	bits   []uint64 // the cone and the defs, a bit each (reading)
	scope  []V
	defs   []V
	inner  []*Stmt
	memo   map[bodyKey]*bodyRecord
	last   *bodyRecord          // the last one written
	texts  map[string]*bodyText // for the table carried, by the conditions applied again inside (carried.go)
	hits   int
	misses int
}

// reading is the values the evaluation reads or makes, a bit for each of the function's n.
func (info *bodyInfo) reading(n int) []uint64 {
	if info.bits == nil {
		info.bits = make([]uint64, (n+63)/64)
		for _, vs := range [][]V{info.cone, info.defs} {
			for _, v := range vs {
				info.bits[v>>6] |= 1 << (v & 63)
			}
		}
	}
	return info.bits
}

func (info *bodyInfo) isOwn(v V) bool {
	if info.own == nil {
		info.own = map[V]bool{}
		for _, d := range info.defs {
			info.own[d] = true
		}
	}
	return info.own[v]
}

// bodyInfos is computed once per analysis: each loop statement's scope by a
// walk of the function keeping the values visible at each point.
func (a *intervals) bodyInfos() map[*Stmt]*bodyInfo {
	if a.bodies != nil {
		return a.bodies
	}
	a.bodies = map[*Stmt]*bodyInfo{}
	var walk func(r *Region, vis []V, round bool)
	walk = func(r *Region, vis []V, round bool) {
		vis = append(vis, r.Params...)
		for _, p := range r.Pis {
			vis = append(vis, p.V)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OLoop && len(s.Sub) > 0 {
				info := &bodyInfo{parts: s.Sub[:1], scope: append([]V(nil), vis...), memo: map[bodyKey]*bodyRecord{}}
				info.defs, info.inner = defsOf(s.Sub[0])
				free := freeOf(s.Sub[0])
				for _, d := range info.defs { // and the names from outside that an operation of the body starts from (onevalue.go)
					if w, ok := a.earlier[d]; ok {
						free = append(free, w)
					}
				}
				info.cone = a.coneOf(free, info.defs)
				a.bodies[s] = info
			}
			if s.Op == OIf && round && !PlantArmsNotKept {
				a.ifInfo(s)
			}
			for _, sub := range s.Sub {
				walk(sub, vis[:len(vis):len(vis)], round || s.Op == OLoop)
			}
			vis = append(vis, s.Res...)
		}
		if r.T == TBranch {
			walk(r.Then, vis[:len(vis):len(vis)], round)
			walk(r.Else, vis[:len(vis):len(vis)], round)
		}
	}
	walk(a.f.Body, append([]V(nil), a.f.Params...), false)
	return a.bodies
}

// A CONDITIONAL STATEMENT IN A LOOP IS TABULATED AS A BODY IS. It has no exit but its end, so its evaluation is a function of the same argument, the facts of its cone and what is assumed where it stands, and it is asked again in every round of every loop around it: of what the analysis
// evaluated for a program over files on windows, 73% stood in a conditional whose argument it had met (arms-2026-12-26). A small one is evaluated sooner than its argument is hashed. PlantArmsNotKept evaluates each.
func (a *intervals) ifInfo(s *Stmt) {
	info := &bodyInfo{parts: s.Sub, arms: true, memo: map[bodyKey]*bodyRecord{}}
	own := map[V]bool{}
	for _, r := range s.Sub {
		d, in := defsOf(r)
		info.defs, info.inner = append(info.defs, d...), append(info.inner, in...)
	}
	if len(info.defs) < leastKept {
		return
	}
	info.defs = append(info.defs, s.Res...)
	for _, d := range info.defs {
		own[d] = true
	}
	free := []V{s.Args[0]}
	for i, r := range s.Sub {
		if i > 0 && PlantOneArmsCone {
			break
		}
		for _, v := range freeOf(r) {
			if !own[v] {
				free = append(free, v)
			}
		}
	}
	for _, d := range info.defs {
		if w, ok := a.earlier[d]; ok {
			free = append(free, w)
		}
	}
	info.cone = a.coneOf(free, info.defs)
	a.bodies[s] = info
}

// leastKept is how many values a conditional defines, at least, to be kept.
const leastKept = 12

// PlantOneArmsCone keys a conditional on what its first arm reads (TestTheBodyMemoChangesNoFact).
var PlantOneArmsCone bool

// PlantArmsNotKept evaluates a conditional statement each time, as before: only work is lost, so this plant is a measure.
var PlantArmsNotKept bool

// evalIf evaluates conditional s, or replays a recorded evaluation of the same argument.
func (a *intervals) evalIf(s *Stmt) {
	info := (*bodyInfo)(nil)
	if !PlantBodyMemoOff {
		info = a.bodyInfos()[s]
	}
	if info == nil || a.climbing && len(info.inner) > 0 {
		a.arms(s)
		return
	}
	var none exitFacts
	a.evaluated(info, nil, &none, func() { a.arms(s) })
}

// recorded runs an evaluation of info's, whose region is r, and gives what it wrote.
func (a *intervals) recorded(info *bodyInfo, r *Region, lc *exitFacts, held0 map[V]iv, lent0 map[V][]fact, run func()) (*bodyRecord, int) {
	outer, said := a.left, a.said
	a.left, a.said = nowhere, nil
	a.evals = append(a.evals, r)
	run()
	a.evals = a.evals[:len(a.evals)-1]
	left := a.left
	a.left = min(outer, left)
	out := slices.DeleteFunc(a.said, func(l learned) bool { return l.at >= a.depthOf(r) })
	a.said = append(said, out...)
	rec := &bodyRecord{defs: make([]factNo, len(info.defs)), lc: copyExit(*lc),
		left: left, said: slices.Clone(out)}
	if len(info.inner) > 0 {
		rec.trips, rec.halts = make(map[*Stmt]tripRec, len(info.inner)), make(map[*Stmt]haltRec, len(info.inner))
	}
	for i, v := range info.defs {
		if info.last != nil && PlantFactOfTheLast {
			rec.defs[i] = info.last.defs[i]
			continue
		}
		rec.defs[i] = a.noOf(v)
	}
	for _, t := range info.inner {
		n, ok := a.trips[t]
		rec.trips[t] = tripRec{n, ok}
		h, hok := a.halts[t]
		rec.halts[t] = haltRec{h, hok}
	}
	if !sameMap(held0, a.held) {
		rec.held, rec.heldSet = heldNow(a), true
	}
	if !sameLent(lent0, a.lentOut) {
		rec.lentOut, rec.lentSet = copyLent(a.lentOut), true
	}
	return rec, left
}

// freeOf is the values region r uses and does not define, at any depth.
func freeOf(r *Region) []V {
	def := map[V]bool{}
	used := map[V]bool{}
	var walk func(r *Region)
	walk = func(r *Region) {
		for _, p := range r.Params {
			def[p] = true
		}
		for _, p := range r.Pis {
			def[p.V] = true
			used[p.Of] = true
			if p.Other >= 0 {
				used[p.Other] = true
			}
		}
		for i := range r.Stmts {
			st := &r.Stmts[i]
			for _, x := range st.Args {
				used[x] = true
			}
			for _, x := range st.Res {
				def[x] = true
			}
			for _, sub := range st.Sub {
				walk(sub)
			}
		}
		for _, x := range r.Args {
			used[x] = true
		}
		if r.T == TBranch {
			used[r.Cond] = true
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(r)
	var out []V
	for v := range used {
		if v >= 0 && !def[v] {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// PlantConeNotClosed keys on the free values alone, not their upward closure:
// a fact read by a backward narrowing or a condition's structure is then out of
// the key (TestTheBodyMemoChangesNoFact).
var PlantConeNotClosed bool

// coneOf closes roots under the analysis's upward dependence, v ↦ def(v)'s
// arguments and v ↦ its π's source and other side, stopping at parameters and
// leaving out the body's own values.
func (a *intervals) coneOf(roots, defs []V) []V {
	own := map[V]bool{}
	for _, v := range defs {
		own[v] = true
	}
	in := map[V]bool{}
	var out []V
	work := append([]V(nil), roots...)
	for len(work) > 0 {
		v := work[len(work)-1]
		work = work[:len(work)-1]
		if v < 0 || in[v] || own[v] {
			continue
		}
		in[v] = true
		out = append(out, v)
		if PlantConeNotClosed {
			continue
		}
		if d := a.def[v]; d != nil {
			work = append(work, d.Args...)
		}
		if src, ok := a.piOf[v]; ok {
			work = append(work, src)
		}
		if w, ok := a.earlier[v]; ok {
			work = append(work, w)
		}
		if pi, ok := a.piRel[v]; ok {
			work = append(work, pi.Of)
			if pi.Other >= 0 {
				work = append(work, pi.Other)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// defsOf is every value region r defines, at any depth, and every loop inside it.
func defsOf(r *Region) ([]V, []*Stmt) {
	var defs []V
	var inner []*Stmt
	var walk func(r *Region)
	walk = func(r *Region) {
		defs = append(defs, r.Params...)
		for _, p := range r.Pis {
			defs = append(defs, p.V)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			defs = append(defs, s.Res...)
			if s.Op == OLoop {
				inner = append(inner, s)
			}
			for _, sub := range s.Sub {
				walk(sub)
			}
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(r)
	return defs, inner
}

// putFact appends a fact's bytes.
func putFact(b []byte, f fact) []byte {
	b = putIV(b, f.v)
	b = putIV(b, f.ln)
	b = putIV(b, f.el)
	for _, c := range f.cols.list() {
		b = append(putIV(b, c), 4)
	}
	var x byte
	if f.hasLn {
		x |= 1
	}
	if f.hasEl {
		x |= 2
	}
	return append(b, x)
}

func putIV(b []byte, x iv) []byte {
	b = putEP(b, x.lo)
	b = putEP(b, x.hi)
	var f byte
	if x.nlo {
		f |= 1
	}
	if x.phi {
		f |= 2
	}
	if x.bot {
		f |= 4
	}
	return append(b, f)
}

func putEP(b []byte, e ep) []byte {
	b = binary.LittleEndian.AppendUint64(b, uint64(e.h))
	b = binary.LittleEndian.AppendUint64(b, e.m)
	b = binary.LittleEndian.AppendUint64(b, e.l)
	b = binary.AppendUvarint(b, uint64(len(e.x))) // its bytes may be any
	return append(b, e.x...)
}

func putV(b []byte, v V) []byte { return binary.LittleEndian.AppendUint64(b, uint64(v)) }

// condCone is what condition c is read from, found once.
func (a *intervals) condCone(c V) []V {
	vs, ok := a.cones[c]
	if !ok {
		if a.cones == nil {
			a.cones = map[V][]V{}
		}
		vs = a.coneOf([]V{c}, nil)
		a.cones[c] = vs
	}
	return vs
}

// bodyKeyOf is F_B's argument hashed: the scope's facts, the body's parameters',
// and the analysis state an evaluation reads.
func (a *intervals) bodyKeyOf(info *bodyInfo, params []V) bodyKey {
	var k bodyKey
	// the values the pending conditions read, beyond the static cone: only a
	// LOSSY one is applied again inside the body (arm's Granger step), so only
	// its operands can be read; the others' identity is in the key below
	a.pendNow++
	if a.pendAt == nil {
		a.pendAt = make([]int32, len(a.fs))
	}
	var pend []V
	for _, p := range a.pending {
		if !p.lossy && !PlantPendingAllRoots {
			continue
		}
		for _, v := range a.condCone(p.c) {
			if a.pendAt[v] != a.pendNow {
				a.pendAt[v], pend = a.pendNow, append(pend, v)
			}
		}
	}
	mine := info.reading(len(a.fs))
	reads := func(v V) bool { return v >= 0 && (mine[v>>6]&(1<<(v&63)) != 0 || a.pendAt[v] == a.pendNow) }
	// THE ARGUMENT SERIALIZED ONCE, then hashed under each seed: the two hashes are of one byte string, so the 128-bit key is
	// what two passes over the argument gave, at one pass's cost (TestARationalOfAnySize spent a third of its time here)
	b := a.keyBuf[:0]
	for _, v := range info.cone {
		b = a.putNo(b, v)
	}
	b = append(b, 1)
	// the pending conditions' own cones: a condition applied again reads them
	for _, v := range pend {
		b = putV(b, v)
		b = a.putNo(b, v)
	}
	if !PlantBodyKeyNoParams {
		for _, q := range params {
			b = a.putNo(b, q)
		}
	}
	b = append(b, 2)
	// the zone, sorted
	ks := make([][2]V, 0, len(a.assumed))
	for x := range a.assumed {
		if !PlantBodyKeyNoZone && !(reads(x[0]) && reads(x[1])) {
			continue // an entry of two places the body cannot reach
		}
		ks = append(ks, x)
	}
	sort.Slice(ks, func(i, j int) bool {
		return ks[i][0] < ks[j][0] || (ks[i][0] == ks[j][0] && ks[i][1] < ks[j][1])
	})
	for _, x := range ks {
		b = putV(b, x[0])
		b = putV(b, x[1])
		b = putIV(b, a.assumed[x])
	}
	b = append(b, 3)
	// the pending conditions, outermost first, and the arm's lossy state
	for _, p := range a.pending {
		b = putV(b, p.c)
		flags := byte(0)
		if p.holds {
			flags |= 1
		}
		if p.lossy {
			flags |= 2
		}
		b = append(b, flags)
		for _, s := range p.support {
			b = putV(b, s)
		}
		b = append(b, 4)
	}
	if a.lossy {
		b = append(b, 5)
	}
	for _, s := range a.support {
		b = putV(b, s)
	}
	b = append(b, 6)
	// the held cells and the lent buffers, sorted
	hv := make([]V, 0, len(a.held))
	for v := range a.held {
		if reads(v) {
			hv = append(hv, v)
		}
	}
	sort.Slice(hv, func(i, j int) bool { return hv[i] < hv[j] })
	for _, v := range hv {
		b = putV(b, v)
		b = putIV(b, a.held[v])
	}
	b = append(b, 7)
	lv := make([]V, 0, len(a.lentOut))
	for v := range a.lentOut {
		if reads(v) {
			lv = append(lv, v)
		}
	}
	sort.Slice(lv, func(i, j int) bool { return lv[i] < lv[j] })
	for _, v := range lv {
		b = putV(b, v)
		for _, f := range a.lentOut[v] {
			b = putFact(b, f)
		}
	}
	a.keyBuf = b
	for i, seed := range bodySeeds {
		k[i] = maphash.Bytes(seed, b)
	}
	return k
}

// evalBody evaluates loop s's body under its current parameters' facts, into lc,
// or replays a recorded evaluation of the same argument.
func (a *intervals) evalBody(s *Stmt, body *Region, lc *exitFacts) {
	*lc = exitFacts{params: body.Params, at: map[*Region][2][]fact{}}
	if PlantBodyMemoOff {
		BodiesMade.Inc()
		a.region(body)
		return
	}
	info := a.bodyInfos()[s]
	if info == nil || a.climbing && len(info.inner) > 0 { // what the loops inside give then is of where they stood too (goeson.go)
		BodiesMade.Inc()
		a.region(body)
		return
	}
	a.evaluated(info, body.Params, lc, func() {
		BodiesMade.Inc()
		a.region(body)
	})
}

// evaluated is one evaluation of info's, a loop's body or a conditional's arms: a record of this analysis replayed, or one carried from the last applied (carried.go), or run.
func (a *intervals) evaluated(info *bodyInfo, params []V, lc *exitFacts, run func()) {
	k := a.bodyKeyOf(info, params)
	if rec, ok := info.memo[k]; ok {
		info.hits++
		a.left = min(a.left, rec.left)
		a.replay(info, rec, lc)
		return
	}
	info.misses++
	held0, lent0 := heldNow(a), copyLent(a.lentOut)
	var text *bodyText
	var ck bodyKey
	var found *carriedBody
	keep := false
	if a.carried != nil && len(info.parts) == 1 { // a conditional's is of its analysis alone: carried, it won nothing and cost a tenth of the memory (arms-2026-12-26)
		text = a.textOf(info, info.parts[0])
		if ck, keep = a.carriedKey(text, params); keep {
			if found = a.carried.is[ck]; found == nil {
				found = a.carried.was[ck]
			}
			if CarriedAsked != nil {
				CarriedAsked(found != nil)
			}
		}
	}
	rec, left := a.recorded(info, info.parts[0], lc, held0, lent0, func() {
		if found != nil {
			a.apply(found, info, text, lc)
		} else {
			run()
		}
	})
	info.memo[k], info.last = rec, rec
	switch {
	case !keep:
	case found != nil:
		a.carried.is[ck] = found
	case left >= a.depthOf(info.parts[0]):
		if c := a.keepBody(info, text, rec, held0, lent0); c != nil {
			a.carried.is[ck] = c
		}
	}
}

// replay writes a record's facts and state as its evaluation wrote them.
func (a *intervals) replay(info *bodyInfo, rec *bodyRecord, lc *exitFacts) {
	for i, v := range info.defs {
		a.fs[v] = a.numbered.at[rec.defs[i]]
	}
	*lc = copyExit(rec.lc)
	for t, r := range rec.trips {
		if r.ok {
			a.trips[t] = r.n
		} else {
			delete(a.trips, t)
		}
	}
	for t, r := range rec.halts {
		if r.ok {
			a.halts[t] = r.h
		} else {
			delete(a.halts, t)
		}
	}
	if rec.heldSet {
		a.held = make(map[V]iv, len(rec.held))
		maps.Copy(a.held, rec.held)
	}
	if rec.lentSet {
		a.lentOut = copyLent(rec.lentOut)
	}
	if info.arms && len(rec.said) > 0 && !PlantSaidAgainInside { // learned past it (pastarms.go)
		defer a.pastIt()()
	}
	a.sayAgain(rec.said)
}

// PlantSaidAgainInside says what a conditional's arms learned as if where it stands and not past it (TestAConditionalReplayedLearnsPastIt).
var PlantSaidAgainInside bool

// heldNow is a copy of what a's cells hold, nothing for none.
func heldNow(a *intervals) map[V]iv {
	if len(a.held) == 0 {
		return nil
	}
	return copyMap(a.held)
}

func copyExit(e exitFacts) exitFacts {
	out := e
	out.cont = append([]fact(nil), e.cont...)
	out.brk = append([]fact(nil), e.brk...)
	out.pre = append([]fact(nil), e.pre...)
	out.params = append([]V(nil), e.params...)
	if e.at != nil {
		out.at = make(map[*Region][2][]fact, len(e.at))
		for r, x := range e.at {
			out.at[r] = [2][]fact{append([]fact(nil), x[0]...), append([]fact(nil), x[1]...)}
		}
	}
	return out
}

func copyMap[K comparable, T any](m map[K]T) map[K]T {
	if m == nil {
		return nil
	}
	out := make(map[K]T, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func sameMap[K comparable, T comparable](x, y map[K]T) bool {
	if len(x) != len(y) {
		return false
	}
	for k, v := range x {
		if w, ok := y[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// copyLent is a copy of what each lent λ leaves in its buffers, sharing nothing.
func copyLent(m map[V][]fact) map[V][]fact {
	if len(m) == 0 {
		return nil
	}
	out := make(map[V][]fact, len(m))
	for k, v := range m {
		out[k] = append([]fact(nil), v...)
	}
	return out
}

func sameLent(a, b map[V][]fact) bool {
	if len(a) != len(b) {
		return false
	}
	for k, x := range a {
		y, ok := b[k]
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if x[i] != y[i] {
				return false
			}
		}
	}
	return true
}
