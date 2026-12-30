package ir

import (
	"fmt"
	"slices"
	"sort"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A TABLE OF NUMERALS OWNS WHAT IT HOLDS (ADR 0189 item 6, 0096; containment-research §2): every numeral in a table is that table's alone, or the one zero in read-only
// data. It is an invariant of the type, so it holds across calls, and needs no reading of what filled a table, as a table of words does. It is kept by copying, a value being
// immutable and its copy unobservable:
//
//   - WHERE A VALUE IS PUT and is not the function's to give: a store, a rule's element, a literal's entry of what was read out of a table, is a parameter, or is used after;
//   - WHERE A FUNCTION ANSWERS what it read out of a table: its caller owns what a call answers (the frame rule, ADR 0101);
//   - WHERE WHAT WAS READ joins what the function made, in a loop's variable or a choice: the join is then one owner's;
//   - WHERE WHAT WAS READ is used after its place may have been written: a borrow lives to the next store there and no longer.
//
// With it a store frees what it writes over, and a table's death frees each numeral it holds. The zero is told by its length, 1: the library makes no numeral of one entry
// (targets/llvm/nat.oro, nroom), so the one is the constant in read-only data. A computed zero one entry long, a remainder's copy of the constant, was kept by every table
// that held it (ownheap-2026-12-15).

// numeralTableType says ty is a table of numerals.
func numeralTableType(tg *emit.Target, ty string) bool {
	return ty != "" && unbuffer(ty) == "array "+NumeralType(tg)
}

// holdsNumerals says v is a table of numerals whose contents f keeps by the invariant: a table of rows of the same type that a caller outside the program lends is the caller's.
func (c *relCtx) holdsNumerals(v V) bool {
	if !c.f.numTables || v < 0 || int(v) >= len(c.f.Types) || !numeralTableType(c.tg, c.f.Types[v]) {
		return false
	}
	return true
}

// numPuts are the numerals f puts in tables, each at its place.
func (c *relCtx) numPuts() []storedAt {
	var out []storedAt
	c.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch {
			case s.Op == OSet && len(s.Args) == 3 && c.holdsNumerals(s.Args[0]):
				out = append(out, storedAt{c.rootOf(s.Args[2]), s.Res[0], loc{r, i}})
			case s.Op == OArray && c.holdsNumerals(s.Res[0]):
				for _, a := range s.Args {
					out = append(out, storedAt{c.rootOf(a), s.Res[0], loc{r, i}})
				}
			case s.Op == OTabulate && c.holdsNumerals(s.Res[0]):
				for _, y := range yieldsOf(s.Sub[0]) {
					for _, a := range y.Args {
						out = append(out, storedAt{c.rootOf(a), s.Res[0], loc{y, len(y.Stmts)}})
					}
				}
			}
		}
	})
	return out
}

// zeroNumeral says v is the zero in read-only data.
func (c *relCtx) zeroNumeral(v V) bool {
	d := c.defOf[c.rootOf(v)]
	if d == nil || d.Op != OConst {
		return false
	}
	k, ok := ConstValue(d.Lit)
	return ok && k.Sign() == 0
}

// containNumerals reads each numeral put in a table as moved there, and each read out of one as a borrow of it.
func (c *relCtx) containNumerals() {
	if !c.f.numTables || PlantNumeralsUnowned {
		return
	}
	for _, p := range c.numPuts() {
		for k, u := range c.uses[p.a] {
			if u.at == p.at && u.kind == useEscape {
				c.uses[p.a][k].kind = useMove
				c.moves[p.a] = append(c.moves[p.a], c.uses[p.a][k])
			}
		}
	}
	c.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OIndex && len(s.Args) == 2 && c.holdsNumerals(s.Args[0]) {
				c.numRead = append(c.numRead, elemAt{s.Res[0], c.rootOf(s.Args[0])})
				if !(PlantNumeralReadUnborrowed && !c.w11) {
					c.lentBy(s.Res[0], c.rootOf(s.Args[0]))
				}
			}
		}
	})
}

