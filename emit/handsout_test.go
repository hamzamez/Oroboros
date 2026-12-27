package emit_test

import (
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION OF THE PROGRAM IS NO CALL OF THE HOST'S: one that takes a mutex and answers any value got the value by a call of its own, and the mutex holds nothing for it.
func TestABodyIsNoCallOfTheHosts(t *testing.T) {
	const obj, value = "go/sync.Mutex", "go.Value"
	says := func() bool {
		tg := goNative(t)
		tg.SetPrim("p", emit.Prim{Name: "p", Args: []string{obj}, Result: value, Kind: "expr", Program: true, Form: "p(${0})"})
		return tg.HandsOut(obj)
	}
	if says() {
		t.Error("a mutex is said to hand values out")
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantProgramsHandsOut = true
	defer func() { emit.PlantProgramsHandsOut = false }()
	if !says() {
		t.Error("PlantProgramsHandsOut: it is said to hand none out")
	}
}
