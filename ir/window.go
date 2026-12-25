package ir

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// W18: A WINDOW IS NOT READ PAST ITS END (ADR 0191 item 3, window-research.md §4).
// A table a host call answers is a window where its declaration does not claim it
// given (emit/window.go): its memory is a part of the host's, and means what it
// meant at the call until a call that may write it. Theorem W: if every read of
// the window, and of every value that may share its memory, comes before the
// first such call, the program means what it means with a copy made at the call.
//
// WHICH CALLS MAY. A window's owners are the host objects its call was given. An
// owner is OWN to the function where each call it comes from claims it new, `ensure
// s ↦ _`: the memory its methods answer parts of, no other name has. And it stays
// so where it is only ever a receiver, the `self` of its type's method, lent for
// the call. Then nothing reaches it but by name, and a call ends the window iff
// the owner is among its arguments. An owner that is not own, or is handed to any
// other parameter, which may keep it anywhere, is reached by every call that is
// not pure; and so is a window with no owner.
//
// A CALL GIVEN THE WINDOW reads it while it runs, so it is a use past the end
// unless the call ends nothing, leaves the table as it was and keeps no part of
// it, `ensure p' == p && p' ↦ _`, io.Writer's two sentences.
//
// What may share the memory is closed under the edges a value flows along, and
// each member is asked where it is defined: no ending call may lie between its
// definition and a use of it.
//
// A HANDLE READ OUT OF A WINDOW IS A VALUE, its identity, and no part of the
// window's memory: the copy theorem W is about has the same one. So it HOLDS
// and does not share: it may be used past the window's end, given to any call,
// and put in a table of the program's own, which is the copy a refusal asks
// for. What a call answers of it, a table, is the host's memory again. But the
// handle is a part of the owner, whose memory it was found in (tableOwners): a call given it,
// or what is made of it, ends the window as a call given the owner does.

// PlantPureAnswerShared reads a pure call's answer as sharing its arguments' memory even where the declaration claims it
// new (TestAPureCallsNewAnswerIsNoWindow).
var PlantPureAnswerShared bool

// PlantPiForgetsItsWindow asks a window's end of each π alone, from its arm on, as before (TestAWindowEnds).
var PlantPiForgetsItsWindow bool

// CheckWindows refuses a window read past its end.
func CheckWindows(tg *emit.Target, f *Func) error {
	w := newWinCtx(tg, f)
	w.scan(f.Body)
	if len(w.made) == 0 {
		return nil
	}
	w.owned()
	for _, v := range w.made {
		if err := w.check(v); err != nil {
			return err
		}
	}
	return nil
}

func newWinCtx(tg *emit.Target, f *Func) *winCtx {
	return &winCtx{tg: tg, f: f, c: newRelCtx(tg, f), uses: map[V][]loc{}, flow: map[V][]V{},
		draws: map[V][]V{}, asks: map[V][]V{}, same: map[V][]V{}, loose: map[V]bool{}, elem: map[V]bool{}, of: map[V]V{}, conn: map[V]V{}, into: map[V][]V{}, askedOf: map[V][]V{}, given: map[V]bool{}, elemOf: map[V]V{}}
}

type winCtx struct {
	tg      *emit.Target
	f       *Func
	c       *relCtx
	uses    map[V][]loc // every place a value is an operand
	flow    map[V][]V   // a value to those that may share its memory
	draws   map[V][]V   // a table to the handles read out of it
	asks    map[V][]V   // a value to what a call given it answers
	same    map[V][]V   // a value to those it flows to unchanged
	loose   map[V]bool  // a value no longer the function's own
	of      map[V]V     // a π to the value it is
	elem    map[V]bool  // an element of a table, which its other readers have
	calls   []loc       // the calls that are not pure
	made    []V         // the windows
	all     map[V][]V   // same, both ways: one object's names
	notOwn  map[V]bool  // loose or an element, closed under an object's names
	away    map[V]bool  // loose alone, closed so
	conn    map[V]V     // the connection graph's union-find (window-research §3): objects that meet in one call
	into    map[V][]V   // an object to the tables built of it
	elemOf  map[V]V     // an element to the table it was read out of
	askedOf map[V][]V   // the objects a table was answered by a call given them
	tableOf map[V][]V   // a table to the objects that own its elements, none where one may be another's
	given   map[V]bool  // a table given to a call that keeps no part of it
	comps   *comps      // the components, once the graph is whole
	callNo  map[loc]int // a call's place in calls
}

