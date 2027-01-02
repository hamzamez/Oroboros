package ir

import (
	"fmt"
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A TEXT WITH A SECOND OWNER (docs/ownership-research.md §6, step 4). A table of texts gives its words back where every word put in it was made here and moved in (containStrings). A word that is read
// after, or put in twice, or another table's, or a literal, is not, and then none of the table's words was given back.
//
// `share` is contraction: s' = share(s) is s's own text with one owner more, so what it means is the identity, and in the logic it makes a value, as a copy's result is one (Reynolds 2002; Boyland 2003). It
// stands before each put of a word that is not the table's alone. Every word is then made here and moved in, and no rule of ownership changes. Whoever ends a text that may have been shared asks the count
// (`release-text`, targets/llvm/shares.oro), and the last gives the storage back.
//
// It is made where it buys something: in a table into which a word made here is put. A table of literals alone, or of another's words, owes nobody anything.

// PlantNoShare makes none: a table of a word twice gives back neither (TestATableSharesItsWords).
var PlantNoShare bool

// PlantSharedReleased gives a shared text back without asking who else has it (TestATableSharesItsWords: W11 refuses it).
var PlantSharedReleased bool

// PlantNoShareOfKeys leaves a map's keys as they were: one key a program reads after, or a literal's, and none is given back (TestAMapSharesItsKeys).
var PlantNoShareOfKeys bool

// PlantSortShares makes the shares of a table whose words are moved about in it too (TestAShareIsMadeWhereItBuys).
var PlantSortShares bool

// PlantMovedByItsClass takes a word for one moved about in its table where a join has it beside one read there, as before: `t = array { a, … }; loop z = a { …; again(t[2]) }` never gave a back (TestAShareIsMadeWhereItBuys).
var PlantMovedByItsClass bool

const (
	shareName   = "share"
	shareTable  = "share-table"
	releaseText = "release-text"
	releaseWord = "release-word"
	releaseKey  = "release-key"

	releaseWords     = "release-strings"
	releaseWordsLast = "release-strings-last"
	aloneAt          = "alone"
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
	// EACH OF THE THREE MAY MAKE A TABLE ONE THAT OWNS ITS WORDS, and what is read out of it then owes a share that none of them had asked: where it is used after a store (W11 refused the program), and where it is
	// put in a table that outlives it (a body was opened that stands). Each adds shares and takes none away, so they come to an end.
	n := 0
	for {
		k := 0
		if n == 0 || !PlantPutsAskedOnce {
			k = sharePuts(tg, f)
		}
		k += shareReads(tg, f)
		j := shareJoins(tg, f)
		if n += k + j; k+j == 0 || PlantJoinsSharedLast || PlantPutsAskedOnce && j == 0 {
			break
		}
	}
	return n + copySent(tg, f) + shareSent(tg, f) + shareAnswers(tg, f)
}

// PlantJoinsSharedLast asks nothing more once the joins have their shares, as before (TestAReadIsSharedOnceItsTableOwns).
var PlantJoinsSharedLast bool

// PlantPutsAskedOnce asks what is put in a table before the joins have their shares and not after, as before (TestAnAnsweredTableKeepsItsWords: W11 refuses the body, and it is opened).
var PlantPutsAskedOnce bool

func sharePuts(tg *emit.Target, f *Func) int {
	c := newRelCtx(tg, f)
	ps := c.owedShares()
	if len(ps) == 0 {
		return 0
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
	// A TABLE WHOSE OWN WORDS ARE MOVED ABOUT IN IT, `t[i] := t[j]`, a sort's, is left as it is: a share at each move and an end at each store would be two searches of the count for what changes no owner. Its
	// words were not given back before either.
	sent := c.wordsSent(find)
	for _, st := range stored { // one that outlives who lent it a word likewise
		if c.holdsPast(st) {
			sent[find(c.rootOf(st.via))] = true
		}
	}
	if !PlantSortShares {
		for _, st := range stored {
			cls := find(c.rootOf(st.via))
			if sent[cls] {
				continue // such a table owns every word in it, so those moved about in it are shared
			}
			came := c.cameFrom(st.a)
			for _, e := range c.elemRead {
				if find(c.rootOf(e.tab)) == cls && (came[e.res] || PlantMovedByItsClass && find(e.res) == find(st.a)) && !c.intoAnother(st, e.tab) {
					theirs[cls] = true
				}
			}
		}
	}
	mine, times := sent, map[storedAt]int{}
	for _, st := range stored {
		if (c.births[st.a] || made(st.a)) && !c.nobodys(st.a) {
			mine[find(c.rootOf(st.via))] = true
		}
		times[storedAt{a: st.a, at: st.at}]++
	}
	var out []put
	for _, st := range stored {
		cls := find(c.rootOf(st.via))
		if !mine[cls] || theirs[cls] || c.nobodys(st.a) {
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
	return c.lastMoves(out, made, func(st storedAt) bool { return times[storedAt{a: st.a, at: st.at}] == 1 })
}

// lastMoves leaves out the last put of a text made here, where each one before it takes a share: n puts are n words that hold it, the one it was made with and n − 1 shares, and what is put last hands the first over. Every other use of
// it then comes before, an earlier put only lending it to its share. PlantLastPutUnordered asks no order of the puts; PlantLastPutShares shares at each, as before.
func (c *relCtx) lastMoves(ps []put, made func(V) bool, once func(storedAt) bool) []put {
	if PlantLastPutShares {
		return ps
	}
	shared := map[V]map[loc]bool{}
	for _, p := range ps {
		if shared[p.a] == nil {
			shared[p.a] = map[loc]bool{}
		}
		shared[p.a][p.at] = true
	}
	var out []put
	for _, p := range ps {
		last := len(shared[p.a]) > 1 && isString(c.f.Types[p.a]) && (c.births[p.a] || made(p.a)) && once(p.storedAt) && !c.loopBetween(c.def[p.a].r, p.at)
		for _, u := range c.uses[p.a] {
			if u.at == p.at {
				continue
			}
			before := !c.mayFollow(c.def[p.a].r, p.at, u.at)
			if shared[p.a][u.at] { // a put in another arm is not before this one, and each would be the last
				before = before && c.mayFollow(c.def[p.a].r, u.at, p.at)
			} else {
				before = before && u.kind == useBorrow
			}
			last = last && (before || PlantLastPutUnordered && shared[p.a][u.at])
		}
		if !last {
			out = append(out, p)
		}
	}
	return out
}

// PlantLastPutShares and PlantLastPutUnordered: lastMoves (TestTheLastPutIsAMove).
var PlantLastPutShares, PlantLastPutUnordered bool

// intoAnother is whether st fills a fresh table and from is not that one: a list that grows, `t := array { if i < n { t[i] } else { "" } : … }`, copies its words out of one table into another, and moves none about in
// either. The two go by one name afterwards, the loop's, and were taken for one, so that no text of such a list was given back.
func (c *relCtx) intoAnother(st storedAt, from V) bool {
	if PlantGrownIsMovedAbout {
		return false
	}
	if c.fresh == nil {
		c.fresh = map[*Region]freshAt{}
		c.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == ONew && len(s.Res) == 1 && isString(elemOf(c.f.Types[s.Res[0]])) {
					if l := fillLoop(c.f, s); l != nil {
						inside := map[*Region]bool{}
						(&Func{Body: l.Sub[0]}).Walk(func(b *Region) { inside[b] = true })
						for b := range inside {
							c.fresh[b] = freshAt{s.Res[0], inside}
						}
					}
				}
			}
		})
	}
	in, ok := c.fresh[st.at.r]
	root := c.rootOf(from)
	return ok && root != in.b && !in.inside[c.def[root].r]
}

// freshAt is the table a loop fills, and that loop's regions.
type freshAt struct {
	b      V
	inside map[*Region]bool
}

// PlantGrownIsMovedAbout takes a list that grows for a table whose words are moved about in it, as before (TestATableThatGrowsGivesItsWordsBack: they are lost).
var PlantGrownIsMovedAbout bool

// cameFrom are the values v may be: itself, and what the joins it is read out of were given.
func (c *relCtx) cameFrom(v V) map[V]bool {
	is, todo := map[V]bool{v: true}, []V{v}
	for len(todo) > 0 {
		v, todo = todo[len(todo)-1], todo[:len(todo)-1]
		for _, w := range append(slices.Clone(c.edges[v]), c.rootOf(v)) {
			if !is[w] {
				is[w] = true
				todo = append(todo, w)
			}
		}
	}
	return is
}

// A JOIN OF A TEXT MADE HERE WITH ONE THAT IS ANOTHER'S TOO, `case m[k] { 'some(s) -> s; 'none -> "a" ++ x }`, a table's word on one path: each text that is not the join's alone is given a share where it is
// handed over, as one put in a table is, and the join then owns what it has on every path. A literal needs none (literal.go), and a join in which nothing is made here gets none: it borrows.
func shareJoins(tg *emit.Target, f *Func) int {
	if PlantJoinUnshared {
		return 0
	}
	c := newRelCtx(tg, f)
	find := c.classes()
	bytes := c.asBytes(find)
	made, some := c.madeHere(), c.someMade()
	for v := range c.outlivers() {
		some[v] = true
	}
	var ps []put
	for _, v := range sorted(c.uses) {
		if c.def[v].r == nil && (PlantParameterUnshared || !slices.Contains(f.Params, v)) {
			continue // what a caller gave is the caller's, and is made nowhere here
		}
		times := map[loc]int{}
		for _, u := range c.uses[v] {
			if u.kind == useMove {
				times[u.at]++
			}
		}
		for _, u := range c.uses[v] {
			if u.kind != useMove || u.to < 0 || !isString(f.Types[u.to]) || !some[u.to] || bytes[find(u.to)] || c.literalInto(u.to, v) {
				continue
			}
			alone := made(v) && times[u.at] == 1 && !c.loopBetween(c.def[v].r, u.at)
			for _, o := range c.uses[v] {
				alone = alone && (o.at == u.at || !c.mayFollow(c.def[v].r, u.at, o.at))
			}
			if !alone {
				ps = append(ps, put{storedAt{v, u.to, u.at}, find(u.to)})
			}
		}
	}
	if len(ps) == 0 {
		return 0
	}
	insertShares(f, c, ps)
	f.facts = nil
	return len(ps)
}

// PlantParameterUnshared gives a parameter no share where it joins a text made here, as before: that one was then nobody's (TestWhatABodyAnswersIsItsCallers: it leaks).
var PlantParameterUnshared bool

// A JOIN THAT OUTLIVES WHO LENDS IT A WORD HAS IT FOR ITS OWN: `loop last = "" { …; t = words(i); again(t[0]) }` reads a word of a round's table in the next round, when that table is gone. The table could end nowhere, and W11 refused
// the program. outlivers are such joins: those a lent word reaches that are there where its owner is not yet.
func (c *relCtx) outlivers() map[V]bool {
	is := map[V]bool{}
	if PlantOutlivedUnshared {
		return is
	}
	for b, owners := range c.borrowOf {
		for _, w := range c.onward(b)[1:] {
			if slices.ContainsFunc(owners, func(o V) bool { return c.thereBefore(w, o) }) {
				is[w] = true
			}
		}
	}
	return is
}

// thereBefore is whether w is there where o is not yet: made elsewhere, or before it, a loop's variable.
func (c *relCtx) thereBefore(w, o V) bool {
	d := c.def[o]
	if d.r == nil || c.def[w].r == nil {
		return false
	}
	at := c.chain(c.def[w])
	k := depth(at, d.r)
	return k < 0 || at[k].i < d.i
}

// AND SO DOES A TABLE THAT OUTLIVES WHO LENDS IT A WORD: `names[i] := p[1]`, p a round's own table and names the loop's. With no word made here put in it, names was one that owes nobody anything, and read
// after the loop it read what p had given back (W11, text-out-of-a-table-in-a-loop). holdsPast is whether st's table, by any name it has from there on, is there where who lent it the word is not.
func (c *relCtx) holdsPast(st storedAt) bool {
	owners := c.borrowOf[st.a]
	if len(owners) == 0 || PlantPutPastItsOwner {
		return false
	}
	return slices.ContainsFunc(c.onward(st.via), func(w V) bool {
		return slices.ContainsFunc(owners, func(o V) bool { return c.thereBefore(w, o) || c.answered(w) && c.def[o].r != nil && !c.answered(o) })
	})
}

// answered is whether v is what the function answers, on some way through it: whoever called has it when every table made here is given back.
func (c *relCtx) answered(v V) bool {
	if PlantAnsweredEndsHere {
		return false
	}
	if c.answers == nil {
		c.answers = map[V]bool{}
		for _, y := range yieldsOf(c.f.Body) {
			for _, a := range y.Args {
				c.answers[c.rootOf(a)] = true
			}
		}
	}
	return c.answers[c.rootOf(v)]
}

// PlantAnsweredEndsHere has a table a function answers end with those made in it, as before (TestAnAnsweredTableKeepsItsWords: W11 refuses the body, and it is opened).
var PlantAnsweredEndsHere bool

// PlantPutPastItsOwner gives a table that outlives its words' owner none of them, as before (TestATableKeepsAWordOfARoundsTable: W11 refuses the program).
var PlantPutPastItsOwner bool

// PlantOutlivedUnshared gives such a join no share, as before (TestAWordOutlivesItsTable: W11 refuses the program).
var PlantOutlivedUnshared bool

// A TEXT PUT IN A MESSAGE IS THE MESSAGE'S (modes.go), so one that is another's too, a table's, a caller's, or read after, is given a share where it is sent. A literal needs none.
//
// A TABLE'S SHARE IS A STATEMENT AND NO VALUE: `share-table(storage t)`, just before the message it is for, gives t's storage one owner more, and the message is that owner (sharesBefore). A table a constant holds is asked for one too, since
// the count says it is nobody's.
func shareSent(tg *emit.Target, f *Func) int {
	if PlantSentUnshared || !ownMessages(tg) || !HasProcesses(f) {
		return 0
	}
	c := newRelCtx(tg, f)
	made, owned := c.madeHere(), c.ownership()
	var ps []put
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if n, _ := opOf(s); n == "" {
				continue
			}
			at, times := loc{r, i}, map[V]int{}
			for _, a := range s.Args {
				if c.sendable(a) && !c.nobodys(c.rootOf(a)) {
					times[c.rootOf(a)]++
				}
			}
			for _, v := range sorted(times) {
				// a table chosen between one made each round and one made before the loop is made here on every path, and is not this function's to give
				alone := made(v) && (owned[v] || isString(f.Types[v]) || PlantMadeIsGiven) && c.def[v].r != nil && !c.loopBetween(c.def[v].r, at)
				for _, u := range c.uses[v] {
					alone = alone && (u.at == at || u.kind != useEscape && !c.mayFollow(c.def[v].r, at, u.at))
				}
				if PlantTableSentTwice && !isString(f.Types[v]) {
					alone = made(v)
				}
				n := times[v]
				if alone {
					n--
				}
				for range n {
					ps = append(ps, put{storedAt{v, -1, at}, -1})
				}
			}
		}
	})
	if len(ps) == 0 {
		return 0
	}
	insertShares(f, c, ps)
	f.facts = nil
	return len(ps)
}

