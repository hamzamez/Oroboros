package ir

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A TABLE IS RELEASED AT ITS DEATH (ADR 0096, ir.md W11, llvm.md §4).
//
// A frozen table's view is counted fractions, not persistent: freezing splits
// the full permission into one fraction per reference, each reference's death
// returns its fraction, and at the last death `free`'s precondition holds
// (Boyland 2003; Bornat et al. 2005). Where the references are SSA names the
// count is static, and the last death is the point after the last use
// (integers-research Proposition 3). A table is OWNED when its storage has one
// reference at a time:
//   - it is a BIRTH, a build, tabulate or array literal with its storage, or a
//     loop parameter or a join's result whose every incoming value is owned and
//     MOVED in (a loop's init, a continue, a break, a yield, a `the`);
//   - it is moved at most once, nothing uses it after the move, and no loop
//     lies between its definition and the move;
//   - everything else it meets BORROWS it: len, an index, a call that returns
//     no table.
// An owned table that is not moved on a path is released there, after its
// last use. A table that is not owned is not released: a leak, never a use
// after free.

// The planted faults, each of which W11 must refuse.
var (
	// PlantReleaseFirstUse releases after the first use, not the last.
	PlantReleaseFirstUse bool
	// PlantReleaseMoved releases a table on a path where it was moved.
	PlantReleaseMoved bool
	// PlantReleaseInLoop admits a move inside a loop the value is defined
	// outside, so one storage is moved, and released, once per iteration.
	PlantReleaseInLoop bool
	// PlantCallArgsEscape reads a program function's call as a host's, its
	// arguments escaping and its result owned by nobody: every result leaks.
	PlantCallArgsEscape bool
	// PlantReleaseFrozenBuild reads the evaluator's buffer at its freeze as a
	// borrow and not a move: freed, then read.
	PlantReleaseFrozenBuild bool
)

// A loc is a point of the function: a statement of a region, or its
// terminator at index len(Stmts).
type loc struct {
	r *Region
	i int
}

// relCtx is the function's region tree and every table's uses.
type relCtx struct {
	// owned is ownership's greatest fixed point as owedCopies took it, kept for worthIt, which weighs the same context: one
	// fixed point a round, where two had cost roundtrip's compile a quarter more (tokenarm's night, checkgc-2026-12-17)
	owned map[V]bool
	tg    *emit.Target
	f     *Func
	news  bool // its buffers are the evaluator's, made by `new`
	// THE KIND IS A PARAMETER (ownership-research §5): what has storage here, the language's tables, texts and numerals, or a host's integers that its
	// operations write into (Go's *big.Int, its destination forms). The modes and the fixed point are the same; only what a resource is differs.
	objects bool
	// collected is where the host gives storage back itself: a table is born where it is made, and no storage is written beside it
	collected bool
	holders   map[string]bool  // the kinds of object that hold a table (ADR 0292)
	parent    map[*Region]loc  // the statement or terminator a region is nested in
	chains    map[loc][]loc    // each point's chain, memoized (chain)
	loopOf    map[*Region]bool // a loop's body
	def       map[V]loc        // a value's definition: a statement, or a region's start (i = −1)
	uses      map[V][]use      // every use of a table
	births    map[V]bool       // a build, tabulate or array literal with its storage
	edges     map[V][]V        // a parameter's or result's incoming values
	moves     map[V][]use      // each table's moves
	alias     names            // a π's name: the reference it renames
	w11       bool             // W11's context: the pass's planted faults are not its
	// THE CONTAINMENT (containment-research §3): each String moved into a map's cell, by its address; the tables a
	// borrow read out of a map is stored into, whose uses are the map's too; and, after ownership, the slot span of each
	// table released by its drop glue
	keysIn      []keyMove
	keyed       []storedAt          // the same, and where
	fills       map[*Region]bool    // the loops that fill a table of texts whose storage began as anything (share.go)
	fresh       map[*Region]freshAt // the fresh table of texts a region fills (intoAnother)
	answers     map[V]bool          // the roots of what the function answers (answered)
	borrows     []borrowExt
	dropOf      map[V]int
	borrowOf    map[V][]V     // a String read out of a table's cell: its owner, the table, or each table that lent that one what it holds
	elemRead    []elemAt      // each String read out of a table of Strings, a borrow where the table owns its elements
	strIn       []keyMove     // each String moved into a table of Strings that owns its elements
	strOwns     map[V]bool    // the classes of tables of Strings whose every element stored is a word or the empty literal
	stored      []storedAt    // each String put in a table: a set's element, a rule's yield, a literal's entry
	leaving     func(V) bool  // whether its class leaves the function as bytes (literal.go)
	joins       map[V][]V     // of each value, the joins it is given to (onward)
	received    map[V]bool    // the tables of texts a message or a process was given, which own their words (sentwords.go)
	unknownFill map[V]bool    // the tables of Strings whose contents something this function does not see may hold (filled)
	numRead     []elemAt      // each numeral read out of a table of them
	users       map[V][]*Stmt // each value's statement uses
	defOf       map[V]*Stmt   // each value's defining statement
}

// keyMove is a String k moved into table tab's cell (its address, ptrtoint, the cell's one use a `set`).
type keyMove struct{ k, tab V }

// elemAt is a String res read out of table tab (an index).
type elemAt struct{ res, tab V }

// storedAt is a String a stored into a table by the set at at, whose result is via.
type storedAt struct {
	a, via V
	at     loc
}

// borrowExt is a table via holding a borrow out of owner: owner lives while via's storage is used.
type borrowExt struct{ owner, via V }

type use struct {
	at   loc
	kind int // useBorrow, useMove, useEscape
	to   V   // a move's target
}

const (
	useBorrow = iota
	useMove
	useEscape
)

// PlantNewUnreleased leaves a buffer the evaluator makes unreleased, as before: a call leaks its tables (the JSON tree on windows).
var PlantNewUnreleased bool

// rootOf is the reference a π's name renames, or v.
func (c *relCtx) rootOf(v V) V { return c.alias.root(v) }

func (c *relCtx) table(v V) bool {
	if c.objects {
		return v >= 0 && int(v) < len(c.f.Types) && c.f.Types[v] == core.BigType
	}
	return v >= 0 && int(v) < len(c.f.Types) && (strings.HasPrefix(c.f.Types[v], "array") ||
		c.news && strings.HasPrefix(c.f.Types[v], "buffer") || isString(c.f.Types[v]) && !PlantStringEscapes)
}

// tracked says v's uses are followed: a table's, and those of a host's object that holds one, `ensure k ↦ x`, which is lent by it (ADR 0292).
func (c *relCtx) tracked(v V) bool {
	return c.table(v) || c.holders != nil && v >= 0 && int(v) < len(c.f.Types) && c.holders[c.f.Types[v]]
}

// isString says a type is the language's String, on this layer the table of its UTF-8 (llvm/str).
func isString(ty string) bool { return ty == "string" }

// A WORD IS BORN BY ι (ADR 0095, containment-research §3 item 1): `ascii(b, lo, n)` is one copy on every target, so its
// String is a fresh table, a birth, released at its death through its bytes. A program function's String is no birth here:
// a literal it returns is static data.
// No program reaches that rule today: ADR 0214 keeps a definition only where its values are words, and an outlined one is made
// after this pass (ir/outline.go), so it is the conservative side, a leak and never a release of static data.
// So is a text made empty with room to grow (growtext.go).
func stringBirth(s *Stmt) bool {
	return s.Op == OCall && (s.Name == "ascii" || s.Name == textGrow) && len(s.Res) == 1
}

// analyse indexes the function: its region tree, its definitions, the table
// values' uses, and the edges a move follows.
func newRelCtx(tg *emit.Target, f *Func) *relCtx { return newRelCtxOf(tg, f, false) }

// newRelCtxOf is newRelCtx, for W11 where w11 holds: the pass's planted faults are then not read.
func newRelCtxOf(tg *emit.Target, f *Func, w11 bool) *relCtx { return newCtx(tg, f, w11, false) }

// newObjCtx is the relations of f's host integers of any size (bigreuse.go, bigpool.go): what each operation does with an object, and who owns one.
func newObjCtx(tg *emit.Target, f *Func) *relCtx { return newCtx(tg, f, false, true) }

// EndsInItsRound says, on a host that collects its own storage, whether the table a loop's j-th parameter holds ends with the round, so that a printer may write a later one into it: the parameter owns it, and wherever the
// round moves it, it leaves the loop or stops. It is the fixed point that says where storage is given back: a table waiting in a message, or going round under another name, is read again.
func EndsInItsRound(tg *emit.Target, f *Func) func(l *Stmt, j int) bool {
	c := newCtxOf(tg, f, relCtx{collected: true})
	owned := c.ownership()
	return func(l *Stmt, j int) bool {
		seen := map[V]bool{}
		var ends func(v V) bool
		ends = func(v V) bool {
			v = c.rootOf(v)
			if seen[v] {
				return true
			}
			if seen[v] = true; !owned[v] {
				return false
			}
			for _, m := range c.moves[v] {
				r, last := m.at.r, m.at.i == len(m.at.r.Stmts)
				switch {
				case last && r.T == TYield && m.to < 0, last && r.T == TBreak && slices.Contains(l.Res, m.to):
					// it leaves the loop, which writes no more
				case slices.Contains(l.Sub[0].Params, m.to) || m.to < 0:
					return false
				case !last && r.Stmts[m.at.i].Op == OCall:
					return false
				case !ends(m.to):
					return false
				}
			}
			return true
		}
		return ends(l.Sub[0].Params[j])
	}
}

func newCtx(tg *emit.Target, f *Func, w11, objects bool) *relCtx {
	return newCtxOf(tg, f, relCtx{w11: w11, objects: objects})
}

