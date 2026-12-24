package ir

import (
	"slices"

	"github.com/hamzamez/oroboros/emit"
)

// A TEXT WITH A SECOND OWNER (docs/ownership-research.md §6, step 4). A table of texts gives its words back where every word put in it was made here and moved in (containStrings). A word that is read
// after, or put in twice, or another table's, or a literal, is not, and then none of the table's words was given back.
//
// `share` is contraction: s' = share(s) is s's own text with one owner more, so what it means is the identity, and in the logic it makes a value, as a copy's result is one (Reynolds 2002; Boyland 2003). It
// stands before each put of a word that is not the table's alone. Every word is then made here and moved in, and no rule of ownership changes. Whoever ends a text that may have been shared asks the count
// (`release-text`, targets/llvm/shares.oro), and the last gives the storage back.
//
// It is made where it buys something: in a table that is given back, and into which a word made here is put. Which tables those are is asked of a clone with the shares made, as the copies are (worthIt).

// PlantNoShare makes none: a table of a word twice gives back neither (TestATableSharesItsWords).
var PlantNoShare bool

// PlantSharedReleased gives a shared text back without asking who else has it (TestATableSharesItsWords: W11 refuses it).
var PlantSharedReleased bool

// PlantShareAlways makes a share for every table, given back or not (TestAShareIsMadeWhereItBuys).
var PlantShareAlways bool

// PlantNoShareOfKeys leaves a map's keys as they were: one key a program reads after, or a literal's, and none is given back (TestAMapSharesItsKeys).
var PlantNoShareOfKeys bool

const (
	shareName   = "share"
	releaseText = "release-text"
)

// put is a word put in a table of texts at a place, and that table's class.
type put struct {
	storedAt
	cls V
}

// Share makes the shares f's tables of texts owe, and says how many.
func Share(tg *emit.Target, f *Func) int {
	if PlantNoShare || !termRealized(tg, shareName) || !Textual(tg) {
		return 0
	}
	c := newRelCtx(tg, f)
	ps := c.owedShares()
	if len(ps) == 0 {
		return 0
	}
	if !PlantShareAlways {
		if ps = c.boughtShares(ps); len(ps) == 0 {
			return 0
		}
	}
	insertShares(f, c, ps)
	f.facts = nil
	return len(ps)
}

// owedShares are the puts of a word that is not its table's alone, in each class of tables into which one made here is put too.
func (c *relCtx) owedShares() []put {
	find := c.classes()
	made := c.madeHere()
	theirs := map[V]bool{}
	for v := range c.unknownFill {
		theirs[find(c.rootOf(v))] = true
	}
	bytes := c.asBytes(find)
	stored := slices.Clone(c.stored)
	if !PlantNoShareOfKeys {
		stored = append(stored, c.keyed...) // a map's keys, each an address put in a cell of its table
	}
	for _, st := range stored {
		if bytes[find(st.a)] {
			theirs[find(c.rootOf(st.via))] = true
		}
	}
	mine, times := map[V]bool{}, map[storedAt]int{}
	for _, st := range stored {
		if (c.births[st.a] || made(st.a)) && !c.emptyLiteral(st.a) {
			mine[find(c.rootOf(st.via))] = true
		}
		times[storedAt{a: st.a, at: st.at}]++
	}
	var out []put
	for _, st := range stored {
		cls := find(c.rootOf(st.via))
		if !mine[cls] || theirs[cls] || c.emptyLiteral(st.a) {
			continue
		}
		alone := (c.births[st.a] || made(st.a)) && times[storedAt{a: st.a, at: st.at}] == 1 && !c.loopBetween(c.def[st.a].r, st.at)
		for _, u := range c.uses[st.a] {
			alone = alone && (u.at == st.at || u.kind == useBorrow && !c.mayFollow(c.def[st.a].r, st.at, u.at))
		}
		if !alone {
			out = append(out, put{st, cls})
		}
	}
	return out
}

// asBytes are the classes of tables that enter or leave f as bytes and not as text: whoever is at the other side ends them as a table, and asks no count, so no text of theirs is given a share.
func (c *relCtx) asBytes(find func(V) V) map[V]bool {
	is := map[V]bool{}
	see := func(vs []V) {
		for _, v := range vs {
			if c.table(v) && !isString(c.f.Types[v]) {
				is[find(c.rootOf(v))] = true
			}
		}
	}
	see(c.f.Params)
	for _, y := range yieldsOf(c.f.Body) {
		see(y.Args)
	}
	c.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OCall && c.tg.Prims.At(s.Name).Program {
				see(s.Args)
				see(s.Res)
			}
		}
	})
	return is
}

// boughtShares keeps those of the tables that give their words back once every share is made.
func (c *relCtx) boughtShares(ps []put) []put {
	g := c.f.Clone()
	of := map[*Region]*Region{}
	var fr, gr []*Region
	c.f.Walk(func(r *Region) { fr = append(fr, r) })
	g.Walk(func(r *Region) { gr = append(gr, r) })
	for i := range fr {
		of[fr[i]] = gr[i]
	}
	moved := slices.Clone(ps)
	for i := range moved {
		moved[i].at.r = of[moved[i].at.r]
	}
	insertShares(g, c, moved)
	c2 := newRelCtx(c.tg, g)
	owned := c2.ownership()
	drops := c2.drops(func(v V) bool { return owned[v] })
	var out []put
	for _, p := range ps {
		if v := c2.rootOf(p.via); owned[v] && drops[v] != 0 {
			out = append(out, p)
		}
	}
	return out
}

// insertShares gives each put a share of its word, made just before it.
func insertShares(f *Func, c *relCtx, ps []put) {
	before := map[loc][]Stmt{}
	for _, p := range ps {
		args, from := p.at.r.Args, 0
		if p.at.i < len(p.at.r.Stmts) {
			s := &p.at.r.Stmts[p.at.i]
			args = s.Args
			if s.Op == OSet {
				from = 2 // the value stored, and not the table or the index
			}
		}
		for j := from; j < len(args); j++ {
			if c.rootOf(args[j]) != p.a || !isString(f.Types[args[j]]) {
				continue
			}
			w := V(len(f.Types))
			f.Types = append(f.Types, "string")
			before[p.at] = append(before[p.at], Stmt{Op: OCall, Name: shareName, Args: []V{args[j]}, Res: []V{w}, FromTerm: true})
			args[j] = w
			break // one put, one share: a word put twice at one place is two puts
		}
	}
	insertAt(before)
}

// insertAt puts each place's statements before it.
func insertAt(before map[loc][]Stmt) {
	rs := map[*Region]bool{}
	for at := range before {
		rs[at.r] = true
	}
	for r := range rs {
		var out []Stmt
		for i := 0; i <= len(r.Stmts); i++ {
			out = append(out, before[loc{r, i}]...)
			if i < len(r.Stmts) {
				out = append(out, r.Stmts[i])
			}
		}
		r.Stmts = out
	}
}

// shared says, of each text of f, whether one other than its owner here may have it: given a share here, or given to or by a function of the program's, which may give it one.
func (c *relCtx) shared() func(V) bool {
	find := c.classes()
	is := map[V]bool{}
	c.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall || s.Name != shareName && !c.tg.Prims.At(s.Name).Program {
				continue
			}
			for _, v := range append(slices.Clone(s.Args), s.Res...) {
				if isString(c.f.Types[v]) { // by the name it goes by there: its bytes alone, given away, are given no share (asBytes)
					is[find(c.rootOf(v))] = true
				}
			}
		}
	})
	return func(v V) bool { return is[find(c.rootOf(v))] }
}
