package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A STRUCT'S NUMBER IS NO THING (ir/hostrun.go, fields): a call leaves a VARIANT, whose first word is what is owed and whose second is a number, and says of the three together what kind they are. The run held one
// thing for the whole struct, so the number read after the first word was given counted as a thing changed since, and a right program was stopped: examples/win/sheet.oro, by the check's sweep.
func TestAStructsNumberIsNoThing(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	defer func(states, hosts bool, from int) { ir.StatesOn, ir.HostsOn, eval.CloseFrom = states, hosts, from }(ir.StatesOn, ir.HostsOn, eval.CloseFrom)
	ir.StatesOn, ir.HostsOn, eval.CloseFrom = false, true, 1 // at a body of its own, as in the sheet
	const src = `use windows/oleauto
use windows/safearray
use windows/variant
use windows/winnt

fn at(sheet ∈ safearray.SAFEARRAY, r ∈ winnt.LONG) (v ∈ variant.VARIANT_owned) where safearray.vartype(sheet) == variant.ANY && safearray.dims(sheet) == 2 ensure v.vt == variant.kind(v.held, v.hi) && sheet' ↦ _ {
    (v, _) = oleauto.SafeArrayGetElement_variant(sheet, record { first : 0, second : r })
    v
}
export fn f(n ∈ 1..9) (Int) {
    case oleauto.SafeArrayCreate_2(variant.ANY, record { first : safearray.bound(1, 0), second : safearray.bound(n, 0) }) {
        'none -> 0
        'some(sheet) -> { v = at(sheet, 0); k = v.vt; ignore(oleauto.VariantClear(v)); ignore(oleauto.SafeArrayDestroy(sheet)); k }
    }
}
`
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src}); err != nil {
		t.Fatalf("a right program is stopped: %v", err)
	}
	ir.PlantStructIsOneThing = true
	defer func() { ir.PlantStructIsOneThing = false }()
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src}); err == nil || !strings.Contains(err.Error(), "a run against a host") {
		t.Errorf("with one thing for a struct it is to be stopped by the run, got %v", err)
	}
}
