package ir

import (
	"encoding/binary"
	"hash/maphash"
	"sort"
	"strings"
	"unsafe"

	"github.com/hamzamez/oroboros/emit"
)

// WHAT A LOOP'S BODY WAS FOUND TO DO IS CARRIED FROM ONE ANALYSIS TO THE NEXT (carried-2026-12-23).
//
// A program is analysed again after each pass that writes in it, and a pass writes in few loops. Within an analysis a body is a function F_B of what it reads, tabulated (bodymemo.go); and F_B is of
// the body's TEXT, not of the analysis. So two bodies that are one text, up to the names of their values, are one function, α-equivalence being a congruence of the semantics, and a table that has the
// text in its key may be kept from one analysis to the next (demanded abstract interpretation: Stein, Chang and Sridharan 2021, whose cells are ours by content and not by place).
//
// THE KEY is the text and the argument, each value a number, by its first place in a walk that is a function of the text: the body; then, of each value from outside, the operation that made it, its
// π's source, its earlier name, and theirs, which is all the analysis walks upward by; the differences someone asks of two of them; what hosts write in the buffers; and the facts, the zone, the held
// and the lent, as the memo's.
//
// WHAT IS OUTSIDE THE KEY IS NOT READ, OR THE EVALUATION IS NOT KEPT: one that read a guard above the body (guardsOf), or a step through the arms of an `if` outside, is marked (looksOut), as are those it stands in up to the region
// looked at, and is of its own analysis alone. No guard of the corpus read by a step stands outside its body: it names the loop's own variables (edits-2026-12-26).
//
// WHAT A BODY LEARNED of a value from outside, `n < 10` assumed at its head, changes nothing inside that the record does not say, and is learned again where the body now stands (sayAgain), which asks how far out it holds there. Until
// 2026-12-26 an evaluation that learned anything was not kept: the outer loops, half the bodies of a program of 300 lines.
//
// A record holds what the body's evaluation wrote, and what it changed of the held and the lent; it is said in the new names by position, the texts being one. Those not asked for or made
// in an analysis are let go in the next.

// PlantBodiesForgotten evaluates each body again in each analysis, as before (TestACarriedBodyIsTheOneEvaluated).
var PlantBodiesForgotten bool

// PlantCarriedTextUnread leaves the body's text out of the key (TestACarriedBodyIsOfItsText).
var PlantCarriedTextUnread bool

// PlantCarriedUnsaid has a body carried say nothing of what it learned outside it (TestACarriedBodyLearnsAgain).
var PlantCarriedUnsaid bool

// CarriedAsked, when a test sets it, is told whether each body not in the analysis's own table was in the one carried.
var CarriedAsked func(hit bool)

// bodyText is a body's text with what it reads of outside, up to names.
type bodyText struct {
	num   map[V]int32
	vals  []V // by number
	outs  []V // those from outside
	regs  []*Region
	regNo map[*Region]int
	fns   []*Stmt // the λs from outside, each of which ends or does not
	hash  bodyKey
	keep  []any // what the text says by its address
}

// carriedBody is an evaluation, everything in it by its position in the text: a value, a region, an inner loop. So it holds nothing of the analysis that made it, whose records and trees a pointer to its text or its loop
// kept alive, 250 MB of the program of 2,700 lines; `keep` alone, the types and declarations the text says by their address, which must not be another's while the text is looked for.
type carriedBody struct {
	keep  []any
	defs  []factNo
	exit  carriedExit
	trips []tripRec // the inner loops', in order
	halts []haltRec
	held  []heldDelta
	lent  []lentDelta
	said  []saidNo
}

// saidNo is a learned by position.
type saidNo struct {
	diff, had bool
	v, x, y   int32
	was, is   factNo
	old, now  iv
}

// carriedExit is an exitFacts by position.
type carriedExit struct {
	cont, brk, pre          []factNo
	hasCont, hasBrk, hasPre bool
	params                  []int32
	at                      []exitAt // nil where the loop's was
	hasAt                   bool
}
type exitAt struct {
	region      int
	args, param []factNo
}

