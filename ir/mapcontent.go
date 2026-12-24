package ir

import (
	"fmt"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/presburger"
)

// WHAT A MAP HOLDS IS A TABLE, vals(m) = m ∘ keys(m) (ADR 0197 item 3), its rows the entries one after another, w numbers a row where a value is a product of w. The order of the entries is the host's, so nothing is
// known of it: an entry is spoken of by a place no program names.
//
//	m' = m[k ↦ v]    an entry of m' is v's, or an entry of m
//
// which is true of every order. An entry that was k's is one of m' no more, which is not said: what is so of every value put in is so of what is there. What a read of m gives is an entry of it, and a map's set being of ranges, its columns' hulls
// (columns.go) already say so.

// Removes says of an insert that it is m[k ↦ ⊥], a removal: the map's key and no value.
func (s *Stmt) Removes() bool { return s.Op == OInsert && len(s.Args) == 2 }

// PlantRemoveKeepsLength says a removal leaves a map as long as it was (TestAKeyIsRemoved).
var PlantRemoveKeepsLength bool

// PlantInsertOwnUnsaid says of an insert's entries that each is one there was, the one put in unsaid (TestAMapsClaimIsOfItsValuesByEachRule).
var PlantInsertOwnUnsaid bool

// width is how many numbers a row of m has.
func (x *prover) width(m V) int {
	_, v, ok := core.MapTypes(unbuffer(x.f.Types[m]))
	if !ok {
		return 0
	}
	if ps := core.ProdTypes(v); ps != nil {
		return len(ps)
	}
	return 1
}

// entry is a place in m, one for each name.
func (x *prover) entry(name string, m V) presburger.Lin {
	return x.variable(name, nil, func(l presburger.Lin) []*presburger.Formula { return []*presburger.Formula{presburger.Ge(l)} })
}

func (x *prover) row(s presburger.Lin, w, c int) presburger.Lin {
	return s.Scale(int64(w)).Add(presburger.Const(int64(c)), 1)
}

// inserted says what r, a read of the values of an insert's map, is.
func (q *query) inserted(s *Stmt, r *read) {
	x := q.x
	w := len(s.Args) - 2
	if s.Removes() { // each entry of m[k ↦ ⊥] is one of m
		w = x.width(s.Args[0])
	}
	for c := range w {
		at, ok := divided(r.i.Add(presburger.Const(int64(c)), -1), int64(w))
		if !ok {
			continue
		}
		if !s.Removes() && !isZ(x.f.Types[s.Args[2+c]]) {
			return
		}
		v := presburger.Var(r.name)
		name := fmt.Sprintf("entry%d@%s", s.Res[0], at)
		k := x.entry(name, s.Args[0])
		own := presburger.Or()
		if !s.Removes() {
			own = presburger.EqF(v.Add(x.lin(s.Args[2+c]), -1))
		}
		old := presburger.And(presburger.EqF(v.Add(x.read(s.Args[0], x.row(k, w, c)), -1)), presburger.Ge(x.length(s.Args[0]).Add(k, -1).Add(presburger.Const(1), -1)))
		out := presburger.Or(presburger.Ge(at.Scale(-1).Add(presburger.Const(1), -1)), presburger.Ge(at.Add(x.length(s.Res[0]), -1)))
		is := presburger.Prop("own" + name) // one choice for the numbers of a row
		if PlantInsertOwnUnsaid {
			is, own = presburger.Or(), presburger.And()
		}
		q.said(r.t, presburger.Or(out, presburger.And(is, own), presburger.And(presburger.Not(is), old)))
		return
	}
}
