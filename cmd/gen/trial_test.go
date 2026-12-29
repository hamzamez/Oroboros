package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TestAFailedTrialIsRemembered: a definition used often is tried whole, so that its copies are not proven one by one, and the answer is kept on the machine either way: `sort.places` was tried in every program that sorts, and failed in each.
func TestAFailedTrialIsRemembered(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	// what `over` asserts holds at each of its calls and of no unknown n, so it does not stand by itself
	const sorts = `fn over(n ∈ Nat, k ∈ Nat) (Int) {
    r = loop i = 0, s = 0 invariant 0 <= i { i >= k -> s; else -> again(i + 1, (s + i) % 1000) }
    assert n > 3
    r
}
export fn f(a ∈ 0..100) (Int) { over(4, a) + over(5, a) + over(6, a) + over(7, a) }
`
	tried := func() int {
		n := ir.TrialsMade.Get()
		if _, err := onGo(t, sorts); err != nil {
			t.Fatal(err)
		}
		return ir.TrialsMade.Get() - n
	}
	if first, again := tried(), tried(); first == 0 || again != 0 {
		t.Errorf("%d definitions tried at first and %d again; want some and none", first, again)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTrialFailedForgotten = true
	defer func() { ir.PlantTrialFailedForgotten = false }()
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	if first, again := tried(), tried(); again == 0 {
		t.Errorf("with what failed forgotten %d are tried at first and none again: the witness cannot fail", first)
	}
}