// PlantNumeralsUnowned keeps every numeral put in a table an escape: nothing a table of numerals holds is freed (TestATableOfNumeralsOwnsThem).
// PlantNumeralReadUnborrowed has a numeral read out as no one's, its table freed before its use.
// PlantNumeralPutUncopied puts a value in a table as it is, whoever owns it. PlantNumeralReadKept keeps a read past a store to its table.
var PlantNumeralsUnowned, PlantNumeralReadUnborrowed, PlantNumeralPutUncopied, PlantNumeralReadKept bool

// PlantHeldUnseen forgets the tables a word was put in: a key taken out of its map is then ended while `keys(m)` holds it (TestAKeyTakenOutIsEnded, in a run with storage).
var PlantHeldUnseen bool

// twice says a is put at two places of one statement.
func twice(ps []storedAt) map[storedAt]bool {
	seen, out := map[storedAt]bool{}, map[storedAt]bool{}
	for _, p := range ps {
		k := storedAt{a: p.a, at: p.at}
		out[k] = out[k] || seen[k]
		seen[k] = true
	}
	return out
}

// writes are the places a table of numerals may be written at: a store, and a call it is lent to as a buffer.
func (c *relCtx) numWrites() []storedAt {
	var out []storedAt
	c.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch {
			case s.Op == OSet && c.holdsNumerals(s.Args[0]):
				out = append(out, storedAt{c.rootOf(s.Args[0]), s.Res[0], loc{r, i}})
			case s.Op == OCall:
				for _, a := range s.Args {
					if c.holdsNumerals(a) && len(c.f.Types[a]) > 6 && c.f.Types[a][:6] == "buffer" {
						out = append(out, storedAt{c.rootOf(a), a, loc{r, i}})
					}
				}
			}
		}
	})
	return out
}

// under says region d is at or above a point.
func (c *relCtx) under(d *Region, at loc) bool { return depth(c.chain(at), d) >= 0 }

// PlantReadByItsArm asks only of writes in the region e is read in, as before: `x = if i < n { t[i] } else { 0 }; t[i] := y; use(x)` used x when the store had ended it, on windows a wrong answer for a text and for a number
// above the word (TestAReadInAnArmOutlivesItsPlace).
var PlantReadByItsArm bool

// PlantKeptUseEnds takes what a host may keep for used at that call alone, as before (TestAWordAHostKeepsIsItsOwn: W11 refuses it).
var PlantKeptUseEnds bool

// onward are the names e may go by: itself, and each join it is given to, and what those are given to.
func (c *relCtx) onward(e V) []V {
	if c.joins == nil {
		c.joins = map[V][]V{}
		for w, from := range c.edges {
			for _, v := range from {
				c.joins[v] = append(c.joins[v], w)
			}
		}
	}
	out := []V{e}
	for i := 0; i < len(out); i++ {
		for _, w := range c.joins[out[i]] {
			if !slices.Contains(out, w) {
				out = append(out, w)
			}
		}
	}
	return out
}

// outlives says the borrow e of a table is used where its table may have been written since it was read: a write may stand between the making of a name it goes by and a use of that name. Asked of each name by itself, for one
// that is read in an arm of a choice is used by the choice's own, and one a loop carries is there before the round's reads.
func (c *relCtx) outlives(e V, find func(V) V, writes []storedAt) bool {
	its := func(t V) bool {
		return slices.ContainsFunc(c.borrowOf[e], func(o V) bool { return find(o) == find(t) })
	}
	usedAfter := func(cls V, at loc) bool {
		for m := range c.uses {
			if find(m) != cls {
				continue
			}
			md := c.def[m].r
			for _, u := range c.uses[m] {
				if u.at != at && c.under(md, at) && c.mayFollow(md, at, u.at) {
					return true
				}
			}
		}
		return false
	}
	// a store that follows a place in the life of one table: asked from where any name it goes by is made, for a table that is made anew each round is not the last round's
	inIts := func(cls V, at, store loc) bool {
		for v, d := range c.def {
			if d.r != nil && find(V(v)) == cls && c.under(d.r, at) && c.under(d.r, store) && c.mayFollow(d.r, at, store) {
				return true
			}
		}
		return false
	}
	var held []V // the tables it was put in, which have it as long as they are used, whatever region it was read in
	if !PlantHeldUnseen {
		for _, st := range append(slices.Clone(c.stored), c.keyed...) {
			if find(st.a) == find(e) {
				held = append(held, find(c.rootOf(st.via)))
			}
		}
	}
	d := c.def[e]
	var names []V
	if !PlantReadByItsArm {
		names = c.onward(e)
	}
	for _, w := range writes {
		if !its(w.a) && !its(w.via) {
			continue
		}
		if PlantReadByItsArm && c.under(d.r, w.at) && w.at != d && c.mayFollow(d.r, d, w.at) && usedAfter(find(e), w.at) {
			return true
		}
		for _, m := range names {
			md := c.def[m]
			// WHAT IS KEPT IS USED FOR GOOD, by who keeps it: no store after the read comes after its last use, and the arm it was read in is no end of it
			if w.at != md && (!PlantKeptUseEnds || c.w11) &&
				slices.ContainsFunc(c.uses[m], func(u use) bool { return u.kind == useEscape && u.at != w.at }) && inIts(find(w.a), md, w.at) {
				return true
			}
			if !c.under(md.r, w.at) || w.at == md || !c.mayFollow(md.r, md, w.at) {
				continue
			}
			for _, u := range c.uses[m] {
				if u.at != w.at && c.mayFollow(md.r, w.at, u.at) {
					return true
				}
			}
		}
		for _, h := range held {
			if h != find(w.a) && h != find(w.via) && usedAfter(h, w.at) {
				return true
			}
		}
	}
	return false
}

