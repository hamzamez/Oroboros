package ir

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A TABLE PUT IN ANOTHER IS THE VALUE IT WAS (wrong-answers.md, the book's finding 383). `all[0] := line` makes all(0) what line is then, and `line[0] := 7` after it is a store into line, not into all. A buffer's versions share one
// storage (ADR 0205, P3), so where all's entry is line's storage the store shows through it: all[0][0] was 7 on every target, and a line filled again each round of a loop, and put in a table each round, was in every place the
// last one. P3 refuses a version read after it is written over where a name reads it, and W7 where a value does; an entry is neither, and nobody asked.
//
// So this follows, on every path, which buffer's version each table holds: put there by a store, an insert, a literal or a rule's yield, and handed on by a read of it, a join and a loop. A holder whose version is written over is
// stale, and a use of a stale one is refused as P3's is, by the same repair: alloc(line) is put, a table of its own. A store nobody reads through is none's concern, as W7 has it.
//
// The names are the IR's and finite, and each step only adds to what is held or stale, so a loop's fixed point is reached.

// PlantHeldWrittenOver asks nothing of what a table holds (TestATablePutInATableStaysWhatItWas).
var PlantHeldWrittenOver bool

type vset map[V]bool

// heldBy is a path's state: what each value holds, and of what a store wrote over, the store.
type heldBy struct {
	holds map[V]vset
	stale map[V]*Stmt
}

func (s heldBy) clone() heldBy {
	t := heldBy{map[V]vset{}, map[V]*Stmt{}}
	t.join(s)
	return t
}

// join adds t's to s, and says whether it added anything.
func (s heldBy) join(t heldBy) bool {
	more := false
	for w, xs := range t.holds {
		for x := range xs {
			more = s.hold(w, x) || more
		}
	}
	for w, by := range t.stale {
		if s.stale[w] == nil {
			s.stale[w], more = by, true
		}
	}
	return more
}

func (s heldBy) hold(w, x V) bool {
	if s.holds[w][x] {
		return false
	}
	if s.holds[w] == nil {
		s.holds[w] = vset{}
	}
	s.holds[w][x] = true
	return true
}

// forget takes out what an earlier round had by names being defined again.
func (s heldBy) forget(vs []V) {
	for _, v := range vs {
		delete(s.holds, v)
		delete(s.stale, v)
		for _, xs := range s.holds {
			delete(xs, v)
		}
	}
}

type holders struct {
	tg    *emit.Target
	f     *Func
	name  map[V]V    // a π, a freezing and an ascription are what they are of
	root  func(V) V  // a value's storage (bufRoots)
	fluid map[V]bool // the storages written in place somewhere
	err   error
	loops []*heldBy // of each loop around, what its `again`s bring to its head
	exits []*heldBy // and what its breaks take out
}

// CheckHeld refuses a table read after a version it holds was written over.
func CheckHeld(tg *emit.Target, f *Func) error {
	if PlantHeldWrittenOver || !f.putsTables() {
		return nil
	}
	h := &holders{tg: tg, f: f, name: map[V]V{}, root: bufRoots(f), fluid: map[V]bool{}}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			h.name[pi.V] = pi.Of
		}
		for i := range r.Stmts {
			if s := &r.Stmts[i]; (s.Op == OThe || s.Op == OFreeze) && len(s.Args) == 1 && len(s.Res) == 1 {
				h.name[s.Res[0]] = s.Args[0]
			}
			if b, ok := h.written(&r.Stmts[i]); ok {
				h.fluid[h.root(b)] = true
			} else if s := &r.Stmts[i]; h.grown(s) {
				h.fluid[h.root(s.Args[0])] = true
			}
		}
	})
	h.region(f.Body, heldBy{map[V]vset{}, map[V]*Stmt{}}, func(st heldBy, ys []V) {
		for _, y := range ys {
			h.used(st, y, nil)
		}
	})
	return h.err
}