func newCtxOf(tg *emit.Target, f *Func, of relCtx) *relCtx {
	c := &relCtx{tg: tg, f: f, w11: of.w11, objects: of.objects, collected: of.collected, parent: map[*Region]loc{}, loopOf: map[*Region]bool{}, def: map[V]loc{},
		uses: map[V][]use{}, births: map[V]bool{}, edges: map[V][]V{}, moves: map[V][]use{}, alias: map[V]V{}}
	c.users, c.defOf = map[V][]*Stmt{}, map[V]*Stmt{}
	if !c.objects {
		c.holders = tg.Holders()
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			st := &r.Stmts[i]
			for _, a := range st.Args {
				c.users[a] = append(c.users[a], st)
			}
			for _, v := range st.Res {
				c.defOf[v] = st
			}
		}
		for _, a := range r.Args {
			c.users[a] = append(c.users[a], nil) // a terminator's use
		}
		if r.T == TBranch {
			c.users[r.Cond] = append(c.users[r.Cond], nil)
		}
	})
	// A BUFFER AS THE EVALUATOR MAKES ONE (spec/eval.md §7): `new` its birth, each `set` and its `freeze` a move of the one storage
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			c.news = c.news || r.Stmts[i].Op == ONew && !PlantNewUnreleased
		}
	})
	// A π IS A RENAMING WITH A FACT: its name is the same reference as its
	// source, so its uses are the source's, at their own points.
	root := c.rootOf
	edge := func(to, from V) { c.edges[to] = append(c.edges[to], root(from)) }
	add := func(v V, u use) {
		v = root(v)
		if c.tracked(v) {
			if !c.table(v) && u.kind == useMove && u.to < 0 {
				u.kind = useEscape // the function's answer, or a message's: whoever has it has what it holds
			}
			c.uses[v] = append(c.uses[v], u)
			if u.kind == useMove {
				c.moves[v] = append(c.moves[v], u)
			}
		}
	}
	// exits walks a region's terminator tree, the arms of its branches, and
	// calls on with each terminator of kind t.
	var exits func(r *Region, t Term, on func(r *Region))
	exits = func(r *Region, t Term, on func(r *Region)) {
		switch r.T {
		case TBranch:
			exits(r.Then, t, on)
			exits(r.Else, t, on)
		default:
			if r.T == t {
				on(r)
			}
		}
	}
	// A π'S RENAMING IS KNOWN BEFORE ANY USE IS READ: an `if` records its arms' yields as moves before the walk enters the
	// arms, so a π named in an arm and yielded there was read as a name of its own, and the arm's yield, unrecorded for
	// the π's source, as the source's escape: a table yielded through a π in an arm was never released.
	if !PlantPiLate {
		f.Walk(func(r *Region) {
			for _, pi := range r.Pis {
				if c.tracked(pi.V) {
					c.alias[pi.V] = root(pi.Of)
				}
			}
			// and so is a text's name for its table (llvm/str.text): made in an arm and yielded there, a numeral was two arms' escapes
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if s.Op == OCall && len(s.Args) == 1 && len(s.Res) == 1 && identityCoercion(tg.Prims.At(s.Name)) && c.table(root(s.Args[0])) &&
					!PlantStringEscapes && !PlantCoercionLate && !(PlantCoercionBorrows && !c.w11) {
					c.alias[s.Res[0]] = root(s.Args[0])
				}
			}
		})
	}
	answers := map[*Region]bool{}
	for _, y := range yieldsOf(f.Body) {
		answers[y] = true
	}
	kept := KeptFns(tg, f)
	var walk func(r *Region)
	walk = func(r *Region) {
		for _, p := range r.Params {
			c.def[p] = loc{r, -1}
		}
		for _, pi := range r.Pis {
			c.def[pi.V] = loc{r, -1}
			if c.tracked(pi.V) {
				c.alias[pi.V] = root(pi.Of)
			}
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			at := loc{r, i}
			for _, v := range s.Res {
				c.def[v] = at
			}
			for k, sub := range s.Sub {
				c.parent[sub] = at
				// AND WHAT MAKES A TABLE RUNS ONCE AN ENTRY: what is done in it to a table made outside it is done again (PlantEntryMadeOnce)
				if (s.Op == OLoop || s.Op == OTabulate && !(PlantEntryMadeOnce && !c.w11)) && k == 0 {
					c.loopOf[sub] = true
				}
				// A λ THE HOST APPLIES DURING A CALL (ADR 0143) runs at that call,
				// 0.. times: its region is placed at the call that uses its value,
				// a loop's body for the rule, so a table it reads lives to the
				// call's end. Placed at the `fn` statement, a release fell between
				// the two, and the λ read freed memory.
				if s.Op == OFn && !PlantFnReleasedEarly {
					if j := consumer(r, i, s.Res[0]); j >= 0 {
						c.parent[sub] = loc{r, j}
					}
					c.loopOf[sub] = true
				}
			}
			// WHAT A FUNCTION THE HOST KEEPS CAPTURES IS KEPT WITH IT: it runs after the call it is given to, at a time no one here knows
			if s.Op == OFn && kept[s.Res[0]] && !(PlantKeptCapturesLent && !c.w11) {
				free(s.Sub[0], func(v V) { add(v, use{at: at, kind: useEscape}) })
			}
			switch s.Op {
			case OLoop:
				body := s.Sub[0]
				for j, a := range s.Args {
					add(a, use{at: at, kind: useMove, to: body.Params[j]})
					edge(body.Params[j], a)
				}
				exits(body, TContinue, func(t *Region) {
					for j, a := range t.Args {
						add(a, use{at: loc{t, len(t.Stmts)}, kind: useMove, to: body.Params[j]})
						edge(body.Params[j], a)
					}
				})
				exits(body, TBreak, func(t *Region) {
					for j, a := range t.Args {
						add(a, use{at: loc{t, len(t.Stmts)}, kind: useMove, to: s.Res[j]})
						edge(s.Res[j], a)
					}
				})
			case OIf:
				for _, sub := range s.Sub {
					exits(sub, TYield, func(t *Region) {
						for j, a := range t.Args {
							add(a, use{at: loc{t, len(t.Stmts)}, kind: useMove, to: s.Res[j]})
							edge(s.Res[j], a)
						}
					})
				}
			default:
				c.apply(c.modesOf(r, i), s, at, add, edge)
			}
			for _, sub := range s.Sub {
				walk(sub)
			}
		}
		end := loc{r, len(r.Stmts)}
		switch r.T {
		case TBranch:
			c.parent[r.Then] = end
			c.parent[r.Else] = end
			walk(r.Then)
			walk(r.Else)
		case TYield, TBreak, TContinue:
			// Moves were recorded by their owner; a yield no owner records is the function's own, its answer, or a value a region yields to an operation that is not an `if` (a build's buffer, a tabulate's
			// element), which escapes.
			//
			// THE FUNCTION'S ANSWER IS ITS CALLER'S (ADR 0101's frame rule: a call makes what it answers): a move out of the function, as a loop's exit is a move to its result. Read as an escape, it kept
			// the value from being owned on every path, and a table answered on one path and dropped on another was freed on neither: nat.bmod's copy of a negative dividend, a word each call
			// (ownheap-2026-12-15). PlantAnswerEscapes.
			for _, a := range r.Args {
				switch {
				case c.recorded(root(a), end):
				case r.T == TYield && answers[r] && !PlantAnswerEscapes:
					add(a, use{at: end, kind: useMove, to: -1})
				default:
					add(a, use{at: end, kind: useEscape})
				}
			}
		}
	}
	if f.Process && c.messagesOwn() && !c.objects { // what it is begun with is its own
		for _, p := range f.Params {
			if c.sendable(p) {
				c.births[p], c.def[p] = true, loc{f.Body, -1}
			}
		}
	}
	walk(f.Body)
	c.passed()
	if !c.objects { // what a table holds, and what it lends, are the language's tables'
		c.filled()
		c.containStrings()
		c.containNumerals()
		c.extendBorrows()
	}
	return c
}

// A MESSAGE LEFT WHERE IT WAS IS A WAY BACK TO ITS `receive`: `#pass` waits again, and the next message is asked by the same guards. So what the message was received with is not the process's on that path, and what was made
// before the `receive` and is read after it, by a guard, is read again: both are used at the `#pass`. Without this a table whose last use was a guard was given back before the message was left, and the next one read it (wrong-answers.md).
func (c *relCtx) passed() {
	if PlantPassUnread && !c.w11 {
		return
	}
	type passes struct{ at, from loc }
	var ps []passes
	c.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if n, _ := opOf(&r.Stmts[i]); n != core.PassName {
				continue
			}
			ch := c.chain(loc{r, i})
		search:
			for k := len(ch) - 1; k >= 0; k-- {
				for j := min(ch[k].i, len(ch[k].r.Stmts)) - 1; j >= 0; j-- {
					if n, _ := opOf(&ch[k].r.Stmts[j]); n == core.ReceiveName {
						ps = append(ps, passes{loc{r, i}, loc{ch[k].r, j}})
						break search
					}
				}
			}
		}
	})
	for _, p := range ps {
		for _, v := range p.from.r.Stmts[p.from.i].Res { // one nobody reads too: it stays where it was
			if c.table(v) {
				c.uses[v] = append(c.uses[v], use{at: p.at, kind: useBorrow})
			}
		}
		for v := range c.uses {
			d, again := c.def[v], false
			if d.r == nil || depth(c.chain(p.from), d.r) < 0 || !c.mayFollow(d.r, d, p.from) {
				continue
			}
			for _, u := range c.uses[v] {
				again = again || c.mayFollow(d.r, p.from, u.at)
			}
			if again {
				c.uses[v] = append(c.uses[v], use{at: p.at, kind: useBorrow})
			}
		}
	}
}

// PlantPassUnread reads nothing there, as before (TestAMessageLeftIsReadAgain: W11 refuses it).
var PlantPassUnread bool