// comps are the connection graph's components of objects, by their root, each found once: the graph does not change after owned, and asked of each
// value a component was the whole function walked, so a function of n objects cost n² (bigcompile-2026-12-23).
type comps struct {
	of  map[V][]V        // a root to its objects, in order
	out map[V]bool       // the function's parameters and what it answers
	own map[V]map[V]bool // a root to its component's names, nil where one of them is anyone's
}

func (w *winCtx) components() *comps {
	if w.comps != nil {
		return w.comps
	}
	for x, ys := range w.all { // an object's names are one component
		for _, y := range ys {
			w.join(x, y)
		}
	}
	c := &comps{of: map[V][]V{}, out: map[V]bool{}, own: map[V]map[V]bool{}}
	for v := V(0); int(v) < len(w.f.Types); v++ {
		if w.object(v) {
			c.of[w.find(v)] = append(c.of[w.find(v)], v)
		}
	}
	for _, x := range w.f.Params {
		c.out[x] = true
	}
	w.exits(w.f.Body, func(r *Region) {
		if r.T == TYield {
			for _, a := range r.Args {
				c.out[a] = true
			}
		}
	})
	w.comps = c
	return c
}

// find is v's component in the connection graph.
func (w *winCtx) find(v V) V {
	for {
		p, ok := w.conn[v]
		if !ok || p == v {
			return v
		}
		if q, ok := w.conn[p]; ok { // halving, where p has a parent: a root is no key, and a missing key reads as %0
			w.conn[v] = q
		}
		v = p
	}
}

func (w *winCtx) join(a, b V) {
	if x, y := w.find(a), w.find(b); x != y {
		w.conn[x] = y
	}
}

func (w *winCtx) mem(v V) bool {
	return v >= 0 && int(v) < len(w.f.Types) && w.tg.HasMemory(w.f.Types[v])
}

// object reports a host object: what has memory and is no table of the program's.
func (w *winCtx) object(v V) bool {
	if !w.mem(v) {
		return false
	}
	t := w.f.Types[v]
	return !strings.HasPrefix(t, "array ") && !strings.HasPrefix(t, "map ") && !strings.HasPrefix(t, "buffer ")
}

// edge says to may share from's memory.
func (w *winCtx) edge(from, to V) { w.link(w.flow, from, to) }

func (w *winCtx) link(by map[V][]V, from, to V) {
	if !PlantWindowNotShared && w.mem(to) {
		by[from] = append(by[from], to)
	}
}

// flows is an edge of a value that stays itself: a π's, a loop's, a join's.
func (w *winCtx) flows(from, to V) {
	w.edge(from, to)
	w.same[from] = append(w.same[from], to)
}

// answers says the object a call answers may be one it was given.
func (w *winCtx) answers(a, v V) {
	if w.object(a) && w.object(v) && !PlantWindowOwnerNew {
		w.same[a] = append(w.same[a], v)
	}
}

// stored is an operand that goes where another name may find it.
func (w *winCtx) stored(v V) {
	if w.object(v) {
		w.loose[v] = true
	}
}

