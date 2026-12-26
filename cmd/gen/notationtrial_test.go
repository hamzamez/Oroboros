package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TestANotationsReaderIsNotProven: what a notation applies is run while compiling and its claims are decided by the run's numbers, so its reader is not proven of any text first: `prolog`'s was tried for six seconds in every program with a rule, and failed.
func TestANotationsReaderIsNotProven(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	const src = `use next/prolog (prolog)
rules = prolog#{ of(n, x) }#
more = prolog#{ is(a) }#
export fn f() (Int) { prolog.called(rules, "of") + prolog.called(more, "is") }
`
	tried := func() int {
		n := ir.TrialsMade.Get()
		if _, err := onGo(t, src); err != nil {
			t.Fatal(err)
		}
		return ir.TrialsMade.Get() - n
	}
	n := tried()
	if !planted.Due(t) {
		return
	}
	eval.PlantNotationProven = true
	defer func() { eval.PlantNotationProven = false }()
	if all := tried(); all <= n {
		t.Errorf("%d definitions tried, and %d with a notation's reader proven too: the witness cannot fail", n, all)
	}
}