// apply records what a statement does with its operands (modes.go) as their uses.
func (c *relCtx) apply(m modes, s *Stmt, at loc, add func(V, use), edge func(to, from V)) {
	for j, o := range m.args {
		a := s.Args[j]
		switch o.mode {
		case borrows:
			add(a, use{at: at, kind: useBorrow})
		case takes:
			add(a, use{at: at, kind: useMove, to: o.to})
			if o.to >= 0 { // a message has no name here
				edge(o.to, a)
			}
		case renames:
			c.alias[o.to] = c.rootOf(a)
		case passesOn:
			c.alias[o.to] = c.rootOf(a)
			if !PlantPassedOnUnused || c.w11 {
				add(a, use{at: at, kind: useBorrow})
			}
		case puts:
			if s.Op == OCall { // a key's address, the text its map's from here on, and never released by its own name
				add(a, use{at: at, kind: useMove})
				c.keysIn = append(c.keysIn, keyMove{c.rootOf(a), o.to})
				c.keyed = append(c.keyed, storedAt{c.rootOf(a), o.to, at})
				break
			}
			// A TABLE OF BORROWS (containment-research §2): a key read out of a map stored into a table is still the map's, so the map lives while the table's storage is used, and the table owns only itself
			if c.table(c.rootOf(a)) && isString(c.f.Types[a]) {
				c.stored = append(c.stored, storedAt{c.rootOf(a), o.to, at})
			}
			add(a, use{at: at, kind: useEscape}) // until the table is found to own what is put in it (containStrings, containNumerals)
		default:
			add(a, use{at: at, kind: useEscape})
		}
	}
	for _, v := range m.made {
		c.births[v] = true
	}
	for _, l := range m.lends {
		c.lentBy(l.to, c.rootOf(l.of))
	}
	if m.lent < 0 {
		return
	}
	if s.Op == OIndex {
		if isString(c.f.Types[m.lent]) && c.table(c.rootOf(m.lender)) {
			c.elemRead = append(c.elemRead, elemAt{m.lent, c.rootOf(m.lender)})
		}
		return
	}
	c.lentBy(m.lent, c.rootOf(m.lender))
}

// lentBy says that owner lends e, beside whoever does already; it is false where that was known.
func (c *relCtx) lentBy(e, owner V) bool {
	if slices.Contains(c.borrowOf[e], owner) {
		return false
	}
	if c.borrowOf == nil {
		c.borrowOf = map[V][]V{}
	}
	c.borrowOf[e] = append(c.borrowOf[e], owner)
	return true
}

// A TABLE OF STRINGS OWNS ITS WORDS (containment-research §7, plan item 14): where every String stored into a table's class
// is a word born here (an `ascii`) or the empty literal it is born full of, each word stored is moved into the table, which
// releases its non-empty elements at its death (release-strings), and each element read out is a borrow of it, its own
// class (§2), so the table lives while what it lent is used. A table of any other filling keeps its elements' escape and
// its shallow release, as before. PlantStrElemsEscape keeps every table's so.
func (c *relCtx) containStrings() {
	if PlantStrElemsEscape {
		return
	}
	find := c.classes()
	stores := map[V][]storedAt{}
	for _, st := range c.stored {
		stores[find(c.rootOf(st.via))] = append(stores[find(c.rootOf(st.via))], st)
	}
	theirs := map[V]bool{}
	for v := range c.unknownFill {
		theirs[find(c.rootOf(v))] = true
	}

	received := map[V]bool{}
	for v := range c.received {
		received[find(c.rootOf(v))] = true
		if _, ok := stores[find(c.rootOf(v))]; !ok {
			stores[find(c.rootOf(v))] = nil
		}
	}
	made := c.madeHere()
	mine := func(v V) bool { return c.births[v] || !PlantPutBornAlone && made(v) } // a number's text is a choice of two made here
	for cls, sts := range stores {
		ok := !theirs[cls] || PlantFillUnread && !c.w11
		some := received[cls] // a table of literals alone has none to give back
		put := map[storedAt]bool{}
		for _, st := range sts {
			if !mine(st.a) && !c.nobodys(st.a) {
				ok = false
			}
			some = some || mine(st.a)
			k := storedAt{a: st.a, at: st.at} // one value at two places of a literal is neither's
			ok = ok && (!put[k] || c.nobodys(st.a))
			put[k] = true
		}
		if !(ok && some) && !(PlantStrDropAny && !c.w11) {
			continue
		}
		if c.strOwns == nil {
			c.strOwns = map[V]bool{}
		}
		c.strOwns[cls] = true
		for _, st := range sts {
			if !mine(st.a) {
				continue
			}
			for k, u := range c.uses[st.a] {
				if u.at == st.at && u.kind == useEscape {
					c.uses[st.a][k].kind = useMove
					c.moves[st.a] = append(c.moves[st.a], c.uses[st.a][k])
				}
			}
			c.strIn = append(c.strIn, keyMove{st.a, st.via})
		}
	}
	c.keepReceived(find)
	for _, e := range c.elemRead {
		if c.strOwns[find(c.rootOf(e.tab))] && (!PlantStrElemUnborrowed || c.w11) {
			c.lentBy(e.res, c.rootOf(e.tab))
		}
	}
	// A TABLE LENDS WHAT IT WAS LENT: `keys(m)[0]` is m's still, and a word of a table the caller gave is the caller's. One whose words are neither its own nor another's here
	// lends nothing: each was kept where it was put. A word lent may be put in a table that then lends too, so this is asked again until nothing is added.
	// WHO LENDS IT IS WHO LENT THE TABLE ITS WORDS, and not the table, which may end before the word does: said to be the table's, `ks = keys(m)`, whose words are moved about in it
	// as they are sorted, was used after each move of it, and given back by nobody (threeleaks-2026-12-24).
	if PlantLentIsNotLentOn && !c.w11 {
		return
	}
	lenders := map[V][]V{} // of each class of tables that holds another's, whose
	for _, p := range c.f.Params {
		cls := find(c.rootOf(p))
		lenders[cls] = append(lenders[cls], c.rootOf(p))
	}
	for changed := true; changed; {
		changed = false
		lent := map[V][]V{}
		for _, b := range sorted(c.borrowOf) {
			for _, o := range c.borrowOf[b] {
				if !slices.Contains(lent[find(b)], o) {
					lent[find(b)] = append(lent[find(b)], o)
				}
			}
		}
		for _, st := range c.stored {
			cls := find(c.rootOf(st.via))
			for _, o := range lent[find(st.a)] {
				if !slices.Contains(lenders[cls], o) {
					lenders[cls], changed = append(lenders[cls], o), true
				}
			}
		}
		for _, e := range c.elemRead {
			cls := find(c.rootOf(e.tab))
			if c.strOwns[cls] {
				continue // its own
			}
			for _, o := range lenders[cls] {
				if PlantLentByTheHolder && !c.w11 {
					o = c.rootOf(e.tab)
				}
				changed = c.lentBy(e.res, o) || changed
			}
		}
	}
}

// PlantLentByTheHolder says a word read out of a table of others' words is that table's, as before: keys(m) was given back by nobody (TestATableOfAnothersWordsIsGivenBack).
var PlantLentByTheHolder bool

// PlantLentIsNotLentOn has a table lend a word only where it owns it, as before: a key read out of `keys(m)` was read after m was given back (TestAKeyOfKeysIsTheMaps).
var PlantLentIsNotLentOn bool

// PlantKeptCapturesLent takes what a function the host keeps captures for lent to the call it is given to, as before: a number it holds was written over by the next round
// (TestWhatAKeptFunctionHoldsIsItsOwn).
var PlantKeptCapturesLent bool

// EVERY WAY INTO A TABLE IS READ (ownfill-2026-12-12). A table owns what it holds where each thing in it was moved in, so what filled it is known whole: a store; the
// elements a rule yields and a literal lists, which were read as escapes of their own and never as the table's; and where its storage came from a call, nothing is
// known, the callee having filled it. With a store alone read, `if c { alloc(array { t[i] : … }) } else { v }`, v a table of words moved in, was one class that owned
// its words, and the drop freed t's while t was read after: on windows a program printed blanks. PlantFillUnread reads the stores alone, and W11 refuses it.
func (c *relCtx) filled() {
	c.unknownFill, c.received = map[V]bool{}, map[V]bool{}
	if c.f.Process && c.messagesOwn() {
		for _, p := range c.f.Params {
			if c.sendable(p) && c.holdsWords(p) {
				c.received[p] = true
			}
		}
	}
	holds := func(v V) bool { return c.table(v) && strings.HasSuffix(unbuffer(c.f.Types[v]), "array string") }
	put := func(a, via V, at loc) {
		// a text made here is another name of its table of bytes (stringbirths-2026-12-13), so it is a text by the name it is put by
		text := isString(c.f.Types[a]) && !PlantPutByItsRoot
		if a = c.rootOf(a); c.table(a) && (text || isString(c.f.Types[a])) && !(PlantFillUnread && !c.w11) {
			c.stored = append(c.stored, storedAt{a, via, at})
		}
	}
	c.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range s.Res {
				if !holds(v) {
					continue
				}
				switch s.Op {
				case OTabulate:
					for _, y := range yieldsOf(s.Sub[0]) {
						for _, a := range y.Args {
							put(a, v, loc{y, len(y.Stmts)})
						}
					}
				case OArray:
					for _, a := range s.Args {
						put(a, v, loc{r, i})
					}
				case ONew, OZero, OSet, OFreeze, OThe, OLoop, OIf: // the zero table, the empty one, and the moves of one
				default:
					if s.Op == OCall && c.tg.Prims.At(s.Name).Kind == emit.ProcessKind && c.messagesOwn() && c.sendable(v) {
						c.received[v] = true
						continue
					}
					if p := c.tg.Prims.At(s.Name); s.Op == OCall && p.Program && slices.Index(s.Res, v) < len(p.Words) && p.Words[slices.Index(s.Res, v)] {
						c.received[v] = true // its words are its own, as a message's (answerwords.go)
						continue
					}
					if s.Op != OCall || storageOp(c.tg, s.Name) != textsGrow { // what it was given, moved
						c.unknownFill[v] = true
					}
				}
			}
			// WHAT A CALL ANSWERS MAY BE A PART OF WHAT IT WAS GIVEN: `fn pick(t) (String) { t[0] }` kept as a function answers t's word, and one answering a table may
			// put t's words in it. W13 has the callee return no argument, and says nothing of what an argument holds.
			if s.Op == OCall && c.tg.Prims.At(s.Name).Program {
				for _, v := range s.Res {
					if !holds(v) && !isString(c.f.Types[v]) {
						continue
					}
					if p, k := c.tg.Prims.At(s.Name), slices.Index(s.Res, v); !holds(v) && k < len(p.Made) && p.Made[k] || holds(v) && k < len(p.Words) && p.Words[k] {
						continue // it is the caller's own, whole (shareanswer.go, answerwords.go)
					}
					for _, a := range s.Args {
						if holds(a) {
							c.unknownFill[c.rootOf(a)] = true
						}
					}
				}
			}
		}
	})
}

