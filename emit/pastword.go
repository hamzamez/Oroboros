package emit

import (
	"fmt"
	"sort"

	"github.com/hamzamez/oroboros/core"
)

// A HOST'S INTEGER IS HELD IN A WORD, OR SAYS WHAT ELSE (ADR 0190: a value reaches
// a host by a representation stated once). A declaration's integer set names the
// values a call takes; inside S, or U where the target has one, it names its
// representation too, the target's own word. A set past both is the rung above, the
// host's integer of any size, which the template did not ask for: js.fint over
// −2⁵³..2⁵³, a point past JavaScript's word at each end, was handed a BigInt and
// divided by it, 1 ÷ 1 == 1 false (pastword-2026-11-29). So it is refused: a
// declaration that takes the host's big integer says `big`, as its arithmetic does.
//
// So with a set that has one end, `Nat`: a count of Go's declared in it was taken for a big integer, and Go's compiler was who refused. A plain `Int` is an operator's of the target, whose values are computed at each call.

// PlantPastWordAccepted takes such a declaration, as before
// (TestADoubleOfAnIntegerOnJavaScript).
var PlantPastWordAccepted bool

// PlantOpenEndAccepted takes a set with one end, as before.
var PlantOpenEndAccepted bool

func (tg *Target) checkPastWord() error {
	if PlantPastWordAccepted {
		return nil
	}
	var names []string
	for n := range tg.Prims.All() {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		check := func(what, ty string) error {
			lo, hi, ok := core.RangeEnds(ty)
			if !ok || lo == nil && hi == nil || (lo == nil || hi == nil) && p.Form == "" || tg.ValueType(ty) != core.BigType { // a body in the language decides its own claim
				return nil
			}
			if lo == nil || hi == nil {
				if PlantOpenEndAccepted {
					return nil
				}
				return fmt.Errorf("%s's %s is declared in %s, which has no end on one side, and a host's integer is held in a word of target %s: "+
					"declare the set of the host's own type (Go's int is -2^63..2^63-1, of a count 0..2^63-1), or `big`, the host's integer of any size (ADR 0190)",
					core.ShowName(spelled(n)), what, core.ShowSet(ty), tg.Name)
			}
			return fmt.Errorf("%s's %s is declared in %s, past every word of target %s, and a host's integer is held in a word: "+
				"declare a set inside it, or `big`, the host's integer of any size, where that is what the host takes (ADR 0190)",
				core.ShowName(spelled(n)), what, core.ShowSet(ty), tg.Name)
		}
		for i, a := range p.Args {
			if err := check(fmt.Sprintf("argument %d", i+1), a); err != nil {
				return err
			}
		}
		for _, r := range append([]string{p.Result}, p.Results...) {
			if err := check("result", r); err != nil {
				return err
			}
		}
	}
	return nil
}