// CheckSent is W11 of what is sent: a text given to a message is a literal, or the function's own, given once and read by nothing after.
func CheckSent(tg *emit.Target, f *Func) error {
	if !ownMessages(tg) || !HasProcesses(f) {
		return nil
	}
	c := newRelCtxOf(tg, f, true)
	owned, find := c.ownership(), c.classes()
	var err error
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if n, _ := opOf(s); n == "" {
				continue
			}
			seen := map[V]bool{}
			shares := c.sharesBefore(r, i)
			for _, a := range s.Args {
				v := c.rootOf(a)
				if !c.sendable(a) || c.nobodys(v) {
					continue
				}
				if c.holdsWords(a) && !c.ownWords(a, find) {
					err = fmt.Errorf("W11: %%%d is given to %s, and a word in it may be another's", v, core.ShowName(s.Name))
				}
				if shares[v] > 0 {
					shares[v]--
					continue
				}
				if !owned[v] || seen[v] {
					err = fmt.Errorf("W11: %%%d is given to %s, and is not this function's own to give once", v, core.ShowName(s.Name))
				} else {
					seen[v] = true
				}
			}
		}
	})
	return err
}

// PlantMadeIsGiven gives a message every table made here, whether or not it is the function's to give (TestATableOfTextsInAMessageIsGivenBack: W11 refuses the program).
var PlantMadeIsGiven bool

