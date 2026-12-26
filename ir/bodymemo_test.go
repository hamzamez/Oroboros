package ir

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// analysisOf is every fact, trip count and halting verdict one analysis of f
// computes, as text.
func analysisOf(tg *emit.Target, f *Func) string {
	a := newIntervals(tg, f)
	a.region(f.Body)
	var b strings.Builder
	for v, x := range a.fs {
		fmt.Fprintf(&b, "%d:%v\n", v, x)
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OLoop {
				fmt.Fprintf(&b, "loop %d: trip %v halts %v\n", i, a.trips[s], a.halts[s])
			}
		}
	})
	return b.String()
}

// THE BODY MEMO CHANGES NO FACT (bodymemo.go): every function of a corpus, the
// gauntlet's native programs and K(ℕ*)'s instances on windows render among them,
// analysed with the memo and without, every fact, trip count and halting verdict
// the same. Planted: the key without the loop's parameters, so two rounds of one
// loop share a record, which the comparison must see.
func TestTheBodyMemoChangesNoFact(t *testing.T) {
	type unit struct {
		name string
		tg   *emit.Target
		f    *Func
	}
	var units []unit
	all, _ := filepath.Glob(filepath.Join("..", "examples", "native", "*.oro"))
	srcs := sampleOf(t, all)
	for _, src := range srcs {
		for _, target := range []string{"go", "windows"} {
			tg, p, err := compilePath(t, src, target, Options{})
			if err != nil {
				continue // a program meant for another target
			}
			for _, f := range p.Funcs {
				units = append(units, unit{filepath.Base(src) + "/" + target + "/" + f.Name, tg, f})
			}
		}
	}
	for _, tg := range numeralTargets(t) {
		if tg.Name != "windows" {
			continue
		}
		for _, fn := range sampleOf(t, []string{"add", "mul", "sub", "div", "rem", "render"}) {
			f, err := buildNatCallee(tg, fn, natPrefix+fn)
			if err != nil {
				t.Fatal(err)
			}
			units = append(units, unit{"windows/" + fn, tg, f})
		}
	}
	if len(units) < 20 && !inSample() {
		t.Fatalf("%d functions: the corpus cannot see the memo", len(units))
	}
	compare := func() (differ []string, hits int, off, on time.Duration) {
		for _, u := range units {
			PlantBodyMemoOff = true
			t0 := time.Now()
			want := analysisOf(u.tg, u.f)
			off += time.Since(t0)
			PlantBodyMemoOff = false
			t0 = time.Now()
			a := newIntervals(u.tg, u.f)
			a.region(u.f.Body)
			on += time.Since(t0)
			for _, info := range a.bodies {
				hits += info.hits
			}
			if got := analysisOf(u.tg, u.f); got != want {
				differ = append(differ, u.name)
			}
		}
		return
	}
	differ, hits, off, on := compare()
	for _, d := range differ {
		t.Errorf("%s: the memo changed a fact", d)
	}
	if hits == 0 {
		t.Fatal("the memo answered no evaluation, so the comparison cannot see it")
	}
	kept := 0
	for _, u := range units {
		a := newIntervals(u.tg, u.f)
		a.region(u.f.Body)
		for s, info := range a.bodies {
			if s.Op == OIf {
				kept += info.hits
			}
		}
	}
	if kept == 0 {
		t.Error("no conditional's evaluation was answered by the memo")
	}
	t.Logf("%d functions, %d evaluations answered by the memo; the analyses %v without it, %v with", len(units), hits, off.Round(time.Millisecond), on.Round(time.Millisecond))
	if inSample() {
		return // the faults are seen on the whole corpus
	}
	PlantBodyKeyNoParams = true
	differ, _, _, _ = compare()
	PlantBodyKeyNoParams = false
	if len(differ) == 0 {
		t.Error("with the parameters out of the key, some fact should differ, so the witness can fail")
	}
	PlantOneArmsCone = true
	differ, _, _, _ = compare()
	PlantOneArmsCone = false
	if len(differ) == 0 {
		t.Error("with a conditional's second arm out of its key, some fact should differ, so the witness can fail")
	}
	PlantConeNotClosed = true
	differ, _, _, _ = compare()
	PlantConeNotClosed = false
	t.Logf("with the cone not closed upward, %d functions' facts differ: %v", len(differ), differ)
}

// A FACT IS KEPT ONCE (factTable): the records of a function hold each distinct fact one time, which is what a compile's memory is, and what they give back is what was written. Planted: each value given the fact it had in the loop's last record.
func TestAFactIsKeptOnce(t *testing.T) {
	tg, p, err := compilePath(t, filepath.Join("..", "examples", "native", "dot.oro"), "go", Options{})
	if err != nil {
		t.Fatal(err)
	}
	units := p.Funcs
	for _, w := range numeralTargets(t) {
		if w.Name == "windows" {
			f, err := buildNatCallee(w, "mul", natPrefix+"mul")
			if err != nil {
				t.Fatal(err)
			}
			tg, units = w, append(units[:0:0], f)
		}
	}
	for _, f := range units {
		PlantBodyMemoOff = true
		want := analysisOf(tg, f)
		PlantBodyMemoOff = false
		if got := analysisOf(tg, f); got != want {
			t.Errorf("%s: a numbered fact is not the one written", f.Name)
		}
		a := newIntervals(tg, f)
		a.region(f.Body)
		held, seen := 0, map[fact]bool{}
		for _, info := range a.bodies {
			for _, r := range info.memo {
				held += len(r.defs)
			}
		}
		for _, x := range a.numbered.at {
			if seen[x] {
				t.Fatalf("%s: %v is kept twice", f.Name, x)
			}
			seen[x] = true
		}
		t.Logf("%s: %d facts held, %d of them different", f.Name, held, len(seen))
		if held < 4*len(seen) {
			t.Errorf("%s: %d facts held and %d different: the records share nothing, so this test sees nothing", f.Name, held, len(seen))
		}
		if !planted.Due(t) {
			continue
		}
		PlantFactOfTheLast = true
		got := analysisOf(tg, f)
		PlantFactOfTheLast = false
		if got == want {
			t.Errorf("%s: with each fact the last record's, some fact should differ", f.Name)
		}
	}
}
