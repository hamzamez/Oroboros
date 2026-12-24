package ir

import (
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/internal/randclaim"
)

// AN ASSUMPTION AFTER WHAT MAY NOT END says nothing of before (holds.go): the loop goes round for ever at a p past 999, so what is past it has a p below 1000, and what was made before it has not. After a loop that ends, p is below 1000 from where it is made.
func TestAnAssumptionAfterALoopThatMayNotEnd(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	top := func(next string) ep {
		p, err := Read(`(ir 1 (target go) (stage A) (ops const add ge lt loop assume yield break continue branch)
  (func g (params (%0 (int 0 1048576))) (results int)
    (region
      (val (%1 int) (const 1000))
      (val (%2 int) (const 0))
      (do (loop (init %2)
        (region
          (params (%3 int))
          (val (%4 bool) (` + next + `))
          (branch %4
            (region (break))
            (region (val (%5 int) (const 1)) (val (%6 int) (add %3 %5)) (continue %6))))))
      (val (%7 bool) (lt %0 %1))
      (do (assume %7))
      (yield %0))))`)
		if err != nil {
			t.Fatal(err)
		}
		return analyse(tg, p.Funcs[0])[0].v.hi
	}
	const may, does = "lt %0 %1", "ge %3 %1"
	if x := top(may); x != ei(1048576) {
		t.Errorf("after a loop that may not end, its p is to be what it was: %v", x)
	}
	if x := top(does); x != ei(999) {
		t.Errorf("after one that ends, p is below 1000: %v", x)
	}
	PlantEveryStatementEnds = true
	x := top(may)
	PlantEveryStatementEnds = false
	if x != ei(999) {
		t.Errorf("with every statement taken to end, p is below 1000 before the loop too: %v", x)
	}
}

// AND AFTER A CALL OF WHAT MAY NOT END (ADR 0269): the same loop in a function given to a host whose function is pure.
func TestAnAssumptionAfterACallOfWhatMayNotEnd(t *testing.T) {
	planted.Beside(t)
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	top := func(next string) ep {
		p, err := Read(`(ir 1 (target go) (stage A) (ops const add ge lt loop fn call assume yield break continue branch)
  (func g (params (%0 (int 0 1048576))) (results int)
    (region
      (val (%1 int) (const 1000))
      (val (%8 string) (const "abc"))
      (val (%9 (callback "go/strings.runePred"))
        (fn (callback "go/strings.runePred")
          (region
            (params (%10 int))
            (val (%2 int) (const 0))
            (do (loop (init %2)
              (region
                (params (%3 int))
                (val (%4 bool) (` + next + `))
                (branch %4
                  (region (break))
                  (region (val (%5 int) (const 1)) (val (%6 int) (add %3 %5)) (continue %6))))))
            (val (%11 bool) (const true))
            (yield %11))))
      (val (%12 int) (call "go/strings.IndexFunc" %8 %9))
      (val (%7 bool) (lt %0 %1))
      (do (assume %7))
      (yield %0))))`)
		if err != nil {
			t.Fatal(err)
		}
		return analyse(tg, p.Funcs[0])[0].v.hi
	}
	const may, does = "lt %0 %1", "ge %3 %1"
	if x := top(may); x != ei(1048576) {
		t.Errorf("after a call of what may not end, its p is to be what it was: %v", x)
	}
	if x := top(does); x != ei(999) {
		t.Errorf("after one of what ends, p is below 1000: %v", x)
	}
	if !planted.Due(t) {
		return
	}
	PlantLatentEffectUnread = true
	x := top(may)
	PlantLatentEffectUnread = false
	if x != ei(999) {
		t.Errorf("with the call taken for its host's alone, p is below 1000 before it too: %v", x)
	}
}

