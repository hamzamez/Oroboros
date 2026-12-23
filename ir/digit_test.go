package ir

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// numeralTargets are the targets whose integers above the word are K(ℕ*):
// those of ../targets that load, have no bignum and hold ℤ by the limb rung
// (Target.HoldsZ). Derived, so a new member is checked when it is added.
func numeralTargets(t *testing.T) []*emit.Target {
	t.Helper()
	ents, err := os.ReadDir("../targets")
	if err != nil {
		t.Fatal(err)
	}
	var out []*emit.Target
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		tg, err := emit.LoadTargetLayers(e.Name(), []string{"../targets"}, []string{"../lib"})
		if err != nil {
			continue // a layer (llvm, win32) is no target alone
		}
		if !tg.HasBig() && tg.HoldsZ() {
			out = append(out, tg)
		}
	}
	return out
}

// undecidedInstances is every step of K(ℕ*) that is not decided under its parameters' sets on tg, with its reason: those a program calls and those copied
// into it alike. The copied ones were asked by nothing until 2026-12-14, and the division by a word and its remainder were proven nowhere on x86-64.
func undecidedInstances(t *testing.T, tg *emit.Target) []string {
	var bad, all []string
	all = emit.NatSteps()
	for _, fn := range sampleOf(t, all) {
		if _, err := buildNatCallee(tg, fn, "nat."+fn); err != nil && !strings.Contains(err.Error(), "W13: a program function returns its parameter") { // a bound's check answers what it is given, and is never called
			s := err.Error()
			if i := strings.Index(s, "\n"); i > 0 {
				s = s[:i]
			}
			bad = append(bad, tg.Name+": "+s)
		}
	}
	return bad
}

// THE LIBRARY IS A THEORY CHECKED ONCE, ON EVERY TARGET IT SERVES (ADR 0035,
// 0101, noend-2026-11-17). Every instance a program calls is decided under its
// parameters' sets on every target whose integers above the word are K(ℕ*).
// P4 inlines an instance that is not (ADR 0102), which keeps every program's
// verdict, but hides the library's defect and makes each program pay for it:
// windows32's `div`, undecided before ADR 0124's lemma, made two programs
// compile for over 20 minutes. So the theory is checked here, once, and not by
// the program that happens to call it. THE PLANTED FAULT reads the two-digit
// lemma on ℤ's operations alone: windows32's `div` is then undecided, and the
// check reports it.
func TestTheLibraryIsDecidedOnEveryTargetItServes(t *testing.T) {
	planted.Beside(t)
	tgs := numeralTargets(t)
	var names []string
	for _, tg := range tgs {
		names = append(names, tg.Name)
	}
	if !strings.Contains(" "+strings.Join(names, " ")+" ", " windows32 ") || len(tgs) < 2 {
		t.Fatalf("K(ℕ*)'s targets should include windows and windows32, got %v", names)
	}
	for _, tg := range tgs {
		for _, b := range undecidedInstances(t, tg) {
			t.Errorf("an instance a program calls is not decided: %s", b)
		}
	}
	if !planted.Due(t) {
		return
	}
	// the lemma's reading of the unsigned word's operations decides windows32's div where the words pass has written them,
	// which only a decision after ρ reads since legality is held before it (ADR 0210): planted with that decision's return
	PlantQuotientWordOnly, PlantRepresentationRedecided = true, true
	defer func() { PlantQuotientWordOnly, PlantRepresentationRedecided = false, false }()
	for _, tg := range tgs {
		if tg.Name != "windows32" {
			continue
		}
		_, err := buildNatCallee(tg, "div", "nat.div")
		if err == nil || !strings.Contains(err.Error(), "K(ℕ*)'s div is not decided") {
			t.Errorf("with the lemma on ℤ's operations alone windows32's div should be undecided, so the check reaches the rule; got %v", err)
		}
	}
}

// THE COPY'S ARGUMENTS ARE IN ITS SETS, or it takes no fact with it (ir/fit.go): the division by a word was proven for a divisor in 1..2²⁸−1.
func TestALibrarysFactsAreOfItsSets(t *testing.T) {
	t.Parallel()
	tg := numeralTargets(t)[0]
	c, err := stagedLibrary(tg, true, "div-small", "div-small", "nat-", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	carried := func(c *Func) (n int) {
		c.Walk(func(r *Region) {
			for i := range r.Stmts {
				if r.Stmts[i].Lemma {
					n++
				}
			}
		})
		return n
	}
	if carried(c) == 0 || len(c.assumes) != 2 {
		t.Fatalf("%d facts carried under %v", carried(c), c.assumes)
	}
	f := &Func{Types: []string{NumeralType(tg), "int"}}
	for _, w := range []struct {
		lo, hi int64
		in     bool
	}{{1, 9, true}, {1, 1<<28 - 1, true}, {0, 9, false}, {1, 1 << 28, false}, {-3, 9, false}} {
		if got := c.holdsAt(tg, f, []V{0, 1}, []fact{topFact, {v: rangeIV(w.lo, w.hi)}}); got != w.in {
			t.Errorf("a divisor in %d..%d: its facts hold: %v, want %v", w.lo, w.hi, got, w.in)
		}
	}
	if n := carried(c.uncarried()); n != 0 {
		t.Errorf("%d facts left on a copy that is not in its sets", n)
	}
}