// yieldsOf are the regions r ends in by a yield of its own.
func yieldsOf(r *Region) []*Region {
	switch r.T {
	case TBranch:
		return append(yieldsOf(r.Then), yieldsOf(r.Else)...)
	case TYield:
		return []*Region{r}
	}
	return nil
}

// PlantUnreadDropShallow gives a table that nothing reads after its last store back without what it holds, as before (TestAMapEndsItsTexts).
var PlantUnreadDropShallow bool

// PlantPutBornAlone takes into a table of texts a text born in one place, and not one a choice gives: each number's was lost
// (TestATableOfTextsFreesThem).
var PlantPutBornAlone bool

// PlantPutByItsRoot reads what is put in a table of texts by the table of bytes it names, as before: a rule's texts were then none, and each
// was lost (TestATableOfTextsFreesThem).
var PlantPutByItsRoot bool

// PlantFillUnread reads a table of Strings as filled by its stores alone (TestATableOwnsWhatWasMovedIn).
var PlantFillUnread bool

// PlantStrElemUnborrowed reads an element read out of a table of Strings as no one's: the table, and its words, are released
// before the element's last use, and W11 refuses it.
var PlantStrElemUnborrowed bool

// PlantStrDropAny gives a table of Strings its drop glue whatever is stored into it: a caller's text stored there with no
// share (PlantNoShare) would be released under the caller, and W11 refuses it (TestATableOfStringsOwnsItsWords).
var PlantStrDropAny bool

// PlantStrElemsEscape keeps every String stored into a table an escape, as before plan item 14: no table of Strings
// releases its words.
var PlantStrElemsEscape bool

// cellOf is the table a value is stored into, where its one use is a `set` of it as the element: the set's result.
func (c *relCtx) cellOf(a V) (V, bool) {
	us := c.users[a]
	if len(us) != 1 || us[0] == nil || us[0].Op != OSet || len(us[0].Args) != 3 || us[0].Args[2] != a || us[0].Args[0] == a {
		return 0, false
	}
	return us[0].Res[0], true
}

// cellRead is the table t of p = llvm.pointer(t[x]): an address read out of a table's cell.
func (c *relCtx) cellRead(p V) (V, bool) {
	d := c.defOf[p]
	if d == nil || d.Op != OCall || d.Name != "llvm.pointer" || len(d.Args) != 1 {
		return 0, false
	}
	x := c.defOf[d.Args[0]]
	if x == nil || x.Op != OIndex || len(x.Args) != 2 || !c.table(x.Args[0]) {
		return 0, false
	}
	return x.Args[0], true
}

// classes are the tables joined by the moves' edges, one storage each along its chain (a union-find over edges).
func (c *relCtx) classes() func(V) V {
	up := map[V]V{}
	var find func(V) V
	find = func(v V) V {
		for {
			u, ok := up[v]
			if !ok || u == v {
				return v
			}
			v = u
		}
	}
	for to, froms := range c.edges {
		for _, from := range froms {
			a, b := find(to), find(from)
			// THE CLASS'S NAME IS ITS LEAST MEMBER, whatever order the edges are met in: two calls name one class alike
			// (containStrings marks a class, drops reads the mark). The root kept was the edges map's iteration order's,
			// and a mark could miss its class. PlantClassRootByOrder keeps it so.
			switch {
			case a == b:
			case a < b || PlantClassRootByOrder:
				up[b] = a
			default:
				up[a] = b
			}
		}
	}
	return find
}

// PlantClassRootByOrder names a class by whichever root the union met last, as before: a table of Strings marked as
// owning its words may then not be found by its drop, or another class taken for it (TestAClassIsNamedByItsLeastMember).
var PlantClassRootByOrder bool

// PlantOneOwnerOfAChoice keeps one owner of a word that is one table's or another's, as before: `if c { a[1] } else { b[2] }` was read after b was given back (TestAWordOfOneOfTwoTablesIsBoths).
var PlantOneOwnerOfAChoice bool

// extendBorrows makes each borrow out of a table a use of the table (containment-research §2). A borrow's class, the
// values the moves' edges join it to (an `if` joining it with a literal, a loop carrying it), is no storage of the owner,
// so nothing in it moves the owner; each use of it is the owner's use, an escape the owner's escape. A borrow stored into
// a table makes that table's class a borrower too: the store itself a borrow, and every use of the table's storage the
// owner's. Repeated until nothing changes, so the owner dies after the last use of anything holding its borrows.
func (c *relCtx) extendBorrows() {
	if len(c.borrowOf) == 0 {
		return
	}
	find := c.classes()
	owners := map[V][]V{} // a borrow class: its owners, for a word that is one of two tables' is both's
	for _, b := range sorted(c.borrowOf) {
		cls := find(b)
		for _, t := range c.borrowOf[b] {
			if PlantOneOwnerOfAChoice && !c.w11 {
				owners[cls] = nil
			}
			if !slices.Contains(owners[cls], t) {
				owners[cls] = append(owners[cls], t)
			}
		}
	}
	for _, st := range c.stored {
		ts := owners[find(st.a)]
		if len(ts) == 0 || PlantKeyReadUnborrowed && !c.w11 {
			continue
		}
		for k, u := range c.uses[st.a] {
			if u.at == st.at && u.kind == useEscape {
				c.uses[st.a][k].kind = useBorrow
			}
		}
		for _, t := range ts {
			c.borrows = append(c.borrows, borrowExt{t, st.via})
		}
	}
	// a borrowed String whose address a map's cell holds: the map is a borrower of its owner
	for _, k := range c.keysIn {
		for _, t := range owners[find(k.k)] {
			c.borrows = append(c.borrows, borrowExt{t, k.tab})
		}
	}
	vias := map[V][]V{} // each owner's classes of uses: its borrows' and its borrowers'
	for _, cls := range sorted(owners) {
		for _, t := range owners[cls] {
			vias[t] = append(vias[t], cls)
		}
	}
	for _, b := range c.borrows {
		vias[b.owner] = append(vias[b.owner], find(c.rootOf(b.via)))
	}
	for changed := true; changed; {
		changed = false
		for t, clss := range vias {
			in := map[V]bool{}
			for _, cl := range clss {
				in[cl] = true
			}
			for m := range c.uses {
				if !in[find(m)] || m == t {
					continue
				}
				for _, u := range append([]use(nil), c.uses[m]...) {
					// a borrower's own release reads its storage, not the borrows in it
					if st := stmtAt(u.at); st != nil && st.FromTerm && (st.Op == OStorage || st.Op == OLen ||
						st.Op == OCall && (st.Name == "release" || st.Name == "release-keys" || st.Name == releaseWords || st.Name == releaseWordsLast || st.Name == "release-numeral" || st.Name == "llvm/str.utf8")) {
						continue
					}
					k := use{at: u.at, kind: useBorrow}
					if u.kind == useEscape || !c.table(m) && c.holders != nil && !c.reaches(t, u.at) { // what holds a table outlives the arm the table was made in, and there is no name to give it back by: it is kept (ADR 0292)
						k.kind = useEscape
					}
					if !c.hasUse(t, k) {
						c.uses[t] = append(c.uses[t], k)
						changed = true
					}
				}
			}
		}
	}
}

func (c *relCtx) hasUse(v V, u use) bool {
	for _, x := range c.uses[v] {
		if x.at == u.at && x.kind == u.kind {
			return true
		}
	}
	return false
}

// drops computes, from an ownership, the slot span of each table released by its drop glue: its class has a span
// recorded (Func.keyStride) and every String moved into the class is owned. Elsewhere a table is released shallow.
func (c *relCtx) drops(owned func(V) bool) map[V]int {
	find := c.classes()
	span := map[V]int{}
	for v, n := range c.f.keyStride {
		span[find(c.rootOf(v))] = n
	}
	bad := map[V]bool{}
	has := map[V]bool{}
	for _, k := range c.keysIn {
		cls := find(c.rootOf(k.tab))
		if c.nobodys(k.k) {
			continue // a map whose every key is a literal has none to give back
		}
		has[cls] = true
		if !owned(k.k) {
			bad[cls] = true
		}
	}
	out := map[V]int{}
	// each table there is, one that nothing reads after its last store among them: it had no use, and went without its words
	all := map[V]bool{}
	for v := range c.uses {
		all[v] = true
	}
	if !PlantUnreadDropShallow {
		for v := range c.births {
			all[v] = true
		}
		for v := range c.edges {
			all[v] = true
		}
	}
	for v := range all {
		cls := find(v)
		if n := span[cls]; n > 0 && has[cls] && (!bad[cls] || PlantDropAnyMap && !c.w11) {
			out[v] = n
		}
	}
	// A TABLE OF STRINGS THAT OWNS ITS WORDS: every word moved into its class owned; marked by the span -1
	strBad := map[V]bool{}
	for _, k := range c.strIn {
		if !owned(k.k) {
			strBad[find(c.rootOf(k.tab))] = true
		}
	}
	for v := range all {
		cls := find(v)
		if c.strOwns[cls] && (!strBad[cls] || PlantStrDropAny && !c.w11) && out[v] == 0 {
			out[v] = -1
		}
	}
	return out
}