type heldDelta struct {
	v   int32
	x   iv
	has bool
}
type lentDelta struct {
	v  int32
	fs []fact
}

// carriedBodies are a function's, of its last analysis and of this one.
type carriedBodies struct {
	tg      *emit.Target
	version int64
	repr    string
	facts   factTable
	was, is map[bodyKey]*carriedBody
}

// carriedFor is the table the analysis reads and writes, nil where nothing is kept.
func (f *Func) carriedFor(tg *emit.Target) *carriedBodies {
	if !f.remembers || tg.Version() == 0 || PlantBodiesForgotten {
		return nil
	}
	c := f.bodies
	if c == nil || c.tg != tg || c.version != tg.Version() || c.repr != tg.BigRepr {
		c = &carriedBodies{tg: tg, version: tg.Version(), repr: tg.BigRepr}
		f.bodies = c
	}
	c.was, c.is = c.is, map[bodyKey]*carriedBody{}
	return c
}

// nowhere is a depth no body stands at.
const nowhere = 1 << 30

// looksOut notes that what is being evaluated read region g, which is outside every body deeper than it.
func (a *intervals) looksOut(g *Region) {
	if len(a.evals) == 0 {
		return
	}
	a.left = min(a.left, a.depthOf(g))
}

// depthOf is how many regions r stands in.
func (a *intervals) depthOf(r *Region) int {
	if a.depths == nil {
		a.depths = map[*Region]int{}
		var walk func(r *Region, d int)
		walk = func(r *Region, d int) {
			a.depths[r] = d
			for i := range r.Stmts {
				for _, s := range r.Stmts[i].Sub {
					walk(s, d+1)
				}
			}
			if r.T == TBranch {
				walk(r.Then, d+1)
				walk(r.Else, d+1)
			}
		}
		walk(a.f.Body, 0)
	}
	return a.depths[r]
}

// intoArms notes that a step was read through the arms of d, an `if`, whose text a body it is outside of does not name.
func (a *intervals) intoArms(d *Stmt) {
	if len(a.evals) > 0 && len(d.Res) > 0 {
		if p, ok := a.made[d.Res[0]]; ok {
			a.looksOut(p.r)
		}
	}
}

type textWriter struct {
	a    *intervals
	t    *bodyText
	info *bodyInfo
	b    []byte
	work []V
}

// addr says x by its address, which stays its own while the text is kept.
func (w *textWriter) addr(x any, p unsafe.Pointer) {
	w.t.keep = append(w.t.keep, x)
	w.b = binary.LittleEndian.AppendUint64(w.b, uint64(uintptr(p)))
}
func (w *textWriter) n(x int64) { w.b = binary.AppendVarint(w.b, x) }
func (w *textWriter) s(x string) {
	w.n(int64(len(x)))
	w.b = append(w.b, x...)
}
func (w *textWriter) bits(bs ...bool) {
	x := int64(0)
	for i, b := range bs {
		if b {
			x |= 1 << i
		}
	}
	w.n(x)
}
func (w *textWriter) v(v V) {
	if v < 0 || int(v) >= len(w.a.f.Types) {
		w.n(-1)
		return
	}
	n, ok := w.t.num[v]
	if !ok {
		n = int32(len(w.t.vals))
		w.t.num[v], w.t.vals = n, append(w.t.vals, v)
		if !w.info.isOwn(v) {
			w.t.outs = append(w.t.outs, v)
		}
		w.work = append(w.work, v)
	}
	w.n(int64(n))
}
func (w *textWriter) vs(vs []V) {
	w.n(int64(len(vs)))
	for _, v := range vs {
		w.v(v)
	}
}

