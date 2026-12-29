package ir

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// WHAT BOTH ARMS KNOW OF A VALUE IS KNOWN PAST THE CONDITIONAL (pastarms.go), and no more than both, and no earlier than it: each value of a run asked against its fact.
func TestWhatBothArmsKnowIsTrue(t *testing.T) {
	planted.Beside(t)
	const (
		two   = "export fn f(n ∈ 0..100, k ∈ 0..9) (Int) {\n    x = n + k\n    y = if x >= 10 { 1 } else { 2 }\n    assert y >= 1\n    x * y\n}"
		guard = "use go/os as os\nexport fn f(n ∈ 0..100) (Int) {\n    y = if n >= 10 { os.Exit(3); 1 } else { 2 }\n    n * y\n}"
		round = "export fn f(n ∈ 2..9, k ∈ 0..9) (Int) {\n    assert n + k >= 2\n    loop i = 0, b = 0, s = 0 { i >= n -> s; else -> { x = k + i % 2; d = x - b; c = if d < 0 { 1 } else { 0 }; again(i + 1, 1, s + c) } }\n}"
	)
	asked := func(src string) factRuns {
		t.Helper()
		f := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		o, err := runFacts(t, f, "go", 60, 1)
		if err != nil {
			t.Fatal(err)
		}
		if o.runs == 0 {
			t.Errorf("no run of\n%s\n%v", src, o.ends)
		}
		return o
	}
	for _, src := range []string{two, round} {
		if o := asked(src); len(o.bad) > 0 {
			t.Errorf("%.200v, of\n%s", o.bad, src)
		}
	}
	// where the arm is the run's end, what the other knows is not known before it
	before := func() iv {
		t.Helper()
		f := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(f, []byte(guard), 0o644); err != nil {
			t.Fatal(err)
		}
		tg, p, err := compilePath(t, f, "go", Options{})
		if err != nil {
			t.Fatal(err)
		}
		g := p.Funcs[len(p.Funcs)-1]
		return analyse(tg, g)[g.Params[0]].v
	}
	if x := before(); x.hi != ei(100) {
		t.Errorf("n is in 0..100 where the guard is read, and is known in %v", x)
	}
	if !planted.Due(t) {
		return
	}
	PlantPastIsBefore = true
	if x := before(); x.hi == ei(100) {
		t.Errorf("with it known before the conditional n is in 0..9 at the guard: %v", x)
	}
	PlantPastIsBefore = false
	sees := func(what string, p *bool, src string) {
		t.Helper()
		*p = true
		defer func() { *p = false }()
		if o := asked(src); len(o.bad) == 0 {
			t.Errorf("%s: no run is outside its facts, so this test cannot see it (%d runs, %v)", what, o.runs, o.ends)
		}
	}
	sees("one arm is believed", &PlantOneArmBelieved, two)
}