// fieldRead is the one read of leaf j of the struct cell statement i of r
// makes, where the cell is used by nothing but host calls and its reads, all
// in r after it, and leaf j is a table read once: ok is false otherwise.
func (c *relCtx) fieldRead(r *Region, i, j int) (V, bool) {
	s := &r.Stmts[i]
	if s.Type == "" || len(s.Res) != 1 || j >= len(s.Args) || !c.table(s.Args[j]) {
		return 0, false
	}
	if _, _, ok := c.tg.CStruct(s.Type); !ok {
		return 0, false
	}
	cell := s.Res[0]
	var read V
	reads := 0
	var scan func(sub *Region, top bool) bool
	scan = func(sub *Region, top bool) bool {
		for k := range sub.Stmts {
			t := &sub.Stmts[k]
			if top && k <= i {
				continue
			}
			for _, a := range t.Args {
				if a != cell {
					continue
				}
				switch {
				case !top:
					return false // the cell inside a nested region
				case t.Op == OCellGet && t.Lit != nil && int(t.Lit.Int) == j && len(t.Res) == 1:
					reads++
					read = t.Res[0]
				case t.Op == OCellGet:
				case t.Op == OCall && !c.tg.Prims.At(t.Name).Program:
				default:
					return false
				}
			}
			for _, x := range t.Sub {
				if !scan(x, false) {
					return false
				}
			}
		}
		for _, a := range sub.Args {
			if a == cell {
				return false // yielded or carried on
			}
		}
		if sub.T == TBranch {
			return scan(sub.Then, false) && scan(sub.Else, false)
		}
		return true
	}
	if !scan(r, true) || (reads != 1 && !PlantFieldReadTwice) || reads == 0 || !c.table(read) {
		return 0, false
	}
	return read, true
}

// PlantFieldCopyEscapes keeps every struct's table field escaping, as before:
// TestATableFieldsCopyIsReleased must see the menu program's copy unreleased.
var PlantFieldCopyEscapes bool

// PlantFieldReadTwice moves a table field into a read though the cell reads it
// twice: two owners of one storage, the first's release freeing what the
// second reads (TestATableFieldsCopyIsReleased, a hand-built function).
var PlantFieldReadTwice bool

// recorded reports a terminator's argument a move already records.
func (c *relCtx) recorded(v V, at loc) bool {
	for _, u := range c.uses[v] {
		if u.kind == useMove && u.at == at {
			return true
		}
	}
	return false
}

// chain is a point's path from the function's body: each region and the
// index in it of the statement or terminator the next region is nested in.
//
// IT IS A FUNCTION OF at AND THE REGIONS' NESTING, which a context fixes when it is made (parent), so it is computed once a point
// (chains) and its callers read it and never write into it. Rebuilt at each call, it was a fifth of roundtrip's compile, called
// twice for each pair of a value's uses by mayFollow, and the collector's work after it (timing-2026-12-17). PlantChainUnmemoized.
func (c *relCtx) chain(at loc) []loc {
	if ch, ok := c.chains[at]; ok && !PlantChainUnmemoized {
		return ch
	}
	if c.chains == nil {
		c.chains = map[loc][]loc{}
	}
	ch := c.chainOf(at)
	c.chains[at] = ch
	return ch
}

// PlantChainUnmemoized computes a point's chain at every call, as before: the same answers, slower (TestAChainIsItsPoints).
var PlantChainUnmemoized bool

