package ir

import (
	"slices"
	"strings"
)

// WHAT IS GIVEN OF AN OBJECT IS TAKEN WITH IT: `p = GlobalLock(h)` and `GlobalUnlock(h, p)`. That the h of the taking is the h of the giving is a relation of two values, p's maker had h, and a relation is carried
// where both its sides are: through a loop's round the two that it goes round with, through an arm the two that the arm gives. So it is proven by induction on how the key came here, each step back a step of both, and where
// the object does not go along it must be one no round changes. Asked of each alone, where the object came from and where the key did, one value made in every round was one object, and a loop that gave back the key of the
// round before with this round's object was accepted (pairs-2027-01-01). PlantPairOfAnotherRound.

// sideBySide is one way values go together into others: a loop's entry or its next round, an arm's yield, a break, a name for the same.
type sideBySide struct{ from, to []V }

// PlantPairOfAnotherRound has an object of this round be the one of the round before (TestAKeyIsGivenBackWithItsOwn).
var PlantPairOfAnotherRound bool

// PlantPairApart follows the two apart, as if the object stayed where it is while the key goes back a round (TestAKeyIsGivenBackWithItsOwn).
var PlantPairApart bool

type pairOf struct{ key, obj V }

// paired says every call that made x was given y, or nothing made it.
func (t *takenCtx) paired(x, y V, seen map[pairOf]bool) bool {
	y = t.itself(y, map[V]V{})
	at := pairOf{x, y}
	if seen[at] {
		return true
	}
	seen[at] = true
	if g := t.w.def[x]; g != nil && g.Op == OCall && !t.w.itsArgument(g) {
		p, ok := t.tg.Prims.Get(g.Name)
		if !ok || !p.Tells() || !p.Gives(slices.Index(g.Res, x)) {
			return true // no call's to give up, and refused as that
		}
		for _, c := range g.Args {
			if t.f.Types[c] == t.f.Types[y] && !t.one(y, t.itself(c, map[V]V{})) {
				return false
			}
		}
		return true
	}
	for _, m := range t.w.moves[x] {
		obj := y
		if j := slices.Index(m.to, y); j >= 0 && !PlantPairApart {
			obj = m.from[j]
		} else if l := t.w.round[x]; l != nil && t.within[l][y] && !PlantPairOfAnotherRound {
			return false // another object in each round, and the key is an earlier round's
		}
		if !t.paired(m.from[slices.Index(m.to, x)], obj, seen) {
			return false
		}
	}
	return true
}

// itself is the value v is another name of: what it is a π of, and a loop's variable that no round changes. What a statement answers is no name of a value inside it, which is another one each time it runs.
func (t *takenCtx) itself(v V, known map[V]V) V {
	if r, ok := known[v]; ok {
		return r
	}
	known[v] = v
	s := t.w.def[v]
	if s == nil {
		s = t.w.round[v]
	} else if s.Op != OIf && s.Op != OLoop && s.Op != OThe && !(s.Op == OCall && t.w.itsArgument(s)) {
		return v
	}
	is := v
	for _, m := range t.w.moves[v] {
		r := t.itself(m.from[slices.Index(m.to, v)], known)
		if r == v {
			continue
		}
		if is != v && is != r {
			return v
		}
		is = r
	}
	if s != nil && t.within[s][is] {
		return v
	}
	known[v] = is
	return is
}

// PlantKeptKeyIsAnys takes what the program's state had with any object, as before (TestAKeyKeptInAStateIsOfNoKnownObject).
var PlantKeptKeyIsAnys bool

// keptOf is the object argument that s takes argument i with, where i is what the program's state had and a call gives such a thing of such an object: which one it was is in no cell's set, and another call may have been
// between. No program needed it said, and a library's own pair, a key that holds its object (windows/wave's), says it.
func (t *takenCtx) keptOf(s *Stmt, i int) (k int, by string) {
	if PlantKeptKeyIsAnys || !slices.ContainsFunc(t.owners(s.Args[i]), func(r V) bool {
		g := t.w.def[r]
		if g == nil {
			return false
		}
		l, _ := leafAt(g)
		return l != ""
	}) {
		return -1, ""
	}
	kind := t.f.Types[s.Args[i]]
	for k, b := range s.Args {
		if k == i || !t.w.object(b) {
			continue
		}
		var makers []string
		for n, p := range t.tg.Prims.All() {
			if len(p.New) > 0 && slices.Contains(p.Args, t.f.Types[b]) && slices.ContainsFunc(append(slices.Clone(p.Results), p.Result), func(r string) bool { return strings.Contains(r, kind) }) {
				makers = append(makers, n)
			}
		}
		if len(makers) > 0 {
			return k, slices.Min(makers)
		}
	}
	return -1, ""
}

// ofOne refuses what s takes as its argument i where another of its objects is not the one it was given of.
func (t *takenCtx) ofOne(s *Stmt, i int) (g *Stmt, m, k int) {
	for k, b := range s.Args {
		if k == i || PlantTakenOfAnother || !t.w.object(b) || t.paired(s.Args[i], b, map[pairOf]bool{}) {
			continue
		}
		for _, r := range t.owners(s.Args[i]) {
			if g := t.w.def[r]; g != nil && g.Op == OCall {
				for m, c := range g.Args {
					if t.f.Types[b] == t.f.Types[c] {
						return g, m, k
					}
				}
			}
		}
	}
	return nil, 0, 0
}