// scan reads a region. A λ the host applies during a call is placed at that call
// (newRelCtx), so its reads are the call's.
func (w *winCtx) scan(r *Region) {
	// a π is its value under another name, so a use of the one is a use of the other: asked of the π alone, whose life begins at its
	// arm, a window read each time round a loop forgot the round before (unzip-2026-12-20)
	use := func(v V, at loc) {
		w.uses[v] = append(w.uses[v], at)
		for x, ok := w.of[v]; ok && !PlantPiForgetsItsWindow; x, ok = w.of[x] {
			w.uses[x] = append(w.uses[x], at)
		}
	}
	for _, pi := range r.Pis {
		w.of[pi.V] = pi.Of
		w.flows(pi.Of, pi.V)
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		at := loc{r, i}
		if s.Op != OLen { // a window's length is the view's own, and no memory is read
			for _, a := range s.Args {
				use(a, at)
			}
		}
		for _, sub := range s.Sub {
			if s.Op == OFn && !PlantGivenIsTheFunctions { // what the host hands a function is no more the function's own than a parameter of ours is: the host has it, and so may whoever gave it to the host
				for _, x := range sub.Params {
					w.stored(x)
				}
			}
			w.scan(sub)
		}
		switch s.Op {
		case OCall:
			w.call(s, at)
		case OLoop:
			if len(s.Sub) > 0 {
				w.loop(s, s.Sub[0])
			}
		case OIf, OTabulate:
			for _, sub := range s.Sub {
				w.exits(sub, func(x *Region) {
					if x.T != TYield {
						return
					}
					for j, a := range x.Args {
						if s.Op == OTabulate {
							j = 0
							w.stored(a)
						}
						if j < len(s.Res) {
							w.flows(a, s.Res[j])
						}
					}
				})
			}
		case OThe, ORequire, OAssume:
			if s.Claim != nil {
				break
			}
			for _, a := range s.Args {
				for _, v := range s.Res {
					w.flows(a, v)
				}
			}
		case OLen, OKeys, OFn, OEq, ONe:
		case OCellSet:
			w.edge(s.Args[1], s.Args[0])
			w.stored(s.Args[1])
		case OCellGet: // an object a call left in the cell is an answer of its, and nothing says that it is new
			for _, v := range s.Res {
				w.edge(s.Args[0], v)
				if !PlantLeftInACellIsNew {
					w.stored(v)
				}
			}
		case OIndex, ORead:
			for _, v := range s.Res {
				if w.object(v) {
					w.link(w.draws, s.Args[0], v)
					w.elem[v] = true
					w.elemOf[v] = s.Args[0]
				} else {
					w.edge(s.Args[0], v)
				}
			}
		case OArray:
			// A TABLE BUILT OF OBJECTS stores them, unless it goes only where a call keeps no part of it: a variadic's list
			// at fmt.Fprintln(w, "x:", e), its error printed and kept nowhere (decided after the scan, in owned)
			for _, a := range s.Args {
				for _, v := range s.Res {
					w.edge(a, v)
					if w.object(a) && !PlantOwnerGraphUnbuilt {
						w.into[a] = append(w.into[a], v)
					} else {
						w.stored(a)
					}
				}
			}
		default:
			for _, a := range s.Args {
				w.stored(a)
				for _, v := range s.Res {
					w.edge(a, v)
				}
			}
		}
	}
	at := loc{r, len(r.Stmts)}
	for _, a := range r.Args {
		use(a, at)
	}
	if r.T == TBranch {
		use(r.Cond, at)
		w.scan(r.Then)
		w.scan(r.Else)
	}
}

func (w *winCtx) loop(s *Stmt, body *Region) {
	to := func(as []V, bs []V) {
		for j, a := range as {
			if j < len(bs) {
				w.flows(a, bs[j])
			}
		}
	}
	to(s.Args, body.Params)
	w.exits(body, func(x *Region) {
		switch {
		case x.T == TContinue && !PlantWindowBackEdge:
			to(x.Args, body.Params)
		case x.T == TBreak:
			to(x.Args, s.Res)
		}
	})
}

