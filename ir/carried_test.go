package ir

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// carriedDiffers compiles each program, making each analysis twice, with what the last one found of the loops' bodies and without, and says where a fact, a loop's bound or its end is not the same.
func carriedDiffers(srcs, targets []string) (hits, asked int64, differ []string) {
	var h, n atomic.Int64
	CarriedAsked = func(hit bool) {
		n.Add(1)
		if hit {
			h.Add(1)
		}
	}
	where := ""
	analysisAsked = func(tg *emit.Target, f *Func, halting bool) func(*intervals) {
		var loops []*Stmt
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == OLoop {
					loops = append(loops, s)
				}
			}
		})
		heads := make([]*loopHeads, len(loops))
		for i, s := range loops {
			heads[i] = s.heads
		}
		w := newIntervals(tg, f)
		w.halting = halting
		w.region(f.Body)
		for i, s := range loops { // an analysis leaves each loop its invariant, which the next asks
			s.heads = heads[i]
		}
		return func(a *intervals) {
			for v := range w.fs {
				if x, y := w.fs[v], a.fs[v]; x != y {
					differ = append(differ, fmt.Sprintf("%s: %s: %%%d is %v, and carried %v", where, f.Name, v, x, y))
					return
				}
			}
			for i, s := range loops {
				if x, y := fmt.Sprint(w.trips[s], w.halts[s]), fmt.Sprint(a.trips[s], a.halts[s]); x != y {
					differ = append(differ, fmt.Sprintf("%s: %s: loop %d is %s, and carried %s", where, f.Name, i, x, y))
					return
				}
			}
		}
	}
	defer func() { CarriedAsked, analysisAsked = nil, nil }()
	for _, src := range srcs {
		for _, target := range targets {
			where = filepath.ToSlash(src) + " on " + target
			_ = CompileWhole(src, target)
		}
	}
	return h.Load(), n.Load(), differ
}

// A BODY CARRIED IS THE ONE EVALUATED (carried.go): over a corpus, each analysis of a compile is made with what the last found and without, and every fact, trip count and halting verdict is the same.
// Planted: the text out of the key, so that two bodies of one argument share a record, whatever they do.
func TestACarriedBodyIsTheOneEvaluated(t *testing.T) {
	var srcs []string
	for _, g := range []string{"native/*.oro", "table/*.oro", "io/*.oro", "logic/*.oro", "json/*.oro"} {
		all, err := filepath.Glob(filepath.Join("..", "examples", filepath.FromSlash(g)))
		if err != nil {
			t.Fatal(err)
		}
		srcs = append(srcs, all...)
	}
	srcs = sampleOf(t, srcs)
	t0 := time.Now()
	hits, asked, differ := carriedDiffers(srcs, []string{"go", "windows"})
	for _, d := range differ {
		t.Error(d)
	}
	if hits == 0 {
		t.Error("no body was carried: the test sees nothing")
	}
	t.Logf("%d programs, %d of %d bodies carried, in %v", len(srcs), hits, asked, time.Since(t0).Round(time.Millisecond))
	if !planted.Due(t) {
		return
	}
	PlantBodiesForgotten = true
	defer func() { PlantBodiesForgotten = false }()
	if hits, _, _ := carriedDiffers([]string{filepath.Join("..", "examples", "table", "sieve.oro")}, []string{"go"}); hits != 0 {
		t.Errorf("PlantBodiesForgotten: %d bodies carried still, so the count above says nothing", hits)
	}
}

// WHAT WOULD CARRY A WRONG ONE. A body of the last analysis is taken for another's where the key does not say the text.
func TestACarriedBodyIsOfItsText(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "p.oro")
	// two loops of one shape, one argument, and two steps
	if err := os.WriteFile(src, []byte("export fn f(n ∈ 0..100) (Int) {\n    a = loop i = 0, s = 0 { i < n -> again(i + 1, s + 1); else -> s }\n    b = loop i = 0, s = 0 { i < n -> again(i + 1, s + 3); else -> s }\n    a + b\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, differ := carriedDiffers([]string{src}, []string{"go"}); len(differ) > 0 {
		t.Fatal(differ[0])
	}
	if !planted.Due(t) {
		return
	}
	PlantCarriedTextUnread = true
	defer func() { PlantCarriedTextUnread = false }()
	if _, _, differ := carriedDiffers([]string{src}, []string{"go"}); len(differ) == 0 {
		t.Error("PlantCarriedTextUnread: every fact is still its own, so this test cannot see it")
	}
}

// WHAT A BODY SAYS OF WHAT IS OUTSIDE IT IS NOT CARRIED. `n < 10` assumed at a loop's head holds from the loop on (holds.go), so `n + n` past it is at most 18, in the first analysis of a function and
// in the next. (Its variable stays what it was: a second round, evaluated, would say it again.) The record says nothing of n, so an evaluation that narrowed it is of its own analysis alone. Planted: it is kept, and a later analysis has n + n anything.
func TestACarriedBodyLooksAtNothingElse(t *testing.T) {
	planted.Beside(t)
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Read(`(ir 1 (target go) (stage A) (ops const add ge lt loop assume yield break continue branch)
  (func g (params (%0 (int 0 1048576))) (results int)
    (region
      (val (%1 int) (const 0))
      (do (loop (init %1)
        (region
          (params (%2 int))
          (val (%3 int) (const 10))
          (val (%4 bool) (lt %0 %3))
          (do (assume %4))
          (val (%5 bool) (ge %2 %0))
          (branch %5
            (region (break))
            (region (continue %2))))))
      (val (%8 int) (add %0 %0))
      (yield %8))))`)
	if err != nil {
		t.Fatal(err)
	}
	f := p.Funcs[0]
	sum := V(-1)
	for _, s := range f.Body.Stmts {
		if s.Op == OAdd {
			sum = s.Res[0]
		}
	}
	often := func() (out []string) {
		f.remember()
		defer f.forget()
		for range 4 { // each may carry what the one before was the first to evaluate
			out = append(out, show(runAnalysis(tg, f, true).fs[sum].v))
		}
		return
	}
	if got := often(); slices.ContainsFunc(got, func(x string) bool { return x != "[0, 18]" }) {
		t.Fatalf("n + n is %v, want [0, 18] each time", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantCarriedLooksOut = true
	defer func() { PlantCarriedLooksOut = false }()
	if got := often(); got[0] == got[3] {
		t.Errorf("PlantCarriedLooksOut: %v still, so this test cannot see it", got)
	}
}
