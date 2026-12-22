package ir

import (
	"fmt"
	"sort"

	"github.com/hamzamez/oroboros/emit"
)

// AN OBJECT IS NAMED WITH ITS STATE (objectstate-2026-12-20).
//
// A host's call declared pure is a function of what it is given, and the logic has it as a symbol, equal at equal arguments. Of a number or a text an argument's name is its value. Of a host's object it is the object's identity, which a call that
// is not pure leaves as it is while it changes what the object holds: `Set.has(s, n)` before `Set.add(s, n)` and after it were one proposition, `assert before == after` was proven, and a test of it would have been taken out of the program.
//
// So where the logic reads an object it names it as it is there: its value and its EPOCH, the last statement before the point that may have changed it. Two points of one epoch have no such statement between them on any path: a statement with one
// inside it, a conditional or a loop, is one whole, and each round of a loop with one inside begins its own.
//
// WHICH STATEMENTS MAY CHANGE IT IS THE FRAME RULE'S QUESTION (ADR 0261 item 2), asked of the connection graph a window's end is asked of (window.go): an object of the function's own, new where it was made and given only where nothing keeps it, is reached by
// a call given it, or given an object it is connected with, and by no other. One that may be anyone's, a parameter, an element of the host's table, one a call kept, is reached by every call that is not pure.
//
// WHAT NEVER CHANGES IS SAID BY A `spec` (ADR 0200), a function of the object's identity: gif's frames, a cipher mode's block size. It is given the name alone.

// point names the point before the i-th statement of r, where objects are read; the epoch is each object's own.
func (x *prover) epoch(r *Region, i int) string {
	at := step{r, i}
	if n, ok := x.pointName[at]; ok {
		return n
	}
	if x.points == nil {
		x.points, x.pointName = map[string]step{}, map[step]string{}
	}
	n := fmt.Sprintf("p%d", len(x.points))
	x.points[n], x.pointName[at] = at, n
	return n
}

// epochFor is the epoch of the object v at a point.
func (x *prover) epochFor(v V, at step) string { return x.epochOver(x.ownersOf(v), at) }

// epochOver is the epoch at a point of what a component of the connection graph holds: of the statements that may change it, the last before the point.
func (x *prover) epochOver(g *owned, at step) string {
	changing := x.changing(g)
	r, i := at.r, at.at
	for r != nil {
		if k := lastBelow(changing[r], i); k >= 0 {
			return x.epochOf(&r.Stmts[k], "")
		}
		up, ok := x.up[r]
		if !ok {
			break
		}
		if up.s != nil && up.s.Op != OIf && lastBelow(changing[up.in], up.at+1) == up.at { // a round of it: what an earlier one changed is changed here
			return x.epochOf(up.s, "in")
		}
		r, i = up.in, up.at
	}
	return "0"
}

// lastBelow is the greatest of ks, in order, that is below i, -1 where there is none.
func lastBelow(ks []int, i int) int {
	if n := sort.SearchInts(ks, i); n > 0 {
		return ks[n-1]
	}
	return -1
}

func (x *prover) epochOf(s *Stmt, in string) string {
	if x.epochs == nil {
		x.epochs = map[*Stmt]int{}
	}
	n, ok := x.epochs[s]
	if !ok {
		n = len(x.epochs) + 1
		x.epochs[s] = n
	}
	return fmt.Sprintf("%s%d", in, n)
}

// owned is a component of the connection graph, and what is known of which statements may change it: own nil is anyone's.
type owned struct {
	own      map[V]bool
	changing map[*Region][]int // of each region, the statements that may, by their places, in order
}

// anyone is the component of what may be anyone's.
func (x *prover) anyone() *owned {
	if x.anyones == nil {
		x.anyones = &owned{}
	}
	return x.anyones
}

// ownersOf is the component v is of.
func (x *prover) ownersOf(v V) *owned {
	v = x.rep(v)
	if g, ok := x.ownerOf[v]; ok {
		return g
	}
	if x.ownerOf == nil {
		x.ownerOf = map[V]*owned{}
	}
	g := x.anyone()
	if !PlantOneEpoch {
		if x.win == nil {
			x.win = newWinCtx(x.tg, x.f)
			x.win.scan(x.f.Body)
			x.win.owned()
		}
		if own := x.win.component([]V{v}); own != nil {
			g = &owned{own: own}
			for o := range own {
				x.ownerOf[x.rep(o)] = g
			}
		}
	}
	x.ownerOf[v] = g
	return g
}

