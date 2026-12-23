package emit_test

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A WIDTH THAT DOUBLES ENDS, AND A BOUND CLAMPED AT THE END IS A STEP (ir/trip.go's deltaFrom and orderedAt; sortends-2026-12-19): the two loops of a merge sort, by widths and by runs, were proven to end in no
// program. c·x − x = (c − 1)·x, and a value leaving an arm is ordered against the variable by the guards the arm stands under. The refused are loops of the same shapes that go on for ever, each for some argument.
func TestAWidthThatDoublesEnds(t *testing.T) {
	planted.Beside(t)
	ends := func(body string) bool {
		t.Helper()
		rep := reportGo(t, "export fn f(n ∈ 0..2^30, d ∈ 0..2^20, m ∈ 0..50) (Int) {\n    "+body+"\n}")
		return rep.Loops > 0 && rep.Terminates == rep.Loops
	}
	const (
		doubles = "loop w = 1 { w >= n -> w; else -> again(2 * w) }"
		clamped = "loop x = 0 { x >= n -> x; else -> again(if 3 < n - x { x + 3 } else { n }) }"
		still   = "loop x = 0 { x >= 100 -> x; else -> again(if x < m { x + 1 } else { m }) }" // at m, for ever
		byD     = "loop w = 1 { w >= n -> w; else -> again(d * w) }"                           // d may be 0 or 1
	)
	for body, want := range map[string]bool{
		doubles: true,
		"loop w = 1 { w >= n -> w; else -> again(if w < n - w { 2 * w } else { n }) }": true,
		clamped: true,
		"loop w = 1 { w >= n -> w; else -> { ignore(loop x = 0 { x >= n -> x; else -> { y = if w < n - x { x + w } else { n }; again(if w < n - y { y + w } else { n }) } }); again(if w < n - w { 2 * w } else { n }) } }": true,
		still: false,
		byD:   false,
		"loop w = 0 { w >= n -> w; else -> again(2 * w) }":                             false, // from 0 it stays at 0
		"loop x = 0 { x >= n -> x; else -> again(if 3 < n - x { x + 3 } else { m }) }": false, // set back to m
		"loop x = 0 { x > n -> x; else -> again(if 3 < n - x { x + 3 } else { n }) }":  false, // n − x may be 0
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
		{&ir.PlantMultipleUnread, "PlantMultipleUnread", doubles, false},
		{&ir.PlantGuardsUnreadAtExits, "PlantGuardsUnreadAtExits", clamped, false},
		{&ir.PlantMultipleIsItself, "PlantMultipleIsItself", byD, true},
		{&ir.PlantGuardOfTheOtherArm, "PlantGuardOfTheOtherArm", still, true},
	} {
		*c.plant = true
		if got := ends(c.body); got != c.want {
			t.Errorf("under %s, %s: proven to end %v, want %v", c.name, c.body, got, c.want)
		}
		*c.plant = false
	}
}
