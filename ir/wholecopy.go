package ir

import (
	"maps"
	"strings"

	"github.com/hamzamez/oroboros/emit"
)

// A WHOLE COPY OF A TABLE THAT CHANGES NO MORE IS THAT TABLE (library-byhand-2026-12-27 §3).
//
// A table is a function on [0, len(b)), and `array { b[i] : i ∈ 0..len(b)-1 }` is b, by extensionality. Where neither is stored into again, one name serves for both, and who owns the storage, who gives it back and where
// a second one is needed after all is what the passes behind this one decide of any value with two uses (contract.go, release.go). A text made of a table is written so on the LLVM layer (`lang.text_v`), a String being the
// table of its UTF-8 (ADR 0117): each step of a library that goes from a text to a text made its table, copied it, and gave the first back. Of `texts.small(texts.trimmed(s))` that was four regions where two are written.
//
// How wide the entries are is chosen after this, once for a table, by all that reads it (ADR 0083), so what a host's functions ask of the two has to be one width. b is a table of this function's own, made by a rule or a buffer closed, so that what is handed on is its to give; a table given to it is another's.

// PlantCopyOfAnyLength takes a part from the beginning for the whole, and PlantCopyOfALiveBuffer takes a buffer that is stored into later (TestAWholeCopyIsTheTable). PlantWholeCopiesMade makes every copy, as before.
var PlantCopyOfAnyLength, PlantCopyOfALiveBuffer, PlantWholeCopiesMade bool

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
			if t := strings.Fields(f.Types[v]); len(t) != 2 && (len(t) != 4 || t[1] != "int") || t[0] != "array" || t[1] == "string" || t[1] == "bool" {
				return PlantCopyOfALiveBuffer && t[0] == "buffer"
			} else if len(t) == 4 {
				all[ElemBytes(tg, f.Types[v])] = true
			}
			maps.Copy(all, asked[v])
		}
		return len(all) <= 1
	}
	var gone []V
	f.Walk(func(r *Region) {
		keep := make([]Stmt, 0, len(r.Stmts)) // def points into the old ones
		for _, s := range r.Stmts {
			if b, ok := wholeOf(&s, def, root); ok {
				c := s.Res[0]
				d := def[b]
				own := d != nil && (d.Op == OTabulate || d.Op == OFreeze) || PlantCopyOfALiveBuffer && strings.HasPrefix(f.Types[b], "buffer ")
				if own && oneWidth(c, b) {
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
			keep = append(keep, s)
		}
		r.Stmts = keep
	})
	for _, c := range gone {
		renameIn(f.Body, c, root(c))
	}
	return len(gone)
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
	if at == nil || at.Op != OIndex || len(at.Args) != 2 || root(at.Args[1]) != k.Params[0] {
		return 0, false
	}
	for i := range k.Stmts {
		if t := &k.Stmts[i]; t != at && t.Op != ORequire && t.Op != OAssume && t.Op != OLen && t.Op != OConst && t.Op != OLt && t.Op != OLe {
			return 0, false
		}
	}
	b, n := root(at.Args[0]), root(s.Args[0])
	d, made := def[n], def[b]
	switch {
	case d != nil && d.Op == OLen && root(d.Args[0]) == b, PlantCopyOfAnyLength:
	case made != nil && made.Op == OTabulate && len(made.Args) == 1 && root(made.Args[0]) == n: // as long as it was made
	default:
		return 0, false
	}
	return b, true
}
