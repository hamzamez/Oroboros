package ir

import (
	"math/rand/v2"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A SET OF PLACES IS ONE: the union and Bernstein's condition against a map's, over every kind.
func TestPlacesAreASet(t *testing.T) {
	t.Parallel()
	kinds := []Place{World, {kind: inCell, v: 1}, {kind: inCell, v: 2}, {kind: inObject, v: 1}, {kind: inSlot, slot: "a"}, {kind: inSlot, slot: "a", leaf: 1}, {kind: inSlot, slot: "b"}}
	rnd := rand.New(rand.NewPCG(uint64(planted.Seed(t)), 1))
	draw := func() (Places, map[Place]bool) {
		var ps []Place
		m := map[Place]bool{}
		for range rnd.IntN(6) {
			p := kinds[rnd.IntN(len(kinds))]
			ps, m[p] = append(ps, p), true
		}
		return placesOf(ps...), m
	}
	all := func(Place) bool { return true }
	for range 20000 {
		a, am := draw()
		b, bm := draw()
		r, rm := draw()
		or, met := a.Or(b), false
		for _, p := range kinds {
			met = met || am[p] && (bm[p] || rm[p])
			if in := len(placesOf(append(append([]Place{}, or...), p)...)) == len(or); in != (am[p] || bm[p]) {
				t.Fatalf("%v ∪ %v = %v", a, b, or)
			}
		}
		if _, apart := (Effect{Writes: a}).Apart(Effect{Writes: b, Reads: r}, all); apart == met {
			t.Fatalf("writes %v, against writes %v and reads %v: apart %v", a, b, r, apart)
		}
		if _, apart := (Effect{Writes: b, Reads: r}).Apart(Effect{Writes: a}, all); apart == met {
			t.Fatal("Bernstein's condition is not symmetric")
		}
	}
}
