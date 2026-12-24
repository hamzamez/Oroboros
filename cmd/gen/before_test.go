package gen

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// A CLAIMED CALL READS ONLY WHAT ITS ENSURE NAMES (eval/claim.go's before): the value a lent place held before the call is a
// term of an `ensure` alone (x beside x'), so it is read only where the header states one. Read for a set alone, a callback's
// slot was loaded and the load left unread: the browser's counter, whose up(n ∈ 0..1000 inout) owes its cell's set since the
// cell rule (TestWhatACellIsLeftHoldingIsClaimed), printed `(genMain_slot1_0);` before each click's read.
func TestAClaimedCallReadsOnlyWhatItsEnsureNames(t *testing.T) {
	b, err := os.ReadFile("../../examples/page/counter.oro")
	if err != nil {
		t.Fatal(err)
	}
	const unread = "\t(genMain_slot1_0);"
	code, err := surfaceGen(t, "browser", map[string]string{"p.oro": string(b)})
	if err != nil || strings.Contains(code, unread) {
		t.Errorf("the counter: want no unread load of its slot, got %v\n%s", err, code)
	}
	// a load nothing reads is taken out as well since a statement's places are known (ir/effect.go), and two with no write between are one (ir/reread.go), so the fault is seen with both off too
	eval.PlantBeforeAlways, ir.PlantLoadIsSeen, ir.PlantReadAtEach = true, true, true
	code, err = surfaceGen(t, "browser", map[string]string{"p.oro": string(b)})
	eval.PlantBeforeAlways, ir.PlantLoadIsSeen, ir.PlantReadAtEach = false, false, false
	if err != nil || !strings.Contains(code, unread) {
		t.Errorf("PlantBeforeAlways: no unread load, so this test cannot see the rule: %v", err)
	}
}