// PlantSentUnshared gives it none (TestWhatAMessageHoldsIsGivenBack: W11 refuses it).
var PlantSentUnshared bool

// PlantJoinUnshared gives such a text none, as before (TestATextOrALiteralIsGivenBack).
var PlantJoinUnshared bool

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
				p := c.tg.Prims.At(s.Name)
				for j, a := range s.Args { // what it is lent it reads and gives back, and nobody ends it there
					if p.Left(j) != emit.LeftBack || PlantLentBytesLeave {
						see([]V{a})
					}
				}
				see(s.Res)
			}
		}
	})
	return is
}

// PlantLentBytesLeave takes a text whose bytes a function of the program is lent for one that function may end (TestAWordReadByItsBytes: it is never given back).
var PlantLentBytesLeave bool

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
			if c.rootOf(args[j]) != p.a {
				continue
			}
			if !isString(f.Types[args[j]]) {
				if c.sendable(args[j]) {
					q, ok := V(len(f.Types)), V(len(f.Types)+1)
					f.Types = append(f.Types, "ptr", "bool")
					before[p.at] = append(before[p.at], Stmt{Op: OStorage, Args: []V{args[j]}, Res: []V{q}, FromTerm: true}, Stmt{Op: OCall, Name: shareTable, Args: []V{q}, Res: []V{ok}, FromTerm: true})
					break
				}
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

// sharesBefore are the tables given an owner more just before statement i of r, for the message there, and how many times.
func (c *relCtx) sharesBefore(r *Region, i int) map[V]int {
	is := map[V]int{}
	for k := i - 1; k > 0; k-- {
		s := &r.Stmts[k]
		if s.Op == OCall && s.Name == shareName {
			continue // a text's, for the same message
		}
		st := &r.Stmts[k-1]
		if s.Op != OCall || s.Name != shareTable || len(s.Args) != 1 || st.Op != OStorage || len(st.Res) != 1 || st.Res[0] != s.Args[0] {
			break
		}
		is[c.rootOf(st.Args[0])]++
		k--
	}
	return is
}

// PlantTableSentTwice takes every table made here for its message's alone (TestWhatAMessageHoldsIsGivenBack: W11 refuses it).
var PlantTableSentTwice bool

// unmade are the tables the call s answers that its function does not make on every path. A TABLE A FUNCTION DOES NOT MAKE ON EVERY PATH MAY BE THE ZERO, the storage of a slot no tag selects, which lies in the program's image and is
// nobody's, as a literal is (literal.go). A function that hands one on says so of its own answer (answersMade): or its caller, two calls from the zero, gives the image back.
func (c *relCtx) unmade(s *Stmt) (out []V) {
	p := c.tg.Prims.At(s.Name)
	if s.Op != OCall || !p.Program || PlantZeroGivenBack && !c.w11 {
		return nil
	}
	for k, v := range s.Res {
		if c.table(v) && !isString(c.f.Types[v]) && k < len(p.Made) && !p.Made[k] {
			out = append(out, v)
		}
	}
	return out
}

// PlantZeroHandedOnIsMade has a function that answers what another did say that it made it, as before (TestAnAnsweredZeroIsNobodysTwoCallsAway).
var PlantZeroHandedOnIsMade bool

// PlantZeroGivenBack gives back as made what a call answers in a slot its tag may not select, the zero in the program's image (TestAnAnsweredZeroIsNobodys: W11 refuses it).
var PlantZeroGivenBack bool

// shared says, of each text of f, whether one other than its owner here may have it: given a share here, or given to or by a function of the program's, which may give it one.
func (c *relCtx) shared() func(V) bool {
	find := c.classes()
	is := map[V]bool{}
	if c.f.Process && c.messagesOwn() && !(PlantBegunWithAlone && !c.w11) {
		for _, p := range c.f.Params { // whoever began the process may have given a share, or a literal
			if c.sendable(p) {
				is[find(p)] = true
			}
		}
	}
	mine := c.messagesOwn()
	c.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall {
				continue
			}
			if p := c.tg.Prims.At(s.Name); mine && p.Kind == emit.ProcessKind {
				for _, v := range append(slices.Clone(s.Args), s.Res...) {
					if c.sendable(v) {
						is[find(c.rootOf(v))] = true
					}
				}
			}
			if s.Op != OCall || s.Name != shareName && !c.tg.Prims.At(s.Name).Program && c.tg.Prims.At(s.Name).Kind != emit.ProcessKind {
				continue
			}
			for _, v := range c.unmade(s) {
				is[find(c.rootOf(v))] = true
			}
			for _, v := range append(slices.Clone(s.Args), s.Res...) {
				if isString(c.f.Types[v]) { // by the name it goes by there: its bytes alone, given away, are given no share (asBytes)
					is[find(c.rootOf(v))] = true
				}
			}
		}
	})
	if PlantLiteralUnasked && !c.w11 {
		return func(v V) bool { return is[find(c.rootOf(v))] }
	}
	for v, from := range c.edges {
		for _, s := range from {
			if c.literalInto(v, s) {
				is[find(v)] = true
			}
		}
	}
	return func(v V) bool { return is[find(c.rootOf(v))] }
}

