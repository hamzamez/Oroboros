package ir

import (
	"maps"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A WHOLE COPY OF A TABLE THAT CHANGES NO MORE IS THAT TABLE (library-byhand-2026-12-27 §3).
//
// A table is a function on [0, len(b)), and `array { b[i] : i ∈ 0..len(b)-1 }` is b, by extensionality. Where neither is stored into again, one name serves for both, and who owns the storage, who gives it back and where
// a second one is needed after all is what the passes behind this one decide of any value with two uses (contract.go, release.go). A text made of a table is written so on the LLVM layer (`lang.text_v`), a String being the
// table of its UTF-8 (ADR 0117): each step of a library that goes from a text to a text made its table, copied it, and gave the first back. Of `texts.lower(texts.trimmed(s))` that was four regions where two are written.
//
// How wide the entries are is chosen after this, once for a table, by all that reads it (ADR 0083), so what a host's functions ask of the two has to be one width. b is a table of this function's own, made by a rule or a buffer closed, so that what is handed on is its to give; a table given to it is another's.

// OF A BUFFER it is the buffer closed there (`ascii(t, 0, len(t))`, the end of a numeral's writing). One that is stored into again is copied by the rule of copying, as any closed one is.

// PlantCopyOfAnyLength takes a part from the beginning for the whole, and PlantWholeCopiesMade makes every copy, as before (TestAWholeCopyIsTheTable).
var PlantCopyOfAnyLength, PlantWholeCopiesMade bool

// PlantBufferGoesOn makes a buffer the table where it is named again (TestAWholeCopyIsTheTable).
var PlantBufferGoesOn bool

// WholeCopies makes each such copy its table, and reports how many.
func WholeCopies(tg *emit.Target, f *Func) int {
	if PlantWholeCopiesMade {
		return 0
	}
	def := map[V]*Stmt{}
	of := map[V]V{} // a name a guard gives, to what it names
	f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			of[p.V] = p.Of
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
		}
	})
	root := func(v V) V {
		for {
			w, ok := of[v]
			if !ok {
				return v
			}
			v = w
		}
	}
	asked := map[V]map[int]bool{} // the widths a host's functions ask of a table
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall {
				continue
			}
			p := tg.Prims.At(s.Name)
			for j, a := range s.Args {
				if j < len(p.Args) && strings.HasPrefix(p.Args[j], "array ") {
					if b := root(a); asked[b] == nil {
						asked[b] = map[int]bool{}
					}
					asked[root(a)][ElemBytes(tg, p.Args[j])] = true
				}
			}
		}
	})
	oneWidth := func(c, b V) bool {
		all := map[int]bool{}
		for _, v := range []V{c, b} {
			if t := strings.Fields(f.Types[v]); len(t) != 2 && len(t) != 4 || t[1] != "int" || v == c && t[0] != "array" {
				return false
			} else if len(t) == 4 {
				all[ElemBytes(tg, f.Types[v])] = true
			}
			maps.Copy(all, asked[v])
		}
		return len(all) <= 1
	}
	closed := 0
	var gone []V
	var walk func(r *Region, after func(func(V) bool) bool)
	walk = func(r *Region, after func(func(V) bool) bool) {
		if r == nil {
			return
		}
		keep := make([]Stmt, 0, len(r.Stmts)) // def points into the old ones
		for i, s := range r.Stmts {
			behind := func(is func(V) bool) bool { return namedFrom(r, i+1, is) || after(is) }
			if b, ok := wholeOf(&s, def, root); ok && oneWidth(s.Res[0], b) {
				c, d := s.Res[0], def[b]
				switch {
				case strings.HasPrefix(f.Types[b], "buffer "):
					if behind(func(v V) bool { return root(v) == b }) && !PlantBufferGoesOn {
						break
					}
					keep = append(keep, Stmt{Op: OFreeze, Args: []V{b}, Res: []V{c}, Line: s.Line, Src: s.Src})
					closed++
					continue
				case d != nil && (d.Op == OTabulate || d.Op == OFreeze):
					of[c] = b
					if len(strings.Fields(f.Types[b])) == 2 {
						f.Types[b] = f.Types[c] // its entries are the copy's, so they lie in the set that was said of those
					}
					for w := range asked[c] {
						if asked[b] == nil {
							asked[b] = map[int]bool{}
						}
						asked[b][w] = true
					}
					gone = append(gone, c)
					continue
				}
			}
			for _, q := range s.Sub {
				walk(q, behind)
			}
			keep = append(keep, s)
		}
		walk(r.Then, after)
		walk(r.Else, after)
		r.Stmts = keep
	}
	walk(f.Body, func(func(V) bool) bool { return false })
	for _, c := range gone {
		renameIn(f.Body, c, root(c))
	}
	return len(gone) + closed
}

