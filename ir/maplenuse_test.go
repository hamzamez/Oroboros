package ir

import (
	"strings"
	"testing"
)

// A MAP'S LENGTH IS A USE (W7): an insert of a new key changes it, so read after the insert consumed its version it is
// another number. The evaluator never writes such a read (P3 refuses it first), so the verifier's rule, an independent check
// of what the evaluator writes, is witnessed on IR text: a map's length after one insert, then read from the consumed version.
// Planted: PlantMapLengthNoUse exempts it, and the read verifies (owedsweep-2026-12-10).
func TestAMapsLengthAfterItsInsertIsAUse(t *testing.T) {
	tg, _ := compile(t, "examples/native/dot.oro", "go")
	const good = `(ir 1
  (target go)
  (stage P)
  (ops const len insert new-map yield)
  (func gen-f (params (%0 (int 0 9))) (results int)
    (region
      (val (%1 (int 4 4)) (const 4))
      (val (%2 (map int int)) (new-map %1))
      (val (%3 (int 1 1)) (const 1))
      (val (%4 (map int int)) (insert %2 %0 %3))
      (val (%5 (int 0 9223372036854775807)) (len %4))
      (yield %5))))`
	check := func(src string) error {
		p, err := Read(src)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		return Verify(tg, p)
	}
	if err := check(good); err != nil {
		t.Fatalf("the length of the inserted map does not verify: %v", err)
	}
	stale := strings.Replace(good, "(len %4)", "(len %2)", 1)
	if err := check(stale); err == nil || !strings.Contains(err.Error(), "W7") {
		t.Errorf("the length of the version the insert consumed: want W7, got %v", err)
	}
	PlantMapLengthNoUse = true
	err := check(stale)
	PlantMapLengthNoUse = false
	if err != nil {
		t.Errorf("PlantMapLengthNoUse: the stale read is still refused, so this test cannot see the rule: %v", err)
	}
}
