package ir

import (
	"testing"

	"github.com/hamzamez/Oroboros/emit"
)

// A SLOT READ BACK HOLDS ALL ITS USES (ir/progfunc.go, slotLeaf): the text names it and says no set of it, and the reader took its first use's, so a count that begins at 0 was a slot of 0 alone. No printer reads it, so every program was printed the same; the reader of ranges found it (evidence-2026-12-14).
func TestASlotReadBackHoldsAllItsUses(t *testing.T) {
	held := func() string {
		tg, err := emit.LoadTarget("../targets/windows")
		if err != nil {
			t.Fatal(err)
		}
		p, err := Read(`(ir 1 (target windows) (stage P) (ops const call yield)
  (func f (params (%0 (int 1 1000))) (results int)
    (region
      (val (%1 (int 0 0)) (const 0))
      (val (%2 (int 0 0)) (call f~slot1~0~set %1))
      (val (%3 (int 1 1000)) (call f~slot1~0~set %0))
      (yield %0))))`)
		if err != nil {
			t.Fatal(err)
		}
		RegisterProgram(tg, p)
		return tg.Prims.At("f~slot1~0~get").Result
	}
	if got := held(); got != "int 0 1000" {
		t.Errorf("a slot given 0 and then 1..1000 holds %q", got)
	}
	PlantSlotIsItsFirstUse = true
	got := held()
	PlantSlotIsItsFirstUse = false
	if got != "int 0 0" {
		t.Errorf("read off its first use it holds %q", got)
	}
}
