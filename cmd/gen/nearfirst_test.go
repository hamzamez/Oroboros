package gen

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// twentyLoops is a table read under a condition that twenty loops come before, each counting to what the one before it made: the index is no more than its own loop's counter, and rests on all of them by the condition.
func twentyLoops(more string) string {
	var b strings.Builder
	b.WriteString("fn f(n ∈ 0..100) (Int) {\n    t = array { k : k ∈ 0..n - 1 }\n    v0 = n\n")
	for k := 1; k <= 20; k++ {
		fmt.Fprintf(&b, "    v%d = loop j = 0, s = 0 { j >= v%d -> s; else -> again(j + 1, (s + j) %% 11) }\n", k, k-1)
	}
	b.WriteString(`    if v20 > 3 {
        loop i = 0, p = 0 {
            i >= n -> p
            t[p] == 3 -> again(i + 1, p)
            else -> { assert ` + more + `p <= i; again(i + 1, p + 1) }
        }
    } else { 0 }
}
export fn g(n ∈ 0..100) (Int) { f(n) }
`)
	return b.String()
}

// TestTheNearestLoopsAreSearchedFirst: a claim's invariants are sought of the loops nearest to it, and of those farther where that was not enough; and of a claim of two sentences, one of which follows, for the other alone.
func TestTheNearestLoopsAreSearchedFirst(t *testing.T) {
	ir.NoCache = true
	defer func() { ir.NoCache = false }()
	states := func(src string) int {
		t.Helper()
		was := ir.StatesAsked.Get()
		if _, err := onGo(t, src); err != nil {
			t.Fatal(err)
		}
		return ir.StatesAsked.Get() - was
	}
	near := states(twentyLoops(""))
	if near == 0 {
		t.Error("nothing is asked: the program needs no invariant")
	}
	// each loop counts no more than the one before it, so what the last counts is no more than n by all nine: the nearest eight are not enough, and all of them are
	var far strings.Builder
	far.WriteString("fn f(n ∈ 0..100) (Int) {\n    v0 = n\n")
	for k := 1; k <= 9; k++ {
		fmt.Fprintf(&far, "    v%d = loop j = 0, s = 0 { j >= v%d -> s; else -> again(j + 1, s + j %% 2) }\n", k, k-1)
	}
	far.WriteString("    assert v9 <= n\n    v9\n}\nexport fn g(n ∈ 0..100) (Int) { f(n) }\n")
	was, wide := ir.StatesAsked.Get(), ir.SearchesWide.Get()
	if _, err := onGo(t, far.String()); err != nil || ir.SearchesWide.Get() != wide {
		t.Errorf("a claim that rests on nine loops: %v", err)
	}
	t.Logf("%d states for the near claim, %d for the far one", near, ir.StatesAsked.Get()-was)
	both := twentyLoops("v20 <= 10 && v19 <= 10 && v18 <= 10 && v17 <= 10 && v16 <= 10 && v15 <= 10 && v14 <= 10 && v13 <= 10 && ")
	parts := states(both)
	if !planted.Due(t) {
		return
	}
	ir.PlantAllLoopsAtOnce = true
	defer func() { ir.PlantAllLoopsAtOnce = false }()
	if all := states(twentyLoops("")); all < 2*near {
		t.Errorf("all loops at once ask %d states and the nearest first %d: the witness cannot fail", all, near)
	}
	ir.PlantAllLoopsAtOnce = false
	ir.PlantConjunctsTogether = true
	defer func() { ir.PlantConjunctsTogether = false }()
	if whole := states(both); whole <= parts {
		t.Errorf("a claim whole asks %d states and its open part %d: the witness cannot fail", whole, parts)
	}
}
