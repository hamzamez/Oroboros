package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/emit"
)

// A HOST'S ≠ IS A FACT (ADR 0224): on a target that states it, realize != = llvm.ne, a guard by the host's own ≠ gives
// its arm what one by !(a == b) does, and the division below is proven. Unstated, the verifier refused the correct program in
// its own words, "its arm's guard does not imply" (PlantNotEqualUnstated).
func TestAHostsNotEqualIsAFact(t *testing.T) {
	src := "use llvm\n\nexport fn f(a ∈ 0..100, d ∈ 0..9) (Int) { if llvm.ne(d, 0) { a / d } else { 0 } }\n"
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src}); err != nil {
		t.Errorf("a division guarded by llvm.ne should be proven: %v", err)
	}
	emit.PlantNotEqualUnstated = true
	_, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
	emit.PlantNotEqualUnstated = false
	if err == nil || !strings.Contains(err.Error(), "does not imply") {
		t.Errorf("with ≠ unstated the guard says nothing: want it refused, got %v", err)
	}
}