// PlantBegunWithAlone takes a text a process is begun with for one no other has, a literal too (TestWhatAMessageHoldsIsGivenBack).
var PlantBegunWithAlone bool

// WHAT A STORE WRITES OVER is ended by it, in a table that owns its words, and a word read out of the table is the table's: so one that is read after its place may have been written is made its own first,
// by a share at the read (the numerals' rule, OwnNumerals, a share where they take a copy). `s = b[1]; b[1] := other; print(s)`.

// PlantWordReadKept keeps such a read the table's (TestAStoreEndsTheWordItReplaces: W11 refuses it). PlantOverwrittenWordKept ends nothing at a store, as before (the same).
// PlantAnyWordEnded ends what a store replaces in any table of texts, a literal or another's (the same: W11 refuses it).
var PlantWordReadKept, PlantOverwrittenWordKept, PlantAnyWordEnded bool

// endsWords are the classes of tables that give their words back, and whose every place holds one where a store may write over it: a buffer whose fill nothing reads
// begins as storage of any contents, and the loop that fills it (fill.go) ends nothing.
func (c *relCtx) endsWords() map[V]bool {
	owned := c.ownership()
	drops := c.drops(func(v V) bool { return owned[v] })
	find := c.classes()
	is := map[V]bool{}
	for v, n := range drops {
		if n == -1 && owned[v] {
			is[find(v)] = true
		}
	}
	c.fills = map[*Region]bool{}
	c.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != ONew || len(s.Store) == 0 {
				continue
			}
			if a := c.defOf[s.Store[0]]; a != nil && a.Name == "alloc" {
				continue
			}
			l := fillLoop(c.f, s)
			if l == nil {
				delete(is, find(c.rootOf(s.Res[0])))
				continue
			}
			(&Func{Body: l.Sub[0]}).Walk(func(b *Region) { c.fills[b] = true })
		}
	})
	return is
}

