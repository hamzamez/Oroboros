package eval

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION OVER A GIVEN SET ANSWERS IN IT: an operation of a record over S was known to answer an integer and no more once S was a set, 0..255 or another, so a loop that folds by it had a value of any
// size, which was no value of S (setofvalues-2026-12-30).
func TestAFunctionOverAGivenSetAnswersInIt(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	forms, err := core.ReadModule("fn f(S, x ∈ S, op ∈ fn(a ∈ S, b ∈ S) (S) pure) (S) { op(x, x) }\n", "p.oro", "")
	if err != nil {
		t.Fatal(err)
	}
	r, err := core.LoadResolved(forms, core.SearchPath([]string{"../lib"}), tg)
	if err != nil {
		t.Fatal(err)
	}
	p := &Program{Resolved: r, Target: tg}
	said := func(set string) string {
		sets := map[string]string{"S": set}
		r.AddMember("f", "f-at", []int{0}, sets, func(ty string) string { return emit.InPlaceOf(ty, sets) }, func(t *core.Term) *core.Term { return t })
		defer p.arrows("f-at")()
		return tg.Prims.At(arrowName("op")).Result
	}
	for set, want := range map[string]string{"int 0 255": "int 0 255", "int 0 +inf": "int 0 +inf", "int": "int", "string": "string"} {
		if got := said(set); got != want {
			t.Errorf("over %s it answers %q, want %q", set, got, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantGivenRangeForgotten = true
	defer func() { PlantGivenRangeForgotten = false }()
	if got := said("int 0 255"); got != "int" {
		t.Errorf("its set forgotten, over 0..255 it answers %q", got)
	}
}
