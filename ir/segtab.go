package ir

import (
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A TABLE OF WORDS OF ONE TEXT IS THE TABLE OF THEIR SEGMENTS (strtab-2026-12-07's cure; ADR 0189, a table represented
// position by position, its elements' representation chosen by their facts).
//
// Where every String stored into a table's class is `ascii(b, lo, n)` of one table b no store changes, or the empty
// literal, the element is determined by the pair (lo, n): ascii(b, lo, n) is ι of b's segment [lo, lo + n), and "" is
// ascii(b, 0, 0). So the table is represented by the pairs, interleaved in a table of integers, [2i] = lo and [2i + 1] = n,
// its length twice the table's; a store writes the pair, and a read makes the word again from it, w = ascii(b, lo', n').
// What the word is read for, its bytes and its address kept, is then SinkWordCopies': the reads are b's, the copy is made
// only where a word is kept. The words a table of copies made and released are made by nobody.
//
// It is sound by the representation's abstraction d(t)(i) = ascii(b, t[2i], t[2i + 1]): every store keeps d, a read is d's,
// and nothing else reads the table (its values are used only by stores, reads, lengths, its loops' carrying and a freeze; a
// table that escapes keeps its Strings). The pair's reads are inside the new table by its length, 2·len; ascii's
// precondition at the made word holds since every pair stored met it at its store, (0, 0) included.
//
// A NAME IS ONE VALUE AS LONG AS IT IS IN SCOPE, AND NO LONGER: b made in a loop's body is a table a round, so d is read in the b that is
// current, and is d only while that is the b the pairs were written of (textOutlived, wintext-2026-12-27).

// SegmentTables rewrites f's tables of words of one text, and reports how many.
func SegmentTables(tg *emit.Target, f *Func) int {
	// where a String is the table of its bytes (the LLVM layer, ADR 0117), as SinkWordCopies reads it; a host's string is
	// the host's own, whose copy is no allocation this layer makes
	if _, ok := tg.Prims.Get("llvm/str.utf8"); !ok || PlantSegmentTablesOff {
		return 0
	}
	n := 0
	tried := map[V]bool{}
	for {
		var at *Stmt
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if at == nil && s.Op == ONew && len(s.Res) == 1 && f.Types[s.Res[0]] == "buffer string" && !tried[s.Res[0]] {
					at = s
				}
			}
		})
		if at == nil {
			return n
		}
		tried[at.Res[0]] = true
		if segmentTable(f, at.Res[0]) {
			n++
		}
	}
}