// putsTables is whether f puts a table in a table: what everything here is of.
func (f *Func) putsTables() bool {
	some := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				some = some || int(v) < len(f.Types) && f.nests(v)
			}
		}
		for _, v := range r.Params {
			some = some || f.nests(v)
		}
	})
	return some
}

// nests is whether v is a table or a map whose entries are tables.
func (f *Func) nests(v V) bool {
	ty := f.Types[v]
	return strings.Count(ty, "array")+strings.Count(ty, "buffer")+strings.Count(ty, "map") > 1
}

func (h *holders) of(v V) V {
	for n, ok := h.name[v]; ok; n, ok = h.name[v] {
		v = n
	}
	return v
}

func (h *holders) isTable(v V) bool {
	return strings.HasPrefix(h.f.Types[v], "array") || strings.HasPrefix(h.f.Types[v], "buffer") || strings.HasPrefix(h.f.Types[v], "map")
}

// used is v read where st holds.
func (h *holders) used(st heldBy, v V, s *Stmt) {
	if by := st.stale[h.of(v)]; by != nil && h.err == nil {
		h.err = fmt.Errorf("%s: a table was put in another before this store into it, and the other is read after: what it holds would change with the store. Put a copy in it, `alloc(…)` of the table (ADR 0205, P3)", h.f.at(by))
	}
}

// written is what s writes in place.
func (h *holders) written(s *Stmt) (V, bool) {
	switch s.Op {
	case OSet, OInsert:
		return s.Args[0], true
	case OCall:
		if p := h.tg.Prims.At(s.Name); p.Kind == "stmt" && len(s.Args) > p.Value && (p.Result != core.UnitType || PlantUnitCallConsumes) {
			return s.Args[p.Value], true
		}
	}
	return 0, false
}

// grown is whether s answers its first argument with more room.
func (h *holders) grown(s *Stmt) bool {
	return s.Op == OCall && grows(storageOp(h.tg, s.Name)) && len(s.Args) > 0 && len(s.Res) == 1
}

// put is x put in w. ONLY A STORAGE THAT IS WRITTEN CAN BE WRITTEN OVER, so what holds any other is not followed: a program of tables of tables that are never changed carried each of them through every arm, a twelfth of the
// compile of the largest program there is.
func (h *holders) put(st heldBy, w, x V) {
	w, x = h.of(w), h.of(x)
	if !h.isTable(x) || w == x {
		return
	}
	if x < 0 || h.fluid[h.root(x)] {
		st.hold(w, x)
	}
	for y := range st.holds[x] {
		st.hold(w, y)
	}
	if by := st.stale[x]; by != nil && st.stale[w] == nil {
		st.stale[w] = by
	}
}

// is hands the storages as on as the names to, at once.
func (h *holders) is(st heldBy, to, as []V) {
	now := st.clone()
	st.forget(to)
	for i, t := range to {
		if i >= len(as) {
			break
		}
		a := h.of(as[i])
		if !h.isTable(a) {
			continue
		}
		for w, xs := range now.holds {
			if !xs[a] {
				continue
			}
			for j, u := range to { // a holder by the name it has now
				if j < len(as) && h.of(as[j]) == w {
					st.hold(u, t)
				}
			}
			if !contains(to, w) {
				st.hold(w, t)
			}
		}
		for x := range now.holds[a] {
			if !contains(to, x) {
				st.hold(t, x)
			}
		}
		if by := now.stale[a]; by != nil {
			st.stale[t] = by
		}
	}
}

func contains(vs []V, v V) bool {
	for _, w := range vs {
		if w == v {
			return true
		}
	}
	return false
}

// writes is b written in place by s, whose result is it after.
func (h *holders) writes(st heldBy, b V, s *Stmt) {
	b = h.of(b)
	for w, xs := range st.holds {
		if xs[b] && st.stale[w] == nil {
			st.stale[w] = s
		}
	}
}