func (w *textWriter) region(r *Region) {
	if r == nil {
		w.n(-2)
		return
	}
	w.t.regNo[r] = len(w.t.regs)
	w.t.regs = append(w.t.regs, r)
	w.n(int64(r.T))
	w.vs(r.Params)
	w.n(int64(len(r.Pis)))
	for _, p := range r.Pis {
		w.v(p.V)
		w.v(p.Of)
		w.v(p.Other)
		w.s(p.Rel)
		w.bits(p.Len)
	}
	w.n(int64(len(r.Stmts)))
	for i := range r.Stmts {
		w.stmt(&r.Stmts[i])
	}
	w.vs(r.Args)
	if r.T == TBranch {
		w.v(r.Cond)
		w.region(r.Then)
		w.region(r.Else)
	}
}

func (w *textWriter) stmt(s *Stmt) {
	w.n(int64(s.Op))
	w.n(int64(s.Mode.wraps()))
	w.s(s.Name)
	w.s(s.Type)
	w.s(s.Via)
	w.bits(s.Scoped, s.Realized, s.FromTerm, s.Lemma, s.Digit, s.Lit != nil, s.Claim != nil)
	w.n(s.RawW)
	if s.Lit != nil {
		w.addr(s.Lit, unsafe.Pointer(s.Lit))
	}
	if c := s.Claim; c != nil {
		w.addr(c.P, unsafe.Pointer(c.P))
		w.bits(c.Assumed, c.Asked, c.Unsought, c.Theorem)
	}
	if s.Op == OLoop && !w.a.halting {
		w.bits(s.Halts, s.HaltsAsked)
	}
	w.vs(s.Args)
	w.vs(s.Res)
	w.vs(s.Store)
	w.n(int64(len(s.Sub)))
	for _, r := range s.Sub {
		w.region(r)
	}
}

// textOf is the text of loop s's body, found once an analysis.
func (a *intervals) textOf(info *bodyInfo, body *Region) *bodyText {
	var roots string
	for _, p := range a.pending { // the arms' conditions applied again inside (arm)
		if p.lossy {
			roots += string(putV(nil, p.c))
		}
	}
	if t := info.texts[roots]; t != nil {
		return t
	}
	t := &bodyText{num: map[V]int32{}, regNo: map[*Region]int{}}
	w := &textWriter{a: a, t: t, info: info}
	w.bits(a.halting)
	w.region(body)
	for _, p := range a.pending {
		if p.lossy {
			w.v(p.c)
			w.bits(p.holds)
		}
	}
	for len(w.work) > 0 {
		v := w.work[0]
		w.work = w.work[1:]
		w.s(a.f.Types[v])
		if d := a.def[v]; d != nil && !info.isOwn(v) {
			if len(d.Sub) > 0 && !(d.Op == OIf && a.f.Types[v] == "bool") && d.Op != OFn { // walked up into is a condition's `if` alone; and a step's, which says so (intoArms)
				w.n(int64(d.Op))
				w.vs(d.Args)
			} else {
				w.stmt(d)
			}
			if d.Op == OFn {
				t.fns = append(t.fns, d)
			}
		}
		if p, ok := a.piRel[v]; ok {
			w.v(p.Of)
			w.v(p.Other)
			w.s(p.Rel)
			w.bits(p.Len)
		}
		if of, ok := a.piOf[v]; ok {
			w.v(of)
		}
		if e, ok := a.earlier[v]; ok {
			w.v(e)
		}
		w.n(-3)
	}
	for i, v := range t.vals {
		if strings.HasPrefix(a.f.Types[v], "buffer") {
			if x, ok := a.hostWritesTo(v); ok {
				w.n(int64(i))
				w.b = putIV(w.b, x)
			}
		}
	}
	w.n(-4)
	var ps []int64
	for _, v := range t.vals {
		for _, u := range a.subsOf(v) {
			if n, ok := t.num[u]; ok {
				ps = append(ps, int64(t.num[v])<<32|int64(n))
			}
		}
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i] < ps[j] })
	for _, p := range ps {
		w.n(p)
	}
	for i, seed := range bodySeeds {
		t.hash[i] = maphash.Bytes(seed, w.b)
	}
	if info.texts == nil {
		info.texts = map[string]*bodyText{}
	}
	info.texts[roots] = t
	return t
}

