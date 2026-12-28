package gen

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE COUNTED IN A LOOP WITHIN A LOOP (the containers' third finding): Theorem 3 (ir/trip.go) bounds what a loop's stores add to a cell, and composes: through an inner loop by its trips, through a store that reads what one before it wrote by the sum. Such a table was held in integers of any size.
// Each bound here is reached by a run, so it is accepted and one less is not.
func TestATableCountedInALoopWithinALoop(t *testing.T) {
	planted.Beside(t)
	of := func(body string, lo, hi int) string {
		return fmt.Sprintf(`export fn count(n ∈ 0..100, m ∈ 0..7, s ∈ 0..3) (r ∈ Array(%d..%d)) {
    var t := array { 0 : _ ∈ 0..3 }
    loop i = 0 { i >= n -> (); else -> { %s; again(i + 1) } }
    t
}
`, lo, hi, body)
	}
	const inner = "loop j = 0 { j >= m -> (); else -> { t[s] := t[s] + 1; again(j + 1) } }"
	cases := []struct {
		what, body string
		lo, hi     int
	}{
		{"the product of the trips", inner, 0, 100 * 7},
		{"two stores, the second of what the first wrote", "t[s] := t[s] + 1; t[0] := t[0] + 2", 0, 100 * 3},
		{"a store before the inner loop and one after", "t[s] := t[s] + 1; " + inner + "; t[0] := t[0] + 1", 0, 100 * 9},
		{"down as well", "loop j = 0 { j >= m -> (); else -> { t[s] := t[s] - 2; again(j + 1) } }; t[0] := t[0] + 1", -100 * 14, 100},
		{"a fresh value, then added to", "t[s] := 50; " + inner, 0, 50 + 100*7},
		{"three deep", "loop k = 0 { k >= 3 -> (); else -> { " + inner + "; again(k + 1) } }", 0, 100 * 21},
		{"in an arm", "if s > 1 { " + inner + " } else { t[0] := t[0] + 9 }", 0, 100 * 9},
	}
	for _, c := range cases {
		if _, err := onGo(t, of(c.body, c.lo, c.hi)); err != nil {
			t.Errorf("%s: %v", c.what, err)
		}
		for _, less := range [][2]int{{c.lo, c.hi - 1}, {c.lo + 1, c.hi}} {
			if _, err := onGo(t, of(c.body, less[0], less[1])); err == nil || !strings.Contains(err.Error(), "does not establish") {
				t.Errorf("%s, in %v: %v", c.what, less, err)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantGrowthOfOneLoop = true
	_, err := onGo(t, of(cases[0].body, 0, 700))
	ir.PlantGrowthOfOneLoop = false
	if err == nil {
		t.Error("the theorem of one loop alone, as before: accepted; the test sees nothing")
	}
	ir.PlantInnerTripOnce = true
	defer func() { ir.PlantInnerTripOnce = false }()
	if _, err := onGo(t, of(cases[0].body, 0, 100)); err != nil {
		t.Errorf("an inner loop's step taken once, a false bound: %v; the test sees nothing", err)
	}
}

// growStep is a statement that stores into a table of 4 cells, its text and its meaning.
type growStep struct {
	text string
	run  func(t *[4]int, s, m int)
}

// growSteps draws a statement: a store of a constant, of a cell and a constant, or of the larger of the two, a choice by s, a loop of up to 3 or m turns, or two of them.
func growSteps(r *rand.Rand, depth int, name func() string) growStep {
	at, from, k := r.Intn(4), r.Intn(4), r.Intn(9)-4
	switch kind := r.Intn(8); {
	case depth == 0 || kind < 2:
		text, run := fmt.Sprintf("t[%d] := t[%d] + (%d)", at, from, k), func(t *[4]int, s, m int) { t[at] = t[from] + k }
		switch r.Intn(4) {
		case 0:
			text, run = fmt.Sprintf("t[%d] := %d", at, k*10), func(t *[4]int, s, m int) { t[at] = k * 10 }
		case 1:
			text = fmt.Sprintf("t[%d] := if s > %d { t[%d] + (%d) } else { %d }", at, at, from, k, k*3)
			run = func(t *[4]int, s, m int) {
				if s > at {
					t[at] = t[from] + k
				} else {
					t[at] = k * 3
				}
			}
		}
		return growStep{text, run}
	case kind < 4:
		a, b := growSteps(r, depth-1, name), growSteps(r, depth-1, name)
		return growStep{"if s > " + strconv.Itoa(at) + " { " + a.text + " } else { " + b.text + " }", func(t *[4]int, s, m int) {
			if s > at {
				a.run(t, s, m)
			} else {
				b.run(t, s, m)
			}
		}}
	case kind < 6:
		j, a, end, by := name(), growSteps(r, depth-1, name), "3", func(int) int { return 3 }
		if r.Intn(2) == 0 {
			end, by = "m", func(m int) int { return m }
		}
		return growStep{fmt.Sprintf("loop %s = 0 { %s >= %s -> (); else -> { %s; again(%s + 1) } }", j, j, end, a.text, j), func(t *[4]int, s, m int) {
			for range by(m) {
				a.run(t, s, m)
			}
		}}
	default:
		a, b := growSteps(r, depth-1, name), growSteps(r, depth-1, name)
		return growStep{a.text + "; " + b.text, func(t *[4]int, s, m int) { a.run(t, s, m); b.run(t, s, m) }}
	}
}

// WHAT THE THEOREM SAYS OF A TABLE'S CELLS HOLDS OF EVERY RUN: programs drawn at random, the ends the compiler finds against the least and the greatest a cell comes to.
func TestATablesGrowthHoldsOfEveryRun(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	says := regexp.MustCompile(`its elements are \[(-?\d+), (-?\d+)\]`)
	// outside is how many of n programs a run leaves the bound of, and how many had one; with one, up to the first
	outside := func(n int, one bool) (bad, bounded int, first string) {
		for range n {
			if one && bad > 0 {
				return
			}
			loops := 0
			step := growSteps(r, 3, func() string { loops++; return fmt.Sprintf("j%d", loops) })
			src := "export fn count(n ∈ 0..5, m ∈ 0..4, s ∈ 0..4) (r ∈ Array(100000..100001)) {\n    var t := array { 0 : _ ∈ 0..3 }\n    loop i = 0 { i >= n -> (); else -> { " + step.text + "; again(i + 1) } }\n    t\n}\n"
			_, err := onGo(t, src)
			if err == nil {
				t.Fatalf("accepted:\n%s", src)
			}
			ends := says.FindStringSubmatch(err.Error())
			if ends == nil {
				if !strings.Contains(err.Error(), "its elements are") {
					t.Fatalf("%v, of\n%s", err, src)
				}
				continue
			}
			bounded++
			lo, _ := strconv.Atoi(ends[1])
			hi, _ := strconv.Atoi(ends[2])
			out := false
			for k := range 6 * 5 * 5 {
				var tab [4]int
				for range k % 6 {
					step.run(&tab, k/6%5, k/30)
				}
				for _, x := range tab {
					out = out || x < lo || x > hi
				}
			}
			if out {
				if bad++; first == "" {
					first = fmt.Sprintf("a cell leaves %s, of\n%s", ends[0], src)
				}
			}
		}
		return
	}
	n := planted.Sample(60)
	if bad, bounded, first := outside(n, false); bad > 0 {
		t.Errorf("%d of %d: %s", bad, bounded, first)
	} else if t.Logf("%d of %d had a bound", bounded, n); bounded < n/3 {
		t.Errorf("only %d of %d had a bound: it asks little", bounded, n)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantInnerTripOnce = true
	defer func() { ir.PlantInnerTripOnce = false }()
	if bad, _, _ := outside(200, true); bad == 0 {
		t.Error("an inner loop's step taken once, a false bound: every run inside; the test sees nothing")
	}
}