// segmentTable rewrites the class of born, a table of Strings, where it qualifies.
func segmentTable(f *Func, born V) bool {
	type key struct {
		r *Region
		i int
	}
	defs := map[V]*Stmt{}
	defAt := map[V]key{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				defs[v] = &r.Stmts[i]
				defAt[v] = key{r, i}
			}
		}
	})
	// THE CLASS: the values the table's storage flows through, by stores, a freeze, π's, its loops' carrying and its joins, and every table that flows into one of them:
	// one representation (Theorem D′). Grown only along the flow, the two arms of `if c { a table of words } else { alloc(array { … }) }` were two classes, and the join held
	// a pair's table and a String's: a correct program refused by W5 (ownfill-2026-12-12). PlantSegmentForwardOnly grows it so.
	class := map[V]bool{born: true}
	flows := map[V][]V{} // each value the storage flows to: from which
	ok := true
	for grew := true; grew; {
		grew = false
		clear(flows)
		add := func(v V) {
			if !class[v] {
				class[v], grew = true, true
			}
		}
		link := func(to, from V) {
			if class[from] {
				add(to)
			}
			if class[to] && !PlantSegmentForwardOnly {
				add(from)
			}
			if class[to] && class[from] {
				flows[to] = append(flows[to], from)
			}
		}
		f.Walk(func(r *Region) {
			for _, p := range r.Pis {
				link(p.V, p.Of)
			}
			for i := range r.Stmts {
				s := &r.Stmts[i]
				switch s.Op {
				case OSet, OFreeze:
					if len(s.Args) > 0 {
						link(s.Res[0], s.Args[0])
					}
				case OLoop:
					for k, a := range s.Args {
						if k < len(s.Sub[0].Params) {
							link(s.Sub[0].Params[k], a)
						}
					}
					body := s.Sub[0]
					var exits func(x *Region)
					exits = func(x *Region) {
						for k, a := range x.Args {
							switch x.T {
							case TContinue:
								if k < len(body.Params) {
									link(body.Params[k], a)
								}
							case TBreak:
								if k < len(s.Res) {
									link(s.Res[k], a)
								}
							}
						}
						if x.T == TBranch {
							exits(x.Then)
							exits(x.Else)
						}
						for j := range x.Stmts {
							if x.Stmts[j].Op != OLoop {
								for _, sub := range x.Stmts[j].Sub {
									exits(sub)
								}
							}
						}
					}
					exits(body)
				case OIf:
					for _, sub := range s.Sub {
						var yields func(x *Region)
						yields = func(x *Region) {
							if x.T == TYield {
								for k, a := range x.Args {
									if k < len(s.Res) {
										link(s.Res[k], a)
									}
								}
							}
							if x.T == TBranch {
								yields(x.Then)
								yields(x.Else)
							}
						}
						yields(sub)
					}
				}
			}
		})
	}
	// EACH TABLE THAT FLOWS IN IS ONE MADE HERE: a literal, a rule, a call's and a parameter are Strings already. born is the first of them, and the rest are as it is
	borns := []V{}
	named := map[V]bool{} // what a loop's region and a π name
	f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			named[p.V] = true
		}
		for i := range r.Stmts {
			if st := &r.Stmts[i]; st.Op == OLoop {
				for _, q := range st.Sub[0].Params {
					named[q] = true
				}
			}
		}
	})
	for v := range class {
		switch d := defs[v]; {
		case d != nil && d.Op == ONew && len(d.Args) == 1:
			borns = append(borns, v)
		case d != nil && (d.Op == OSet || d.Op == OFreeze || d.Op == OLoop || d.Op == OIf), d == nil && named[v]:
		default:
			ok = ok && PlantSegmentForwardOnly
		}
	}
	sort.Slice(borns, func(i, j int) bool { return borns[i] < borns[j] })

	// THE USES: each a store, a read, a length, a freeze, or a carrying; and the text the words are of
	var src V = -1
	var reads, lens []key
	var sets []key
	f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			if class[p.Of] && p.Len {
				ok = false // a fact on its length: the length changes
			}
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for j, a := range s.Args {
				if !class[a] {
					continue
				}
				switch {
				case s.Op == OSet && j == 0 && len(s.Args) == 3:
					sets = append(sets, key{r, i})
					v := s.Args[2]
					d := defs[v]
					switch {
					case d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KStr && d.Lit.Str == "":
					case d != nil && d.Op == OCall && d.Name == "ascii" && len(d.Args) == 3:
						src = d.Args[0]
					default:
						ok = false
					}
				case s.Op == OIndex && j == 0:
					reads = append(reads, key{r, i})
				case s.Op == OLen && j == 0:
					lens = append(lens, key{r, i})
				case s.Op == OFreeze, s.Op == OLoop, s.Op == OSet && j == 0:
				default:
					ok = false
				}
			}
		}
		for _, a := range r.Args {
			// carried by its loops and joins; the function's own result, or any other terminator's, is an escape
			if class[a] && (r == f.Body || r.T != TContinue && r.T != TBreak && r.T != TYield) {
				ok = false
			}
		}
	})
	// the text by its source: a π of it, in scope at a store, is no name at a read elsewhere
	piOf := map[V]V{}
	f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			piOf[p.V] = p.Of
		}
	})
	srcOf := func(v V) V {
		for {
			u, isPi := piOf[v]
			if !isPi {
				return v
			}
			v = u
		}
	}

	if !ok || src < 0 || !strings.HasPrefix(f.Types[src], "array ") {
		return false
	}
	text := srcOf(src)
	for _, k := range sets { // one text, by its source: a pair says where in the text, not which text
		if d := defs[k.r.Stmts[k.i].Args[2]]; d != nil && d.Op == OCall && srcOf(d.Args[0]) != text && !PlantSegmentAnyText {
			return false
		}
	}
	readAt := make([]loc, len(reads))
	for i, k := range reads {
		readAt[i] = loc{k.r, k.i}
	}
	if textOutlived(f, text, flows, readAt) && !PlantSegmentTextOutlived {
		return false
	}
	fresh := func(ty string) V {
		v := V(len(f.Types))
		f.Types = append(f.Types, ty)
		return v
	}
	konst := func(n int64) (Stmt, V) {
		v := fresh("int")
		return Stmt{Op: OConst, Lit: core.Int(n), Res: []V{v}, FromTerm: true}, v
	}
	ins := map[key][]Stmt{}
	del := map[key]bool{}
	// the length twice
	isBorn := map[V]bool{}
	for _, b := range borns {
		d := defs[b]
		k2, two := konst(2)
		l2 := fresh("int")
		ins[defAt[b]] = append(ins[defAt[b]], k2, Stmt{Op: OMul, Args: []V{d.Args[0], two}, Res: []V{l2}, FromTerm: true})
		d.Args = []V{l2}
		isBorn[b] = true
	}
	// A STORE OF "" WHERE THE TABLE IS STILL ZERO IS THE IDENTITY (zerofill-2026-12-07): a pair's zero, (0, 0), is "", and
	// `new` is the zero table, so fill(0) ∘ zero = zero. The zero values are a greatest fixed point: the fresh table; a store
	// of "" into a zero one; a loop's carried table whose initial value and every back edge are zero, and its result where
	// every break is; a π of a zero one. A store into a zero table is deleted, its result its table, and the loop that did
	// only that is empty (`array { "" : _ ∈ 0..n }`, 2(n + 1) stores a call where `new` is already the table).
	isEmpty := func(v V) bool {
		d := defs[v]
		return d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KStr && d.Lit.Str == ""
	}
	zero := map[V]bool{}
	for v := range class {
		zero[v] = true // optimistic, then the violators removed
	}
	// each loop's carried positions: what its body's continues and breaks pass, not a nested loop's
	type carried struct{ conts, breaks [][]V }
	loops := map[*Stmt]*carried{}
	var exits func(r *Region, c *carried)
	exits = func(r *Region, c *carried) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op != OLoop {
				for _, sub := range s.Sub {
					exits(sub, c)
				}
			}
		}
		switch r.T {
		case TContinue:
			c.conts = append(c.conts, r.Args)
		case TBreak:
			c.breaks = append(c.breaks, r.Args)
		case TBranch:
			exits(r.Then, c)
			exits(r.Else, c)
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OLoop && len(s.Sub) == 1 {
				c := &carried{}
				exits(s.Sub[0], c)
				loops[s] = c
			}
		}
	})
	zeroStore := func(s *Stmt) bool { return isEmpty(s.Args[2]) && (zero[s.Args[0]] || PlantZeroAnyEmpty) }
	for changed := true; changed; {
		changed = false
		drop := func(v V) {
			if zero[v] {
				delete(zero, v)
				changed = true
			}
		}
		f.Walk(func(r *Region) {
			for _, p := range r.Pis {
				if !zero[p.Of] {
					drop(p.V)
				}
			}
			for i := range r.Stmts {
				s := &r.Stmts[i]
				switch {
				case s.Op == OSet && len(s.Args) == 3 && class[s.Args[0]]:
					if !zeroStore(s) {
						drop(s.Res[0])
					}
				case s.Op == OLoop && len(s.Sub) == 1:
					c := loops[s]
					for j, p := range s.Sub[0].Params {
						ok := j < len(s.Args) && zero[s.Args[j]]
						for _, a := range c.conts {
							ok = ok && j < len(a) && zero[a[j]]
						}
						if !ok {
							drop(p)
						}
					}
					for j, v := range s.Res {
						ok := len(c.breaks) > 0
						for _, a := range c.breaks {
							ok = ok && j < len(a) && zero[a[j]]
						}
						if !ok {
							drop(v)
						}
					}
				default:
					for _, v := range s.Res {
						if !isBorn[v] {
							drop(v)
						}
					}
				}
			}
		})
	}
	ren := map[V]V{}
	{
		kept := sets[:0]
		for _, k := range sets {
			if s := &k.r.Stmts[k.i]; zeroStore(s) {
				ren[s.Res[0]] = s.Args[0]
				del[k] = true
				continue
			}
			kept = append(kept, k)
		}
		sets = kept
	}
	// each store, the pair
	asciiUses := map[V]int{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, a := range r.Stmts[i].Args {
				asciiUses[a]++
			}
		}
	})
	for _, k := range sets {
		s := &k.r.Stmts[k.i]
		t, idx, v := s.Args[0], s.Args[1], s.Args[2]
		var lo, n V
		d := defs[v]
		var pre []Stmt
		if d.Op == OConst {
			c0, z := konst(0)
			pre = append(pre, c0)
			lo, n = z, z
		} else {
			lo, n = d.Args[1], d.Args[2]
			if asciiUses[v] == 1 && !PlantSegmentCopyKept {
				del[defAt[v]] = true
			}
		}
		k2, two := konst(2)
		k1, one := konst(1)
		i2, i3, mid := fresh("int"), fresh("int"), fresh(strings.Replace(f.Types[s.Res[0]], "string", "int", 1))
		pre = append(pre, k2, k1,
			Stmt{Op: OMul, Args: []V{idx, two}, Res: []V{i2}, FromTerm: true},
			Stmt{Op: OSet, Args: []V{t, i2, lo}, Res: []V{mid}, FromTerm: true},
			Stmt{Op: OAdd, Args: []V{i2, one}, Res: []V{i3}, FromTerm: true})
		ins[k] = append(ins[k], pre...)
		s.Args = []V{mid, i3, n}
	}
	// each read, the word made again
	for _, k := range reads {
		s := &k.r.Stmts[k.i]
		t, idx, w := s.Args[0], s.Args[1], s.Res[0]
		k2, two := konst(2)
		k1, one := konst(1)
		i2, i3, lo, n := fresh("int"), fresh("int"), fresh("int"), fresh("int")
		ins[k] = append(ins[k], k2, k1,
			Stmt{Op: OMul, Args: []V{idx, two}, Res: []V{i2}, FromTerm: true},
			Stmt{Op: OIndex, Args: []V{t, i2}, Res: []V{lo}, FromTerm: true},
			Stmt{Op: OAdd, Args: []V{i2, one}, Res: []V{i3}, FromTerm: true},
			Stmt{Op: OIndex, Args: []V{t, i3}, Res: []V{n}, FromTerm: true})
		*s = Stmt{Op: OCall, Name: "ascii", Args: []V{text, lo, n}, Res: []V{w}}
	}
	// each length, half
	for _, k := range lens {
		s := &k.r.Stmts[k.i]
		k2, two := konst(2)
		whole := fresh("int")
		res := s.Res[0]
		ins[k] = append(ins[k], k2, Stmt{Op: OLen, Args: s.Args, Res: []V{whole}, FromTerm: true})
		*s = Stmt{Op: ODiv, Args: []V{whole, two}, Res: []V{res}, FromTerm: true}
	}
	for v := range class {
		f.Types[v] = strings.Replace(f.Types[v], "string", "int", 1)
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

// THE TABLE MAY NOT OUTLIVE THE TEXT ITS PAIRS ARE OF. A pair says where in b, so the table is its words only together with b, and a name says which b only where it is in scope: b defined in a region
// R has one value an activation of R. Let D be the values of the class made where b is in scope. If no value outside D is given one of D, what is written of one activation's b is held by values of that
// activation alone, and those outside D hold no word but "", which is (0, 0) in every text. If each read stands where b is in scope too, it reads the b its pairs were written of, and d is kept. A loop's
// variable given back a table written in its body, b made there, is not in D and is given one: at the next round b is another table, and every pair would be read in it.
//
// Then the table holds its words, each a copy of its own, which is what ι makes (ADR 0095): no name of the text is asked again, and the text dies in its round.
func textOutlived(f *Func, text V, flows map[V][]V, reads []loc) bool {
	parent, def := map[*Region]loc{}, map[V]loc{}
	f.Walk(func(r *Region) {
		for _, p := range r.Params {
			def[p] = loc{r, -1}
		}
		for _, p := range r.Pis {
			def[p.V] = loc{r, -1}
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = loc{r, i}
			}
			for _, sub := range r.Stmts[i].Sub {
				parent[sub] = loc{r, i}
			}
		}
		if r.T == TBranch {
			parent[r.Then], parent[r.Else] = loc{r, len(r.Stmts)}, loc{r, len(r.Stmts)}
		}
	})
	b, ok := def[text]
	if !ok {
		return false // the function's own parameter: one value everywhere
	}
	inScope := func(at loc) bool {
		for {
			if at.r == b.r {
				return at.i > b.i
			}
			up, ok := parent[at.r]
			if !ok {
				return false
			}
			at = up
		}
	}
	for _, at := range reads {
		if !inScope(at) {
			return true
		}
	}
	for to, from := range flows {
		if d, ok := def[to]; ok && inScope(d) {
			continue
		}
		for _, v := range from {
			if d, ok := def[v]; ok && inScope(d) {
				return true
			}
		}
	}
	return false
}

