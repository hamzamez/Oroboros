package emit_test

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A LOOP OVER LESS AND LESS OF A TABLE ENDS (eval/part.go; arms-2026-12-23): a search that goes on with half of what it has, its end asked as a program writes it, of a
// length that is 0. One that may go on with all of it is not proven.
func TestALoopOverPartsEnds(t *testing.T) {
	planted.Beside(t)
	ends := func(guard, left string) bool {
		t.Helper()
		rep := reportGo(t, "export fn f(t ∈ Array(0..255), x ∈ 0..255) (Bool) {\n    loop s = t { "+guard+" -> false; else -> {\n        m = len(s) / 2\n"+
			"        if s[m] == x { true } else { if s[m] < x { again(s[m + 1:len(s)]) } else { again("+left+") } }\n    } }\n}")
		return rep.Loops > 0 && rep.Terminates == rep.Loops
	}
	if !ends("len(s) == 0", "s[0:m]") || !ends("0 == len(s)", "s[0:m]") || !ends("len(s) <= 0", "s[0:m]") {
		t.Error("a search by halves is not proven to end")
	}
	if ends("len(s) == 0", "s[0:len(s)]") || ends("len(s) == 0", "s") {
		t.Error("a search that may go on with all it has is said to end")
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantEmptyPartByEquality = true
	defer func() { eval.PlantEmptyPartByEquality = false }()
	if ends("len(s) == 0", "s[0:m]") {
		t.Error("with an empty part asked by its length's equality the search should not be proven to end, so the test sees the rule")
	}
}
