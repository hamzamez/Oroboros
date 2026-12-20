package eval_test

import (
	"fmt"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
)

// A REGION LEFT LEAVES NO STATE: a region abandoned by a refusal a caller recovers from (an invariant's conjunct assumed as
// computation, `lo == n || ∀ i ∈ …`, whose ∀ arm is no computation) leaves the renaming as it was, so what is staged after it
// reads the loop's variable and not the abandoned arm's π of it. The claim's function had read a value it never made and the
// compile panicked. THE PLANTED FAULT restores the state on a normal return alone.
func TestARegionLeftLeavesNoState(t *testing.T) {
	try := func() (err error) {
		defer func() {
			if x := recover(); x != nil {
				err = fmt.Errorf("panic: %v", x)
			}
		}()
		_, err = compileWith("go", "testdata/logic/orall.oro", "", "m", false, nil)
		return err
	}
	if err := try(); err != nil {
		t.Errorf("orall.oro: %v; want it compiled", err)
	}
	eval.PlantRegionStateLeaks = true
	err := try()
	eval.PlantRegionStateLeaks = false
	if err == nil {
		t.Errorf("eval.PlantRegionStateLeaks: orall.oro compiled, so this test cannot see the state left")
	}
}