func (w *winCtx) call(s *Stmt, at loc) {
	p, ok := w.tg.Prims.Get(s.Name)
	for _, v := range s.Res {
		if w.mem(v) && !w.object(v) {
			for _, a := range s.Args {
				if w.object(a) {
					w.askedOf[v] = append(w.askedOf[v], a)
				}
			}
		}
	}
	if ok && p.Pure {
		// a pure call keeps nothing; its answer may be a part of what it is given, unless its declaration claims it new,
		// `ensure r ↦ _`, as the path below reads it for a call that is not pure: bytes.Clone of a window is the program's
		// own, a copy (golibpem-2026-12-09). PlantPureAnswerShared shares it with the arguments, as before.
		for j, v := range s.Res {
			if w.tg.Window(p, j) { // a table read of an object, which is the object's until a call changes it
				w.made = append(w.made, v)
			}
			if p.Gives(j) && !PlantPureAnswerShared { // new, and so no other name's, as an impure call's is below
				if PlantPureNewAnyones {
					w.stored(v)
				}
				continue
			}
			gave := false // given an object, its answer is joined to it (answers), and the connection graph's
			for _, a := range s.Args {
				w.link(w.asks, a, v)
				w.answers(a, v)
				gave = gave || w.object(a)
			}
			if !gave || PlantOwnerGraphUnbuilt {
				w.stored(v)
			}
		}
		return
	}
	w.calls = append(w.calls, at)
	// THE CONNECTION GRAPH (window-research §3): the objects one call is given meet there, and any may be stored in another
	var objs []V
	for i, a := range s.Args {
		receiver := i == 0 && len(p.Names) > 0 && p.Names[0] == "self"
		// an argument the call gives back whole, keeping no part, `ensure x' ↦ _`, is stored nowhere by it, and meets nothing
		kept := p.Lent(i).Keeps || PlantOwnerGraphUnbuilt
		if !receiver && !PlantWindowOwnerKept && (kept || PlantGivenBackIsKept) {
			w.stored(a)
		}
		if w.object(a) && kept {
			if len(objs) > 0 {
				w.join(objs[0], a)
			}
			objs = append(objs, a)
		}
		if !kept {
			w.given[a] = true
		}
	}
	for j, v := range s.Res {
		if ok && w.tg.Window(p, j) {
			w.made = append(w.made, v)
		}
		if p.Gives(j) {
			continue
		}
		// a statement's value is its argument (plan's alias); any other
		// answer may be what the call was given, and more
		if ok && p.Kind == "stmt" && len(s.Args) > p.Value {
			w.flows(s.Args[p.Value], v)
			continue
		}
		for _, a := range s.Args {
			w.link(w.asks, a, v)
			w.answers(a, v)
		}
		// AN ANSWER IS HELD BY WHAT ITS CALL WAS GIVEN: a part of a given object, or new, so it is one component with them,
		// and no other name has it unless one of them is another's (window-research §3). Taken for any name's, `stored`, a
		// text xml.Decoder's Token answered ended at every call, and feed copied each (feed-2026-12-21). An answer of a call
		// given no object of the function's, `os.Stdin()`, may be anyone's. PlantOwnerGraphUnbuilt takes every answer so.
		if len(objs) > 0 && w.object(v) && !PlantOwnerGraphUnbuilt && !PlantWindowOwnerNew {
			w.join(objs[0], v)
			continue
		}
		if !PlantWindowOwnerNew {
			w.stored(v)
		}
	}
}

// PlantOwnerGraphUnbuilt takes every answer of a call not claimed new for one another name may have, as before the connection
// graph (TestAWindowsOwnersAreAComponent).
var PlantOwnerGraphUnbuilt bool

// PlantLeftInACellIsNew takes an object a host's call left in a cell for the function's own, as before (TestAnObjectLeftInACellIsAnyones).
var PlantLeftInACellIsNew bool

// PlantGivenIsTheFunctions takes an object the host hands to a function for the function's own, as before (TestWhatAHostHandsAFunctionIsNotItsOwn).
var PlantGivenIsTheFunctions bool

// exits calls on with each terminator of a region, its branches' arms' included.
func (w *winCtx) exits(r *Region, on func(*Region)) {
	if r.T == TBranch {
		w.exits(r.Then, on)
		w.exits(r.Else, on)
		return
	}
	on(r)
}

// The planted faults (TestAWindowEnds): a window followed along no edge, along no
// back edge; an owner own wherever it was handed, and own where no call claims it
// new.
var PlantWindowNotShared, PlantWindowBackEdge, PlantWindowOwnerKept, PlantWindowOwnerNew bool

// tableOwners is the objects a table's elements may be parts of: those the calls that answered it were given, whichever of its sources it is, round
// a loop or out of a join; and whether that is every source, since of another its elements may be anyone's.
func (w *winCtx) tableOwners(t V, from map[V][]V) (out []V, every bool) {
	every = true
	seen, todo := map[V]bool{t: true}, []V{t}
	for len(todo) > 0 {
		x := todo[0]
		todo = todo[1:]
		if len(from[x]) == 0 {
			if len(w.askedOf[x]) == 0 {
				every = false
			}
			out = append(out, w.askedOf[x]...)
		}
		for _, y := range from[x] {
			if !seen[y] {
				seen[y] = true
				todo = append(todo, y)
			}
		}
	}
	return out, every
}

