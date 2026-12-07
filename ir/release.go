package ir

import (
	"fmt"
	"strings"

	"oroboros/core"
	"oroboros/emit"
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
	// PlantReleaseFrozenBuild releases every build's storage after the build,
	// its buffer frozen into a result or not: freed, then read; and the
	// evaluator's buffer at its freeze, read as a borrow and not a move.
	PlantReleaseFrozenBuild bool
)

// A BUILD'S BUFFER NOT FROZEN OUT DIES AT THE BUILD'S END (gauntlet-2026-11-16).
// A build's region holds its buffer's full view, and the region's yield is the
// build's value (ADR 0031): a product of frozen buffers and values. A buffer the
// yield freezes passes its view on, as a table, a birth the rules above follow.
// One the yield does not freeze returns the view at the region's end, and
// nothing outside the region names it, so its storage is dead right after the
// build: release(p, n, w), with p, n, w its allocation's own. Until this rule a
// buffer whose scope's value was an integer (a stack, a worklist) was never
// released: the JSON tree leaked 18 KiB a call on windows.
//
// own(b) is the least set holding the region's buffer parameter and closed
// under each statement's results: a result that is a buffer or a table and
// has an argument in own; by position, a loop's body parameter whose initial
// value or any continuing value is in own and a loop's, an if's or a nested
// build's result whose breaking or yielded value is; a π of a value in own. An
// integer read from the buffer is no member. Taking a member too many only
// keeps a storage alive, so own may over-approximate b's descendants and never
// under-approximate them: the build is dead at its end iff no value its region
// yields to it is in own.
func ownOf(f *Func, b *Stmt) map[V]bool {
	if len(b.Sub) == 0 || len(b.Sub[0].Params) == 0 {
		return nil
	}
	own := map[V]bool{b.Sub[0].Params[0]: true}
	tableOrBuffer := func(v V) bool {
		return v >= 0 && int(v) < len(f.Types) &&
			(strings.HasPrefix(f.Types[v], "array") || strings.HasPrefix(f.Types[v], "buffer"))
	}
	mark := func(v V) bool {
		if own[v] || !tableOrBuffer(v) {
			return false
		}
		own[v] = true
		return true
	}
	var exits func(r *Region, t Term, on func(*Region))
	exits = func(r *Region, t Term, on func(*Region)) {
		if r.T == TBranch {
			exits(r.Then, t, on)
			exits(r.Else, t, on)
		} else if r.T == t {
			on(r)
		}
	}
	// by position: result j is in own when some terminator of kind t yields a
	// member at j
	byPos := func(sub *Region, t Term, res []V) bool {
		changed := false
		exits(sub, t, func(x *Region) {
			for j, a := range x.Args {
				if own[a] && j < len(res) && mark(res[j]) {
					changed = true
				}
			}
		})
		return changed
	}
	for changed := true; changed; {
		changed = false
		var walk func(r *Region)
		walk = func(r *Region) {
			for _, p := range r.Pis {
				if own[p.Of] && mark(p.V) {
					changed = true
				}
			}
			for i := range r.Stmts {
				s := &r.Stmts[i]
				switch {
				case s.Op == OLoop:
					body := s.Sub[0]
					for j, a := range s.Args {
						if own[a] && j < len(body.Params) && mark(body.Params[j]) {
							changed = true
						}
					}
					changed = byPos(body, TContinue, body.Params) || changed
					changed = byPos(body, TBreak, s.Res) || changed
				case s.Op == OIf || s.Op == OBuild || s.Op == OBuildMap:
					for _, sub := range s.Sub {
						changed = byPos(sub, TYield, s.Res) || changed
					}
				case len(s.Sub) > 0:
					// an operation with a region this rule does not name: every
					// result a member when anything it reads or yields is one
					hit := false
					for _, a := range s.Args {
						hit = hit || own[a]
					}
					for _, sub := range s.Sub {
						for _, t := range []Term{TYield, TBreak, TContinue} {
							exits(sub, t, func(x *Region) {
								for _, a := range x.Args {
									hit = hit || own[a]
								}
							})
						}
					}
					for _, v := range s.Res {
						if hit && mark(v) {
							changed = true
						}
					}
				default:
					for _, a := range s.Args {
						if own[a] {
							for _, v := range s.Res {
								if mark(v) {
									changed = true
								}
							}
							break
						}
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
		walk(b.Sub[0])
	}
	return own
}

// deadBuild reports a build whose region yields it no member of own: its
// buffer is frozen into none of its results.
func deadBuild(f *Func, b *Stmt) bool {
	if b.Op != OBuild || len(b.Store) != 1 {
		return false
	}
	if PlantReleaseFrozenBuild {
		return true
	}
	own := ownOf(f, b)
	if own == nil {
		return false
	}
	dead := true
	var exits func(r *Region)
	exits = func(r *Region) {
		if r.T == TBranch {
			exits(r.Then)
			exits(r.Else)
			return
		}
		if r.T == TYield {
			for _, a := range r.Args {
				dead = dead && !own[a]
			}
		}
	}
	exits(b.Sub[0])
	return dead
}

// allocOf is the statement in r before index i that allocates p: `alloc` or
// `alloc-raw` of (n, w), which Storage places before the build it serves.
func allocOf(r *Region, i int, p V) *Stmt {
	for k := i - 1; k >= 0; k-- {
		s := &r.Stmts[k]
		if len(s.Res) == 1 && s.Res[0] == p {
			if s.Op == OCall && (s.Name == "alloc" || s.Name == "alloc-raw") && len(s.Args) == 2 {
				return s
			}
			return nil
		}
	}
	return nil
}

// A loc is a point of the function: a statement of a region, or its
// terminator at index len(Stmts).
type loc struct {
	r *Region
	i int
}

// relCtx is the function's region tree and every table's uses.
type relCtx struct {
	tg     *emit.Target
	f      *Func
	news   bool             // its buffers are the evaluator's, made by `new`
	parent map[*Region]loc  // the statement or terminator a region is nested in
	loopOf map[*Region]bool // a loop's body
	def    map[V]loc        // a value's definition: a statement, or a region's start (i = −1)
	uses   map[V][]use      // every use of a table
	births map[V]bool       // a build, tabulate or array literal with its storage
	edges  map[V][]V        // a parameter's or result's incoming values
	moves  map[V][]use      // each table's moves
	alias  map[V]V          // a π's name: the reference it renames
	w11    bool             // W11's context: the pass's planted faults are not its
	// THE CONTAINMENT (containment-research §3): each String moved into a map's cell, by its address; the tables a
	// borrow read out of a map is stored into, whose uses are the map's too; and, after ownership, the slot span of each
	// table released by its drop glue
	keysIn   []keyMove
	borrows  []borrowExt
	dropOf   map[V]int
	borrowOf map[V]V       // a String read out of a table's cell: its owner, the table
	elemRead []elemAt      // each String read out of a table of Strings, a borrow where the table owns its elements
	strIn    []keyMove     // each String moved into a table of Strings that owns its elements
	strOwns  map[V]bool    // the classes of tables of Strings whose every element stored is a word or the empty literal
	stored   []storedAt    // each String stored into a table, a set's element
	users    map[V][]*Stmt // each value's statement uses
	defOf    map[V]*Stmt   // each value's defining statement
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
func (c *relCtx) rootOf(v V) V {
	for {
		a, ok := c.alias[v]
		if !ok {
			return v
		}
		v = a
	}
}

func (c *relCtx) table(v V) bool {
	return v >= 0 && int(v) < len(c.f.Types) && (strings.HasPrefix(c.f.Types[v], "array") ||
		c.news && strings.HasPrefix(c.f.Types[v], "buffer") || isString(c.f.Types[v]) && !PlantStringEscapes)
}

// isString says a type is the language's String, on this layer the table of its UTF-8 (llvm/str).
func isString(ty string) bool { return ty == "string" }

// A WORD IS BORN BY ι (ADR 0095, containment-research §3 item 1): `ascii(b, lo, n)` is one copy on every target, so its
// String is a fresh table, a birth, released at its death through its bytes. A program function's String is no birth here:
// a literal it returns is static data.
// No program reaches that rule today: ADR 0214 keeps a definition only where its values are words, and an outlined one is made
// after this pass (ir/outline.go), so it is the conservative side, a leak and never a release of static data.
func stringBirth(s *Stmt) bool { return s.Op == OCall && s.Name == "ascii" && len(s.Res) == 1 }

// analyse indexes the function: its region tree, its definitions, the table
// values' uses, and the edges a move follows.
func newRelCtx(tg *emit.Target, f *Func) *relCtx { return newRelCtxOf(tg, f, false) }

// newRelCtxOf is newRelCtx, for W11 where w11 holds: the pass's planted faults are then not read.
func newRelCtxOf(tg *emit.Target, f *Func, w11 bool) *relCtx {
	c := &relCtx{tg: tg, f: f, w11: w11, parent: map[*Region]loc{}, loopOf: map[*Region]bool{}, def: map[V]loc{},
		uses: map[V][]use{}, births: map[V]bool{}, edges: map[V][]V{}, moves: map[V][]use{}, alias: map[V]V{}}
	c.users, c.defOf = map[V][]*Stmt{}, map[V]*Stmt{}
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
	root := func(v V) V {
		for {
			a, ok := c.alias[v]
			if !ok {
				return v
			}
			v = a
		}
	}
	edge := func(to, from V) { c.edges[to] = append(c.edges[to], root(from)) }
	add := func(v V, u use) {
		v = root(v)
		if c.table(v) {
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
				if c.table(pi.V) {
					c.alias[pi.V] = root(pi.Of)
				}
			}
		})
	}
	var walk func(r *Region)
	walk = func(r *Region) {
		for _, p := range r.Params {
			c.def[p] = loc{r, -1}
		}
		for _, pi := range r.Pis {
			c.def[pi.V] = loc{r, -1}
			if c.table(pi.V) {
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
				if s.Op == OLoop && k == 0 {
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
			switch s.Op {
			case OIndex:
				for j, a := range s.Args {
					add(a, use{at: at, kind: map[bool]int{true: useBorrow, false: useEscape}[j == 0]})
				}
				if len(s.Res) == 1 && len(s.Args) == 2 && isString(f.Types[s.Res[0]]) && c.table(root(s.Args[0])) {
					c.elemRead = append(c.elemRead, elemAt{s.Res[0], root(s.Args[0])})
				}
			case OLen, OStorage:
				add(s.Args[0], use{at: at, kind: useBorrow})
			case OCall:
				// AN IDENTITY COERCION IS A RENAMING, as a π is
				// (strings-2026-11-16): llvm/str.text's term is its argument, so
				// its String is the table's own storage. A String is no table
				// this pass follows, so the table escapes into it and is never
				// released, where a borrow would free it under the string.
				if identityCoercion(tg.Prims[s.Name]) && PlantCoercionBorrows && !c.w11 {
					for _, a := range s.Args {
						add(a, use{at: at, kind: useBorrow})
					}
					continue
				}
				if identityCoercion(tg.Prims[s.Name]) {
					// A STRING IS ITS TABLE (containment-research §3 item 1): a
					// coercion of a table the pass follows is a renaming of it, as a
					// π is, so its String's uses are the table's, and the storage is
					// released once, after the last of either name. A coercion of
					// anything else (a literal, a host's string) escapes, as before.
					if len(s.Args) == 1 && len(s.Res) == 1 && c.table(root(s.Args[0])) && !PlantStringEscapes {
						c.alias[s.Res[0]] = root(s.Args[0])
						continue
					}
					// A KEY READ OUT OF ITS MAP IS A BORROW (containment-research §2): the String at a cell's address,
					// str.at(llvm.pointer(t[x])), is the map's, so its uses are t's and t lives through them
					if t, ok := c.cellRead(s.Args[0]); ok && len(s.Res) == 1 && (!PlantKeyReadUnborrowed || c.w11) {
						if c.borrowOf == nil {
							c.borrowOf = map[V]V{}
						}
						c.borrowOf[s.Res[0]] = root(t)
						continue
					}
					for _, a := range s.Args {
						add(a, use{at: at, kind: useEscape})
					}
					continue
				}
				// A MAP'S GROWTH IS A MOVE (ADR 0215): its result is the table's successor wherever its storage now lies, as a
				// `set`'s is; the old storage, where it grew, is given back inside the term
				if (s.Name == "map-grow" || s.Name == "maps-grow") && len(s.Args) == 2 && len(s.Res) == 1 && (!PlantGrowEscapes || c.w11) {
					add(s.Args[0], use{at: at, kind: useMove, to: s.Res[0]})
					edge(s.Res[0], s.Args[0])
					continue
				}
				// AN ADDRESS OUTLIVES ITS CALL: `ptrtoint` (llvm/str.address, a map's key cell)
				// hands the storage to whatever holds the integer, so its argument escapes;
				// read as the borrow every other call's argument is, the key is released while
				// the map still holds it.
				if strings.HasPrefix(strings.TrimSpace(tg.Prims[s.Name].Form), "ptrtoint") && (!PlantAddressBorrows || c.w11) {
					// A KEY MOVED INTO ITS MAP (containment-research §3 item 2): the address's one use is a `set` of it
					// into a table's cell, so the String is that table's from here on, moved and never released by
					// its own name; the table's drop glue releases it, where every key moved into its storage is owned.
					if tab, ok := c.cellOf(s.Res[0]); ok && len(s.Args) == 1 && (!PlantKeyNotMoved || c.w11) {
						add(s.Args[0], use{at: at, kind: useMove})
						c.keysIn = append(c.keysIn, keyMove{root(s.Args[0]), tab})
						continue
					}
					for _, a := range s.Args {
						add(a, use{at: at, kind: useEscape})
					}
					continue
				}
				// A PROGRAM FUNCTION'S CALL IS THE FRAME RULE (ADR 0101): its
				// arguments are borrowed and its result is a birth, owned here;
				// W13 checks the callee returns no argument of its own.
				if tg.Prims[s.Name].Program && !PlantCallArgsEscape {
					for _, a := range s.Args {
						add(a, use{at: at, kind: useBorrow})
					}
					for _, r := range s.Res {
						if c.table(r) && !isString(f.Types[r]) {
							c.births[r] = true
						}
					}
					continue
				}
				ret := false
				// a String answered is no table an argument escapes into: every call answering one copies (ascii,
				// utf8_decode's text_v, ++), but an identity coercion, a renaming above; so the pass read it before
				// strings were tables, and so it reads it now
				for _, r := range s.Res {
					ret = ret || c.table(r) && !isString(f.Types[r]) || strings.HasPrefix(f.Types[r], "buffer")
				}
				for _, a := range s.Args {
					add(a, use{at: at, kind: map[bool]int{true: useEscape, false: useBorrow}[ret]})
				}
			case OCellRef:
				// A STRUCT'S TABLE FIELD IS MOVED INTO ITS CELL AND OUT AT ITS
				// READ (ADR 0136 item 1): the copy is written into the struct and
				// read back as the same storage, so where the cell's one read of
				// that leaf follows in this region, and the cell meets nothing but
				// the host's call and its reads, the read is the copy's one owner,
				// a move as a π's renaming is, across the call that borrows the
				// cell. Any other use keeps the copy escaping: a leak, never a
				// use after free.
				for j, a := range s.Args {
					if g, ok := c.fieldRead(r, i, j); ok && !PlantFieldCopyEscapes {
						add(a, use{at: at, kind: useMove, to: g})
						edge(g, a)
						continue
					}
					add(a, use{at: at, kind: useEscape})
				}
			case OThe:
				add(s.Args[0], use{at: at, kind: useMove, to: s.Res[0]})
				edge(s.Res[0], s.Args[0])
			case OSet, OFreeze:
				if s.Op == OFreeze && c.news && PlantReleaseFrozenBuild {
					add(s.Args[0], use{at: at, kind: useBorrow}) // the buffer freed after its freeze, the table read after
					break
				}
				if !c.news {
					for _, a := range s.Args {
						add(a, use{at: at, kind: useEscape})
					}
					break
				}
				add(s.Args[0], use{at: at, kind: useMove, to: s.Res[0]})
				edge(s.Res[0], s.Args[0])
				for j, a := range s.Args[1:] {
					// A TABLE OF BORROWS (containment-research §2): a key read out of a map stored into a table is still
					// the map's, so the map lives while the table's storage is used, and the table owns only itself
					if j == 1 && s.Op == OSet && c.table(root(a)) && isString(f.Types[a]) {
						c.stored = append(c.stored, storedAt{root(a), s.Res[0], at})
					}
					add(a, use{at: at, kind: useEscape})
				}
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
				for _, a := range s.Args {
					add(a, use{at: at, kind: useEscape})
				}
			}
			if stringBirth(s) && c.table(s.Res[0]) {
				c.births[s.Res[0]] = true
			}
			// A BIRTH: the one table a storage-bearing statement makes.
			if len(s.Store) > 0 && (s.Op == OBuild || s.Op == OTabulate || s.Op == OArray || s.Op == ONew && c.news) {
				var made []V
				for _, v := range s.Res {
					if c.table(v) {
						made = append(made, v)
					}
				}
				if len(made) == 1 {
					c.births[made[0]] = true
				}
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
			// Moves were recorded by their owner; a yield no owner records is
			// the function's own, its result, which escapes. So is any value a
			// region yields to an operation that is not an `if` (a build's
			// buffer, a tabulate's element).
			for _, a := range r.Args {
				if !c.recorded(root(a), end) {
					add(a, use{at: end, kind: useEscape})
				}
			}
		}
	}
	walk(f.Body)
	c.containStrings()
	c.extendBorrows()
	return c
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

	for cls, sts := range stores {
		ok := true
		for _, st := range sts {
			if !c.births[st.a] && !c.emptyLiteral(st.a) {
				ok = false
			}
		}
		if !ok && !(PlantStrDropAny && !c.w11) {
			continue
		}
		if c.strOwns == nil {
			c.strOwns = map[V]bool{}
		}
		c.strOwns[cls] = true
		for _, st := range sts {
			if !c.births[st.a] {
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
	for _, e := range c.elemRead {
		if c.strOwns[find(c.rootOf(e.tab))] && (!PlantStrElemUnborrowed || c.w11) {
			if c.borrowOf == nil {
				c.borrowOf = map[V]V{}
			}
			c.borrowOf[e.res] = c.rootOf(e.tab)
		}
	}
}

// emptyLiteral says v is the constant "", static data a table of Strings may be born full of.
func (c *relCtx) emptyLiteral(v V) bool {
	d := c.defOf[v]
	return d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KStr && d.Lit.Str == ""
}

// PlantStrElemUnborrowed reads an element read out of a table of Strings as no one's: the table, and its words, are released
// before the element's last use, and W11 refuses it.
var PlantStrElemUnborrowed bool

// PlantStrDropAny gives a table of Strings its drop glue whatever is stored into it: a literal stored there would be
// released from static data, and W11 refuses it.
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
	owner := map[V]V{} // a borrow class: its owner
	for b, t := range c.borrowOf {
		owner[find(b)] = t
	}
	for _, st := range c.stored {
		t, ok := owner[find(st.a)]
		if !ok || PlantKeyReadUnborrowed && !c.w11 {
			continue
		}
		for k, u := range c.uses[st.a] {
			if u.at == st.at && u.kind == useEscape {
				c.uses[st.a][k].kind = useBorrow
			}
		}
		c.borrows = append(c.borrows, borrowExt{t, st.via})
	}
	// a borrowed String whose address a map's cell holds: the map is a borrower of its owner
	for _, k := range c.keysIn {
		if t, ok := owner[find(k.k)]; ok {
			c.borrows = append(c.borrows, borrowExt{t, k.tab})
		}
	}
	vias := map[V][]V{} // each owner's classes of uses: its borrows' and its borrowers'
	for cls, t := range owner {
		vias[t] = append(vias[t], cls)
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
						st.Op == OCall && (st.Name == "release" || st.Name == "release-keys" || st.Name == "release-strings" || st.Name == "llvm/str.utf8")) {
						continue
					}
					k := use{at: u.at, kind: useBorrow}
					if u.kind == useEscape {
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
		has[cls] = true
		if !owned(k.k) {
			bad[cls] = true
		}
	}
	out := map[V]int{}
	for v := range c.uses {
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
	for v := range c.uses {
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
				case t.Op == OCall && !c.tg.Prims[t.Name].Program:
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
func (c *relCtx) chain(at loc) []loc {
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
// are exclusive.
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
			return pb.i > pa.i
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

// oneJoin says a buffer of the evaluator's is moved once on every path: its moves each on a path of its own, none of them
// possibly followed by another (a `set` in one arm of a choice and a yield in the other), as a single move is.
func (c *relCtx) oneJoin(v V) bool {
	if !c.news || PlantJoinMovesTwice || len(c.moves[v]) == 0 {
		return false
	}
	d := c.def[v].r
	ms := c.moves[v]
	for i := range ms {
		for j := range ms {
			if i != j && c.mayFollow(d, ms[i].at, ms[j].at) {
				return false
			}
		}
	}
	return true
}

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
	for changed := true; changed; {
		changed = false
		for v := range owned {
			ok := c.births[v] || len(c.edges[v]) > 0
			for _, u := range c.uses[v] {
				ok = ok && u.kind != useEscape
			}
			for _, s := range c.edges[v] {
				if !owned[s] {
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
	c := newRelCtx(tg, f)
	owned := c.ownership()
	c.dropOf = c.drops(func(v V) bool { return owned[v] })

	type ins = relIns
	plan := map[*Region][]ins{}
	for v := range owned {
		if !c.table(v) {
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
	n := 0
	fresh := func(ty string) V {
		v := V(len(f.Types))
		f.Types = append(f.Types, ty)
		return v
	}
	if !PlantReleasePerExit {
		joinExitReleases(c, plan, fresh)
	}
	// a build's buffer frozen into none of its results, released right after
	// the build by its allocation's own (n, w)
	dead := map[*Region]map[int]*Stmt{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if !deadBuild(f, s) {
				continue
			}
			if a := allocOf(r, i, s.Store[0]); a != nil {
				if dead[r] == nil {
					dead[r] = map[int]*Stmt{}
				}
				dead[r][i] = a
			}
		}
	})
	for r := range dead { // a region with a dead build and no table's release
		if _, ok := plan[r]; !ok {
			plan[r] = nil
		}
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

				if c.dropOf[v] == -1 {
					ok := fresh("bool")
					out = append(out, Stmt{Op: OCall, Name: "release-strings", Args: []V{v}, Res: []V{ok}, FromTerm: true})
				}
				if n := c.dropOf[v]; n > 0 {
					sv, ok := fresh(fmt.Sprintf("int %d %d", n, n)), fresh("bool")
					out = append(out,
						Stmt{Op: OConst, Lit: core.Int(int64(n)), Res: []V{sv}, FromTerm: true},
						Stmt{Op: OCall, Name: "release-keys", Args: []V{v, sv}, Res: []V{ok}, FromTerm: true})
				}
				if isString(f.Types[v]) {
					b := fresh("array int 0 255")
					out = append(out, Stmt{Op: OCall, Name: "llvm/str.utf8", Args: []V{v}, Res: []V{b}, FromTerm: true})
					v = b
				}
				p, ln, w, ok := fresh("ptr"), fresh("int"), fresh("int"), fresh("bool")
				out = append(out,
					Stmt{Op: OStorage, Args: []V{v}, Res: []V{p}, FromTerm: true},
					Stmt{Op: OLen, Args: []V{v}, Res: []V{ln}, FromTerm: true},
					Stmt{Op: OConst, Lit: core.Int(int64(ElemBytes(tg, f.Types[v]))), Res: []V{w}, FromTerm: true},
					Stmt{Op: OCall, Name: "release", Args: []V{p, ln, w}, Res: []V{ok}, FromTerm: true})
				n++
			}
		}
		for i := range r.Stmts {
			emitAt(i)
			out = append(out, r.Stmts[i])
			if a := dead[r][i]; a != nil {
				ok := fresh("bool")
				out = append(out, Stmt{Op: OCall, Name: "release", Args: []V{r.Stmts[i].Store[0], a.Args[0], a.Args[1]},
					Res: []V{ok}, FromTerm: true})
				n++
			}
		}
		emitAt(len(r.Stmts))
		r.Stmts = out
	}
	return n
}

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
func joinExitReleases(c *relCtx, plan map[*Region][]relIns, fresh func(string) V) {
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
				inside = inside && c.within(v, s.Sub[0])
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
			if s.Op == OCall && (s.Name == "release-keys" || s.Name == "release-strings") {
				drops = append(drops, loc{r, i})
			}
			// release(storage(t), len t, w): the table released is the one
			// whose storage the first argument is
			if s.Op == OCall && s.Name == "release" && len(s.Args) == 3 && i >= 1 &&
				r.Stmts[i-1].Op == OBuild && len(r.Stmts[i-1].Store) == 1 && r.Stmts[i-1].Store[0] == s.Args[0] {
				if err := checkDeadBuildRelease(f, r, i); err != nil {
					errs = append(errs, err.Error())
				}
			} else if s.Op == OCall && s.Name == "release" && len(s.Args) == 3 && i >= 3 {
				if st := &r.Stmts[i-3]; st.Op == OStorage && len(st.Res) == 1 && st.Res[0] == s.Args[0] {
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
	// owned, re-derived: a birth, or an edge target every source of which is
	// owned and moved in once, with nothing after the move and no loop between.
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
		if c.births[v] {
			return true
		}
		srcs := c.edges[v]
		if len(srcs) == 0 {
			return false
		}
		for _, s := range srcs {
			ms := c.moves[s]
			if !owned(s, seen) || len(ms) == 0 || len(ms) > 1 && (!c.news || PlantJoinMovesTwice) {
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
		if at.i+4 >= len(at.r.Stmts) || at.r.Stmts[at.i+1].Op != OStorage || c.rootOf(at.r.Stmts[at.i+1].Args[0]) != t ||
			at.r.Stmts[at.i+4].Name != "release" {
			return fmt.Errorf("W11: %%%d's keys are released apart from its own release", t)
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

// checkDeadBuildRelease is W11 for a build's storage released after it,
// re-derived: the region freezes no member of own(b), the release's size is
// the allocation's own (n, w), and nothing else in the function names p, so
// this release is its one death and nothing reads it after.
func checkDeadBuildRelease(f *Func, r *Region, i int) error {
	b, rel := &r.Stmts[i-1], &r.Stmts[i]
	p := rel.Args[0]
	own := ownOf(f, b)
	frozen := own == nil
	var exits func(x *Region)
	exits = func(x *Region) {
		if x.T == TBranch {
			exits(x.Then)
			exits(x.Else)
		} else if x.T == TYield {
			for _, a := range x.Args {
				frozen = frozen || own[a]
			}
		}
	}
	exits(b.Sub[0])
	if frozen {
		return fmt.Errorf("W11: the storage of a build is released after it, and its buffer is frozen into the build's value")
	}
	a := allocOf(r, i-1, p)
	if a == nil || a.Args[0] != rel.Args[1] || a.Args[1] != rel.Args[2] {
		return fmt.Errorf("W11: a build's storage %%%d is released by a size that is not its allocation's", p)
	}
	names := 0
	f.Walk(func(x *Region) {
		for k := range x.Stmts {
			s := &x.Stmts[k]
			for _, v := range append(append([]V(nil), s.Args...), s.Store...) {
				if v == p {
					names++
				}
			}
		}
		for _, v := range x.Args {
			if v == p {
				names++
			}
		}
	})
	if names != 2 { // the build's store and the release
		return fmt.Errorf("W11: a build's storage %%%d is named %d times, not by its build and its release alone", p, names)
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
