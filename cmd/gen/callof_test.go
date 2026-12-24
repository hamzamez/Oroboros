package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION IS TOLD OF ITS CALL (ADR 0200's `where`, over the call's other parameters): `swap ∈ fn(i, j) () where i < n && j < n`, n the number of places Shuffle is given, so a table of n is read at i with no test of the
// program's; and the table it is lent is as long in the function as outside it. Where n is more than the table's length it is refused.
func TestAFunctionIsToldOfItsCall(t *testing.T) {
	gen := func(n string) (string, error) {
		return surfaceGen(t, "go", map[string]string{"p.oro": "use go/math/rand\nexport fn f(names ∈ Array(0..9)) (Int) {\n    n = len(names)\n    var t := array { names[i] : i ∈ 0..n - 1 }\n" +
			"    rand.Shuffle(" + n + ", fn(i, j) { x = t[i]; t[i] := t[j]; t[j] := x })\n    len(t)\n}\n"})
	}
	if _, err := gen("n"); err != nil {
		t.Errorf("a shuffle of all: %v", err)
	}
	if _, err := gen("6"); err == nil || !strings.Contains(err.Error(), "i < len(t) does not follow") {
		t.Errorf("a shuffle of more than there may be: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	for name, plant := range map[string]*bool{"the call's arguments unnamed": &eval.PlantCallUnnamed, "the lent table's length unknown": &ir.PlantLentLengthUnknown} {
		*plant = true
		_, err := gen("n")
		*plant = false
		if err == nil {
			t.Errorf("planted, %s: want it refused", name)
		}
	}
}
