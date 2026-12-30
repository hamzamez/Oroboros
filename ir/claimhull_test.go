package ir

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// aGame is one loop whose body compares with forty constants, so that a climb has more places to stop than rounds, and in which count is handed on as it is or as step makes it.
func aGame(n, step, init string) string {
	var b strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&b, "            i == %d -> %d\n", 3*i+1, (7*i)%5)
	}
	return "export fn f(n ∈ " + n + ") (Int) {\n    loop i = 0, count = " + init + ", s = 0 {\n        i >= n -> count\n        i % 2 == 1 -> again(i + 1, count, s)\n        else -> {\n            k = case {\n" + b.String() + "            else -> 9\n        }\n            next = { " + step + " }\n            again(i + 1, next, (s + k) % 10)\n        }\n    }\n}\n"
}

// WHAT A VARIABLE IS EVER GIVEN BOUNDS IT (claimhull.go): the count of a game, claimed in 0..600 where it is raised and else handed on, is in 0..600 however many constants the loop compares with; through a choice, a second claim, and a loop inside. Each value of a run is inside its fact.
// One that is raised with no claim has no such hull, and one road without a claim takes the hull away. Planted: unread, each count has no end.
func TestAVariableIsInTheHullOfWhatItIsGiven(t *testing.T) {
	planted.Beside(t)
	const up = "w ∈ 0..600 = if count + 1 > 600 { 600 } else { count + 1 }\n"
	cases := []struct{ what, step, init, want string }{
		{"raised under a claim, or set back", up + "if k == 4 { 0 } else { w }", "0", "[0, 600]"},
		{"started above", up + "if k == 4 { 0 } else { w }", "700", "[0, 700]"},
		{"two claims", up + "v ∈ 0..900 = if count + 2 > 900 { 900 } else { count + 2 }\nif k == 4 { v } else { if k == 3 { 0 } else { w } }", "0", "[0, 900]"},
		{"through a loop inside", up + "loop j = 0, c = if k == 4 { 0 } else { w } { j >= 3 -> c; else -> { d ∈ 0..650 = if c + 1 > 650 { 650 } else { c + 1 }\nagain(j + 1, d) } }", "0", "[0, 650]"},
	}
	fact := func(src string) string {
		tg, p, err := compilePath(t, written(t, src), "go", Options{})
		if err != nil {
			t.Fatalf("%v\n%s", err, src)
		}
		f := p.Funcs[0]
		a := newIntervals(tg, f)
		a.region(f.Body)
		return show(a.fs[f.Body.Args[0]].v)
	}
	for _, c := range cases {
		if got := fact(aGame("Nat", c.step, c.init)); got != c.want {
			t.Errorf("%s: the count is %s, want %s", c.what, got, c.want)
		}
	}
	for _, c := range cases[:2] {
		o, err := runFacts(t, written(t, aGame("0..60", c.step, c.init)), "go", 12, planted.Seed(t))
		if err != nil {
			t.Fatal(err)
		}
		if len(o.bad) > 0 || o.runs < 6 {
			t.Errorf("%s: %d runs: %v", c.what, o.runs, o.bad)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantHullUnread = true
	defer func() { PlantHullUnread = false }()
	for _, c := range cases {
		if c.init != "0" || strings.Contains(c.what, "inside") { // a climb from 700 has few places on its way, and a loop inside climbs for itself
			continue
		}
		if got := fact(aGame("Nat", c.step, c.init)); got == c.want {
			t.Errorf("PlantHullUnread: %s: this test cannot see it", c.what)
		} else {
			t.Logf("PlantHullUnread: %s: %s", c.what, got)
		}
	}
}
