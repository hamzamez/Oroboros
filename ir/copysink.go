package ir

import "github.com/hamzamez/oroboros/emit"

// A WORD IS READ THROUGH ITS TEXT, AND COPIED ONLY WHERE IT IS KEPT (g4win-2026-12-07's cause 2).
//
// `ascii(b, lo, n)` is ι : (B₇)* ↪ Σ*, one copy (ADR 0095), and on this layer a String is the table of its UTF-8, `str.utf8`
// the identity on its storage (ADR 0117). So ι's read-back law holds on the representation:
//
//	len(utf8(ascii(b, lo, n))) = n        utf8(ascii(b, lo, n))[j] = b[lo + j]
//
// where b is a table, a value that no store changes. A word whose every use reads its bytes (a map's hash, an equality) needs
// no copy for them: each read is the text's. What is left is the copy's one use that keeps it, its address stored into a map's
// cell (containment-research §3 item 2), and a pure value computed where it is used computes the same: the copy sinks to that
// use (partial dead code elimination, Knoop, Rüthing and Steffen 1994). Sunk into a loop it runs once each time it is reached,
// so it is sunk only where no loop lies between the two points but one the use leaves by its `break` (`leaves`), which runs it
// at most once, as before.
//
// The reads are new, b[lo + j], and the IR owes nothing for a read's index (a read's domain is a claim the evaluator decided
// at the program's line, ADR 0204), so each is inside b by derivation: the read u[j] it replaces was proven inside u, so
// 0 ≤ j < n, and ascii's precondition gives 0 ≤ lo and lo + n ≤ len(b). Only the addition lo + j is new arithmetic, and the
// function is rewritten on a copy and kept only where the decision taken again proves everything it proved before
// (SinkWordCopies' caller): for the corpus a net never met, so it has no planted fault of its own.

// SinkWordCopies rewrites f's words read only through their bytes and kept at most once, and reports how many.
func SinkWordCopies(tg *emit.Target, f *Func) int {
	if PlantWordCopiesKept {
		return 0
	}
	n := 0
	tried := map[V]bool{}
	for {
		var r0 *Region
		i0 := -1
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if r0 == nil && s.Op == OCall && s.Name == "ascii" && len(s.Args) == 3 && len(s.Res) == 1 && !tried[s.Res[0]] {
					r0, i0 = r, i
				}
			}
		})
		if r0 == nil {
			break
		}
		tried[r0.Stmts[i0].Res[0]] = true
		if sinkWord(newRelCtx(tg, f), f, r0, i0) {
			n++
		}
	}
	return n
}

