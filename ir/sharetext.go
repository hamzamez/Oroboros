package ir

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE TEXT OF A TABLE THAT CHANGES NO MORE IS THAT TABLE'S MEMORY (sharetext-2026-12-31).
//
// A host's text and a table of bytes are two types there, and `utf8_decode(t)` and `ascii(t, 0, len(t))` are a copy between them. A text never changes, so the two may be one memory where the table never changes either: strings.Builder answers its own so.
// A table is a value: no operation of the IR writes into one, and a function that may write into what it is given is not given one (ADR 0191). What is written into is a buffer, and one closed here is refused by the verifier wherever it is named again (W7). So it is asked:
//
//   - that the table is the program's own: written out, made by a rule, a buffer closed, or answered by a host's function that says its memory is new (`ensure r ↦ _`). Another that a host answers may be written by the host later;
//   - that it is read whole. A text of a few letters would keep all of a large table.
//
// A target states the reading, `text-shared` : Array(0..255) → Σ*; one that states none keeps the copy. A target whose texts are tables of its own has wholecopy.go.
const textShared = "text-shared"

// PlantTextOfOpenBuffer shares a buffer that is written into again, PlantTextOfAPart the whole table for a part of it, and PlantTextOfAnothers one that a host keeps (TestATextSharesTheTableItIsMadeOf).
var PlantTextOfOpenBuffer, PlantTextOfAPart, PlantTextOfAnothers bool

// PlantTextsCopied copies each, as before.
var PlantTextsCopied bool

func textsShared(tg *emit.Target, f *Func) int {
	if _, ok := tg.Prims.Get(textShared); !ok || PlantTextsCopied {
		return 0
	}
	is := namesOf(f)
	def := map[V]*Stmt{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
		}
	})
	madeHere := originsOf(f, is, def)
	n := 0
	var walk func(r *Region, after func(func(V) bool) bool)
	walk = func(r *Region, after func(func(V) bool) bool) {
		if r == nil {
			return
		}
		keep := make([]Stmt, 0, len(r.Stmts)) // def points into the old ones
		for i, s := range r.Stmts {
			behind := func(at func(V) bool) bool { return namedFrom(r, i+1, at) || after(at) }
			for _, q := range s.Sub {
				walk(q, behind)
			}
			b, ok := wholeText(&s, def, is.root)
			if !ok {
				keep = append(keep, s)
				continue
			}
			made := def[b]
			switch {
			case strings.HasPrefix(f.Types[b], "buffer "):
				if !madeHere(b) || behind(func(v V) bool { return is.root(v) == b }) && !PlantTextOfOpenBuffer {
					keep = append(keep, s)
					continue
				}
				t := b
				if !PlantTextOfOpenBuffer {
					t = f.fresh("array " + strings.TrimPrefix(f.Types[b], "buffer "))
					keep = append(keep, Stmt{Op: OFreeze, Args: []V{b}, Res: []V{t}, Line: s.Line, Src: s.Src})
				}
				b = t
			case made != nil && (made.Op == OArray || made.Op == OFreeze || made.Op == OTabulate || made.Op == OCall && (tg.Prims.At(made.Name).Gives(slices.Index(made.Res, b)) || PlantTextOfAnothers)):
			default:
				keep = append(keep, s)
				continue
			}
			s.Name, s.Args = textShared, []V{b}
			keep, n = append(keep, s), n+1
		}
		walk(r.Then, after)
		walk(r.Else, after)
		r.Stmts = keep
	}
	walk(f.Body, func(func(V) bool) bool { return false })
	if n > 0 { // a buffer closed here is a value more, and what is printed is what the text says, in its numbers
		Canonicalize(f)
	}
	return n
}

// wholeText is the table that s makes a text of, all of it.
func wholeText(s *Stmt, def map[V]*Stmt, root func(V) V) (V, bool) {
	if s.Op != OCall || len(s.Res) != 1 || len(s.Args) == 0 {
		return 0, false
	}
	b := root(s.Args[0])
	switch {
	case s.Name == "utf8-decode" && len(s.Args) == 1:
		return b, true
	case s.Name == "ascii" && len(s.Args) == 3:
		lo, n := def[root(s.Args[1])], root(s.Args[2])
		if lo == nil || lo.Op != OConst || lo.Lit == nil || lo.Lit.Kind != core.KInt || lo.Lit.Int != 0 {
			return 0, false
		}
		d, t := def[n], def[b]
		if t != nil && t.Op == OArray && d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KInt && d.Lit.Int == int64(len(t.Args)) {
			return b, true // `array { a, b, c }` and 3
		}
		return b, PlantTextOfAPart || lengthOf(b, def, root, 0) == n || d != nil && d.Op == OLen && root(d.Args[0]) == b
	}
	return 0, false
}

// originsOf says of a buffer whether every way to it begins at one that f makes, and at none that is lent to it: through each store, each round and end of a loop, and each arm.
func originsOf(f *Func, is names, def map[V]*Stmt) func(V) bool {
	from := map[V][]V{}
	give := func(to []V, args [][]V) {
		for _, as := range args {
			for i, v := range to {
				if i < len(as) {
					from[v] = append(from[v], is.root(as[i]))
				}
			}
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			switch s := &r.Stmts[i]; {
			case s.Op == OSet:
				give(s.Res[:1], [][]V{s.Args[:1]})
			case s.Op == OLoop && len(s.Sub) == 1:
				give(s.Sub[0].Params, append(ownExits(s.Sub[0], TContinue), s.Args))
				give(s.Res, ownExits(s.Sub[0], TBreak))
			case s.Op == OIf:
				for _, q := range s.Sub {
					give(s.Res, ownExits(q, TYield))
				}
			}
		}
	})
	return func(b V) bool {
		seen, next := map[V]bool{}, []V{b}
		for len(next) > 0 {
			v := next[len(next)-1]
			if next = next[:len(next)-1]; seen[v] {
				continue
			}
			seen[v] = true
			if len(from[v]) == 0 && (def[v] == nil || def[v].Op != ONew) {
				return false
			}
			next = append(next, from[v]...)
		}
		return true
	}
}