// OwnNumerals keeps a borrow inside its lender's life: a numeral read out of a table and used where the table may have been written since is copied at the read, its every use the copy's. The rest of
// the invariant, what is put in a table being the table's, is the one rule of copying's (contract.go). It says how many copies it made.
func OwnNumerals(tg *emit.Target, f *Func) (int, error) {
	if !f.numTables || PlantNumeralsUnowned || PlantNumeralReadKept || !termRealized(tg, "release") {
		return 0, nil
	}
	name, err := natCallee(tg, "copy")
	if err != nil {
		return 0, err
	}
	n := 0
	for round := 0; round < 4; round++ {
		c := newRelCtx(tg, f)
		find := c.classes()
		after := map[V]V{} // a read whose every use is its copy's
		writes := c.numWrites()
		for _, e := range c.numRead {
			if c.outlives(e.res, find, writes) {
				after[e.res] = V(len(f.Types))
				f.Types = append(f.Types, NumeralType(tg))
			}
		}
		if len(after) == 0 {
			return n, nil
		}
		n += len(after)
		renamed(f, after, func(v, w V) Stmt { return Stmt{Op: OCall, Name: name, Args: []V{v}, Res: []V{w}, FromTerm: true} })
	}
	return n, fmt.Errorf("%s: a table of numerals does not come to own them (ir/ownnum.go)", f.Name)
}

// renamed makes w of v by a statement right after v's own, for each v of after, and every use of v a use of w.
func renamed(f *Func, after map[V]V, made func(v, w V) Stmt) {
	rename := func(v V) V {
		if w, ok := after[v]; ok {
			return w
		}
		return v
	}
	f.Walk(func(r *Region) {
		var out []Stmt
		for i := range r.Stmts {
			s := r.Stmts[i]
			for j := range s.Args {
				s.Args[j] = rename(s.Args[j])
			}
			out = append(out, s)
			for _, v := range s.Res {
				if w, ok := after[v]; ok {
					out = append(out, made(v, w))
				}
			}
		}
		for j, a := range r.Args {
			r.Args[j] = rename(a)
		}
		for j := range r.Pis {
			r.Pis[j].Of, r.Pis[j].Other = rename(r.Pis[j].Of), rename(r.Pis[j].Other)
		}
		r.Cond = rename(r.Cond)
		r.Stmts = out
	})
}

