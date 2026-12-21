package ir

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A CARRIED INVARIANT IS ASKED (heads.go). Two loops one in the other, decided, and decided again: the invariants hold, and the facts are the same as a search finds. Then the outer's
// end is written over, 10 become 1000, as no pass may do: the invariant carried, i in 0..10, no longer holds, the loop is searched, and i is in 0..1000. Believed, it would be in 0..10.
func TestACarriedInvariantIsAsked(t *testing.T) {
	defer func() { headsAsked = nil }()
	const src = `(ir 1 (target go) (stage A) (ops const add lt loop yield break continue branch)
  (func f (params) (results int)
    (region
      (val (%0 int) (const 0))
      (val (%1 int) (const 10))
      (val (%2 int) (const 1))
      (val (%3 int) (loop (init %0)
        (region
          (params (%4 int))
          (val (%5 bool) (lt %4 %1))
          (branch %5
            (region
              (pi %6 int (%4 lt %1))
              (val (%7 int) (loop (init %0)
                (region
                  (params (%8 int))
                  (val (%9 bool) (lt %8 %6))
                  (branch %9
                    (region (pi %10 int (%8 lt %6)) (val (%11 int) (add exact %10 %2)) (continue %11))
                    (region (pi %12 int (%8 ge %6)) (break %12))))))
              (val (%13 int) (add exact %6 %2))
              (continue %13))
            (region (pi %14 int (%4 ge %1)) (break %14))))))
      (yield %3))))
`
	decided := func(then int64) (string, int, int) {
		p, err := Read(src)
		if err != nil {
			t.Fatal(err)
		}
		tg, err := emit.LoadTarget(filepath.Join("..", "targets", "go"))
		if err != nil {
			t.Fatal(err)
		}
		f := p.Funcs[0]
		f.tag = headTags.Add(1)
		Decide(tg, f, false)
		f.carries = true
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == OConst && s.Lit.Int == 10 {
					s.Lit = core.Int(then)
				}
			}
		})
		held, fell := 0, 0
		headsAsked = func(ok bool) {
			if ok {
				held++
			} else {
				fell++
			}
		}
		Decide(tg, f, false)
		headsAsked = nil
		var said string
		f.Walk(func(r *Region) {
			for _, q := range r.Params {
				said += fmt.Sprint(f.facts[q].v, " ")
			}
		})
		return said, held, fell
	}
	PlantHeadsForgotten = true
	searched, n, _ := decided(10)
	longer, _, _ := decided(1000)
	PlantHeadsForgotten = false
	if n != 0 {
		t.Errorf("forgotten, %d invariants were asked", n)
	}
	if got, held, fell := decided(10); got != searched || held != 2 || fell != 0 {
		t.Errorf("asked: %s, %d held and %d not; want %s, each held once", got, held, fell, searched)
	}
	if got, _, fell := decided(1000); got != longer || fell == 0 {
		t.Errorf("a loop made longer: %s, %d asked in vain; want %s", got, fell, longer)
	}
	if searched == longer {
		t.Errorf("the two loops read alike: %s", longer)
	}
	if !planted.Due(t) {
		return
	}
	PlantHeadsBelieved = true
	defer func() { PlantHeadsBelieved = false }()
	if got, _, _ := decided(1000); got == longer {
		t.Error("believed unasked, the longer loop should read as the shorter, so the witness can fail")
	}
}

// AN INSTANCE AND ITS TWIN ARE PROVEN ONCE (natDecided): K(ℕ*)'s difference and its token variant, built one after the other, are staged once, and each is the function it is built apart.
func TestATwinIsProvenOnce(t *testing.T) {
	built := func() (string, int64) {
		tg, err := emit.LoadTargetLayers("windows", []string{"../targets"}, []string{"../lib"})
		if err != nil {
			t.Fatal(err)
		}
		n, said := NatStagings.Load(), ""
		for _, fn := range []string{"sub", "sub" + TokSuffix} {
			f, err := buildNatCallee(tg, fn, natPrefix+fn)
			if err != nil {
				t.Fatal(err)
			}
			Canonicalize(f)
			said += Print(&Program{Target: tg.Name, Stage: StageP, Funcs: []*Func{f}})
		}
		return said, NatStagings.Load() - n
	}
	PlantTwinProvenAgain = true
	apart, n := built()
	PlantTwinProvenAgain = false
	if n != 2 {
		t.Errorf("built apart, %d stagings; want 2, or the test sees nothing", n)
	}
	if once, n := built(); once != apart || n != 1 {
		t.Errorf("%d stagings, the two functions as built apart: %v", n, once == apart)
	}
}
