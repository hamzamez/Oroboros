package ir

import (
	"fmt"
	"sort"

	"oroboros/core"
	"oroboros/emit"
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
					if c.borrowOf == nil {
						c.borrowOf = map[V]V{}
					}
					c.borrowOf[s.Res[0]] = c.rootOf(s.Args[0])
				}
			}
		}
	})
}

// PlantNumeralsUnowned keeps every numeral put in a table an escape: nothing a table of numerals holds is freed (TestATableOfNumeralsOwnsThem).
// PlantNumeralReadUnborrowed has a numeral read out as no one's, its table freed before its use.
// PlantNumeralPutUncopied puts a value in a table as it is, whoever owns it. PlantNumeralReadKept keeps a read past a store to its table.
var PlantNumeralsUnowned, PlantNumeralReadUnborrowed, PlantNumeralPutUncopied, PlantNumeralReadKept bool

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

// outlives says the borrow e of a table is used where its table may have been written since it was read.
func (c *relCtx) outlives(e V, find func(V) V, writes []storedAt) bool {
	tab := find(c.borrowOf[e])
	d := c.def[e]
	for _, w := range writes {
		if find(w.a) != tab && find(w.via) != tab || !c.under(d.r, w.at) || !(w.at != d && c.mayFollow(d.r, d, w.at)) {
			continue
		}
		for m := range c.uses {
			if find(m) != find(e) {
				continue
			}
			md := c.def[m].r
			for _, u := range c.uses[m] {
				if u.at != w.at && c.under(md, w.at) && c.mayFollow(md, w.at, u.at) {
					return true
				}
			}
		}
	}
	return false
}

// OwnNumerals keeps the invariant: it copies what is not a table's to take, and says how many copies it made.
func OwnNumerals(tg *emit.Target, f *Func) (int, error) {
	if !f.numTables || PlantNumeralsUnowned || !termRealized(tg, "release") {
		return 0, nil
	}
	name, err := natCallee(tg, "copy")
	if err != nil {
		return 0, err
	}
	fresh := func(ty string) V {
		f.Types = append(f.Types, ty)
		return V(len(f.Types) - 1)
	}
	n := 0
	for round := 0; round < 4; round++ {
		c := newRelCtx(tg, f)
		find := c.classes()
		owned := c.ownership()
		read := map[V]bool{} // the classes a read is in
		for _, e := range c.numRead {
			read[find(e.res)] = true
		}
		born := map[V]bool{}
		for v := range c.births {
			born[find(v)] = true
		}
		type at struct {
			r *Region
			i int
		}
		before := map[at][]Stmt{}
		argOf := map[at]map[V]V{} // the operand of a statement, or of a terminator, its copy
		copyAt := func(p at, v V) {
			if argOf[p] == nil {
				argOf[p] = map[V]V{}
			}
			if _, ok := argOf[p][v]; ok {
				return
			}
			w := fresh(NumeralType(tg))
			before[p] = append(before[p], Stmt{Op: OCall, Name: name, Args: []V{v}, Res: []V{w}, FromTerm: true})
			argOf[p][v] = w
		}
		after := map[V]V{} // a read whose every use is its copy's
		// a read used past a write of its table
		writes := c.numWrites()
		if !PlantNumeralReadKept {
			for _, e := range c.numRead {
				if c.outlives(e.res, find, writes) {
					after[e.res] = fresh(NumeralType(tg))
				}
			}
		}
		if len(after) == 0 {
			puts := c.numPuts()
			two := twice(puts)
			if !PlantNumeralPutUncopied {
				f.Walk(func(r *Region) {
					for i := range r.Stmts {
						s := &r.Stmts[i]
						switch {
						case s.Op == OSet && len(s.Args) == 3 && c.holdsNumerals(s.Args[0]):
							if v := s.Args[2]; !c.zeroNumeral(v) && !owned[c.rootOf(v)] {
								copyAt(at{r, i}, v)
							}
						case s.Op == OArray && c.holdsNumerals(s.Res[0]):
							for _, v := range s.Args {
								if !c.zeroNumeral(v) && (!owned[c.rootOf(v)] || two[storedAt{a: c.rootOf(v), at: loc{r, i}}]) {
									copyAt(at{r, i}, v)
								}
							}
						case s.Op == OTabulate && c.holdsNumerals(s.Res[0]):
							for _, y := range yieldsOf(s.Sub[0]) {
								for _, v := range y.Args {
									if !c.zeroNumeral(v) && !owned[c.rootOf(v)] {
										copyAt(at{y, len(y.Stmts)}, v)
									}
								}
							}
						}
					}
				})
			}
			// what the function answers, and a read that joins what is born here
			for _, y := range yieldsOf(f.Body) {
				for _, v := range y.Args {
					if c.table(v) && !c.holdsNumerals(v) && read[find(c.rootOf(v))] {
						copyAt(at{y, len(y.Stmts)}, v)
					}
				}
			}
			for _, e := range c.numRead {
				if !born[find(e.res)] {
					continue
				}
				for _, u := range c.uses[e.res] {
					if u.kind == useMove {
						copyAt(at{u.at.r, u.at.i}, e.res)
					}
				}
			}
		}
		if len(after) == 0 && len(before) == 0 {
			return n, nil
		}
		rename := func(v V) V {
			if w, ok := after[v]; ok {
				return w
			}
			return v
		}
		roots := func(p at, v V) V {
			if m := argOf[p]; m != nil {
				if w, ok := m[v]; ok {
					return w
				}
				if w, ok := m[c.rootOf(v)]; ok { // a π's name of what is copied
					return w
				}
			}
			return v
		}
		f.Walk(func(r *Region) {
			var out []Stmt
			for i := range r.Stmts {
				s := r.Stmts[i]
				p := at{r, i}
				out = append(out, before[p]...)
				if len(argOf[p]) > 0 {
					s.Args = append([]V(nil), s.Args...)
					for j := range s.Args {
						if s.Op != OSet || j == 2 {
							s.Args[j] = roots(p, s.Args[j])
						}
					}
				}
				for j := range s.Args {
					s.Args[j] = rename(s.Args[j])
				}
				out = append(out, s)
				for _, v := range s.Res {
					if w, ok := after[v]; ok {
						out = append(out, Stmt{Op: OCall, Name: name, Args: []V{v}, Res: []V{w}, FromTerm: true})
						n++
					}
				}
			}
			p := at{r, len(r.Stmts)}
			out = append(out, before[p]...)
			for j, a := range r.Args {
				r.Args[j] = rename(roots(p, a))
			}
			for j := range r.Pis {
				r.Pis[j].Of, r.Pis[j].Other = rename(r.Pis[j].Of), rename(r.Pis[j].Other)
			}
			r.Cond = rename(r.Cond)
			r.Stmts = out
		})
		for _, b := range before {
			n += len(b)
		}
	}
	return n, fmt.Errorf("%s: a table of numerals does not come to own them (ir/ownnum.go)", f.Name)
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
	c.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OCall && s.Name == "release-numeral" && err == nil && !c.freeAt(r, i) {
				err = fmt.Errorf("W11: a numeral is freed, and nothing writes over it or drops its table")
			}
		}
	})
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
	if i+1 < len(r.Stmts) && r.Stmts[i+1].Op == OSet {
		s := r.Stmts[i+1]
		return s.Args[0] == x.Args[0] && s.Args[1] == x.Args[1]
	}
	return i == 4 && r.T == TContinue && len(r.Stmts) == i+3 // the glue's turn
}