// owned closes what is not the function's own under an object's names, a
// parameter and what the function answers among it.
func (w *winCtx) owned() {
	// an object built into a table is stored there unless every use of the table is as an argument a call keeps no part of
	for a, ts := range w.into {
		for _, t := range ts {
			if !w.given[t] || w.used(t) {
				w.stored(a)
			}
		}
	}
	// AN ELEMENT IS ITS TABLE'S OWNER'S: what is read of the table an object answered is part of that object's structure, `File.Decls(t)[i]` of t's,
	// though the table be new: `ensure r ↦ _` of a table says nothing of the objects in it
	if !PlantElementUnowned && !PlantOwnerGraphUnbuilt {
		from := map[V][]V{}
		for a, bs := range w.same {
			for _, b := range bs {
				from[b] = append(from[b], a)
			}
		}
		// joined to each it may be a part of, so a call given it ends what is read of that one; and the component's own only where there is no other
		w.tableOf = map[V][]V{}
		of := map[V][]V{}
		for v := range w.elem {
			t := w.elemOf[v]
			if _, ok := of[t]; !ok {
				ms, every := w.tableOwners(t, from)
				of[t] = ms
				if every || PlantEitherUnowned {
					w.tableOf[t] = ms
				}
			}
			for _, m := range of[t] {
				w.join(m, v)
			}
		}
	}
	w.all, w.notOwn = map[V][]V{}, map[V]bool{}
	for a, bs := range w.same {
		for _, b := range bs {
			w.all[a], w.all[b] = append(w.all[a], b), append(w.all[b], a)
		}
	}
	w.away = w.close(w.loose)
	var todo []V
	mark := func(v V) {
		if !w.notOwn[v] {
			w.notOwn[v] = true
			todo = append(todo, v)
		}
	}
	for v := range w.loose {
		mark(v)
	}
	for v := range w.elem {
		mark(v)
	}
	for _, p := range w.f.Params {
		mark(p)
	}
	w.exits(w.f.Body, func(r *Region) {
		if r.T == TYield {
			for _, a := range r.Args {
				mark(a)
			}
		}
	})
	for len(todo) > 0 {
		x := todo[0]
		todo = todo[1:]
		for _, y := range w.all[x] {
			mark(y)
		}
	}
}

// fromMembers reports a table some member of the component answered, by a call given it.
func (w *winCtx) fromMembers(t V, members map[V]bool) bool {
	if w.givenAway(t) {
		return false // whoever it went to may hold its elements
	}
	for _, m := range w.tableOf[t] {
		if members[m] {
			return true
		}
	}
	for m := range members {
		for _, x := range w.asks[m] {
			if x == t {
				return true
			}
		}
	}
	return false
}

// givenAway reports a table given to a call that is not pure and may keep it, not claiming `x' ↦ _` of it.
func (w *winCtx) givenAway(t V) bool {
	for _, u := range w.uses[t] {
		s := stmtAt(u)
		if s == nil || s.Op != OCall {
			continue
		}
		p, ok := w.tg.Prims.Get(s.Name)
		if !ok {
			return true
		}
		if p.Pure {
			continue
		}
		for i, a := range s.Args {
			if a == t && p.Lent(i).Keeps {
				return true
			}
		}
	}
	return false
}

// used reports a table with a use other than as an argument a call keeps no part of.
func (w *winCtx) used(t V) bool {
	for _, u := range w.uses[t] {
		s := stmtAt(u)
		if s == nil || s.Op != OCall {
			return true
		}
		p, ok := w.tg.Prims.Get(s.Name)
		if !ok {
			return true
		}
		for i, a := range s.Args {
			if a == t && p.Lent(i).Keeps {
				return true
			}
		}
	}
	return false
}

// close is a set of values closed under an object's names.
func (w *winCtx) close(vs map[V]bool) map[V]bool {
	out, todo := map[V]bool{}, []V(nil)
	for v := range vs {
		out[v] = true
		todo = append(todo, v)
	}
	for len(todo) > 0 {
		x := todo[0]
		todo = todo[1:]
		for _, y := range w.all[x] {
			if !out[y] {
				out[y] = true
				todo = append(todo, y)
			}
		}
	}
	return out
}