// chainOf is at's chain, computed.
func (c *relCtx) chainOf(at loc) []loc {
	var out []loc
	for p := at; ; {
		out = append(out, p)
		q, ok := c.parent[p.r]
		if !ok {
			break
		}
		p = q
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// PlantPassedOnUnused does not take a buffer that a call hands on for used there: it was given back before (TestATableLentAtEachEntryDiesOnce).
var PlantPassedOnUnused bool

// PlantEntryMadeOnce takes the body that makes a table's entries for run once, as before: a buffer lent to a host's function in it was given back at each entry (TestATableLentAtEachEntryDiesOnce).
var PlantEntryMadeOnce bool

// depth is the index of region d in a chain, or −1.
func depth(ch []loc, d *Region) int {
	for k, p := range ch {
		if p.r == d {
			return k
		}
	}
	return -1
}

// loopBetween reports a loop body entered on the way from region d down to at, whose next iteration may follow at: a loop the
// path from at leaves by its `break` on every way out runs at at most once each time it is entered (leaves).
func (c *relCtx) loopBetween(d *Region, at loc) bool {
	ch := c.chain(at)
	k := depth(ch, d)
	if k < 0 {
		return true
	}
	for j := k + 1; j < len(ch); j++ {
		if c.loopOf[ch[j].r] && !c.leaves(ch, j) {
			return true
		}
	}
	return false
}

// A MOVE A LOOP LEAVES AFTER IS ONE AN ENTRY OF IT (the map's probe, ADR 0120's realization): the move's path reaches that
// loop's `break` on every way out and its `continue` on none, so no later iteration of the loop follows it, whatever the loop
// does before. Without this, a table the probe stores into once and leaves was never released, a map's whole storage each call
// (g4win-2026-12-07). PlantMoveInLoopRefused refuses every move under a loop, as before.
var PlantMoveInLoopRefused bool

// PlantLeavesByContinue reads a `continue` as leaving its loop too: a move each iteration is taken for one, and W11 refuses
// the release it places.
var PlantLeavesByContinue bool

// isLoop says r is a loop statement's body: a λ the host applies (loopOf too) runs 0.. times at its call, and leaves nothing.
func (c *relCtx) isLoop(r *Region) bool {
	p, ok := c.parent[r]
	return ok && c.loopOf[r] && p.i < len(p.r.Stmts) && p.r.Stmts[p.i].Op == OLoop
}

// leaves says the path from ch's deepest point leaves the loop whose body is ch[kb].r by its break on every way out: the
// regions from that point up to the body, a loop's statement inside it completing whatever it does, each ending in the body's
// break, or yielding to the statement around it; a branch's arms each break.
func (c *relCtx) leaves(ch []loc, kb int) bool {
	if PlantMoveInLoopRefused && !c.w11 || !c.isLoop(ch[kb].r) {
		return false
	}
	start := len(ch) - 1
	for j := kb + 1; j < len(ch); j++ { // an inner loop completes: from its statement on
		if c.isLoop(ch[j].r) || c.loopOf[ch[j].r] {
			start = j - 1
			break
		}
	}
	var allBreak func(r *Region) bool
	allBreak = func(r *Region) bool {
		switch r.T {
		case TBreak, TUnreachable:
			return true
		case TBranch:
			return allBreak(r.Then) && allBreak(r.Else)
		}
		return false
	}
	for j := start; j >= kb; j-- {
		r := ch[j].r
		switch r.T {
		case TBreak, TUnreachable:
			return true
		case TContinue:
			return PlantLeavesByContinue && !c.w11
		case TBranch:
			if ch[j].i < len(r.Stmts) { // before the branch: each arm must leave
				return allBreak(r.Then) && allBreak(r.Else)
			}
			// from an arm that yields: the region's value, to the statement around it
		case TYield:
		default:
			return false
		}
		if j == kb {
			return false
		}
	}
	return false
}

// mayFollow reports an execution in which b happens after a, both inside the
// region d a value is defined in: b later in program order, or both inside a
// loop entered below d, whose next iteration follows. Two arms of one choice
// are exclusive, and nothing follows what stands on a path that ends there, in `abandon` or a trap (PlantEndFollowed).
func (c *relCtx) mayFollow(d *Region, a, b loc) bool {
	if a == b {
		return false
	}
	ca, cb := c.chain(a), c.chain(b)
	k := depth(ca, d)
	if k < 0 || depth(cb, d) != k {
		return true
	}
	for ; k < len(ca) && k < len(cb); k++ {
		pa, pb := ca[k], cb[k]
		if pa.r != pb.r {
			return false // two arms of one choice
		}
		if pa.i != pb.i {
			return pb.i > pa.i && !endsIn(ca[k+1:])
		}
		// one statement: a deeper point is inside it, after its arguments
		if k+1 == len(ca) || k+1 == len(cb) {
			return k+1 == len(ca) && k+1 < len(cb)
		}
		if c.loopOf[ca[k+1].r] && ca[k+1].r == cb[k+1].r && !c.leaves(ca, k+1) {
			return true // both in one loop's body: the next iteration follows, unless a leaves the loop
		}
	}
	return false
}

// endsIn says one of the regions a point lies in goes nowhere after it.
func endsIn(in []loc) bool {
	for _, p := range in {
		if p.r.T == TUnreachable && !PlantEndFollowed {
			return true
		}
	}
	return false
}

// PlantEndFollowed takes what stands after a path's end for what may follow it, as before (TestWhatAMessageHoldsIsGivenBack: what a crash gives back is refused as given back twice).
var PlantEndFollowed bool

// moveOK reports v's move m is its only one, nothing uses v after it, and no
// loop lies between v's definition and it.
func (c *relCtx) moveOK(v V, m use) bool {
	if len(c.moves[v]) != 1 && !c.oneJoin(v) {
		return false
	}
	d := c.def[v].r
	if !PlantReleaseInLoop && c.loopBetween(d, m.at) {
		return false
	}
	for _, u := range c.uses[v] {
		if u.at != m.at && c.mayFollow(d, m.at, u.at) {
			return false
		}
	}
	return true
}

// oneJoin says a table is moved once on every path: its moves each on a path of its own, none of them
// possibly followed by another (a `set` in one arm of a choice and a yield in the other), as a single move is.
func (c *relCtx) oneJoin(v V) bool {
	if !c.news && PlantJoinsForBuffersAlone || PlantJoinMovesTwice || len(c.moves[v]) == 0 {
		return false
	}
	d := c.def[v].r
	ms := c.moves[v]
	for i := range ms {
		for j := range ms {
			// TWO MOVES AT ONE PLACE ARE TWO: one jump that gives a value to two of its loop's variables gives it two owners (law-2026-12-14)
			if i != j && (ms[i].at == ms[j].at && !(PlantMovesByPlace && !c.w11) || c.mayFollow(d, ms[i].at, ms[j].at)) {
				return false
			}
		}
	}
	return true
}

// PlantJoinsForBuffersAlone asks it only in a function that holds a buffer, as it was while two compilers made them: a text handed to an inner loop on one path and left as the result on the
// other had no owner, and none of its rounds' was freed (TestATextBuiltInALoopIsReleased).
var PlantJoinsForBuffersAlone bool

// PlantAnswerEscapes reads the function's answer as an escape, as before: a table answered on one path is freed on none (TestAnAnswerIsMovedToTheCaller).
var PlantAnswerEscapes bool

// PlantMovesByPlace counts a value's moves by their places and not by how often it is given: `again(i + 1, b, b)` gave one storage to two variables, each of which freed it (TestAValueGivenTwiceHasTwoOwners).
var PlantMovesByPlace bool

// PlantJoinMovesTwice reads a buffer yielded from two arms as moved twice, as before: it is never released.
var PlantJoinMovesTwice bool

// ownership is the greatest fixed point of the rules: every table owned to
// begin with, and each that a rule refuses removed until none is.
func (c *relCtx) ownership() map[V]bool {
	owned := map[V]bool{}
	for v := range c.uses {
		owned[v] = true
	}
	for v := range c.births {
		owned[v] = true
	}
	for v := range c.edges {
		owned[v] = true
	}
	some := c.someMade()
	for changed := true; changed; {
		changed = false
		for v := range owned {
			ok := c.births[v] || some[v]
			for _, u := range c.uses[v] {
				ok = ok && u.kind != useEscape
			}
			for _, s := range c.edges[v] {
				if !owned[s] && !c.literalInto(v, s) {
					ok = false
				}
			}
			for _, m := range c.moves[v] {
				ok = ok && c.moveOK(v, m)
			}
			if !ok {
				delete(owned, v)
				changed = true
			}
		}
	}
	return owned
}

// mentions reports v used at statement i of r or anywhere inside it.
func (c *relCtx) mentions(v V, r *Region, i int) bool {
	for _, u := range c.uses[v] {
		ch := c.chain(u.at)
		for _, p := range ch {
			if p.r == r && p.i == i {
				return true
			}
		}
	}
	return false
}

// reaches is whether a place is in the region v is made in.
func (c *relCtx) reaches(v V, at loc) bool {
	return slices.ContainsFunc(c.chain(at), func(p loc) bool { return p.r == c.def[v].r })
}

// movedAt reports a move of v at statement or terminator i of r, or inside it.
func (c *relCtx) movedAt(v V, r *Region, i int) bool {
	for _, m := range c.moves[v] {
		for _, p := range c.chain(m.at) {
			if p.r == r && p.i == i {
				return true
			}
		}
	}
	return false
}

// place finds where owned v dies in region r, from statement `from` on: after
// its last use there, or in each arm where it is live in, and nowhere on a
// path that moves it.
func (c *relCtx) place(v V, r *Region, from int, at map[*Region][]int) {
	end := len(r.Stmts)
	if c.movedAt(v, r, end) && r.T != TBranch {
		return // moved by the terminator
	}
	if r.T == TUnreachable {
		return
	}
	if r.T == TBranch && (c.mentions(v, r, end)) {
		c.place(v, r.Then, 0, at)
		c.place(v, r.Else, 0, at)
		return
	}
	last := -1
	for i := end - 1; i >= from; i-- {
		if c.mentions(v, r, i) {
			last = i
			break
		}
	}
	if PlantReleaseFirstUse {
		for i := from; i < end; i++ {
			if c.mentions(v, r, i) {
				last = i
				break
			}
		}
	}
	switch {
	case last < 0:
		at[r] = append(at[r], from)
	case c.movedAt(v, r, last) && !PlantReleaseMoved:
		s := &r.Stmts[last]
		if s.Op == OIf {
			for _, sub := range s.Sub {
				c.place(v, sub, 0, at)
			}
		}
		// A LOOP THAT MOVES IT ON SOME EXITS RELEASES IT ON THE OTHERS (containment-research §5 step 2): a move inside a
		// loop leaves it (moveOK, `leaves`), so an exit no move reaches in its iteration is reached by none, and v, used
		// by nothing after the loop, dies there: released just before that `break`. A word looked up in a map and found
		// dies on the probe's exit that found it, and is moved into a cell on the one that claims a slot.
		if s.Op == OLoop && len(s.Sub) == 1 && !PlantLoopExitUnreleased {
			d := c.def[v].r
			for _, e := range breakRegions(s.Sub[0]) {
				end := loc{e, len(e.Stmts)}
				moved := false
				for _, m := range c.moves[v] {
					if m.at == end || c.mayFollow(d, m.at, end) {
						moved = true
					}
				}
				if !moved || PlantLoopExitAnyRelease {
					at[e] = append(at[e], len(e.Stmts))
				}
			}
		}
		// moved by the statement itself (an init, a `the`): no release
	default:
		at[r] = append(at[r], last+1)
	}
}

// Release is the pass: a release after each owned table's last use on every
// path where it is not moved. It reports how many it placed.
func Release(tg *emit.Target, f *Func) int {
	if !termRealized(tg, "release") {
		return 0
	}
	freeOverwritten(tg, f)
	endOverwritten(tg, f)
	endRemoved(tg, f)
	c := newRelCtx(tg, f)
	owned := c.ownership()
	c.dropOf = c.drops(func(v V) bool { return owned[v] })
	shared := c.shared()

	type ins = relIns
	plan := map[*Region][]ins{}
	order := sorted(owned) // in the order they are made, which of two a loop's exits hand out being the first of them
	if PlantReleaseAnyOrder {
		order = nil
		for v := range owned {
			order = append(order, v)
		}
	}
	for _, v := range order {
		if !owned[v] || !c.table(v) {
			continue
		}
		d := c.def[v]
		at := map[*Region][]int{}
		c.place(v, d.r, d.i+1, at)
		for r, is := range at {
			for _, i := range is {
				plan[r] = append(plan[r], ins{v, i})
			}
		}
	}
	c.crashed(order, owned, plan)
	n := 0
	fresh := func(ty string) V {
		v := V(len(f.Types))
		f.Types = append(f.Types, ty)
		return v
	}
	if !PlantReleasePerExit {
		joinExitReleases(c, plan, fresh, shared)
	}
	for r, is := range plan {
		at := map[int][]V{}
		for _, x := range is {
			at[x.i] = append(at[x.i], x.v)
		}
		var out []Stmt
		emitAt := func(i int) {
			for _, v := range sortedVs(at[i]) {
				// a String is released through its bytes, ρ the identity on its storage (llvm/str.utf8)

				if c.holdsNumerals(v) && !PlantNumeralsUnowned {
					if shared(v) && termRealized(tg, aloneAt) && !PlantNumbersUnasked {
						out = dropNumeralsLast(tg, f, out, v)
					} else {
						out = dropNumerals(tg, f, out, v)
					}
				}
				if c.dropOf[v] == -1 {
					if ok := fresh("bool"); shared(v) && !PlantWordsUnasked {
						p := fresh("ptr")
						out = append(out, Stmt{Op: OStorage, Args: []V{v}, Res: []V{p}, FromTerm: true},
							Stmt{Op: OCall, Name: releaseWordsLast, Args: []V{v, p}, Res: []V{ok}, FromTerm: true})
					} else {
						out = append(out, Stmt{Op: OCall, Name: releaseWords, Args: []V{v}, Res: []V{ok}, FromTerm: true})
					}
				}
				if n := c.dropOf[v]; n > 0 {
					sv, ok := fresh(fmt.Sprintf("int %d %d", n, n)), fresh("bool")
					out = append(out,
						Stmt{Op: OConst, Lit: core.Int(int64(n)), Res: []V{sv}, FromTerm: true},
						Stmt{Op: OCall, Name: "release-keys", Args: []V{v, sv}, Res: []V{ok}, FromTerm: true})
				}
				name := "release"
				if shared(v) && termRealized(tg, releaseText) && !PlantSharedReleased {
					name = releaseText
				}
				if isString(f.Types[v]) {
					b := fresh("array int 0 255")
					out = append(out, Stmt{Op: OCall, Name: "llvm/str.utf8", Args: []V{v}, Res: []V{b}, FromTerm: true})
					v = b
				}
				width := Stmt{Op: OConst, Lit: core.Int(int64(ElemBytes(tg, f.Types[v]))), FromTerm: true}
				if name == releaseText {
					out = giveUp(f, out, name, v, width)
					n++
					continue
				}
				p, ln, w, ok := fresh("ptr"), fresh("int"), fresh("int"), fresh("bool")
				width.Res = []V{w}
				out = append(out,
					Stmt{Op: OStorage, Args: []V{v}, Res: []V{p}, FromTerm: true},
					Stmt{Op: OLen, Args: []V{v}, Res: []V{ln}, FromTerm: true},
					width,
					Stmt{Op: OCall, Name: name, Args: []V{p, ln, w}, Res: []V{ok}, FromTerm: true})
				n++
			}
		}
		for i := range r.Stmts {
			emitAt(i)
			out = append(out, r.Stmts[i])
		}
		emitAt(len(r.Stmts))
		r.Stmts = out
	}
	return n
}

// WHAT A PROCESS HELD WHEN IT CRASHED is given back there. A path that ends in `abandon` ends the program, and nothing is placed on it; a process's ends the process alone, and the others go on (ADR 0270). So each value that is
// there, owned, and neither given back nor moved on the way to it, dies just before it: after it nothing of this process is read. What the crash itself says is read by it, and is left.
func (c *relCtx) crashed(order []V, owned map[V]bool, plan map[*Region][]relIns) {
	if !c.f.Process || !c.messagesOwn() || PlantCrashKeeps {
		return
	}
	var at []loc
	c.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OCall && s.Name == "abandon" && !s.FromTerm {
				at = append(at, loc{r, i})
			}
		}
	})
	was := map[V][]loc{} // where each is given back: before the statement
	for r, is := range plan {
		for _, x := range is {
			was[x.v] = append(was[x.v], loc{r, x.i})
		}
	}
	for _, v := range order {
		if !owned[v] || !c.table(v) {
			continue
		}
		d := c.def[v]
		for _, a := range at {
			// MADE BEFORE THE CRASH, in the region it is made in: a crash in the loop, or the arm, whose result v is comes before v is
			if k := depth(c.chain(a), d.r); k < 0 || !c.mayFollow(d.r, d, a) || c.chain(a)[k].i <= d.i && !PlantCrashBeforeMade {
				continue
			}
			gone := false
			for _, p := range was[v] {
				if k := depth(c.chain(a), p.r); k >= 0 {
					gone = gone || c.chain(a)[k].i >= p.i // what stands after the crash's own statement, or the loop it is in, is not done yet
				} else {
					gone = gone || c.mayFollow(d.r, loc{p.r, p.i - 1}, a)
				}
			}
			for _, m := range c.moves[v] {
				gone = gone || m.at == a || c.mayFollow(d.r, m.at, a)
			}
			for _, u := range c.uses[v] {
				gone = gone || u.at == a
			}
			if !gone {
				plan[a.r] = append(plan[a.r], relIns{v, a.i})
			}
		}
	}
}

