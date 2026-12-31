package main

import (
	"math"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// begun is how many of the groups of claim n that ask of p begin at once, up to most of them.
func begun(p *pool, n uint64, most int) int {
	before := len(p.running)
	for range most {
		p.ask(&claimed{n: n, yields: true}, false)
	}
	return len(p.running) - before
}

// A GROUP IS GRANTED WHAT IT IS EXPECTED TO HOLD (claimed): of a thousand's claim each, seventeen run in ten thousand, since half of each and 0.35 of the root of their squares is 9,943; beside a step that cannot be stopped, whose four
// thousand are granted whole, nine; one alone whatever it claims, and none beside that. Planted: ten and six, each claim whole.
func TestAGroupIsGrantedWhatItIsExpectedToHold(t *testing.T) {
	ask := func() [3]int {
		beside, alone := &pool{size: 10000}, &pool{size: 10000}
		beside.take(4000)
		alone.ask(&claimed{n: 30000, yields: true}, false)
		return [3]int{begun(&pool{size: 10000}, 1000, 40), begun(beside, 1000, 40), len(alone.running)*10 + begun(alone, 4000, 4)}
	}
	if got, want := ask(), [3]int{17, 9, 10}; got != want {
		t.Errorf("begun: %v, want %v", got, want)
	}
	if !planted.Due(t) {
		return
	}
	PlantClaimsWhole = true
	defer func() { PlantClaimsWhole = false }()
	if got, want := ask(), [3]int{10, 6, 10}; got != want {
		t.Errorf("each claim whole: %v, want %v, so the test cannot fail", got, want)
	}
}

// A GROUP PAST ITS HALF IS COUNTED AS IT IS: ten that hold nine tenths of their claims leave no room for one more, and leave it once they have fallen. What they hold is theirs, and no step's beside them. Planted: half is counted, and one more
// begins beside nine thousand held of ten.
func TestAGroupPastItsHalfIsCountedAsItIs(t *testing.T) {
	ask := func() (early, late int) {
		var all uint64
		p := &pool{size: 10000, held: func() uint64 { return all }}
		begun(p, 1000, 10)
		hold := func(n uint64) {
			all = 0
			for _, c := range p.running {
				c.holds.Store(n)
				all += n
			}
		}
		hold(900)
		early = begun(p, 1000, 1)
		hold(400)
		p.again()
		return early, len(p.running) - 10
	}
	if early, late := ask(); early != 0 || late != 1 {
		t.Errorf("beside ten of 900: %d begun; of 400: %d, want 0 and 1", early, late)
	}
	if !planted.Due(t) {
		return
	}
	PlantGroupsHoldHalf = true
	defer func() { PlantGroupsHoldHalf = false }()
	if early, _ := ask(); early != 1 {
		t.Errorf("taken for half their claims: %d begun, want one, so the test cannot fail", early)
	}
}

// A STOP MAKES THE POOL WARY: of seventeen that would begin, fourteen after one stop, and eight after five and after any more. Planted: seventeen still.
func TestAStopMakesThePoolWary(t *testing.T) {
	ask := func(stops int) int {
		p := &pool{size: 10000}
		for range stops {
			p.stopped()
		}
		return begun(p, 1000, 40)
	}
	if got, want := [4]int{ask(0), ask(1), ask(5), ask(50)}, [4]int{17, 14, 8, 8}; got != want {
		t.Errorf("begun after no stop, one, five and fifty: %v, want %v", got, want)
	}
	if !planted.Due(t) {
		return
	}
	PlantStopsTeachNothing = true
	defer func() { PlantStopsTeachNothing = false }()
	if got := ask(5); got != 17 {
		t.Errorf("that learn nothing: %d begun after five stops, want 17, so the test cannot fail", got)
	}
}

// THE TWO NUMBERS ARE OF WHAT WAS LOOKED AT (roomclaims-2026-12-31): eleven groups of the check of that day, each looked at ten times a second through its run, in parts of its own peak its mean and how far it stands about it. They
// are granted, together, their means and two and a half deviations of the sum; and one alone, the most it held.
func TestWhatIsGrantedCoversTheGroupsLookedAt(t *testing.T) {
	seen := [][2]float64{ // cmd/build's wide four and one of one at a time, cmd/gen's of each kind, emit's wide, ir's three
		{0.60, 0.14}, {0.48, 0.13}, {0.63, 0.14}, {0.61, 0.15}, {0.59, 0.19}, {0.79, 0.10}, {0.64, 0.19}, {0.79, 0.14}, {0.68, 0.18}, {0.76, 0.26}, {0.56, 0.25},
	}
	const peak = 1000.0
	for copies := 1; copies <= 3; copies++ {
		p := &pool{size: 1 << 40}
		mean, square := 0.0, 0.0
		for range copies {
			for _, g := range seen {
				mean, square = mean+g[0]*peak, square+g[1]*peak*g[1]*peak
				p.ask(&claimed{n: uint64(peak * memoryMargin), yields: true}, false)
			}
		}
		if want := mean + 2.5*math.Sqrt(square); float64(p.need(nil)) < want {
			t.Errorf("%d groups are granted %d, and hold %.0f", len(p.running), p.need(nil), want)
		}
	}
	alone := &pool{size: 1 << 40}
	alone.ask(&claimed{n: uint64(peak * memoryMargin), yields: true}, false)
	if alone.need(nil) < peak {
		t.Errorf("one alone is granted %d of the %.0f it held", alone.need(nil), peak)
	}
}
