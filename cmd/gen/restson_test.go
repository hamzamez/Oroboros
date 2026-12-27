package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A machine of eight numbers, two of them of a claim: p is no more than i, which is below n, and the inner loop's is of nothing asked.
const machineOf = `fn f(n ∈ 0..100, a ∈ 0..100) (Int) {
    t = array { k : k ∈ 0..n - 1 }
    loop i = 0, p = 0, b = a, c = a, d = a, e = a, u = a, v = a {
        i >= n -> p + b + c + d + e + u + v
        t[p] == 3 -> again(i + 1, p, b, c, d, e, u, (v + 1) % 7)
        t[p] == 5 -> again(i + 1, p + 1, c, b, d, e, u, v)
        else -> { w = loop j = 0, s = 0 { j >= a -> s; else -> again(j + 1, (s + j) % 11) }; again(i + 1, p + 1, b, c, e, d, w, v) }
    }
}
export fn g(n ∈ 0..100, a ∈ 0..100) (Int) { f(n, a) }
`

func statesOf(t *testing.T) int {
	t.Helper()
	was := ir.StatesAsked.Get()
	if _, err := onGo(t, machineOf); err != nil {
		t.Fatal(err)
	}
	return ir.StatesAsked.Get() - was
}

// TestAClaimsVariablesAreSought: the invariants a claim can use are of the variables it rests on, and no other's are tried: a loop's variable is made by its first value, its next ones and the conditions on their ways.
func TestAClaimsVariablesAreSought(t *testing.T) {
	ir.NoCache = true
	defer func() { ir.NoCache = false }()
	wide := ir.SearchesWide.Get()
	n := statesOf(t)
	if n == 0 || ir.SearchesWide.Get() != wide {
		t.Errorf("%d states asked, and %d searches of every variable; want some, and none", n, ir.SearchesWide.Get()-wide)
	}
	// a rule's index rests on the length it is below: the claim is of k, and n and i come of k's statement (examples/gosrc/draft.oro)
	const ruled = `export fn h(m ∈ 0..100) (Array(Int)) {
    keep = array { k : k ∈ 0..m - 1 }
    n = loop i = 0, n = 0 { i >= len(keep) -> n; keep[i] % 2 == 0 -> again(i + 1, n + 1); else -> again(i + 1, n) }
    array { keep[k] : k ∈ 0..n - 1 }
}
`
	if _, err := onGo(t, ruled); err != nil || ir.SearchesWide.Get() != wide {
		t.Errorf("a rule's index: %v, and %d searches of every variable; want none", err, ir.SearchesWide.Get()-wide)
	}
	if !planted.Due(t) {
		return
	}
	// the claim's bound carried back over the joins has candidates of its own in both, and would hide what the slice saves
	ir.PlantResultGoalKept = true
	defer func() { ir.PlantVariablesSliceUnread, ir.PlantResultGoalKept = false, false }()
	n = statesOf(t)
	ir.PlantVariablesSliceUnread = true
	if all := statesOf(t); all < 2*n {
		t.Errorf("every variable's candidates are owed of %d states, and those of the claim's of %d: the witness cannot fail", all, n)
	}
}

// TestAWayThatMovesNothingIsNotAsked: a candidate is so of a next state that has its variables as they are, and is asked of the others alone; taken for so of a state that moves them, a claim that is false is proven.
func TestAWayThatMovesNothingIsNotAsked(t *testing.T) {
	ir.NoCache = true
	defer func() { ir.NoCache = false }()
	const past = `export fn f(n ∈ 0..100) (Int) {
    t = array { k : k ∈ 0..9 }
    loop i = 0 { i >= n -> t[i]; else -> again(i + 1) }
}
`
	refused := func() bool {
		_, err := onGo(t, past)
		return err != nil && strings.Contains(err.Error(), "i < 10 does not follow")
	}
	if !refused() {
		t.Error("an index past its table is accepted, or refused for another reason")
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantVariablesSliceUnread = true // so that there are variables a way leaves as they were
	defer func() { ir.PlantVariablesSliceUnread = false }()
	n := statesOf(t)
	ir.PlantUnmovedAsked = true
	all := statesOf(t)
	ir.PlantUnmovedAsked = false
	if all <= n {
		t.Errorf("asked of every next state %d, and of those that move it %d: the witness cannot fail", all, n)
	}
	ir.PlantMovedTaken = true
	defer func() { ir.PlantMovedTaken = false }()
	if refused() {
		t.Error("with every next state taken for this one the index past its table is still refused: the witness cannot fail")
	}
}
