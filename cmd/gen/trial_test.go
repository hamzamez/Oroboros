package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TestAFailedTrialIsRemembered: a definition used often is tried whole, so that its copies are not proven one by one, and the answer is kept on the machine either way: `sort.places` was tried in every program that sorts, and failed in each.
func TestAFailedTrialIsRemembered(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	const sorts = `use sort
export fn f(a ∈ Array(0..1000), b ∈ Array(0..1000)) (Int) where len(a) <= 1000 && len(b) <= 1000 {
    s = sort.by(array { a[k] : k ∈ 0..len(a) - 1 }, fn(x, y) { x - y })
    u = sort.by(array { b[k] : k ∈ 0..len(b) - 1 }, fn(x, y) { y - x })
    (if len(s) > 0 { s[0] } else { 0 }) + (if len(u) > 0 { u[0] } else { 0 })
}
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