// members are the values that may share the window v's memory. A handle read out of it is followed, and is none of them: a table asked of it is.
func (w *winCtx) members(v V) map[V]bool {
	shares, holds := map[V]bool{v: true}, map[V]bool{}
	type at struct {
		v    V
		held bool
	}
	todo := []at{{v, false}}
	to := func(y V, held bool) {
		in := shares
		if held {
			in = holds
		}
		if !in[y] {
			in[y] = true
			todo = append(todo, at{y, held})
		}
	}
	for len(todo) > 0 {
		x := todo[0]
		todo = todo[1:]
		for _, y := range w.flow[x.v] {
			to(y, x.held)
		}
		for _, y := range w.draws[x.v] {
			to(y, true)
		}
		for _, y := range w.asks[x.v] {
			to(y, x.held && w.object(y))
		}
	}
	return shares
}

// owners are the names of the objects a window's call was given, nil where one is
// not the function's own or there is none: the component of the connection graph they are in, an object's names among it, and
// nil where any member of it is not the function's own.
func (w *winCtx) owners(made *Stmt) map[V]bool {
	if made == nil {
		return nil
	}
	if !PlantOwnerGraphUnbuilt {
		return w.component(made.Args)
	}
	out := map[V]bool{}
	for _, a := range made.Args {
		if !w.mem(a) {
			continue
		}
		if w.notOwn[a] {
			return nil
		}
		out[a] = true
		for todo := []V{a}; len(todo) > 0; {
			x := todo[0]
			todo = todo[1:]
			for _, y := range w.all[x] {
				if !out[y] {
					out[y] = true
					todo = append(todo, y)
				}
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// component is the names of the objects connected to those of, nil where one of them is anyone's or there is none. It is of objects alone: the table an object is made of and keeps is changed by
// nothing while the object is there, since a call writes no table, a buffer handed to a host that may keep it is the program's no more, and a window given to one is refused (TestAnObjectsFactOutlivesACallThatCannotReachIt).
func (w *winCtx) component(of []V) map[V]bool {
	c := w.components()
	var roots []V
	for _, a := range of {
		if w.object(a) {
			if r := w.find(a); !slices.Contains(roots, r) {
				roots = append(roots, r)
			}
		}
	}
	if len(roots) == 0 {
		return nil
	}
	if len(roots) == 1 {
		if own, ok := c.own[roots[0]]; ok {
			return own
		}
	}
	out := map[V]bool{}
	for _, r := range roots {
		for _, v := range c.of[r] {
			out[v] = true
		}
	}
	// A MEMBER FROM OUTSIDE makes the component anyone's: a parameter, an answer the function yields, one stored where
	// another name finds it (and its object's names), or an element of a table no member answered, whose other readers
	// have it. An element of a member's own table, `Start.Attr(s)`'s, is the component's (feed-2026-12-21).
	for v := range out {
		if w.away[v] || c.out[v] || w.elem[v] && !w.fromMembers(w.elemOf[v], out) {
			out = nil
			break
		}
	}
	if len(roots) == 1 {
		c.own[roots[0]] = out
	}
	return out
}

// ends reports that a call may write what the owners own.
func (w *winCtx) ends(s *Stmt, owners map[V]bool) bool {
	if owners == nil {
		return true
	}
	for _, a := range s.Args {
		if owners[a] {
			return true
		}
	}
	// or is given them in a table built of them, which it may write
	if p, ok := w.tg.Prims.Get(s.Name); !PlantOwnerInATable {
		for o := range owners {
			for _, t := range w.into[o] {
				for i, a := range s.Args {
					if a == t && !(ok && !p.Lent(i).Writes) {
						return true
					}
				}
			}
		}
	}
	return false
}

// PlantOwnerInATable forgets that a call given a table built of an object is given the object (TestAnObjectsFactOutlivesACallThatCannotReachIt).
var PlantOwnerInATable bool

// reads reports that a call given the window m only reads it: it ends nothing, and
// leaves the table as it was, keeping no part of it.
func (w *winCtx) reads(s *Stmt, m V, owners map[V]bool) bool {
	p, ok := w.tg.Prims.Get(s.Name)
	if !ok || w.ends(s, owners) {
		return false
	}
	for i, a := range s.Args {
		if a == m && p.Lent(i) != (emit.Lent{}) {
			return false
		}
	}
	return true
}

// PlantGivenBackIsKept takes an argument a call gives back, `ensure x' ↦ _`, for one another name may have since (TestAPureCallsNewObjectIsItsCallers).
var PlantGivenBackIsKept bool

// PlantElementUnowned leaves an element out of the component of the object its table was asked of, so it is anyone's unless a member was asked too (TestAnElementIsItsTablesOwners).
var PlantElementUnowned bool

// PlantEitherUnowned takes an element of one object's table or of anyone's for the object's own (TestAnElementIsItsTablesOwners).
var PlantEitherUnowned bool

// PlantPureNewAnyones takes what a pure call claims new for one another name may have, so every call may change it, as before
// (TestAPureCallsNewObjectIsItsCallers).
var PlantPureNewAnyones bool

func (w *winCtx) check(v V) error {
	members := w.members(v)
	var ms []V
	for m := range members {
		ms = append(ms, m)
	}
	sort.Slice(ms, func(i, j int) bool { return ms[i] < ms[j] })
	made := stmtAt(w.c.def[v])
	owners := w.owners(made)
	const is = "is a window into the host's memory"
	var left error
	w.exits(w.f.Body, func(r *Region) {
		if r.T != TYield {
			return
		}
		for _, a := range r.Args {
			if members[a] {
				left = fmt.Errorf("%s %s, and it leaves the function: its caller would read it after a call that ends it. "+
					"Answer a copy, or declare `ensure r ↦ _` where the host gives its memory (ADR 0191)", w.text(made), is)
			}
		}
	})
	if left != nil {
		return left
	}
	// the calls that may write what its owners own, by their places in w.calls: found once, and each use asked of these and of itself alone, where asked of
	// every call a program's windows were its uses times its calls (bigcompile-2026-12-23)
	var ending []int
	for k, o := range w.calls {
		if so := stmtAt(o); w.ends(so, owners) { // a call into ∅ ends its region, and nothing follows it (mayFollow)
			ending = append(ending, k)
		}
	}
	for _, m := range ms {
		d, ok := w.c.def[m]
		if !ok {
			continue
		}
		for _, u := range w.uses[m] {
			for _, k := range w.with(ending, u) {
				o := w.calls[k]
				so := stmtAt(o)
				// a call outside the region m is defined in runs before or after
				// the whole of one activation of it, and m's uses are inside
				if o == d || w.inside(o, d) || depth(w.c.chain(o), d.r) < 0 {
					continue
				}
				if o == u {
					if !w.reads(so, m, owners) {
						return fmt.Errorf("%s %s, and it is given to %s, which may write that memory while it reads it, or keep "+
							"it. Copy it first (ADR 0191)", w.text(made), is, w.text(so))
					}
					continue
				}
				if w.c.mayFollow(d.r, d, o) && w.c.mayFollow(d.r, o, u) {
					return fmt.Errorf("%s %s, and it is read after %s, which may write that memory. Copy it before that call, "+
						"or read it before (ADR 0191)", w.text(made), is, w.text(so))
				}
			}
		}
	}
	return nil
}

// with is ks, places in w.calls in order, and u's among them where it is one of those calls.
func (w *winCtx) with(ks []int, u loc) []int {
	if w.callNo == nil {
		w.callNo = map[loc]int{}
		for k, o := range w.calls {
			w.callNo[o] = k
		}
	}
	k, ok := w.callNo[u]
	if !ok {
		return ks
	}
	i, there := slices.BinarySearch(ks, k)
	if there {
		return ks
	}
	return slices.Insert(slices.Clone(ks), i, k)
}

// inside reports that o is in a region of the statement at d.
func (w *winCtx) inside(o, d loc) bool {
	for _, p := range w.c.chain(o) {
		if p == d {
			return true
		}
	}
	return false
}

// text is a call as the program wrote it, for a message.
func (w *winCtx) text(s *Stmt) string {
	if s == nil {
		return "a table"
	}
	n := strings.TrimPrefix(s.Name, "#host:")
	if d, ok := emit.DeclaredName(n); ok {
		n = d
	}
	return core.ShowName(n)
}
