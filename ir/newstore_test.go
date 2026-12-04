package ir

import (
	"strings"
	"testing"
)

// A TABLE'S STORAGE IS IN THE TEXT (ADR 0038, 0092): the IR's text is the printers' whole input, so print ∘ read keeps a
// new buffer's storage as it keeps a build's and an array literal's. The printer had dropped it, which the evaluator's tables,
// new buffers, met first (step 5(e2), K(ℕ*)'s instances). PlantNewStoreUnprinted drops it.
func TestATablesStorageIsInTheText(t *testing.T) {
	const text = `(ir 1
  (target windows)
  (stage P)
  (ops const new call yield)
  (func f (params (%0 (int 0 100))) (results (buffer int))
    (region
      (val (%1 (int 8 8)) (const 8))
      (val (%2 ptr) (call alloc %0 %1))
      (val (%3 (buffer int)) (new store %2 %0))
      (yield %3))))
`
	round := func() string {
		p, err := Read(text)
		if err != nil {
			t.Fatal(err)
		}
		return Print(p)
	}
	if again := round(); !strings.Contains(again, "(new store %2 %0)") {
		t.Errorf("a new buffer's storage is not in its text:\n%s", again)
	}
	PlantNewStoreUnprinted = true
	again := round()
	PlantNewStoreUnprinted = false
	if strings.Contains(again, "store") {
		t.Error("PlantNewStoreUnprinted: the storage is printed still, so this test cannot see it")
	}
}
