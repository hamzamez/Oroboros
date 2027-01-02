package gen

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE HANDED ON IN A LOOP IS ITS LENDER'S (lentwalls-2027-01-02): union.find stores nothing itself and lends its links to halve at each round. They were a frozen table there, which a function that answers it is counted an owner of: 462 lines for 16 statements.
func TestATableHandedOnInALoopIsCountedByNobody(t *testing.T) {
	src, err := os.ReadFile("../../examples/containers/network.oro")
	if err != nil {
		t.Fatal(err)
	}
	defer func(n int) { eval.CloseFrom = n }(eval.CloseFrom)
	eval.CloseFrom = 1
	counts := func() bool {
		fell := eval.Bodies.Fell.Get()
		text, err := genWin(t, string(src))
		if err != nil {
			t.Fatal(err)
		}
		if eval.Bodies.Fell.Get() != fell {
			t.Fatal("its bodies do not stand apart, and this asks of them")
		}
		_, find, ok := strings.Cut(text, "_next_union_find(ptr")
		if !ok || !strings.HasPrefix(find, " noalias") { // its definition, which comes before any call of it
			t.Fatal("no find compiled once in the text")
		}
		find, _, _ = strings.Cut(find, "\n}")
		return strings.Contains(find, "@oro.shares")
	}
	if counts() {
		t.Error("an owner is counted for a table that is lent")
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantLentUnseeded = true
	defer func() { ir.PlantLentUnseeded = false }()
	if !counts() {
		t.Error("no owner is counted with the fault on")
	}
}