// PlantSegmentTextOutlived holds a table of words as their places in a text it outlives, as before: each word of a round was read in the text of the round it was read in, and the program that read one after
// the loop was refused by W11 (TestATableOutlivesTheTextOfItsWords).
var PlantSegmentTextOutlived bool

// PlantZeroAnyEmpty deletes every store of "" into a table of words, as if the table were zero wherever one is stored: a word
// a program writes over with "" keeps the word, and the answer changes (TestATableOfWordsIsTheTableOfTheirSegments).
var PlantZeroAnyEmpty bool

// PlantSegmentForwardOnly grows a table's class along the flow alone, the other tables a join takes in left Strings (TestATableOfWordsIsOneClass).
var PlantSegmentForwardOnly bool

// PlantSegmentTablesOff keeps every table of words a table of copies, as before: G3's 65,536 words a call made and freed.
var PlantSegmentTablesOff bool

// PlantSegmentAnyText rewrites a table whose words are of two texts, reading every pair in the first: a word of the second
// is read in the wrong text, and the answer changes (TestATableOfWordsIsTheTableOfTheirSegments).
var PlantSegmentAnyText bool

// PlantSegmentCopyKept keeps each word's copy at its store beside its pair: the copies are made and never read.
var PlantSegmentCopyKept bool