// wordWrites are the stores into those tables.
func (c *relCtx) wordWrites(ends map[V]bool, find func(V) V) []storedAt {
	var out []storedAt
	c.f.Walk(func(r *Region) {
		if c.fills[r] {
			return
		}
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OSet && len(s.Args) == 3 && ends[find(c.rootOf(s.Args[0]))] {
				out = append(out, storedAt{c.rootOf(s.Args[0]), s.Res[0], loc{r, i}})
			}
		}
	})
	return out
}

func shareReads(tg *emit.Target, f *Func) int {
	if PlantWordReadKept || PlantOverwrittenWordKept {
		return 0
	}
	c := newRelCtx(tg, f)
	if len(c.elemRead) == 0 || len(c.strOwns) == 0 {
		return 0
	}
	find := c.classes()
	c.endsWords() // which finds the loops that fill
	writes := c.wordWrites(c.strOwns, find)
	after := map[V]V{} // a read whose every use is its share's
	n := len(f.Types)
	for _, e := range c.elemRead {
		if len(writes) > 0 && c.outlives(e.res, find, writes) {
			after[e.res] = V(n + len(after))
		}
	}
	if len(after) == 0 {
		return 0
	}
	f.Types = append(f.Types, slices.Repeat([]string{"string"}, len(after))...)
	renamed(f, after, func(v, w V) Stmt { return Stmt{Op: OCall, Name: shareName, Args: []V{v}, Res: []V{w}, FromTerm: true} })
	f.facts = nil
	return len(after)
}