// PlantCrashKeeps gives back nothing there, as before (TestWhatAMessageHoldsIsGivenBack).
var PlantCrashKeeps bool

// PlantCrashBeforeMade gives back too what the crash's own loop would have answered: it is read where nothing has made it (the same; W2).
var PlantCrashBeforeMade bool

// PlantReleaseAnyOrder plans the releases in a map's order, as before, so one program has two texts (TestTwoTablesDieAtOneLoopsEnd).
var PlantReleaseAnyOrder bool

// relIns is a release planned in a region: of v, before its statement i (after the last where i is its length).
type relIns struct {
	v V
	i int
}

// A RELEASE EVERY EXIT OF A LOOP MAKES IS THE LOOP'S CONTINUATION'S. Where each break of a loop ends by releasing a table of one
// type, the releases factor through the loop's join: each break moves its table into one more result of the loop, which is
// owned (a join's result whose every incoming value is owned and moved in), and it is released once, after the loop. On every
// path the same table is released, at the same point of the program's order, since nothing runs between a break and its join;
// what changes is that one release stands where k did. The windows JSON tree's parser released its stack's table in each of
// its four exits, each an inlined `lang.release` with alias scopes of its own, so LLVM merged none of the exits' arms and kept
// three loop-invariant tests in the loop over the bytes (tree-2026-12-03). The old compiler's state translation had carried
// the table out of the loop, and released it there.
//
// Two cases, as a value's scope says. A table made before the loop is in scope after it: the same one released at every exit is
// released once after the loop, the loop unchanged (moved into the loop's result it would no longer be owned, a loop lying
// between its definition and the move, W11). A table made inside the loop is not: it is carried out as one more result.
func joinExitReleases(c *relCtx, plan map[*Region][]relIns, fresh func(string) V, shared func(V) bool) {
	f := c.f
	type site struct {
		r *Region
		i int
	}
	var loops []site
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if r.Stmts[i].Op == OLoop && len(r.Stmts[i].Sub) == 1 {
				loops = append(loops, site{r, i})
			}
		}
	})
	for _, l := range loops {
		s := &l.r.Stmts[l.i]
		exits := breakRegions(s.Sub[0])
		if len(exits) < 2 {
			continue // one exit: one release already
		}
		// a release an exit makes after which nothing allocates (no call, no table made, no nested region): carried to the join,
		// it frees the same storage before any allocation could have reused it
		late := func(e *Region, i int) bool {
			for _, t := range e.Stmts[i:] {
				if t.Op == OCall || t.Op == ONew || t.Op == OArray || len(t.Sub) > 0 {
					return false
				}
			}
			return true
		}
		// the types every exit releases late
		endOf := func(e *Region, ty string) (V, int) {
			for k, x := range plan[e] {
				if late(e, x.i) && f.Types[x.v] == ty && c.dropOf[x.v] == 0 {
					return x.v, k
				}
			}
			return -1, -1
		}
		var types []string
		seen := map[string]bool{}
		for _, x := range plan[exits[0]] {
			if late(exits[0], x.i) && !seen[f.Types[x.v]] && c.dropOf[x.v] == 0 {
				seen[f.Types[x.v]] = true
				types = append(types, f.Types[x.v])
			}
		}
		for _, ty := range types {
			vs := make([]V, len(exits))
			ks := make([]int, len(exits))
			all := true
			for j, e := range exits {
				vs[j], ks[j] = endOf(e, ty)
				if vs[j] < 0 {
					all = false
					break
				}
			}
			if !all {
				continue
			}
			outside := true
			for _, v := range vs {
				outside = outside && v == vs[0] && !c.within(v, s.Sub[0])
			}
			// carried out, a table is moved into the loop's result at each break, k moves each on a path of its own: owned only for
			// the evaluator's buffers, whose moves may be several where none follows another (oneJoin, W11); the old compiler's
			// table may be moved once, so one made in its loop is left to each exit
			inside := c.news
			for _, v := range vs {
				inside = inside && c.within(v, s.Sub[0]) && !shared(v) // its last owner's, or a literal: the join's name would say neither
			}
			if !outside && !inside {
				continue // some made before the loop and some in it: left to each exit
			}
			for j, e := range exits {
				if inside {
					e.Args = append(append([]V(nil), e.Args...), vs[j])
				}
				plan[e] = append(plan[e][:ks[j]:ks[j]], plan[e][ks[j]+1:]...)
			}
			if outside {
				plan[l.r] = append(plan[l.r], relIns{vs[0], l.i + 1})
				continue
			}
			out := fresh(ty)
			s.Res = append(append([]V(nil), s.Res...), out)
			plan[l.r] = append(plan[l.r], relIns{out, l.i + 1})
		}
	}
}

// within says v is made in root or a region nested in it: a statement's result there, or one of their parameters (a loop
// body's own included).
func (c *relCtx) within(v V, root *Region) bool {
	d, ok := c.def[v]
	if !ok {
		return false
	}
	for r := d.r; r != nil; {
		if r == root {
			return true
		}
		p, ok := c.parent[r]
		if !ok {
			return false
		}
		r = p.r
	}
	return false
}

// PlantReleasePerExit releases a loop's table in each of its exits, as before (TestALoopsExitsReleaseOnce).
var PlantReleasePerExit bool