// freeNumerals is Release's half: the numeral a store writes over, freed before it. f's tables hold none but their own.
func freeOverwritten(tg *emit.Target, f *Func) int {
	if !f.numTables || PlantNumeralsUnowned || PlantOverwrittenKept {
		return 0
	}
	c := newRelCtx(tg, f)
	n := 0
	f.Walk(func(r *Region) {
		var out []Stmt
		for _, s := range r.Stmts {
			if s.Op == OSet && len(s.Args) == 3 && c.holdsNumerals(s.Args[0]) && !(s.FromTerm && c.zeroNumeral(s.Args[2])) { // not the fill of a fresh table
				old := V(len(f.Types))
				f.Types = append(f.Types, NumeralType(tg))
				out = append(out, Stmt{Op: OIndex, Args: []V{s.Args[0], s.Args[1]}, Res: []V{old}, FromTerm: true})
				out = releaseNumeral(tg, f, out, old)
				n++
			}
			out = append(out, s)
		}
		r.Stmts = out
	})
	return n
}

// PlantOverwrittenKept frees nothing a store writes over (TestATableOfNumeralsOwnsThem).
var PlantOverwrittenKept bool

// releaseNumeral frees the numeral x of a table.
func releaseNumeral(tg *emit.Target, f *Func, out []Stmt, x V) []Stmt {
	fresh := func(ty string) V {
		f.Types = append(f.Types, ty)
		return V(len(f.Types) - 1)
	}
	p, ln, w, ok := fresh("ptr"), fresh("int"), fresh("int"), fresh("bool")
	return append(out,
		Stmt{Op: OStorage, Args: []V{x}, Res: []V{p}, FromTerm: true},
		Stmt{Op: OLen, Args: []V{x}, Res: []V{ln}, FromTerm: true},
		Stmt{Op: OConst, Lit: core.Int(int64(ElemBytes(tg, NumeralType(tg)))), Res: []V{w}, FromTerm: true},
		Stmt{Op: OCall, Name: "release-numeral", Args: []V{p, ln, w}, Res: []V{ok}, FromTerm: true})
}

// dropNumerals is a table of numerals' drop glue: each numeral it holds freed, before its own release.
func dropNumerals(tg *emit.Target, f *Func, out []Stmt, t V) []Stmt {
	fresh := func(ty string) V {
		f.Types = append(f.Types, ty)
		return V(len(f.Types) - 1)
	}
	i, n, done, x, one, next, i0, all, yes := fresh("int"), fresh("int"), fresh("bool"), fresh(NumeralType(tg)), fresh("int"), fresh("int"), fresh("int"), fresh("bool"), fresh("bool")
	turn := releaseNumeral(tg, f, []Stmt{{Op: OIndex, Args: []V{t, i}, Res: []V{x}, FromTerm: true}}, x)
	body := &Region{Params: []V{i}, Stmts: []Stmt{
		{Op: OLen, Args: []V{t}, Res: []V{n}, FromTerm: true},
		{Op: OGe, Args: []V{i, n}, Res: []V{done}, FromTerm: true},
	}, T: TBranch, Cond: done,
		Then: &Region{Stmts: []Stmt{{Op: OConst, Lit: core.Bool(true), Res: []V{yes}, FromTerm: true}}, T: TBreak, Args: []V{yes}},
		Else: &Region{Stmts: append(turn,
			Stmt{Op: OConst, Lit: core.Int(1), Res: []V{one}, FromTerm: true},
			Stmt{Op: OAdd, Args: []V{i, one}, Res: []V{next}, FromTerm: true}), T: TContinue, Args: []V{next}},
	}
	return append(out,
		Stmt{Op: OConst, Lit: core.Int(0), Res: []V{i0}, FromTerm: true},
		Stmt{Op: OLoop, Args: []V{i0}, Res: []V{all}, Sub: []*Region{body}, FromTerm: true})
}

// dropNumeralsLast is the same of a table that others may have, a message's: whoever has it last ends its numerals.
func dropNumeralsLast(tg *emit.Target, f *Func, out []Stmt, t V) []Stmt {
	fresh := func(ty string) V {
		f.Types = append(f.Types, ty)
		return V(len(f.Types) - 1)
	}
	p, last := fresh("ptr"), fresh("bool")
	return append(out,
		Stmt{Op: OStorage, Args: []V{t}, Res: []V{p}, FromTerm: true},
		Stmt{Op: OCall, Name: aloneAt, Args: []V{p}, Res: []V{last}, FromTerm: true},
		Stmt{Op: OIf, Args: []V{last}, Sub: []*Region{{Stmts: dropNumerals(tg, f, nil, t), T: TYield}, {T: TYield}}, FromTerm: true})
}