// endOverwritten ends the word each store into such a table replaces, just before it.
func endOverwritten(tg *emit.Target, f *Func) {
	if PlantOverwrittenWordKept || PlantNoShare || !termRealized(tg, releaseWord) || !Textual(tg) {
		return
	}
	c := newRelCtx(tg, f)
	if len(c.strOwns) == 0 && !PlantAnyWordEnded {
		return
	}
	find := c.classes()
	ends := c.endsWords()
	f.Walk(func(r *Region) {
		if c.fills[r] {
			return
		}
		var out []Stmt
		for _, s := range r.Stmts {
			if s.Op == OSet && len(s.Args) == 3 && (ends[find(c.rootOf(s.Args[0]))] || PlantAnyWordEnded && isString(f.Types[s.Args[2]])) && !(s.FromTerm && emptyText(c.defOf[s.Args[2]])) { // not the fill of a fresh table
				fresh := func(ty string) V { f.Types = append(f.Types, ty); return V(len(f.Types) - 1) }
				old, b := fresh("string"), fresh("array int 0 255")
				out = append(out,
					Stmt{Op: OIndex, Args: []V{s.Args[0], s.Args[1]}, Res: []V{old}, FromTerm: true},
					Stmt{Op: OCall, Name: "llvm/str.utf8", Args: []V{old}, Res: []V{b}, FromTerm: true})
				out = giveUp(f, out, releaseWord, b, Stmt{Op: OConst, Lit: core.Int(1), FromTerm: true})
			}
			out = append(out, s)
		}
		r.Stmts = out
	})
}

