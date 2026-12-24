package emit

import (
	"fmt"

	"github.com/hamzamez/oroboros/core"
)

// A STATEMENT'S VALUE IS WHAT IT WAS GIVEN: `host stmt` runs a command, which answers nothing, so where its header has a result it is the argument the command changed. A header
// that promises another is refused: `fn delete(s ∈ Set, v ∈ Any) (Bool) { host stmt "${s}.delete(${v})" }` answered the set where a Bool was printed. `(Any)` says that nothing is
// said of it. PlantStatementAnswersAnything.
func (tg *Target) checkStatements() error {
	if PlantStatementAnswersAnything {
		return nil
	}
	first, said := "", ""
	for n, p := range tg.Prims.All() {
		if !tg.wrongStatement(p) {
			continue
		}
		if first == "" || n < first {
			first, said = n, p.Result
		}
	}
	if first == "" {
		return nil
	}
	return fmt.Errorf("%s is a `host stmt` and answers %s: a statement has no value of its own, and what is read after it is its first argument, which is no such thing. Where the host's call has a value it is `host expr`, "+
		"and where it has none the result is `()`", core.ShowName(first), core.ShowSet(said))
}

func (tg *Target) wrongStatement(p Prim) bool {
	if p.Kind != "stmt" || p.Throws || len(p.Results) > 1 || p.Result == "" || p.Result == core.UnitType || p.Result == "any" || p.Result == core.EmptyType {
		return false
	}
	return p.Value >= len(p.Args) || p.Args[p.Value] != "" && p.Args[p.Value] != "any" && !tg.Agrees(p.Args[p.Value], p.Result)
}

// PlantStatementAnswersAnything believes a statement's result whatever it says, as before (TestAStatementAnswersWhatItWasGiven).
var PlantStatementAnswersAnything bool
