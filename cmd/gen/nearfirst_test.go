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
	again := ir.StatesAsked.Get() - was
	false9 := strings.Replace(far.String(), "assert v9 <= n", "assert v9 < n", 1)
	refused := func() bool {
		_, err := onGo(t, false9)
		return err != nil && (strings.Contains(err.Error(), "an `assert` is false: v9 < n") || strings.Contains(err.Error(), "an `assert` does not follow at its point: v9 < n")) // a run finds it (ADR 0337), and none is made with a fault on
	}
	if !refused() {
		t.Error("a claim false at n = 0 is accepted, or refused for another reason")
	}
	both := twentyLoops("v20 <= 10 && v19 <= 10 && v18 <= 10 && v17 <= 10 && v16 <= 10 && v15 <= 10 && v14 <= 10 && v13 <= 10 && ")
	parts := states(both)
	if !planted.Due(t) {
		return
	}
	ir.PlantDroppedTakenForKept = true
	if refused() {
		t.Error("with what the first search dropped taken for known in the second, a false claim is refused all the same: the witness cannot fail")
	}
	ir.PlantDroppedTakenForKept = false
	ir.PlantKeptAskedAgain = true
	if n := states(far.String()); n <= again {
		t.Errorf("asked again of what was kept, the far claim asks %d states, and not again %d: the witness cannot fail", n, again)
	}
	ir.PlantKeptAskedAgain = false
	ir.PlantAllLoopsAtOnce = true
	defer func() { ir.PlantAllLoopsAtOnce = false }()
	if all := states(twentyLoops("")); 2*all < 3*near {
		t.Errorf("all loops at once ask %d states and the nearest first %d: the witness cannot fail", all, near)
	}
	ir.PlantAllLoopsAtOnce = false
	ir.PlantConjunctsTogether = true
	defer func() { ir.PlantConjunctsTogether = false }()
	if whole := states(both); whole <= parts {
		t.Errorf("a claim whole asks %d states and its open part %d: the witness cannot fail", whole, parts)
	}
}

// TestAQuestionIsAskedOfWhatItRestsOn: which word holds a number is asked of the loops it rests on, and of no other when the answer there is no; and a size is asked beside claims that were proven, which are facts then and are proven once.
func TestAQuestionIsAskedOfWhatItRestsOn(t *testing.T) {
	ir.NoCache = true
	defer func() { ir.NoCache = false }()
	// p is no more than 2^80 and in no word, and the first loop has nothing to do with it
	const past = `export fn f(n ∈ 0..100, a ∈ 0..2^40) (Int) {
    s = loop i = 0, s = 0 { i >= n -> s; else -> again(i + 1, (s + i) % 7) }
    p = loop i = 0, p = a { i >= 3 -> p; else -> again(i + 1, p % 2^30 + a) }
    p * p + s
}
`
	wide := func() int {
		t.Helper()
		was := ir.SearchesWide.Get()
		if _, err := onGo(t, past); err != nil {
			t.Fatal(err)
		}
		return ir.SearchesWide.Get() - was
	}
	if n := wide(); n != 0 {
		t.Errorf("%d searches of every loop for a question", n)
	}
	// what follows the word is a size its `where` alone knows, and t[p]'s claim, beside it, wants the loop's invariant
	const sized = `use go/bytes
fn after(b ∈ Array(0..255), at ∈ Nat, n ∈ Nat) (Array(0..255)) where len(b) <= 2^20 && at <= len(b) - n { array { b[at + n + k] : k ∈ 0..len(b) - n - at - 1 } }
export fn f(b ∈ Array(0..255), w ∈ Array(0..255), n ∈ 0..100) (Int) where len(b) <= 1000 && len(w) <= 1000 {
    t = array { k : k ∈ 0..n - 1 }
    q = loop i = 0, p = 0 { i >= n -> p; t[p] == 3 -> again(i + 1, p); else -> again(i + 1, p + 1) }
    i = bytes.Index(b, w)
    q + (if i < 0 { 0 } else { c = alloc(after(b, i, len(w))); loop i = 0, s = 0 { i >= len(c) -> s; else -> again(i + 1, s + c[i]) } })
}
`
	states := func() int {
		t.Helper()
		was := ir.StatesAsked.Get()
		if _, err := onGo(t, sized); err != nil {
			t.Fatal(err)
		}
		return ir.StatesAsked.Get() - was
	}
	once := states()
	if once == 0 {
		t.Error("the claims want no invariant")
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantQuestionSoughtWide = true
	n := wide()
	ir.PlantQuestionSoughtWide = false
	if n == 0 {
		t.Error("asked of every loop, none is searched: the witness cannot fail")
	}
	ir.PlantProvenClaimsAskedAgain = true
	defer func() { ir.PlantProvenClaimsAskedAgain = false }()
	if twice := states(); twice <= once {
		t.Errorf("claims proven again ask %d states, and once %d: the witness cannot fail", twice, once)
	}
}

// TestAQuestionIsAskedOnceOfAll: which word holds a number is asked once of all the loops it rests on, and a claim of the nearest first.
func TestAQuestionIsAskedOnceOfAll(t *testing.T) {
	ir.NoCache = true
	defer func() { ir.NoCache = false }()
	// what each loop takes of what the one before it took is no more than it, since what is taken and what is left are all there was: a relation, which no interval says; the question is asked of all ten, whatever its answer
	var b strings.Builder
	b.WriteString("export fn f(n ∈ 0..100, a ∈ 0..2^40, t ∈ Array(0..2^40)) (Int) where len(t) > 100 {\n    v0 = a\n")
	for k := 1; k <= 10; k++ {
		fmt.Fprintf(&b, "    v%d = loop j = 0, left = v%d, took = 0 { j >= n -> took; t[j] > left -> again(j + 1, left, took); else -> again(j + 1, left - t[j], took + t[j]) }\n", k, k-1)
	}
	b.WriteString("    v10 * 2^20\n}\n")
	rounds := func() int {
		t.Helper()
		was := ir.Rounds.Get()
		if _, err := onGo(t, b.String()); err != nil {
			t.Fatal(err)
		}
		return ir.Rounds.Get() - was
	}
	once := rounds()
	if once == 0 {
		t.Error("the question wants no invariant")
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantQuestionsInRounds = true
	defer func() { ir.PlantQuestionsInRounds = false }()
	if n := rounds(); n <= once {
		t.Errorf("a question in rounds makes %d searches, and at once %d: the witness cannot fail", n, once)
	}
}