// subsOf are the values whose difference with v some operation reads.
func (a *intervals) subsOf(v V) []V {
	if a.subWith == nil {
		a.subWith = map[V][]V{}
		for p := range a.subPairs {
			a.subWith[p[0]] = append(a.subWith[p[0]], p[1])
		}
	}
	return a.subWith[v]
}

// carriedKey is the body's text and the argument, in the text's numbers; false where the argument has what the text does not name.
func (a *intervals) carriedKey(t *bodyText, params []V) (bodyKey, bool) {
	b := a.keyBuf[:0]
	if !PlantCarriedTextUnread {
		b = binary.LittleEndian.AppendUint64(b, t.hash[0])
		b = binary.LittleEndian.AppendUint64(b, t.hash[1])
	}
	for _, v := range t.outs {
		b = a.putNo(b, v)
	}
	b = append(b, 1)
	for _, q := range params {
		b = a.putNo(b, q)
	}
	for _, d := range t.fns {
		if a.regionEnds(d.Sub[0]) {
			b = append(b, 8)
		}
		b = append(b, 9)
	}
	b = append(b, 2)
	type ent struct {
		x, y int32
		d    iv
	}
	var es []ent
	for v, x := range t.num {
		if v < 0 || int(v) >= len(a.others) {
			continue
		}
		for _, w := range a.others[v] {
			if y, ok := t.num[w]; ok {
				es = append(es, ent{x, y, a.assumed[[2]V{v, w}]})
			}
		}
	}
	sort.Slice(es, func(i, j int) bool { return es[i].x < es[j].x || es[i].x == es[j].x && es[i].y < es[j].y })
	for _, e := range es {
		b = putIV(putV(putV(b, V(e.x)), V(e.y)), e.d)
	}
	b = append(b, 3)
	for _, p := range a.pending {
		if !p.lossy {
			continue
		}
		for _, v := range p.support {
			n, ok := t.num[v]
			if !ok {
				return bodyKey{}, false
			}
			b = putV(b, V(n))
		}
		b = append(b, 4)
	}
	b = append(b, 6)
	es = es[:0]
	for v, x := range a.held {
		if n, ok := t.num[v]; ok {
			es = append(es, ent{x: n, d: x})
		}
	}
	sort.Slice(es, func(i, j int) bool { return es[i].x < es[j].x })
	for _, e := range es {
		b = putIV(putV(b, V(e.x)), e.d)
	}
	b = append(b, 7)
	var lv []V
	for v := range a.lentOut {
		if _, ok := t.num[v]; ok {
			lv = append(lv, v)
		}
	}
	sort.Slice(lv, func(i, j int) bool { return t.num[lv[i]] < t.num[lv[j]] })
	for _, v := range lv {
		b = putV(b, V(t.num[v]))
		for _, f := range a.lentOut[v] {
			b = putFact(b, f)
		}
	}
	a.keyBuf = b
	var k bodyKey
	for i, seed := range bodySeeds {
		k[i] = maphash.Bytes(seed, b)
	}
	return k, true
}