// A KEY TAKEN OUT OF ITS MAP is ended there, in a map that gives its keys back, where no text that is the map's is used after. The map's removal answers the key's address and has the statement `release-key` with it
// (maps.go); here it is kept or taken away. A text of the map's that is used after, `ks = keys(m); remove(m, ks[0]); print(ks[0])`, keeps every key taken out there, as before: the map's own release ends no
// key that is out of it.

// PlantRemovedKeyKept ends none, as before; PlantAnyRemovedKey ends one whoever owns the map's keys, and PlantRemovedKeyRead whoever reads them after (the same: W11 refuses each).
var PlantRemovedKeyKept, PlantAnyRemovedKey, PlantRemovedKeyRead bool

// keyRead is a text of the map's that is used after a key is taken out of it at at, or -1.
func (c *relCtx) keyRead(m V, at loc, find func(V) V) V {
	for _, e := range sorted(c.borrowOf) {
		if c.def[e].r != nil && c.outlives(e, find, []storedAt{{c.rootOf(m), m, at}}) {
			return e
		}
	}
	return -1
}

// ownedClass says some name of v's class is given back here.
func (c *relCtx) ownedClass(v V, owned map[V]bool, find func(V) V) bool {
	for o := range owned {
		if owned[o] && find(o) == find(v) {
			return true
		}
	}
	return false
}

