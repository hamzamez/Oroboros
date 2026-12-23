package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A LIST IS REVERSED IN PLACE (reversal-2026-12-22): one step of examples/logic/linkrev.oro, which the emission step proves whole. A ∀ over next[at(j)] and at(j − 1) is asked at the j that solves an application's argument, and what an instance makes is a generation later than what asked for it.
func TestAListIsReversedInPlace(t *testing.T) {
	planted.Beside(t)
	// one step of it, small enough to fail soon
	const step = `fn at(next ∈ Array(0..8), h ∈ 0..8, k ∈ Nat) (Int) { if k == 0 { h } else { if at(next, h, k - 1) == 8 { 8 } else { next[at(next, h, k - 1)] } } }
fn step(a ∈ Array(0..8), next ∈ Array(0..8) inout, h ∈ 0..8, m ∈ 0..8, n ∈ 0..7, p ∈ 0..7, r ∈ 0..8) ()
        where len(a) == 8 && len(next) == 8 && n < m && p == at(a, h, n) && (∀ k ∈ 0..m-1 : at(a, h, k) != 8) &&
              (∀ i ∈ 0..m-1 : ∀ j ∈ 0..m-1 : i < j ⇒ at(a, h, i) != at(a, h, j)) &&
              (n > 0 ⇒ r == at(a, h, n - 1)) && (∀ j ∈ n..m-1 : next[at(a, h, j)] == a[at(a, h, j)]) && (∀ j ∈ 1..n-1 : next[at(a, h, j)] == at(a, h, j - 1))
        ensure ∀ j ∈ 1..n : next'[at(a, h, j)] == at(a, h, j - 1) {
    next[p] := r
}
export fn f(k ∈ 0..3) (Int) { k }
`
	if err := logicGen(t, step); err != nil {
		t.Fatalf("one step is refused: %.300v", err)
	}
	// A CELL MET TWICE IS TURNED TWICE: asked of the step, for the loop's invariants are each call's, and main's own table proves its cells apart
	const apart = "(∀ i ∈ 0..m-1 : ∀ j ∈ 0..m-1 : i < j ⇒ at(a, h, i) != at(a, h, j))"
	if err := logicGen(t, strings.Replace(step, apart, "m >= 0", 1)); err == nil {
		t.Error("a list that may meet a cell twice, and its step is proven")
	}
	if !planted.Due(t) {
		return
	}
	asked := func() (int, error) {
		n := ir.InstancesMade.Get()
		err := logicGen(t, step)
		return ir.InstancesMade.Get() - n, err
	}
	was, _ := asked()
	for _, c := range []struct {
		what string
		p    *bool
	}{
		{"an argument unsolved", &ir.PlantArgumentUnsolved},
		{"a read's index taken for what it is made of", &ir.PlantReadAtItsValue},
		{"an instance's terms at depth 0", &ir.PlantFuelRefilled},
	} {
		*c.p = true
		n, err := asked()
		*c.p = false
		t.Logf("%s: %d instances and not %d, %.60v", c.what, n, was, err)
		if n < was*5/4 {
			t.Errorf("%s: %d instances, and %d without the fault", c.what, n, was)
		}
	}
}
