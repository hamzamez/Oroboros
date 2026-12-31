package eval

import (
	"errors"
	"slices"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A DRAFT TAKES EVERY PROGRAM THAT IS TAKEN WITHOUT IT (drafted). Its first way ends at a claim where the program has another way to be compiled, its second refuses the program, and only then is the program compiled as it is by every way: taken
// there it is a draft with every claim proven, and refused there it is refused in the second's words. A program with no other way is not compiled a third time.
func TestADraftTakesWhatIsTakenWithoutIt(t *testing.T) {
	planted.Beside(t)
	run := func(cut, whole bool) (ways []core.DraftWay, said []string, err error) {
		d := &core.Draft{}
		err = drafted(d, false, func(s string) { said = append(said, s) }, func(checked bool, note func(string), open map[string]bool) error {
			ways = append(ways, d.Way)
			switch d.Way {
			case core.DraftAsIs:
				d.Cut = cut
				return errors.New("the first way's")
			case core.DraftRun:
				note("what was thrown away")
				return errors.New("the second way's")
			}
			if checked {
				t.Error("as the program is, no claim is run")
			}
			if whole {
				return nil
			}
			return errors.New("the last way's")
		})
		return ways, said, err
	}
	taken := func() bool {
		ways, said, err := run(true, true)
		return err == nil && slices.Equal(ways, []core.DraftWay{core.DraftAsIs, core.DraftRun, core.DraftWhole}) && slices.Equal(said, []string{"a draft: every claim is proven"})
	}
	if !taken() {
		t.Error("a program taken without -draft is refused as a draft")
	}
	if ways, _, err := run(true, false); err == nil || err.Error() != "the second way's" || len(ways) != 3 {
		t.Errorf("refused by every way: %v after %v", err, ways)
	}
	if ways, _, err := run(false, true); err == nil || len(ways) != 2 {
		t.Errorf("with no other way: %v after %v", err, ways)
	}
	if !planted.Due(t) {
		return
	}
	PlantDraftRefusedEarly = true
	if taken() {
		t.Error("PlantDraftRefusedEarly: it is taken still, and this test cannot see it")
	}
	PlantDraftRefusedEarly = false
}
