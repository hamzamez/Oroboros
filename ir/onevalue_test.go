package ir

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// ONE OPERATION OF THE SAME VALUES IS ONE VALUE (onevalue.go; the book's finding 332): what a test says of t[j] is so of the t[j] its arm reads, in a loop too, and of any operation; and not past a store.
func TestOneOperationOfTheSameValuesIsOneValue(t *testing.T) {
	planted.Beside(t)
	compile := func(src string) error {
		p := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return CompileWhole(p, "go")
	}
	same := map[string]string{
		"a digit read again": "export fn f(src ∈ Array(0..255), i ∈ 0..1000) (0..9) { loop j = i, n = 0 { j >= len(src) -> n; src[j] < 48 -> n; src[j] > 57 -> n; else -> again(j + 1, src[j] - 48) } }",
		"a remainder":        "export fn f(x ∈ Nat) (0..4) { loop i = 0, n = 0 { i >= 10 -> n; x % 10 > 4 -> n; else -> again(i + 1, x % 10) } }",
		"a buffer's cell":    "export fn f(n ∈ 0..100, m ∈ 0..255) (0..9) { var b := array { m : _ ∈ 0..9 }; loop i = 0, r = 0 { i >= n -> r; b[3] < 10 -> again(i + 1, b[3]); else -> r } }",
		"read before a loop": "export fn f(t ∈ Array(0..255), n ∈ 0..9) (0..9) where len(t) > 0 { if t[0] > 9 { 0 } else { loop i = 0, r = 0 { i >= n -> r; else -> again(i + 1, t[0]) } } }",
	}
	for what, src := range same {
		if err := compile(src); err != nil {
			t.Errorf("%s: %v", what, err)
		}
	}
	// the cell is not what it was before the store
	const stored = "export fn f(n ∈ 0..100, m ∈ 0..255, k ∈ 0..255) (0..9) { var b := array { m : _ ∈ 0..9 }; loop i = 0, r = 0 { i >= n -> r; b[3] < 10 -> { b[3] := k; again(i + 1, b[3]) }; else -> r } }"
	refused := func(err error) bool { return err != nil && strings.Contains(err.Error(), "does not establish") }
	if err := compile(stored); !refused(err) {
		t.Errorf("a cell stored into is not bounded by the test before the store: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	PlantEachReadItsOwn, PlantResultGoalKept, PlantAnswersClaimNoInvariant = true, true, true // the claim's bound asked of what the loop leaves with proves these too, from the guards
	for what, src := range same {
		if err := compile(src); !refused(err) {
			t.Errorf("%s: with PlantEachReadItsOwn it is to be refused, got %v", what, err)
		}
	}
	PlantEachReadItsOwn, PlantResultGoalKept, PlantAnswersClaimNoInvariant = false, false, false
	PlantAStoreIsNoVersion = true
	err := compile(stored)
	PlantAStoreIsNoVersion = false
	if err != nil {
		t.Errorf("with PlantAStoreIsNoVersion the wrong claim is to be accepted, got %v", err)
	}
}

// A STACK'S BOUND IS ITS GUARD'S (guardThresholds; the book's finding 329): sp goes up by one under `sp >= 1000 -> …`, past more constants of the loop's than the widening has rounds for, and one arm hands it on
// before the guard, so from infinity nothing brings it back.
func TestAStacksBoundIsItsGuards(t *testing.T) {
	src := "export fn f(t ∈ Array(0..255), n ∈ 0..1000) (0..1000) { loop sp = 0, i = 0 { i >= n || i >= len(t) -> sp; t[i] == 0 -> again(sp, i + 1); sp >= 1000 -> sp; "
	for c := 5; c < 250; c += 5 {
		src += "t[i] == " + strconv.Itoa(c) + " -> again(if sp > 0 { sp - 1 } else { 0 }, i + 1); "
	}
	src += "else -> again(sp + 1, i + 1) } }"
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	// the intervals' own answer: the prover finds sp <= 1000 by itself, in a function this small
	bounded := func() bool {
		tg, err := emit.LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
		if err != nil {
			t.Fatal(err)
		}
		ok := false
		RhoTrace = func(stage string, f *Func) {
			if stage != "end" {
				return
			}
			g := f.Copy()
			a := newIntervals(tg, g)
			a.region(g.Body)
			for i := range g.Body.Stmts {
				if l := &g.Body.Stmts[i]; l.Op == OLoop {
					ok = ok || a.fs[l.Res[0]].v.within(ep{}, ei(1001))
				}
			}
		}
		defer func() { RhoTrace = nil }()
		if err := CompileWhole(p, "go"); err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !bounded() {
		t.Error("sp is not bounded by its guard")
	}
	if !planted.Due(t) {
		return
	}
	PlantGuardsNotLast = true
	defer func() { PlantGuardsNotLast = false }()
	if bounded() {
		t.Error("with no last stop at the guards sp is to be unbounded")
	}
}