func endRemoved(tg *emit.Target, f *Func) {
	c := newRelCtx(tg, f)
	var owned map[V]bool
	var drops map[V]int
	find := c.classes()
	keep := map[loc]bool{}
	any := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall || s.Name != releaseKey {
				continue
			}
			if !any {
				owned = c.ownership()
				drops = c.drops(func(v V) bool { return owned[v] })
				any = true
			}
			m := c.rootOf(s.Args[1])
			keep[loc{r, i}] = !PlantRemovedKeyKept && (PlantAnyRemovedKey || c.ownedClass(m, owned, find) && drops[m] > 0 && (PlantRemovedKeyRead || c.keyRead(m, loc{r, i}, find) < 0))
		}
	})
	if !any {
		return
	}
	f.Walk(func(r *Region) {
		var out []Stmt
		for i, s := range r.Stmts {
			if k, is := keep[loc{r, i}]; !is || k {
				out = append(out, s)
			}
		}
		r.Stmts = out
	})
}

// checkWords is W11's part for them, asked of the IR again: a word is ended only at once before the store that replaces it, in a table that gives its words back; and no word
// read out of a table that ends one is used after its place may have been written. (The table itself lives on past the store, so no other rule sees that.)
func (c *relCtx) checkWords() error {
	find := c.classes()
	var ends map[V]bool
	var drops map[V]int
	var owned map[V]bool
	var err error
	ending := map[V]bool{} // the reads that are there to end what they read
	c.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OCall && storageOp(c.tg, s.Name) == releaseKey && err == nil {
				if drops == nil {
					owned = c.ownership()
					drops = c.drops(func(v V) bool { return owned[v] })
				}
				if m := c.rootOf(s.Args[1]); !c.ownedClass(m, owned, find) || drops[m] <= 0 {
					err = fmt.Errorf("W11: a key taken out of %%%d is ended, and the map does not own its keys", s.Args[1])
				} else if e := c.keyRead(m, loc{r, i}, find); e >= 0 {
					err = fmt.Errorf("W11: a key taken out of %%%d is ended, and %%%d, which may be it, is used after", s.Args[1], e)
				}
			}
			if s.Op != OCall || storageOp(c.tg, s.Name) != releaseWord || err != nil {
				continue
			}
			if ends == nil {
				ends = c.endsWords()
			}
			if i < 4 || i+1 >= len(r.Stmts) || r.Stmts[i-4].Op != OIndex || r.Stmts[i+1].Op != OSet || r.Stmts[i+1].Args[0] != r.Stmts[i-4].Args[0] || r.Stmts[i+1].Args[1] != r.Stmts[i-4].Args[1] {
				err = fmt.Errorf("W11: a word of a table is ended, and nothing replaces it")
			} else if !ends[find(c.rootOf(r.Stmts[i+1].Args[0]))] {
				err = fmt.Errorf("W11: %%%d's word is ended by a store, and the words are not all its own", r.Stmts[i+1].Args[0])
			} else {
				ending[r.Stmts[i-4].Res[0]] = true
			}
		}
	})
	if err != nil || len(ending) == 0 {
		return err
	}
	writes := c.wordWrites(ends, find)
	for _, e := range c.elemRead {
		if !ending[e.res] && c.outlives(e.res, find, writes) {
			return fmt.Errorf("W11: %%%d was read out of a table that ends its words, and is used after its place may have been written", e.res)
		}
	}
	return nil
}
