package ir

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT BOTH ARMS KNOW OF A VALUE IS KNOWN PAST THE CONDITIONAL (pastarms.go), and no more than both, and no earlier than it: each value of a run asked against its fact.
func TestWhatBothArmsKnowIsTrue(t *testing.T) {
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

// A CONDITIONAL'S EVALUATION REPLAYED LEARNS PAST IT TOO (replay): the second round of a loop asks it of the same values.
func TestAConditionalReplayedLearnsPastIt(t *testing.T) {
	planted.Beside(t)
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	many, last := "", 13
	for ; last < 26; last++ {
		many += fmt.Sprintf("(val (%%%d int) (add %%%d %%7))\n", last, last-1)
	}
	p, err := Read(`(ir 1 (target go) (stage A) (ops const add ge lt call loop if yield unreachable break continue branch)
  (func g (params (%0 (int 0 1048576))) (results int)
    (region
      (val (%1 int) (const 0))
      (val (%2 int) (const 1))
      (val (%3 int) (const 10))
      (val (%4 int) (loop (init %1)
        (region
          (params (%5 int))
          (val (%7 int) (add %0 %0))
          (val (%8 bool) (ge %7 %3))
          (val (%9 int)
            (if %8
              (region (val (%10 empty) (call go/os.Exit %3)) (unreachable))
              (region
                (pi %12 int (%7 lt %3))
                ` + many + `(yield %` + fmt.Sprint(last-1) + `))))
          (val (%30 int) (add %5 %2))
          (val (%31 bool) (ge %5 %3))
          (branch %31
            (region (break %9))
            (region (continue %30))))))
      (yield %4))))`)
	if err != nil {
		t.Fatal(err)
	}
	f := p.Funcs[0]
	twice := V(-1)
	f.Walk(func(r *Region) {
		for _, s := range r.Stmts {
			if s.Op == OAdd && s.Args[0] == s.Args[1] {
				twice = s.Res[0]
			}
		}
	})
	known := func() string { return show(runAnalysis(tg, f, true).fs[twice].v) }
	if got := known(); got != "[0, 2097152]" {
		t.Fatalf("n + n is %v where it is asked whether it is below 10, want [0, 2097152]", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantSaidAgainInside = true
	defer func() { PlantSaidAgainInside = false }()
	if got := known(); got != "[0, 9]" {
		t.Errorf("planted: %v, want [0, 9], so this test cannot see it", got)
	}
}