// PlantNumbersUnasked ends a message's table's numerals without asking whether another has the table (TestAMessageHoldsATableOfNumbersPastTheWord: W11 refuses it).
var PlantNumbersUnasked bool

// checkNumerals is W11's part for them, re-derived from the IR: each numeral put in a table is owned and moved there, or the zero; what is read out of one is used before
// anything writes there; what f answers was not read out of one; and a numeral is freed only where a store writes over it at once, or by its table's drop glue.
func (c *relCtx) checkNumerals(owned func(V) bool) error {
	if !c.f.numTables || PlantNumeralsUnowned {
		return nil
	}
	find := c.classes()
	puts := c.numPuts()
	two := twice(puts)
	for _, p := range puts {
		if !c.zeroNumeral(p.a) && (!owned(p.a) || two[storedAt{a: p.a, at: p.at}]) {
			return fmt.Errorf("W11: %%%d is put in a table of numerals, and it is not the table's alone", p.a)
		}
	}
	writes := c.numWrites()
	es := append([]elemAt(nil), c.numRead...)
	sort.Slice(es, func(i, j int) bool { return es[i].res < es[j].res })
	for _, e := range es {
		if c.freed(e.res) {
			continue
		}
		if c.outlives(e.res, find, writes) {
			return fmt.Errorf("W11: %%%d was read out of a table of numerals and is used after the table may have been written", e.res)
		}
		for _, y := range yieldsOf(c.f.Body) {
			for _, v := range y.Args {
				if find(c.rootOf(v)) == find(e.res) {
					return fmt.Errorf("W11: %%%d was read out of a table of numerals and is answered, its caller's to free", e.res)
				}
			}
		}
	}
	var err error
	shared := c.shared()
	var last map[V]bool // the tables asked for, that nobody else has
	var in func(r *Region)
	in = func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OCall && s.Name == "release-numeral" && err == nil {
				if !c.freeAt(r, i) {
					err = fmt.Errorf("W11: a numeral is freed, and nothing writes over it or drops its table")
				} else if t := r.Stmts[i-4].Args[0]; !storesNext(r, i) && shared(t) && !last[c.rootOf(t)] {
					err = fmt.Errorf("W11: %%%d's numbers are ended by one that is not asked whether another has the table", t)
				}
			}
			if s.Op == OIf {
				if a := c.defOf[s.Args[0]]; a != nil && a.Op == OCall && a.Name == aloneAt {
					if p := c.defOf[a.Args[0]]; p != nil && p.Op == OStorage {
						was := last
						last = map[V]bool{c.rootOf(p.Args[0]): true}
						in(s.Sub[0])
						last = was
						in(s.Sub[1])
						continue
					}
				}
			}
			for _, b := range s.Sub {
				in(b)
			}
		}
		if r.T == TBranch {
			in(r.Then)
			in(r.Else)
		}
	}
	in(c.f.Body)
	return err
}

// freed says e is read to be freed, and for nothing else.
func (c *relCtx) freed(e V) bool {
	us := c.users[e]
	for _, u := range us {
		if u == nil || u.Op != OStorage && u.Op != OLen || !u.FromTerm {
			return false
		}
	}
	return len(us) > 0
}

// freeAt says the freeing at statement i of r is a store's of the same place, at once after it, or a drop glue's, whose loop does nothing else.
func (c *relCtx) freeAt(r *Region, i int) bool {
	if i < 4 || r.Stmts[i-4].Op != OIndex || r.Stmts[i-3].Op != OStorage || r.Stmts[i-3].Args[0] != r.Stmts[i-4].Res[0] || r.Stmts[i].Args[0] != r.Stmts[i-3].Res[0] {
		return false
	}
	x := r.Stmts[i-4]
	if storesNext(r, i) {
		s := r.Stmts[i+1]
		return s.Args[0] == x.Args[0] && s.Args[1] == x.Args[1]
	}
	return i == 4 && r.T == TContinue && len(r.Stmts) == i+3 // the glue's turn
}

// storesNext says the freeing at statement i of r is a store's, and no drop glue's.
func storesNext(r *Region, i int) bool { return i+1 < len(r.Stmts) && r.Stmts[i+1].Op == OSet }
