package eval_test

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// A TARGET DEFINITION'S CLAIM IS DECIDED ONCE ON ITS TARGET (ADR 0035's rule, slowcompiles-2026-12-06): the entry's program, each
// realization's and each theory's instance stage on one target, and a claim of the target's own (`lang.map-cells`, the map's
// realization on windows) is the same theorem for all of them. The planted fault decides it at every program again: the same
// verdict, the cache answering nothing.
func TestATargetsClaimIsDecidedOnce(t *testing.T) {
	// the in-process path: an instance read from the store decided its claims in the process that built it (ir/instcache.go)
	was := ir.NoCache
	ir.NoCache = true
	defer func() { ir.NoCache = was }()
	answered := func() int {
		before := eval.TargetClaimsAnswered.Get()
		if _, err := compile("windows", "../examples/map/twosum.oro", "", "gen", false); err != nil {
			t.Fatal(err)
		}
		return eval.TargetClaimsAnswered.Get() - before
	}
	if n := answered(); n == 0 {
		t.Fatalf("twosum on windows: no target claim answered by its target, so each is decided at every program")
	}
	eval.PlantTargetClaimEach = true
	n := answered()
	eval.PlantTargetClaimEach = false
	if n != 0 {
		t.Errorf("PlantTargetClaimEach: %d answered, where every claim is decided again", n)
	}
}
