package ir

import (
	"encoding/binary"
	"hash/maphash"
	"math/big"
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
//	       B's exit record, its inner loops' trips and halting, the zone, held and
//	       lent after)
//
// and 81% of render's evaluations repeated an argument already seen at the same
// loop. So F_B is tabulated (Sharir and Pnueli 1981; Reps, Horwitz and Sagiv 1995):
// keyed on its argument, an evaluation's writes are recorded, and a repeated
// argument replays them.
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
	defs    []fact // the facts of the values the body defines, in defsOf's order
	lc      exitFacts
	trips   map[*Stmt]tripRec // the inner loops'
	halts   map[*Stmt]haltRec
	assumed map[[2]V]iv
	held    map[V]iv
	lentOut map[V]fact
	fnCall  map[V]*Stmt
}

type tripRec struct {
	n  *big.Int
	ok bool
}

type haltRec struct{ h, ok bool }

// bodyInfo is a loop's static data for the memo: its scope, the values its
// body defines, the loops inside it, and its table.
type bodyInfo struct {
	cone   []V // the static cone: B's free values closed upward
	inCone map[V]bool
	own    map[V]bool
	scope  []V
	defs   []V
	inner  []*Stmt
	memo   map[bodyKey]*bodyRecord
	hits   int
	misses int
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

func containsV(vs []V, v V) bool {
	for _, x := range vs {
		if x == v {
			return true
		}
	}
	return false
}

// bodyInfos is computed once per analysis: each loop statement's scope by a
// walk of the function keeping the values visible at each point.
func (a *intervals) bodyInfos() map[*Stmt]*bodyInfo {
	if a.bodies != nil {
		return a.bodies
	}
	a.bodies = map[*Stmt]*bodyInfo{}
	var walk func(r *Region, vis []V)
	walk = func(r *Region, vis []V) {
		vis = append(vis, r.Params...)
		for _, p := range r.Pis {
			vis = append(vis, p.V)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OLoop && len(s.Sub) > 0 {
				info := &bodyInfo{scope: append([]V(nil), vis...), memo: map[bodyKey]*bodyRecord{}}
				info.defs, info.inner = defsOf(s.Sub[0])
				info.cone, info.inCone = a.coneOf(freeOf(s.Sub[0]), info.defs)
				a.bodies[s] = info
			}
			for _, sub := range s.Sub {
				walk(sub, vis[:len(vis):len(vis)])
			}
			vis = append(vis, s.Res...)
		}
		if r.T == TBranch {
			walk(r.Then, vis[:len(vis):len(vis)])
			walk(r.Else, vis[:len(vis):len(vis)])
		}
	}
	walk(a.f.Body, append([]V(nil), a.f.Params...))
	return a.bodies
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
func (a *intervals) coneOf(roots, defs []V) ([]V, map[V]bool) {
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
		if pi, ok := a.piRel[v]; ok {
			work = append(work, pi.Of)
			if pi.Other >= 0 {
				work = append(work, pi.Other)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, in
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

// putFact writes a fact's bytes.
func putFact(h *maphash.Hash, f fact) {
	putIV(h, f.v)
	putIV(h, f.ln)
	putIV(h, f.el)
	var b [1]byte
	if f.hasLn {
		b[0] |= 1
	}
	if f.hasEl {
		b[0] |= 2
	}
	h.Write(b[:])
}

func putIV(h *maphash.Hash, x iv) {
	putEP(h, x.lo)
	putEP(h, x.hi)
	var b [1]byte
	if x.nlo {
		b[0] |= 1
	}
	if x.phi {
		b[0] |= 2
	}
	if x.bot {
		b[0] |= 4
	}
	h.Write(b[:])
}

func putEP(h *maphash.Hash, e ep) {
	var b [24]byte
	binary.LittleEndian.PutUint64(b[0:], uint64(e.h))
	binary.LittleEndian.PutUint64(b[8:], e.m)
	binary.LittleEndian.PutUint64(b[16:], e.l)
	h.Write(b[:])
	h.WriteString(e.x)
	h.WriteByte(0)
}

func putV(h *maphash.Hash, v V) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(v))
	h.Write(b[:])
}

// bodyKeyOf is F_B's argument hashed: the scope's facts, the body's parameters',
// and the analysis state an evaluation reads.
func (a *intervals) bodyKeyOf(info *bodyInfo, params []V) bodyKey {
	var k bodyKey
	// the values the pending conditions read, beyond the static cone: only a
	// LOSSY one is applied again inside the body (arm's Granger step), so only
	// its operands can be read; the others' identity is in the key below
	var roots []V
	for _, p := range a.pending {
		if p.lossy || PlantPendingAllRoots {
			roots = append(roots, p.c)
		}
	}
	pend, _ := a.coneOf(roots, nil)
	reads := func(v V) bool { return info.inCone[v] || info.isOwn(v) || containsV(pend, v) }
	for i, seed := range bodySeeds {
		var h maphash.Hash
		h.SetSeed(seed)
		for _, v := range info.cone {
			putFact(&h, a.fs[v])
		}
		h.WriteByte(1)
		// the pending conditions' own cones: a condition applied again reads them
		for _, v := range pend {
			putV(&h, v)
			putFact(&h, a.fs[v])
		}
		if !PlantBodyKeyNoParams {
			for _, q := range params {
				putFact(&h, a.fs[q])
			}
		}
		h.WriteByte(2)
		// the zone, sorted
		ks := make([][2]V, 0, len(a.assumed))
		for x := range a.assumed {
			ks = append(ks, x)
		}
		sort.Slice(ks, func(i, j int) bool {
			return ks[i][0] < ks[j][0] || (ks[i][0] == ks[j][0] && ks[i][1] < ks[j][1])
		})
		for _, x := range ks {
			if !PlantBodyKeyNoZone && !(reads(x[0]) && reads(x[1])) {
				continue // an entry of two places the body cannot reach
			}
			putV(&h, x[0])
			putV(&h, x[1])
			putIV(&h, a.assumed[x])
		}
		h.WriteByte(3)
		// the pending conditions, outermost first, and the arm's lossy state
		for _, p := range a.pending {
			putV(&h, p.c)
			flags := byte(0)
			if p.holds {
				flags |= 1
			}
			if p.lossy {
				flags |= 2
			}
			h.WriteByte(flags)
			for _, s := range p.support {
				putV(&h, s)
			}
			h.WriteByte(4)
		}
		if a.lossy {
			h.WriteByte(5)
		}
		for _, s := range a.support {
			putV(&h, s)
		}
		h.WriteByte(6)
		// the held cells and the lent buffers, sorted
		hv := make([]V, 0, len(a.held))
		for v := range a.held {
			hv = append(hv, v)
		}
		sort.Slice(hv, func(i, j int) bool { return hv[i] < hv[j] })
		for _, v := range hv {
			if !reads(v) {
				continue
			}
			putV(&h, v)
			putIV(&h, a.held[v])
		}
		h.WriteByte(7)
		lv := make([]V, 0, len(a.lentOut))
		for v := range a.lentOut {
			lv = append(lv, v)
		}
		sort.Slice(lv, func(i, j int) bool { return lv[i] < lv[j] })
		for _, v := range lv {
			if !reads(v) {
				continue
			}
			putV(&h, v)
			putFact(&h, a.lentOut[v])
		}
		k[i] = h.Sum64()
	}
	return k
}

// evalBody evaluates loop s's body under its current parameters' facts, into lc,
// or replays a recorded evaluation of the same argument.
func (a *intervals) evalBody(s *Stmt, body *Region, lc *exitFacts) {
	*lc = exitFacts{params: body.Params, at: map[*Region][2][]fact{}}
	if PlantBodyMemoOff {
		a.region(body)
		return
	}
	info := a.bodyInfos()[s]
	if info == nil {
		a.region(body)
		return
	}
	k := a.bodyKeyOf(info, body.Params)
	if rec, ok := info.memo[k]; ok {
		info.hits++
		a.replay(info, rec, lc)
		return
	}
	info.misses++
	assumed0, held0, lent0, call0 := copyMap(a.assumed), copyMap(a.held), copyMap(a.lentOut), copyMap(a.fnCall)
	a.region(body)
	rec := &bodyRecord{defs: make([]fact, len(info.defs)), lc: copyExit(*lc),
		trips: map[*Stmt]tripRec{}, halts: map[*Stmt]haltRec{}}
	for i, v := range info.defs {
		rec.defs[i] = a.fs[v]
	}
	for _, t := range info.inner {
		n, ok := a.trips[t]
		rec.trips[t] = tripRec{n, ok}
		h, hok := a.halts[t]
		rec.halts[t] = haltRec{h, hok}
	}
	if !sameMap(assumed0, a.assumed) {
		rec.assumed = copyMap(a.assumed)
	}
	if !sameMap(held0, a.held) {
		rec.held = copyMap(a.held)
	}
	if !sameMap(lent0, a.lentOut) {
		rec.lentOut = copyMap(a.lentOut)
	}
	if !sameMap(call0, a.fnCall) {
		rec.fnCall = copyMap(a.fnCall)
	}
	info.memo[k] = rec
}

// replay writes a record's facts and state as its evaluation wrote them.
func (a *intervals) replay(info *bodyInfo, rec *bodyRecord, lc *exitFacts) {
	for i, v := range info.defs {
		a.fs[v] = rec.defs[i]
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
	if rec.assumed != nil {
		a.assumed = copyMap(rec.assumed)
	}
	if rec.held != nil {
		a.held = copyMap(rec.held)
	}
	if rec.lentOut != nil {
		a.lentOut = copyMap(rec.lentOut)
	}
	if rec.fnCall != nil {
		a.fnCall = copyMap(rec.fnCall)
	}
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