func (h *holders) region(r *Region, st heldBy, yield func(heldBy, []V)) {
	for i := range r.Stmts {
		s := &r.Stmts[i]
		if s.Op != OLoop && s.Op != OIf {
			st.forget(s.Res)
		}
		switch s.Op {
		case OThe, OFreeze, OLen, ORequire, OAssume:
		case OSet, OInsert:
			h.writes(st, s.Args[0], s)
			h.is(st, s.Res[:1], s.Args[:1])
			for _, x := range s.Args[1:] {
				h.put(st, s.Res[0], x)
			}
		case OArray, OMap:
			for _, x := range s.Args {
				h.put(st, s.Res[0], x)
			}
		case OTabulate:
			h.region(s.Sub[0], st.clone(), func(at heldBy, ys []V) {
				st.join(at)
				for _, y := range ys {
					h.put(st, s.Res[0], y)
				}
			})
		case OIf:
			out := heldBy{map[V]vset{}, map[V]*Stmt{}}
			for _, arm := range s.Sub {
				h.region(arm, st.clone(), func(at heldBy, ys []V) {
					h.is(at, s.Res, ys)
					out.join(at)
				})
			}
			st = out
		case OLoop:
			st = h.loop(s, st)
		default:
			for _, a := range s.Args {
				h.used(st, a, s)
			}
			if b, ok := h.written(s); ok {
				h.writes(st, b, s)
				if len(s.Res) == 1 {
					h.is(st, s.Res, []V{b})
				}
				continue
			}
			if h.grown(s) {
				h.is(st, s.Res, s.Args[:1])
				continue
			}
			// what is answered of a holder may be of what it holds
			for _, a := range s.Args {
				for _, v := range s.Res {
					if a = h.of(a); h.isTable(v) && len(st.holds[a]) > 0 {
						for x := range st.holds[a] {
							st.hold(v, x)
						}
					}
				}
			}
		}
	}
	switch r.T {
	case TBranch:
		h.region(r.Then, st.clone(), yield)
		h.region(r.Else, st, yield)
	case TYield:
		yield(st, r.Args)
	case TBreak:
		h.exits[len(h.exits)-1].join(h.handed(st, r.Args))
	case TContinue:
		h.loops[len(h.loops)-1].join(h.handed(st, r.Args))
	}
}

// handed is st with what a terminator hands over under names of its own, the places -2, -3, …: its loop gives them their names.
func (h *holders) handed(st heldBy, as []V) heldBy {
	at := st.clone()
	h.is(at, places(len(as)), as)
	return at
}

func places(n int) []V {
	vs := make([]V, n)
	for i := range vs {
		vs[i] = V(-2 - i)
	}
	return vs
}

// named gives the places a terminator handed over the names to.
func (s heldBy) named(to []V) heldBy {
	at := func(v V) V {
		if i := int(-2 - v); v <= -2 && i < len(to) {
			return to[i]
		}
		return v
	}
	t := heldBy{map[V]vset{}, map[V]*Stmt{}}
	for w, xs := range s.holds {
		for x := range xs {
			t.hold(at(w), at(x))
		}
	}
	for w, by := range s.stale {
		t.stale[at(w)] = by
	}
	return t
}

func (h *holders) loop(s *Stmt, st heldBy) heldBy {
	body := s.Sub[0]
	head := h.handed(st, s.Args).named(body.Params)
	out := heldBy{map[V]vset{}, map[V]*Stmt{}}
	for {
		again, exit := heldBy{map[V]vset{}, map[V]*Stmt{}}, heldBy{map[V]vset{}, map[V]*Stmt{}}
		h.loops, h.exits = append(h.loops, &again), append(h.exits, &exit)
		h.region(body, head.clone(), func(heldBy, []V) {})
		h.loops, h.exits = h.loops[:len(h.loops)-1], h.exits[:len(h.exits)-1]
		out.join(exit.named(s.Res))
		again.forget(body.Params)
		if !head.join(again.named(body.Params)) {
			return out
		}
	}
}
