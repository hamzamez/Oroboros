package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE HELD IN TWO WAYS SAYS WHO ASKS FOR EACH: an entry point's buffer of 0..9 is the caller's, a byte an element on Go, and sort.Ints takes Go's []int. Refused, as one table has one representation, and
// said by a theorem's name and a value's number, `%2 is fixed as buffer int …`. PlantConflictUnsaid.
func TestATableHeldInTwoWaysSaysWhoAsks(t *testing.T) {
	planted.Beside(t)
	const src = "use go/sort\n\nexport fn f(b ∈ Array(0..9) inout) () { sort.Ints(b) }\n"
	const want = "the parameter b is a table of 0..9, and what `go/sort`.Ints takes is one of -2^63..2^63-1"
	said := func() string {
		_, err := codeOf(t, "go", src)
		if err == nil {
			t.Fatal("accepted")
		}
		return err.Error()
	}
	if got := said(); !strings.Contains(got, want) || strings.Contains(got, "%") || strings.Contains(got, "Theorem") {
		t.Errorf("said %s\nwant %s", got, want)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantParameterNamedInside = true
	got := said()
	eval.PlantParameterNamedInside = false
	if !strings.Contains(got, "the parameter x") {
		t.Errorf("with the parameter named by what is inside it says %s: the test cannot see the fault", got)
	}
	ir.PlantConflictUnsaid = true
	defer func() { ir.PlantConflictUnsaid = false }()
	if got := said(); strings.Contains(got, want) {
		t.Errorf("with the conflict unsaid it says %s: the test cannot see the fault", got)
	}
}