// keepBody is the evaluation just made, for the next analysis; nil where it changed what the text does not name.
func (a *intervals) keepBody(info *bodyInfo, t *bodyText, rec *bodyRecord, held0 map[V]iv, lent0 map[V][]fact) *carriedBody {
	c := &carriedBody{keep: t.keep, defs: rec.defs, trips: make([]tripRec, len(info.inner)), halts: make([]haltRec, len(info.inner))}
	for i, s := range info.inner {
		c.trips[i], c.halts[i] = rec.trips[s], rec.halts[s]
	}
	named := true
	no := func(v V) int32 {
		if v < 0 {
			return int32(v)
		}
		n, ok := t.num[v]
		named = named && ok
		return n
	}
	facts := func(fs []fact) []factNo {
		if fs == nil {
			return nil
		}
		out := make([]factNo, len(fs))
		for i, f := range fs {
			out[i] = a.numbered.number(f)
		}
		return out
	}
	lc := rec.lc
	c.exit = carriedExit{cont: facts(lc.cont), brk: facts(lc.brk), pre: facts(lc.pre), hasCont: lc.hasCont, hasBrk: lc.hasBrk, hasPre: lc.hasPre, hasAt: lc.at != nil}
	for _, p := range lc.params {
		c.exit.params = append(c.exit.params, no(p))
	}
	for r, x := range lc.at {
		n, ok := t.regNo[r]
		named = named && ok
		c.exit.at = append(c.exit.at, exitAt{n, facts(x[0]), facts(x[1])})
	}
	if rec.heldSet {
		for v, x := range a.held {
			if old, ok := held0[v]; !ok || old != x {
				c.held = append(c.held, heldDelta{no(v), x, true})
			}
		}
		for v := range held0 {
			if _, ok := a.held[v]; !ok {
				c.held = append(c.held, heldDelta{v: no(v)})
			}
		}
	}
	if rec.lentSet {
		for v, fs := range a.lentOut {
			if !sameLent(map[V][]fact{v: lent0[v]}, map[V][]fact{v: fs}) {
				c.lent = append(c.lent, lentDelta{no(v), append([]fact(nil), fs...)})
			}
		}
		for v := range lent0 {
			if _, ok := a.lentOut[v]; !ok {
				return nil
			}
		}
	}
	for _, l := range rec.said {
		if l.diff {
			c.said = append(c.said, saidNo{diff: true, had: l.had, x: no(l.k[0]), y: no(l.k[1]), old: l.old, now: l.x})
		} else {
			c.said = append(c.said, saidNo{v: no(l.v), was: a.numbered.number(l.was), is: a.numbered.number(l.is)})
		}
	}
	if !named {
		return nil
	}
	return c
}

// apply writes c as its evaluation wrote, in the names of t.
func (a *intervals) apply(c *carriedBody, info *bodyInfo, t *bodyText, lc *exitFacts) {
	at := func(n int32) V {
		if n < 0 {
			return V(n)
		}
		return t.vals[n]
	}
	facts := func(ns []factNo) []fact {
		if ns == nil {
			return nil
		}
		out := make([]fact, len(ns))
		for i, n := range ns {
			out[i] = a.numbered.at[n]
		}
		return out
	}
	for i, v := range info.defs {
		a.fs[v] = a.numbered.at[c.defs[i]]
	}
	e := &c.exit
	*lc = exitFacts{cont: facts(e.cont), brk: facts(e.brk), pre: facts(e.pre), hasCont: e.hasCont, hasBrk: e.hasBrk, hasPre: e.hasPre}
	for _, p := range e.params {
		lc.params = append(lc.params, at(p))
	}
	if e.hasAt {
		lc.at = make(map[*Region][2][]fact, len(e.at))
		for _, x := range e.at {
			lc.at[t.regs[x.region]] = [2][]fact{facts(x.args), facts(x.param)}
		}
	}
	for i, n := range info.inner {
		if r := c.trips[i]; r.ok {
			a.trips[n] = r.n
		} else {
			delete(a.trips, n)
		}
		if r := c.halts[i]; r.ok {
			a.halts[n] = r.h
		} else {
			delete(a.halts, n)
		}
	}
	for _, d := range c.held {
		if d.has {
			a.held[at(d.v)] = d.x
		} else {
			delete(a.held, at(d.v))
		}
	}
	for _, d := range c.lent {
		if a.lentOut == nil {
			a.lentOut = map[V][]fact{}
		}
		a.lentOut[at(d.v)] = append([]fact(nil), d.fs...)
	}
	if PlantCarriedUnsaid {
		return
	}
	ls := make([]learned, len(c.said))
	for i, l := range c.said {
		if l.diff {
			ls[i] = learned{diff: true, had: l.had, k: [2]V{at(l.x), at(l.y)}, old: l.old, x: l.now}
		} else {
			ls[i] = learned{v: at(l.v), was: a.numbered.at[l.was], is: a.numbered.at[l.is]}
		}
	}
	a.sayAgain(ls)
}