// changing are the statements that may change what an object of the component holds: a call that is not pure and may reach it, one given a λ that makes
// such a call, and each statement one of these is inside. Found from the calls that name a member, once: asked of every statement before a point, for every
// component, they were a program's length times its objects (bigcompile-2026-12-23).
func (x *prover) changing(g *owned) map[*Region][]int {
	if g.changing != nil {
		return g.changing
	}
	if x.givenTo == nil {
		x.indexCalls()
	}
	in := map[*Region]map[int]bool{}
	var mark func(s *Stmt, at step)
	mark = func(s *Stmt, at step) {
		if in[at.r][at.at] {
			return
		}
		if in[at.r] == nil {
			in[at.r] = map[int]bool{}
		}
		in[at.r][at.at] = true
		if s.Op == OFn { // a call given the λ makes its calls
			for _, v := range s.Res {
				for _, c := range x.givenTo[v] {
					mark(c.s, c.at)
				}
			}
		}
		for r := at.r; r != nil; { // the statement it is inside
			up, ok := x.up[r]
			if !ok {
				return
			}
			if up.s != nil {
				mark(up.s, step{up.in, up.at})
				return
			}
			r = up.in
		}
	}
	impure := func(c callAt) bool {
		p, ok := x.tg.Prims.Get(c.s.Name)
		return !ok || !p.Pure
	}
	if g.own == nil {
		for _, c := range x.calls {
			if impure(c) {
				mark(c.s, c.at)
			}
		}
	} else {
		of := func(v V) {
			for _, c := range x.givenTo[v] {
				if impure(c) && x.win.ends(c.s, g.own) {
					mark(c.s, c.at)
				}
			}
		}
		for o := range g.own {
			of(o)
			for _, t := range x.win.into[o] { // a table built of it, which the call may write
				of(t)
			}
		}
	}
	g.changing = map[*Region][]int{}
	for r, ks := range in {
		for k := range ks {
			g.changing[r] = append(g.changing[r], k)
		}
		sort.Ints(g.changing[r])
	}
	return g.changing
}

// callAt is a host's call and its place.
type callAt struct {
	s  *Stmt
	at step
}

// indexCalls finds the function's calls, and each value's: the calls it is given to. A call spared (ended.go) is none.
func (x *prover) indexCalls() {
	x.givenTo = map[V][]callAt{}
	x.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall || x.f.spared[s] {
				continue
			}
			c := callAt{s, step{r, i}}
			x.calls = append(x.calls, c)
			for _, a := range s.Args {
				x.givenTo[a] = append(x.givenTo[a], c)
			}
		}
	})
}

// PlantOneEpoch begins an epoch for every object at every call that is not pure, as before (TestAnObjectsFactOutlivesACallThatCannotReachIt).
var PlantOneEpoch bool

// at reads with the epoch of a point, and gives back the function that ends it.
func (x *prover) reading(state string) func() {
	was := x.now
	x.now = state
	return func() { x.now = was }
}

// readAs is reading at the statement that makes v.
func (x *prover) readAs(v V) func() {
	if PlantObjectsTimeless {
		return func() {}
	}
	return x.reading(x.epoch(x.home[v], x.pos[v]))
}

// object is whether v is of a host's object, or a table of them.
func (x *prover) object(v V) bool {
	if x.tg == nil || PlantObjectsTimeless {
		return false
	}
	return x.tg.Object(x.f.Types[v])
}

// stateOf is what the name of the object v is followed by: the epoch it is read at, and read at no known point, one like no other; nothing for a `spec`.
func (x *prover) stateOf(v V) string {
	if x.timeless {
		return ""
	}
	at, ok := x.points[x.now]
	if !ok {
		x.fresh++
		return fmt.Sprintf("@?%d", x.fresh)
	}
	return "@" + x.epochFor(v, at)
}

// apart is whether the object v may be another than the one a call written alike gives. A pure call is a function of what it is given, and WHICH object it gives is no part of that: `URL.Clone(u)` written twice gives two, alike when they are made and no longer once one is
// written. So what made an object names it only while nothing may have changed it since; after that it is the value it is. A table's element and a cell's read are the object itself, whatever has changed it.
func (x *prover) apart(v V) bool {
	s := x.def[v]
	if s == nil || s.Op == OIndex || s.Op == OCellGet || x.timeless || PlantMadeAlikeIsOne {
		return false
	}
	at, ok := x.points[x.now]
	return ok && x.epochFor(v, at) != x.epochFor(v, step{x.home[v], x.pos[v]})
}

// stateMade is what the name of a pure call's answer is followed by, nothing where the call was given an object: the answer is a function of its arguments, and each is named as it was then. Given none, it is one made here, or the host's own, `flag.CommandLine()`,
// which is another once anything may have changed it: the epoch it was made at.
func (x *prover) stateMade(p emit.Prim, epoch string) string {
	if x.timeless {
		return ""
	}
	for _, a := range p.Args {
		if x.tg.Object(a) {
			return ""
		}
	}
	return "@" + epoch
}

// epochHere is the epoch of what a pure call written in a claim would give: of what it makes, none has changed it; of the host's own, any call may have.
func (x *prover) epochHere(p emit.Prim) string {
	if p.Gives(0) {
		return "0"
	}
	at, ok := x.points[x.now]
	if !ok {
		x.fresh++
		return fmt.Sprintf("?%d", x.fresh)
	}
	return x.epochOver(x.anyone(), at)
}

// PlantAskedWithoutState names an object a claim asks of by its call alone, where the value the call gives has its state, as before (TestTwoObjectsMadeAlikeAreTwo).
var PlantAskedWithoutState bool

// PlantMadeAlikeIsOne names two objects made alike as one, whatever has changed either since, as before (TestTwoObjectsMadeAlikeAreTwo).
var PlantMadeAlikeIsOne bool

// PlantObjectsTimeless names an object by its identity alone, as before (TestAnObjectIsNamedWithItsState).
var PlantObjectsTimeless bool
