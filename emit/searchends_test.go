package emit_test

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A BINARY SEARCH ENDS (ir/trip.go's midpoint and halfSum; midpoint-2026-12-19): the middle is below the end it replaces, however it is written. The refused are the searches everyone has written once, which stop moving
// when two places are left, or one.
func TestABinarySearchEnds(t *testing.T) {
	planted.Beside(t)
	ends := func(body string) bool {
		t.Helper()
		rep := reportGo(t, "export fn f(t ∈ Array(Int), x ∈ Int, e ∈ 0..9) (Int) where len(t) < 2^30 {\n    "+body+"\n}")
		return rep.Loops > 0 && rep.Terminates == rep.Loops
	}
	const (
		half  = "loop lo = 0, hi = len(t) { lo >= hi -> lo; else -> { m = lo + (hi - lo) / 2; if t[m] < x { again(m + 1, hi) } else { again(lo, m) } } }"
		sum   = "loop lo = 0, hi = len(t) { lo >= hi -> lo; else -> { m = (lo + hi) / 2; if t[m] < x { again(m + 1, hi) } else { again(lo, m) } } }"
		atEnd = "loop lo = 0, hi = len(t) - 1 { lo > hi -> lo; else -> { m = lo + (hi - lo) / 2; case { t[m] == x -> m; t[m] < x -> again(m + 1, hi); else -> again(lo, m - 1) } } }"
		stuck = "loop lo = 0, hi = len(t) - 1 { lo > hi -> lo; else -> { m = lo + (hi - lo) / 2; if t[m] < x { again(m + 1, hi) } else { again(lo, m) } } }" // at lo = hi, for ever
		other = "loop lo = e, hi = 99 { lo >= hi -> lo; else -> again(lo, lo + (120 - lo) / 2) }"                                                            // the middle of another range, where hi stays
		up    = "loop i = e { i > 0 -> again((i - 1) / 2); else -> i }"                                                                                      // from a heap's place to the one above it
		stays = "loop i = e { i > 0 -> again((i + 2) / 3); else -> i }"                                                                                      // at 1, for ever
	)
	for body, want := range map[string]bool{
		half:  true,
		sum:   true,
		atEnd: true,
		stuck: false,
		other: false,
		"loop lo = 0, hi = len(t) { lo >= hi -> lo; else -> { m = lo + (hi - lo) / 2; if t[m] < x { again(m, hi) } else { again(lo, m) } } }": false,
		up: true,
		"loop i = e { i > 0 -> again((i - 1) / 4); else -> i }":  true,
		"loop i = e { i > 0 -> again((i - 1) >> 1); else -> i }": true,
		"loop i = e { i > 1 -> again((i + 1) / 2); else -> i }":  true,
		"loop i = e { i > 0 -> again((i + 1) / 2); else -> i }":  false, // at 1, for ever
		stays: false,
		"loop lo = 0, hi = len(t) { lo >= hi -> lo; else -> { m = (lo + hi) / 2; if t[m] < x { again(m, hi) } else { again(lo, m) } } }": false,
	} {
		if got := ends(body); got != want {
			t.Errorf("%s: proven to end %v, want %v", body, got, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		plant *bool
		name  string
		body  string
		want  bool
	}{
		{&ir.PlantMidpointUnread, "PlantMidpointUnread", half, false},
		{&ir.PlantMidpointUnread, "PlantMidpointUnread", sum, false},
		{&ir.PlantMidpointOfAnyEnd, "PlantMidpointOfAnyEnd", other, true},
		{&ir.PlantQuotientOfAStepUnread, "PlantQuotientOfAStepUnread", up, false},
		{&ir.PlantStepOfAQuotientForgotten, "PlantStepOfAQuotientForgotten", stays, true},
		{&ir.PlantQuotientOfZeroFalls, "PlantQuotientOfZeroFalls", stuck, true},
	} {
		*c.plant = true
		if got := ends(c.body); got != c.want {
			t.Errorf("under %s, %s: proven to end %v, want %v", c.name, c.body, got, c.want)
		}
		*c.plant = false
	}
}