// WHAT A LOOP'S HEAD ASSUMES IS OF THE LOOP (holds.go, until): the head is come to where the loop is, so an n assumed below 10 there is below 10 after it, and from where it is made. In an arm it is so in the arm, after the loop too, and nowhere else.
func TestAnAssumptionAtALoopsHeadIsOfTheLoop(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	const loop = `(do (loop (init %2)
        (region
          (params (%3 int))
          (val (%4 int) (const 10))
          (val (%5 bool) (lt %0 %4))
          (do (assume %5))
          (val (%6 bool) (ge %3 %0))
          (branch %6
            (region (break))
            (region (val (%7 int) (const 1)) (val (%8 int) (add %3 %7)) (continue %8))))))
      (val (%9 int) (add %0 %0))`
	facts := func(body string) []fact {
		p, err := Read(`(ir 1 (target go) (stage A) (ops const add ge lt if loop assume yield break continue branch)
  (func g (params (%0 (int 0 1048576)) (%1 bool)) (results int)
    (region
      (val (%2 int) (const 0))
      ` + body + `)))`)
		if err != nil {
			t.Fatal(err)
		}
		return analyse(tg, p.Funcs[0])
	}
	plain, arm := loop+"\n (yield %9)", "(val (%10 int) (if %1 (region "+loop+"\n (yield %9)) (region (yield %0)))) (yield %10)"
	for _, c := range []struct {
		what, body string
		v          V
		hi         int64
	}{
		{"n, its loop on the way", plain, 0, 9}, {"n + n after the loop", plain, 9, 18},
		{"n, its loop in an arm", arm, 0, 1048576}, {"n + n after the loop, in the arm", arm, 9, 18}, {"the choice", arm, 10, 1048576},
	} {
		if x := facts(c.body)[c.v].v.hi; x != ei(c.hi) {
			t.Errorf("%s: at most %v, and not %d", c.what, x, c.hi)
		}
	}
	PlantAssumptionLeftEarly = true
	x := facts(plain)[9].v.hi
	PlantAssumptionLeftEarly = false
	if x == ei(18) {
		t.Error("with a loop's head left with its loop, n + n after it is not to be known")
	}
}

// EVALUATING A REGION LEAVES WHAT IS OUTSIDE IT AS IT WAS (holds.go, RegionLeft), asked after each region of the corpus and of random programs. The fault of 2026-12-07, a narrowing that stayed, is found by it in what any program does, and not where a claim or an operation leans on it.
func TestARegionLeavesWhatIsOutsideAsItWas(t *testing.T) {
	asked := func(what string, each func()) (bad []string) {
		regions := 0
		RegionLeft = func(f *Func, r *Region, v V, was, is string) {
			if len(bad) < 5 {
				bad = append(bad, fmt.Sprintf("%s: %s: %%%d was %s, and is %s", what, f.Name, v, was, is))
			}
			regions++
		}
		each()
		RegionLeft = nil
		return bad
	}
	dir := t.TempDir()
	random := func() {
		for s := int64(0); s < 25; s++ {
			p := filepath.Join(dir, "p.oro")
			if err := os.WriteFile(p, []byte(randclaim.Ran(s)), 0o644); err != nil {
				t.Fatal(err)
			}
			_ = CompileWhole(p, "go")
		}
	}
	for _, b := range asked("random", random) {
		t.Error(b)
	}
	files, _ := filepath.Glob("../examples/logic/*.oro")
	more, _ := filepath.Glob("../gauntlet/differential/cases/*.oro")
	by := time.Now().Add(30 * time.Second)
	for _, p := range sampleOf(t, append(files, more...)) {
		if inSample() && time.Now().After(by) {
			break
		}
		for _, b := range asked(filepath.Base(p), func() { _ = CompileWhole(p, "go") }) {
			t.Error(b)
		}
	}
	if planted.Due(t) {
		PlantAssumptionStays = true
		bad := asked("random", random)
		PlantAssumptionStays = false
		if len(bad) == 0 {
			t.Error("an assumption that stays is not seen in 25 programs")
		}
	}
}
