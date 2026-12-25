package ir

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// nestOf is d loops one in another, a sum handed from each to the next, each with the step of the innermost.
func nestOf(d int, step string) string {
	var go1 func(k int) string
	go1 = func(k int) string {
		from, body := "0", fmt.Sprintf("again(i%d + 1, %s)", k, strings.ReplaceAll(step, "s", fmt.Sprintf("s%d", k)))
		if k > 1 {
			from = fmt.Sprintf("s%d", k-1)
		}
		if k < d {
			body = fmt.Sprintf("{ t%d = %s; again(i%d + 1, t%d) }", k, go1(k+1), k, k)
		}
		return fmt.Sprintf("loop i%d = 0, s%d = %s { i%d >= n -> s%d; else -> %s }", k, k, from, k, k, body)
	}
	return "export fn work(n ∈ 0..9) (Int) { " + go1(1) + " }\n"
}

func written(t *testing.T, src string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return f
}

// LOOPS INSIDE LOOPS ARE NOT A POWER OF THEIR DEPTH (goeson.go): the bodies one analysis evaluates, counted and never timed, for two to eight loops one in another. From nothing in each round, six were 23,458. Planted: as before, at five deep.
func TestLoopsInsideLoopsAreNotAPower(t *testing.T) {
	made := func(d int, step string) int {
		tg, p, err := compilePath(t, written(t, nestOf(d, step)), "go", Options{})
		if err != nil {
			t.Fatal(err)
		}
		n := BodiesMade.Get()
		for _, f := range p.Funcs {
			newIntervals(tg, f).region(f.Body)
		}
		return BodiesMade.Get() - n
	}
	const most = 1500 // for eight
	for _, step := range []string{"s + 1", "(s + i1 * i2) % 1000"} {
		var ns []int
		for d := 2; d <= 8; d++ {
			ns = append(ns, made(d, step))
		}
		t.Logf("%s: %v bodies, for two to eight loops", step, ns)
		if last := ns[len(ns)-1]; last > most {
			t.Errorf("%s: %d bodies at eight deep, more than %d", step, last, most)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantInnerFromNothing = true
	defer func() { PlantInnerFromNothing = false }()
	if n := made(5, "s + 1"); n <= most {
		t.Errorf("PlantInnerFromNothing: %d bodies at five deep, so this test cannot see it", n)
	}
}

// AN INNER LOOP THAT GOES ON FINDS WHAT IT FOUND FROM NOTHING: every fact, bound and end of some programs with loops in loops, one analysis each way. No theorem says so (goeson.go), so it is asked.
func TestAnInnerLoopGoesOn(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	srcs := []string{written(t, nestOf(4, "s + 1")), written(t, nestOf(3, "(s + i1 * i2) % 1000"))}
	for _, s := range []string{"table/sieve.oro", "io/jsonfmt.oro", "lines/shape.oro", "json/tree.oro"} {
		srcs = append(srcs, filepath.Join("..", "examples", filepath.FromSlash(s)))
	}
	for _, src := range srcs {
		tg, p, err := compilePath(t, src, "go", Options{})
		if err != nil {
			t.Fatal(src, err)
		}
		for _, f := range p.Funcs {
			PlantInnerFromNothing = true
			n0 := BodiesMade.Get()
			want := strings.Split(analysisOf(tg, f), "\n")
			PlantInnerFromNothing = false
			n1 := BodiesMade.Get()
			got := strings.Split(analysisOf(tg, f), "\n")
			t.Logf("%s %s: %d bodies, and %d from nothing", filepath.Base(src), f.Name, BodiesMade.Get()-n1, n1-n0)
			for i := range want {
				if want[i] != got[i] {
					t.Errorf("%s %s: %s, and from nothing %s", src, f.Name, got[i], want[i])
					break
				}
			}
		}
	}
}

// AN INNER LOOP DESCENDS WHILE THE OUTER CLIMBS, and is bounded by its trips: c is at most 30, and x, which one arm hands on as it is, is at most what c was ever said to be. Planted: neither is done until the climb is over, and x keeps what c was before.
func TestAnInnerLoopDescendsInAClimb(t *testing.T) {
	planted.Beside(t)
	tg, p, err := compilePath(t, written(t, "export fn f(n ∈ 0..50, m ∈ 0..10) (Int) {\n    loop i = 0, x = 0 {\n        i >= n -> x\n        i % 3 == 1 -> again(i + 1, x)\n        else -> { t = loop j = 0, c = 0 { j >= m -> c; else -> again(j + 1, c + 3) }; again(i + 1, t) }\n    }\n}\n"), "go", Options{})
	if err != nil {
		t.Fatal(err)
	}
	f := p.Funcs[0]
	x := func() string {
		a := newIntervals(tg, f)
		a.region(f.Body)
		return show(a.fs[f.Body.Args[0]].v)
	}
	if got := x(); got != "[0, 30]" {
		t.Errorf("x is %s, want [0, 30]", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantClimbsRoughly = true
	defer func() { PlantClimbsRoughly = false }()
	got := x()
	t.Logf("PlantClimbsRoughly: x is %s", got)
	if got == "[0, 30]" {
		t.Error("PlantClimbsRoughly: this test cannot see it")
	}
}

// WHERE AN INNER LOOP STOOD IS ASKED, NOT BELIEVED (goeson.go): x grows by one in the inner loop, in each round of the outer's, up to 50, and each value of a run is inside its fact. Planted: where the inner loop stood in the outer's first rounds is its invariant in the later ones, x stops growing in the analysis and not in the run.
func TestAnInnerLoopsLastPlaceIsAsked(t *testing.T) {
	const src = "export fn f(n ∈ 0..50, m ∈ 0..2) (0..100) {\n    loop i = 0, x = 0 {\n        i >= n -> x\n        else -> { t = loop j = 0, y = x { j >= m -> y; else -> again(j + 1, if x < 100 { x + 1 } else { x }) }; again(i + 1, t) }\n    }\n}\n"
	f := written(t, src)
	o, err := runFacts(t, f, "go", 40, planted.Seed(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(o.bad) > 0 || o.runs < 20 {
		t.Fatalf("%d runs: %v", o.runs, o.bad)
	}
	if !planted.Due(t) {
		return
	}
	PlantGoesOnBelieved = true
	defer func() { PlantGoesOnBelieved = false }()
	o, err = runFacts(t, f, "go", 40, 1)
	t.Logf("%v %.200v", err, o.bad)
	if len(o.bad) == 0 {
		t.Errorf("PlantGoesOnBelieved: %d runs and each value inside its fact, so this test cannot see it: %v", o.runs, err)
	}
}

// WHAT A BODY REPLAYED SAYS OF WHAT IS OUTSIDE IT IS TAKEN BACK WHERE IT WOULD HAVE BEEN (bodymemo.go, holds.go). In the arm where x + 1 <= y a loop's invariant says x <= y, and past the arm nothing does. The inner loop reads nothing of the outer's, so in the outer's second round its body is replayed; and the
// difference it had learned was written back with nothing to take it away, so y - x was 0..10 in every round's rest: with x 4 and y 1, Go read t at -3 and the browser gave NaN. Planted: that.
func TestWhatABodyLearnedOfOutsideIsReplayedAsLearned(t *testing.T) {
	const src = "export fn f(x ∈ 0..10, y ∈ 0..10) (Int) {\n    t = array { 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11 }\n    loop k = 0, s = 0 {\n        k >= 5 -> s\n        else -> {\n" +
		"            a = if x + 1 <= y { loop i = 0 invariant x <= y { i >= 3 -> i; else -> again(i + 1) } } else { 0 }\n            d ∈ 0..10 = y - x\n            again(k + 1, (s + a + t[d]) % 1000)\n        }\n    }\n}\n"
	f := written(t, src)
	if err := CompileWhole(f, "go"); err == nil || !strings.Contains(err.Error(), "the claim d ∈ 0..10 is not proven") {
		t.Errorf("d of any x and y: %v, want it refused", err)
	}
	if !planted.Due(t) {
		return
	}
	PlantZoneReplayedStays = true
	defer func() { PlantZoneReplayedStays = false }()
	o, err := runFacts(t, f, "go", 100, 1)
	if err != nil || len(o.bad) == 0 {
		t.Errorf("PlantZoneReplayedStays: %v, %d false facts, so this test cannot see it", err, len(o.bad))
	}
	t.Logf("%.200v", o.bad)
}

// AND IT IS SAID AGAIN: n < 10 assumed at an inner loop's head holds from that loop on, in the outer's first round and in its last, where the inner body is replayed. n + n was in 0..18 where the body had been evaluated last and in 0..2097152 where it had been replayed, which is chance. Planted: nothing is said again.
func TestABodyReplayedSaysWhatItLearned(t *testing.T) {
	planted.Beside(t)
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Read(`(ir 1 (target go) (stage A) (ops const add ge lt loop assume yield break continue branch)
  (func g (params (%0 (int 0 1048576))) (results int)
    (region
      (val (%1 int) (const 0))
      (val (%2 int) (const 10))
      (val (%3 int) (const 1))
      (val (%4 int) (%5 int) (loop (init %1 %1)
        (region
          (params (%6 int) (%7 int))
          (val (%8 bool) (ge %6 %2))
          (branch %8
            (region (break %6 %7))
            (region
              (do (loop (init %1)
                (region
                  (params (%9 int))
                  (val (%10 bool) (lt %0 %2))
                  (do (assume %10))
                  (val (%11 bool) (ge %9 %2))
                  (branch %11
                    (region (break))
                    (region (continue %9))))))
              (val (%13 int) (add %0 %0))
              (val (%14 int) (add %6 %3))
              (continue %14 %13))))))
      (yield %5))))`)
	if err != nil {
		t.Fatal(err)
	}
	f := p.Funcs[0]
	sum := func() string {
		a := newIntervals(tg, f)
		a.region(f.Body)
		return show(a.fs[13].v)
	}
	if got := sum(); got != "[0, 18]" {
		t.Errorf("n + n is %s, want [0, 18]", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantNothingSaidAgain = true
	defer func() { PlantNothingSaidAgain = false }()
	if got := sum(); got == "[0, 18]" {
		t.Error("PlantNothingSaidAgain: n + n is [0, 18] still, so this test cannot see it")
	}
}