// namedFrom is whether r from its i-th statement on, or its end, names what is asked for. A BUFFER BECOMES THE TABLE WHERE NOTHING NAMES IT AGAIN, there or behind any block it stands in:
// one that goes on, to a store, out of its loop, into the next round or back to who lent it, may be stored into, and the table is what it was. The rule of copying (contract.go) makes a
// second one of a text; of a table read as one it does not, and the program was refused by W7 (render-2026-12-28). PlantBufferGoesOn.
func namedFrom(r *Region, i int, is func(V) bool) bool {
	if r == nil {
		return false
	}
	if slices.ContainsFunc(r.Args, is) || r.T == TBranch && is(r.Cond) || namedFrom(r.Then, 0, is) || namedFrom(r.Else, 0, is) {
		return true
	}
	for ; i < len(r.Stmts); i++ {
		s := &r.Stmts[i]
		if slices.ContainsFunc(s.Args, is) || slices.ContainsFunc(s.Store, is) || slices.ContainsFunc(s.Sub, func(q *Region) bool { return namedFrom(q, 0, is) }) {
			return true
		}
	}
	return false
}

// wholeOf is the table that s copies whole.
func wholeOf(s *Stmt, def map[V]*Stmt, root func(V) V) (V, bool) {
	if s.Op != OTabulate || len(s.Args) != 1 || len(s.Res) != 1 || len(s.Sub) != 1 {
		return 0, false
	}
	k := s.Sub[0]
	if len(k.Params) != 1 || k.T != TYield || len(k.Args) != 1 {
		return 0, false
	}
	at := def[root(k.Args[0])]
	if at == nil || at.Op != OIndex || len(at.Args) != 2 {
		return 0, false
	}
	zero := func(v V) bool {
		d := def[root(v)]
		return d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KInt && d.Lit.Int == 0
	}
	if j := root(at.Args[1]); j != k.Params[0] { // b[0 + k], as a part from its beginning is read
		if d := def[j]; d == nil || d.Op != OAdd || len(d.Args) != 2 || !(zero(d.Args[0]) && root(d.Args[1]) == k.Params[0] || zero(d.Args[1]) && root(d.Args[0]) == k.Params[0]) {
			return 0, false
		}
	}
	for i := range k.Stmts {
		if t := &k.Stmts[i]; t != at && t.Op != OAdd && t.Op != ORequire && t.Op != OAssume && t.Op != OLen && t.Op != OConst && t.Op != OLt && t.Op != OLe {
			return 0, false
		}
	}
	b, n := root(at.Args[0]), root(s.Args[0])
	d, made := def[n], def[b]
	switch {
	case d != nil && d.Op == OLen && root(d.Args[0]) == b, PlantCopyOfAnyLength:
	case made != nil && made.Op == OTabulate && len(made.Args) == 1 && root(made.Args[0]) == n: // as long as it was made
	case lengthOf(b, def, root, 0) == n:
	default:
		return 0, false
	}
	return b, true
}

// lengthOf is the number b was made with, a buffer's kept by each store and by each loop that hands it round, -1 where it is not found.
func lengthOf(b V, def map[V]*Stmt, root func(V) V, deep int) V {
	d := def[b]
	if d == nil || deep > 20 {
		return -1
	}
	switch d.Op {
	case ONew, OTabulate:
		if len(d.Args) > 0 {
			return root(d.Args[0])
		}
	case OFreeze, OSet:
		return lengthOf(root(d.Args[0]), def, root, deep+1)
	case OLoop: // its state at that place, where every round and every end hands on that state or it stored into
		for i, v := range d.Res {
			if v == b {
				return loopLength(d, i, def, root, deep)
			}
		}
	}
	return -1
}

// loopLength is the length of the i-th result of a loop, which is a state of it that is stored into and never exchanged.
func loopLength(l *Stmt, i int, def map[V]*Stmt, root func(V) V, deep int) V {
	params := l.Sub[0].Params
	var state func(v V) int // the place of the state v is, or was stored into from
	state = func(v V) int {
		for v = root(v); ; v = root(def[v].Args[0]) {
			for k, p := range params {
				if p == v {
					return k
				}
			}
			if d := def[v]; d == nil || d.Op != OSet {
				return -1
			}
		}
	}
	at := -1
	ok := true
	var ends func(r *Region)
	ends = func(r *Region) {
		switch r.T {
		case TBranch:
			ends(r.Then)
			ends(r.Else)
		case TBreak:
			k := state(r.Args[i])
			ok = ok && k >= 0 && (at < 0 || at == k)
			at = k
		}
	}
	if ends(l.Sub[0]); !ok || at < 0 {
		return -1
	}
	var rounds func(r *Region)
	rounds = func(r *Region) {
		switch r.T {
		case TBranch:
			rounds(r.Then)
			rounds(r.Else)
		case TContinue:
			ok = ok && state(r.Args[at]) == at
		}
	}
	if rounds(l.Sub[0]); !ok {
		return -1
	}
	return lengthOf(root(l.Args[at]), def, root, deep+1)
}
