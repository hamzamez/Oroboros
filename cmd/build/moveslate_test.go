package build

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A PARAMETER THAT BEGINS TO MOVE LATE HAS ITS OWN ROUNDS (the raylib session's wall 7, 2026-12-25; Blanchet et al. 2003). x moves once the count of 90 is down, and is of 0..100 by the set of the record it is in. THE
// FAULT: the loop's one count of rounds, spent by the counter, and x goes to the word's end.
func TestAParameterThatMovesLate(t *testing.T) {
	planted.Beside(t)
	const src = `use io

set Turn = 'ready(0..90) ∪ 'flying ∪ 'over
set Game = record { turn ∈ Turn, a ∈ 0..7, b ∈ 0..7, x ∈ 0..100 }

fn start(s ∈ 0..100) (Game) { record { turn : 'ready(90), a : 0, b : 0, x : s } }
fn up(n ∈ 0..7) (0..7) { if n < 7 { n + 1 } else { 7 } }
fn step(g ∈ Game) (Game) {
    case g.turn {
        'ready(n) -> g with { turn : if n > 0 { 'ready(n - 1) } else { 'flying } }
        'flying -> if g.x > 50 { g with { a : up(g.a), turn : if g.a == 7 { 'over } else { 'ready(90) } } } else { g with { b : up(g.b), x : g.x + 1 } }
        'over -> g
    }
}

export fn main() {
    var g := start(3)
    loop i = 0 {
        i >= 1000 -> ()
        else -> {
            if g.turn == 'over && i % 7 == 0 { g := start(i % 100) }
            if i % 5 != 0 { g := step(g) }
            if i % 250 == 249 { io.print_line(decimal(g.a * 1000 + g.b * 100 + g.x)) }
            again(i + 1)
        }
    }
}
`
	const want = "1751 3751 6751 80" // by hand, in another language
	for _, target := range []string{"go", "browser", "windows"} {
		if out, err := runOn(t, src, target); err != nil || out != want {
			t.Errorf("%s: %q, %v", target, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantRoundsOfTheLoop, ir.PlantResultGoalKept = true, true // and with no claim carried back over the loop (joinGoals), nor what x is given joined (claimhull.go), which would prove it too
	ir.PlantHullUnread = true
	defer func() { ir.PlantRoundsOfTheLoop, ir.PlantResultGoalKept, ir.PlantHullUnread = false, false, false }()
	if _, err := runOn(t, src, "go"); err == nil {
		t.Error("one count of rounds for the loop: the program is accepted")
	}
}
