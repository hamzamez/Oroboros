package emit

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// THE HULL OF A HEADER'S SETS IS A CLOSURE: what it narrows once it narrows no more, and each parameter a `where` bounds through another is bounded, whatever their order. PLANTED: one pass, by which `a <= h && h <= len(b)` leaves a open, and a second finds it.
func TestAHullIsClosed(t *testing.T) {
	tg := &Target{Word: core.Word{Lo: -1 << 63, Hi: 1<<63 - 1}, MaxLen: 1 << 40}
	le := func(a, b *core.Term) *core.Term { return core.App(core.Name("<="), a, b) }
	n := core.Name
	sig := func() *core.Sig {
		return &core.Sig{
			Params: []core.SigParam{{Name: "a", Type: "int 0 +inf"}, {Name: "g", Type: "int 0 +inf"}, {Name: "h", Type: "int 0 +inf"}, {Name: "k", Type: "int 0 +inf"}, {Name: "b", Type: "array int 0 255"}},
			Where:  core.App(n("if"), le(n("a"), n("g")), core.App(n("if"), le(n("g"), n("h")), le(n("h"), core.App(n("len"), n("b"))), core.Bool(false)), core.Bool(false)),
		}
	}
	types := func(s *core.Sig) (out [5]string) {
		for i, p := range s.Params {
			out[i] = p.Type
		}
		return out
	}
	const in = "int 0 1099511627776"
	once := hullSig(tg, sig())
	if got, want := types(once), [5]string{in, in, in, "int 0 +inf", "array int 0 255"}; got != want {
		t.Errorf("the sets are %v, want %v", got, want)
	}
	if twice := hullSig(tg, once); types(twice) != types(once) {
		t.Errorf("narrowed again they are %v, and were %v", types(twice), types(once))
	}
	if !planted.Due(t) {
		return
	}
	PlantHullOnce = true
	defer func() { PlantHullOnce = false }()
	if first := hullSig(tg, sig()); types(hullSig(tg, first)) == types(first) {
		t.Error("PlantHullOnce: a second pass finds nothing the first had not")
	}
}