// sinkWord rewrites the word r.Stmts[i] = ascii(b, lo, n) where every use of it is a `utf8` read through its bytes or its
// address kept once, and reports whether it did: the reads are the text's, the copy is made where it is kept, and the
// word's own statement, its `utf8` and its lengths are gone.
func sinkWord(c *relCtx, f *Func, r *Region, i int) bool {
	s := r.Stmts[i]
	w, b, lo, n := s.Res[0], s.Args[0], s.Args[1], s.Args[2]
	if len(f.Types[b]) < 5 || f.Types[b][:5] != "array" { // a buffer's contents change: copy now
		return false
	}
	type key struct {
		r *Region
		i int
	}
	ok := true
	pis := map[V]*Region{}    // a π of a byte table: the same table, deleted with it
	uses := func(v V) []loc { // every statement using v; a terminator using it spoils the rewrite
		var out []loc
		f.Walk(func(q *Region) {
			for _, p := range q.Pis {
				if p.Of == v && v == w {
					ok = false // a π of the word itself: a String this rewrite does not follow
				}
			}
			for _, a := range q.Args {
				if a == v {
					ok = false
				}
			}
			if q.T == TBranch && q.Cond == v {
				ok = false
			}
			for k := range q.Stmts {
				for _, a := range q.Stmts[k].Args {
					if a == v {
						out = append(out, loc{q, k})
						break
					}
				}
			}
		})
		return out
	}
	del := map[key]bool{{r, i}: true}
	allTabs := map[V]bool{}
	ins := map[key][]Stmt{}
	ren := map[V]V{}
	var bytes []loc
	var keeps []loc
	for _, u := range uses(w) {
		t := &u.r.Stmts[u.i]
		switch {
		case t.Op == OCall && t.Name == "llvm/str.utf8" && len(t.Args) == 1 && len(t.Res) == 1:
			del[key{u.r, u.i}] = true
			// the byte table and every π of it, closed: one table, its reads each once
			tabs := map[V]bool{t.Res[0]: true}
			if PlantWordReadsRewrittenTwice { // the first build's: one set of tables for the whole word
				for v := range allTabs {
					tabs[v] = true
				}
			}
			for grew := true; grew; {
				grew = false
				f.Walk(func(q *Region) {
					for _, p := range q.Pis {
						if tabs[p.Of] && !tabs[p.V] {
							tabs[p.V], grew = true, true
							pis[p.V] = q
						}
					}
				})
			}
			for v := range tabs {
				allTabs[v] = true
			}
			var xs []loc
			seenAt := map[key]bool{}
			for v := range tabs {
				for _, x := range uses(v) {
					if !seenAt[key{x.r, x.i}] {
						seenAt[key{x.r, x.i}] = true
						xs = append(xs, x)
					}
				}
			}
			for _, x := range xs {
				y := &x.r.Stmts[x.i]
				switch {
				case y.Op == OIndex && len(y.Args) == 2 && tabs[y.Args[0]] && !tabs[y.Args[1]]:
					bytes = append(bytes, x)
				case y.Op == OLen && len(y.Args) == 1 && tabs[y.Args[0]] && len(y.Res) == 1:
					del[key{x.r, x.i}] = true
					ren[y.Res[0]] = n
					if PlantWordLengthTheirs {
						ren[y.Res[0]] = lo
					}
				default:
					ok = false
				}
			}
		case t.Op == OCall && t.Name == "llvm/str.address" && len(t.Args) == 1:
			if c.loopBetween(r, u) {
				ok = false
			}
			keeps = append(keeps, u)
		default:
			ok = false
		}
	}
	if !ok || len(bytes) == 0 {
		return false
	}
	fresh := func(ty string) V {
		v := V(len(f.Types))
		f.Types = append(f.Types, ty)
		return v
	}
	for _, x := range bytes { // b[lo + j]
		y := &x.r.Stmts[x.i]
		j := fresh("int")
		ins[key{x.r, x.i}] = append(ins[key{x.r, x.i}], Stmt{Op: OAdd, Args: []V{lo, y.Args[1]}, Res: []V{j}, FromTerm: true})
		y.Args = []V{b, j}
	}
	for _, u := range keeps { // the copy, where it is kept
		w2 := fresh(f.Types[w])
		ins[key{u.r, u.i}] = append(ins[key{u.r, u.i}], Stmt{Op: OCall, Name: "ascii", Args: []V{b, lo, n}, Res: []V{w2}, FromTerm: s.FromTerm})
		u.r.Stmts[u.i].Args = []V{w2}
	}
	for pv, q := range pis {
		out := q.Pis[:0]
		for _, p := range q.Pis {
			if p.V != pv {
				out = append(out, p)
			}
		}
		q.Pis = out
	}
	f.Walk(func(q *Region) {
		var out []Stmt
		changed := false
		for k := range q.Stmts {
			if x := ins[key{q, k}]; len(x) > 0 {
				out = append(out, x...)
				changed = true
			}
			if del[key{q, k}] {
				changed = true
				continue
			}
			out = append(out, q.Stmts[k])
		}
		if changed {
			q.Stmts = out
		}
	})
	f.rename(ren)
	return true
}

// PlantWordCopiesKept copies every word where it is made, as before: G4's 65,036 words a call the map already holds are
// each copied and freed (TestAWordIsReadThroughItsText).
var PlantWordCopiesKept bool

// PlantWordReadsRewrittenTwice reads the word's byte tables as one set, as the first build did: a read of an earlier table is
// rewritten again under each later one, lo added again at each, and a map of words answers wrongly (cmd/build's TestAWordIsReadThroughItsText).
var PlantWordReadsRewrittenTwice bool

// PlantWordLengthTheirs reads a word's length as its start, a wrong law: the program's answer changes.
var PlantWordLengthTheirs bool
