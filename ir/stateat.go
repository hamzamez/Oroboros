package ir

import (
	"fmt"
	"sort"

	"github.com/hamzamez/oroboros/emit"
)

// THE LOGIC NAMES AN OBJECT WITH ITS STATE (objectstate-2026-12-20, spec/states.md §6). A host's call declared pure is a function of what it is given, and the logic has it as a symbol, equal at equal arguments. Of a number an
// argument's name is its value; of a host's object it is which object it is and what its place is at there: `Set.has(s, n)` before `Set.add(s, n)` and after it are two propositions. The states say what a place is at, so nothing
// is asked here of who may reach what.
//
// WHAT NEVER CHANGES IS SAID BY A `spec` (ADR 0200), a function of the object's identity: gif's frames, a cipher mode's block size. It is given the name alone.

// point names the point before the i-th statement of r, where objects are read.
func (x *prover) point(r *Region, i int) string {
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

// stateIn is the state of one place that a statement makes, or a body begins at (i is then −1).
type stateIn struct {
	i int
	k int32
}

// placeIn is a place in a region.
type placeIn struct {
	r *Region
	p int32
}

// bornAt is what the place of the object v was at when v was made.
func (x *prover) bornAt(v V) (State, bool) {
	x.states(false)
	k, ok := x.born[v]
	if !ok {
		k, ok = x.born[x.rep(v)]
	}
	if !ok && !x.renamed { // a pass has made v since
		x.states(true)
		k, ok = x.born[v]
	}
	if PlantOneEpoch {
		k.P = StateH
	}
	return k, ok
}

// states has the function's states, where they are first asked for: as it was named, or, where it was not or a pass has made a value since, by naming a copy, since a function may share its statements with another.
func (x *prover) states(again bool) {
	if x.makes != nil && !again {
		return
	}
	body := x.f.Body
	x.born = x.f.born
	if x.born == nil || again {
		x.renamed = true
		g := *x.f
		g.Body = cloneRegion(body)
		nameStates(x.tg, &g, false)
		x.born, body = g.born, g.Body
	}
	x.makes = map[placeIn][]stateIn{}
	x.making(x.f.Body, body)
}

// making gathers what each statement of r makes, in order, as is, r or its copy, says, and is the places r changes. A call left out to say what a refusal rests on (ended.go) makes nothing.
func (x *prover) making(r, is *Region) map[int32]bool {
	out := map[int32]bool{}
	if r == nil {
		return out
	}
	add := func(r *Region, i int, ks []State, only map[int32]bool) {
		for _, k := range ks {
			if only == nil || only[k.P] {
				at := placeIn{r, k.P}
				x.makes[at] = append(x.makes[at], stateIn{i, k.K})
			}
		}
	}
	for i := range r.Stmts {
		s, as := &r.Stmts[i], &is.Stmts[i]
		var in map[int32]bool
		if s.Op != OCall {
			in = map[int32]bool{}
			for k, b := range s.Sub {
				was := x.making(b, as.Sub[k])
				add(b, -1, as.In, was)
				for p := range was {
					in[p] = true
				}
			}
			if len(s.Sub) == 0 {
				in = nil
			}
		} else if x.f.spared[s] {
			continue
		}
		add(r, i, as.To, in)
		for _, k := range as.To {
			if in == nil || in[k.P] {
				out[k.P] = true
			}
		}
	}
	for _, arm := range [2][2]*Region{{r.Then, is.Then}, {r.Else, is.Else}} {
		for p := range x.making(arm[0], arm[1]) {
			out[p] = true
		}
	}
	return out
}

// stateAt is what the place p is at, at a point: what the last statement before it to change p made of it.
func (x *prover) stateAt(p int32, at step) int32 {
	for r, i := at.r, at.at; r != nil; {
		ks := x.makes[placeIn{r, p}]
		if n := sort.Search(len(ks), func(j int) bool { return ks[j].i >= i }); n > 0 {
			return ks[n-1].k
		}
		up, ok := x.up[r]
		if !ok {
			break
		}
		r, i = up.in, up.at
	}
	return 0
}

// PlantOneEpoch has every object at one place, which any call that is not pure changes, as before (TestAnObjectsFactOutlivesACallThatCannotReachIt).
var PlantOneEpoch bool

// reading reads at a point, and gives back the function that ends it.
func (x *prover) reading(point string) func() {
	was := x.now
	x.now = point
	return func() { x.now = was }
}

// readAs is reading at the statement that makes v.
func (x *prover) readAs(v V) func() {
	if PlantObjectsTimeless {
		return func() {}
	}
	return x.reading(x.point(x.home[v], x.pos[v]))
}

// object is whether v is of a host's object, or a table of them.
func (x *prover) object(v V) bool {
	if x.tg == nil || PlantObjectsTimeless {
		return false
	}
	return x.tg.Object(x.f.Types[v])
}

// unknownState is one like no other.
func (x *prover) unknownState() string {
	x.fresh++
	return fmt.Sprintf("@?%d", x.fresh)
}

// stateOf is what the name of the object v is followed by: what its place is at where it is read, and nothing for a `spec`.
func (x *prover) stateOf(v V) string {
	if x.timeless {
		return ""
	}
	if at, ok := x.points[x.now]; ok {
		if born, ok := x.bornAt(v); ok {
			return fmt.Sprintf("@%d", x.stateAt(born.P, at))
		}
	}
	return x.unknownState()
}

// apart is whether the object v may be another than the one a call written alike gives. A pure call is a function of what it is given, and WHICH object it gives is no part of that: `URL.Clone(u)` written twice gives two, alike wh
// written. So what made an object names it only while nothing has changed it since; after that it is the value it is. A table's element and a cell's read are the object itself, whatever has changed it.
func (x *prover) apart(v V) bool {
	s := x.def[v]
	if s == nil || s.Op == OIndex || s.Op == OCellGet || x.timeless || PlantMadeAlikeIsOne {
		return false
	}
	at, ok := x.points[x.now]
	if !ok {
		return false
	}
	born, ok := x.bornAt(v)
	return !ok || born.K != x.stateAt(born.P, at)
}

// stateMade is what the name of a pure call's answer v is followed by, nothing where the call was given an object: the answer is a function of its arguments, and each is named as it was then. Given none, it is one made here, or the
// host's own, which is another once anything may have changed it: what its place was at.
func (x *prover) stateMade(p emit.Prim, v V) string {
	if x.timeless || givenObject(x.tg, p) {
		return ""
	}
	if born, ok := x.bornAt(v); ok {
		return fmt.Sprintf("@%d", born.K)
	}
	return x.unknownState()
}

func givenObject(tg *emit.Target, p emit.Prim) bool {
	for _, a := range p.Args {
		if tg.Object(a) {
			return true
		}
	}
	return false
}

// stateHere is stateMade of what a pure call written in a claim would give: of what it makes, none has changed it; of the host's own, any call may have.
func (x *prover) stateHere(p emit.Prim) string {
	if x.timeless || givenObject(x.tg, p) {
		return ""
	}
	if p.Gives(0) {
		return "@0"
	}
	at, ok := x.points[x.now]
	if !ok {
		return x.unknownState()
	}
	x.states(false)
	return fmt.Sprintf("@%d", x.stateAt(StateH, at))
}

// PlantAskedWithoutState names an object a claim asks of by its call alone, where the value the call gives has its state, as before (TestTwoObjectsMadeAlikeAreTwo).
var PlantAskedWithoutState bool

// PlantMadeAlikeIsOne names two objects made alike as one, whatever has changed either since, as before (TestTwoObjectsMadeAlikeAreTwo).
var PlantMadeAlikeIsOne bool

// PlantObjectsTimeless names an object by its identity alone, as before (TestAnObjectIsNamedWithItsState).
var PlantObjectsTimeless bool