// breakRegions is the regions of a loop body that break out of it: its own, not a nested loop's.
func breakRegions(r *Region) []*Region {
	var out []*Region
	var walk func(r *Region)
	walk = func(r *Region) {
		if r.T == TBreak {
			out = append(out, r)
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
		for i := range r.Stmts {
			if r.Stmts[i].Op == OLoop {
				continue
			}
			for _, sub := range r.Stmts[i].Sub {
				walk(sub)
			}
		}
	}
	walk(r)
	return out
}

func sortedVs(vs []V) []V {
	out := append([]V(nil), vs...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// PlantW11MovedUnread has W11 take a value as owned whatever is done with it after it is moved (TestWhatIsMovedIsNoLongerOurs).
var PlantW11MovedUnread bool

// PlantReleaseWidthUnread compares no widths (TestAFileReadIsReleasedByItsOwnLayout).
var PlantReleaseWidthUnread bool

// sameWidths is whether each release's width is that of every birth that may reach it.
// taken is how many statements before a release its storage is taken, which is how many arguments it has: the storage, the length and the width; and of a text that may be nowhere, the storage and the width.
func taken(name string) int {
	switch name {
	case "release":
		return 3
	case releaseText:
		return 2
	}
	return 0
}

// giveUp says that one who has v has it no more. ITS LENGTH IS READ BY THE RELEASE, once it knows that v is somewhere and whose it is: the word a new table holds before its first store is nowhere, and so is the place of a message that
// its constructor has not, and the length loaded here of such a one was read at no address. The heap had no use for it, so LLVM left the load out, until the lists of dead regions asked it (wordnowhere-2026-12-31).
func giveUp(f *Func, out []Stmt, name string, v V, width Stmt) []Stmt {
	fresh := func(ty string) V { f.Types = append(f.Types, ty); return V(len(f.Types) - 1) }
	p, w, ok := fresh("ptr"), fresh("int"), fresh("bool")
	width.Res = []V{w}
	return append(out, Stmt{Op: OStorage, Args: []V{v}, Res: []V{p}, FromTerm: true}, width,
		Stmt{Op: OCall, Name: name, Args: []V{p, w}, Res: []V{ok}, FromTerm: true})
}

func sameWidths(c *relCtx, f *Func, relOf map[loc]V) error {
	def := map[V]*Stmt{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
		}
	})
	konst := func(v V) (int64, bool) {
		if d := def[v]; d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KInt {
			return d.Lit.Int, true
		}
		return 0, false
	}
	for at, root := range relOf {
		as := at.r.Stmts[at.i].Args
		w, ok := konst(as[len(as)-1])
		if !ok {
			continue
		}
		seen := map[V]bool{}
		var walk func(v V) error
		walk = func(v V) error {
			if seen[v] {
				return nil
			}
			seen[v] = true
			if d := def[v]; c.births[v] && d != nil && len(d.Store) == 1 {
				if p := def[d.Store[0]]; p != nil && p.Op == OCall && len(p.Args) > 1 {
					if a, ok := konst(p.Args[len(p.Args)-1]); ok && a != w {
						return fmt.Errorf("W11: table %%%d is asked at %d bytes an element and given back at %d", v, a, w)
					}
				}
			}
			for _, s := range c.edges[v] {
				if err := walk(c.rootOf(s)); err != nil {
					return err
				}
			}
			return nil
		}
		if err := walk(root); err != nil {
			return err
		}
	}
	return nil
}

// CheckReleases is W11 (ir.md §3), re-derived from the IR alone, apart from
// the pass: every release frees a table that is owned, moved nowhere, used by
// nothing after the release, released once on every path, and released in the
// loop nesting it was defined in.
func CheckReleases(tg *emit.Target, f *Func) error {
	c := newRelCtxOf(tg, f, true)
	var errs []string
	var drops []loc
	var rels []loc
	relOf := map[loc]V{}
	var walk func(r *Region)
	walk = func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OCall && (s.Name == "release-keys" || s.Name == releaseWords || s.Name == releaseWordsLast) {
				drops = append(drops, loc{r, i})
			}
			// release(storage(t), len t, w), and release-text(storage(t), w): the table released is the one
			// whose storage the first argument is
			if n := taken(s.Name); s.Op == OCall && n > 0 && len(s.Args) == n && i >= n {
				if st := &r.Stmts[i-n]; st.Op == OStorage && len(st.Res) == 1 && st.Res[0] == s.Args[0] {
					at := loc{r, i}
					rels = append(rels, at)
					relOf[at] = c.rootOf(st.Args[0])
				} else {
					errs = append(errs, fmt.Sprintf("W11: a release of %%%d, which is no table's storage", s.Args[0]))
				}
			}
			for _, sub := range s.Sub {
				walk(sub)
			}
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(f.Body)
	if len(errs) > 0 {
		return fmt.Errorf("%s", errs[0])
	}
	// A TABLE IS GIVEN BACK AT THE WIDTH IT WAS ASKED AT: the allocator chooses between the heap and whole pages by n·w, and so does the release, so two widths are two allocators.
	// Asked at 8 bytes an element and given back at 1, a text of 8,191 bytes was VirtualAlloc's and HeapFree's, and the process faulted after its last line (guards-2026-12-13).
	if err := sameWidths(c, f, relOf); err != nil && !PlantReleaseWidthUnread {
		return err
	}
	// A TEXT ANOTHER MAY HAVE IS GIVEN BACK BY ITS LAST OWNER: its end asks the count (share.go)
	if shared := c.shared(); termRealized(tg, releaseText) {
		for _, at := range rels {
			if v := relOf[at]; at.r.Stmts[at.i].Name == "release" && shared(v) {
				return fmt.Errorf("W11: %%%d may be another's, or nobody's, and it is released without asking who has it", v)
			}
		}
	}
	// owned, re-derived: a birth, or an edge target every source of which is
	// owned and moved in once, with nothing after the move and no loop between.
	some := c.someMade()
	var owned func(v V, seen map[V]bool) bool
	owned = func(v V, seen map[V]bool) bool {
		if seen[v] {
			return true
		}
		seen[v] = true
		// AN ESCAPE IS NO OWNER'S: a value handed where something else may keep it (an address taken, a host's table) is
		// owned by nothing here, born or not. W11 had asked it only of a join's sources, so a born table that escaped was
		// accepted released (containment-research §5 step 1).
		if !PlantW11EscapeUnread {
			for _, u := range c.uses[v] {
				if u.kind == useEscape {
					return false
				}
			}
		}
		// WHAT IS MOVED ON IS THE OTHER'S FROM THE MOVE: moved once on every path, and used by nothing after. Asked of a join's sources alone, a word put in a table and read
		// after the table's death was accepted (numerals-2026-12-12). PlantW11MovedUnread asks it of them alone.
		if !PlantW11MovedUnread {
			for _, m := range c.moves[v] {
				if !c.moveOK(v, m) {
					return false
				}
			}
		}
		if c.births[v] {
			return true
		}
		srcs := c.edges[v]
		if !some[v] {
			return false
		}
		for _, s := range srcs {
			if c.literalInto(v, s) {
				continue
			}
			ms := c.moves[s]
			if !owned(s, seen) || len(ms) == 0 || len(ms) > 1 && (!c.news && PlantJoinsForBuffersAlone || PlantJoinMovesTwice) {
				return false
			}
			d := c.def[s].r
			// moved once on every path: several moves of the evaluator's buffer only where none may follow another
			for _, m := range ms {
				if c.loopBetween(d, m.at) {
					return false
				}
				for _, u := range c.uses[s] {
					if u.at != m.at && c.mayFollow(d, m.at, u.at) {
						return false
					}
					if u.kind == useEscape {
						return false
					}
				}
			}
		}
		return true
	}
	if err := c.checkNumerals(func(v V) bool { return owned(v, map[V]bool{}) }); err != nil {
		return err
	}
	if err := c.checkWords(); err != nil {
		return err
	}
	// A DROP GLUE IS ITS TABLE'S RELEASE, re-derived (containment-research §3 item 5): release_keys(t, s) stands right
	// before t's release, and t's class has span s and owns every String moved into it, so each key it releases is its own.
	ds := c.drops(func(v V) bool { return owned(v, map[V]bool{}) })
	for _, at := range drops {
		s := &at.r.Stmts[at.i]
		t := c.rootOf(s.Args[0])
		n := -1 // a table of Strings' drop: ds marks it -1
		if s.Name == "release-keys" {
			n = 0
			if len(s.Args) > 1 {
				if k := c.defOf[s.Args[1]]; k != nil && k.Op == OConst && k.Lit != nil && k.Lit.Kind == core.KInt {
					n = int(k.Lit.Int)
				}
			}
		}
		own := "" // the table's own release, after its storage and what else it is given
		for _, name := range []string{"release", releaseText} {
			if j := at.i + 1 + taken(name); j < len(at.r.Stmts) && at.r.Stmts[at.i+1].Op == OStorage && c.rootOf(at.r.Stmts[at.i+1].Args[0]) == t && at.r.Stmts[j].Name == name {
				own = name
			}
		}
		if own == "" {
			return fmt.Errorf("W11: %%%d's keys are released apart from its own release", t)
		}
		if last := own == releaseText; last != (s.Name == releaseWordsLast) {
			return fmt.Errorf("W11: %%%d's words are ended by one that is not asked whether another has the table", t)
		}
		if ds[t] == 0 || ds[t] != n {
			return fmt.Errorf("W11: %%%d's keys are released, and they are not all its own: a key moved into it may have another owner", t)
		}
	}
	for _, at := range rels {
		v := relOf[at]
		d := c.def[v]
		switch {
		case !owned(v, map[V]bool{}):
			return fmt.Errorf("W11: %%%d is released, and it is not owned: its storage may have another reference", v)
		case len(c.moves[v]) > 0:
			for _, m := range c.moves[v] {
				if !c.mayFollow(d.r, at, m.at) && !c.mayFollow(d.r, m.at, at) {
					continue // the move and the release are on exclusive paths
				}
				return fmt.Errorf("W11: %%%d is released on a path where it is moved on", v)
			}
		}
		if c.loopBetween(d.r, at) {
			return fmt.Errorf("W11: %%%d is released inside a loop it is defined outside of, once an iteration", v)
		}
		for _, u := range c.uses[v] {
			if u.at == at || relOf[u.at] == v {
				continue
			}
			// the release's own storage and length, taken just before it
			if s := stmtAt(u.at); s != nil && (s.Op == OLen || s.Op == OStorage) && u.at.r == at.r && at.i-3 <= u.at.i && u.at.i < at.i {
				continue
			}
			if c.mayFollow(d.r, at, u.at) {
				return fmt.Errorf("W11: %%%d is used after it is released", v)
			}
		}
		for _, other := range rels {
			if other != at && relOf[other] == v && c.mayFollow(d.r, at, other) {
				return fmt.Errorf("W11: %%%d is released twice on one path", v)
			}
		}
	}
	return nil
}

func stmtAt(at loc) *Stmt {
	if at.i >= 0 && at.i < len(at.r.Stmts) {
		return &at.r.Stmts[at.i]
	}
	return nil
}

// identityCoercion is a host operation whose term is its one argument's
// address, `getelementptr i8, ${x}, i64 0` (loaded as `%1`), from a table to
// a value this pass does not follow: its result is that table's own storage.
func identityCoercion(q emit.Prim) bool {
	if len(q.Args) != 1 || q.Result == "" {
		return false
	}
	if strings.HasPrefix(q.Result, "array") && (PlantStringEscapes || q.Args[0] != "string") {
		return false
	}
	return strings.TrimSpace(q.Form) == "getelementptr i8, %1, i64 0"
}

// PlantPiLate registers a π's renaming only when the walk reaches its region, as before: a table an arm yields through a
// π escapes, and is never released (TestATableYieldedThroughAPiIsReleased).
var PlantPiLate bool

// PlantLoopExitUnreleased places no release in a loop that moves the value on some exit, as before: a word found in a
// map is leaked (TestAMapsKeysAreReleasedWithIt).
var PlantLoopExitUnreleased bool

// PlantLoopExitAnyRelease releases the value at every exit of such a loop, the one that moved it too, and W11 refuses it.
var PlantLoopExitAnyRelease bool

// PlantGrowEscapes reads a map's growth as any call answering a table, its argument escaping: no map is released.
var PlantGrowEscapes bool

// PlantKeyNotMoved reads a key's address stored into a cell as an escape, as before containment-research step 2: no map
// releases its keys (TestAMapsKeysAreReleasedWithIt).
var PlantKeyNotMoved bool

// PlantKeyReadUnborrowed reads a key read out of its map as no one's: the map is released before the key's last use, and
// W11, which reads the borrow, refuses it.
var PlantKeyReadUnborrowed bool

// PlantDropAnyMap gives a map its drop glue whether or not every key moved into it is owned: a literal key is released
// from static data, and W11 refuses it.
var PlantDropAnyMap bool

// PlantW11EscapeUnread is W11 as it was, reading no escape of a birth.
var PlantW11EscapeUnread bool

// PlantStringEscapes reads a coercion between a table and its String as an escape, as before containment-research: no
// string made at run time is released.
var PlantStringEscapes bool

// PlantCoercionLate reads a text's name for its table when its statement is met, after the choice that yields it (TestATextMadeIsReleased).
var PlantCoercionLate bool

// PlantAddressBorrows reads `ptrtoint`'s argument as borrowed: a map's key is released under the map that holds its
// address, and W11 refuses it.
var PlantAddressBorrows bool

// PlantCoercionBorrows reads llvm/str.text as borrowing its table, as before
// strings-2026-11-16: a program's table is then released under its string.
var PlantCoercionBorrows bool

// consumer is the index of the statement after i in r that uses v, or −1.
func consumer(r *Region, i int, v V) int {
	for j := i + 1; j < len(r.Stmts); j++ {
		for _, a := range r.Stmts[j].Args {
			if a == v {
				return j
			}
		}
	}
	return -1
}

// PlantFnReleasedEarly places a λ's region at its `fn` statement, as before:
// a table the λ reads is then released before the call that applies it
// (TestACallbackCapturesItsEnvironmentThroughTheContextWord, windows only).
var PlantFnReleasedEarly bool
