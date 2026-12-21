package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A STORE'S VALUE IS ITS BUFFER'S ELEMENT (verify.go, W5 by sort): `b[0] := 5` into a table of truth values was printed as
// Go's `v[0] = 5` into a []bool, which Go refuses; the verifier checked a store's index and not its value. A store of a truth
// value into the same buffer verifies. PLANTED: PlantSetValueUnchecked, and the integer passes.
func TestAStoresValueIsItsBuffersElement(t *testing.T) {
	text := func(value string) string {
		return `(ir 1
  (target go)
  (stage P)
  (ops const new set freeze index yield)
  (func t-f (params) (results bool)
    (region
      (val (%0 int) (const 3))
      (val (%1 (buffer bool)) (new %0))
      (val (%2 int) (const 0))
      ` + value + `
      (val (%4 (buffer bool)) (set %1 %2 %3))
      (val (%5 (array bool)) (freeze %4))
      (val (%6 bool) (index %5 %2))
      (yield %6))))
`
	}
	tg, err := emit.LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	verify := func(value string) error {
		p, err := Read(text(value))
		if err != nil {
			t.Fatal(err)
		}
		return Verify(tg, p)
	}
	const integer, truth = "(val (%3 int) (const 5))", "(val (%3 bool) (const true))"
	if err := verify(truth); err != nil {
		t.Fatalf("a truth value stored into a table of them: %v", err)
	}
	if err := verify(integer); err == nil || !strings.Contains(err.Error(), "W5") || !strings.Contains(err.Error(), "(set …)'s value") {
		t.Errorf("an integer stored into a table of truth values: want W5 at the store's value, got %v", err)
	}
	PlantSetValueUnchecked = true
	defer func() { PlantSetValueUnchecked = false }()
	if err := verify(integer); err != nil && strings.Contains(err.Error(), "(set …)'s value") {
		t.Errorf("with the value unchecked the store should pass its own rule, so the test can see it: %v", err)
	}
}
