package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// AN ENTRY POINT ANSWERS A TABLE OF PAIRS, as it takes one: its numbers beside each other, in the set that holds them all, each number owed its own part's set. "The body yields Array(Int)" refused it.
func TestAnEntryAnswersATableOfPairs(t *testing.T) {
	planted.Beside(t)
	of := func(sets, text string) string {
		return "export fn f(n ∈ 0..3) (" + sets + ") { " + text + " }\n"
	}
	const pairs = "array { (i, i + n) : i ∈ 0..3 }"
	ask := func(sets, text, want string) {
		t.Helper()
		_, err := onGo(t, of(sets, text))
		if want == "" && err != nil || want != "" && (err == nil || !strings.HasSuffix(strings.SplitN(strings.TrimSpace(err.Error()), "\n", 2)[0], want)) {
			t.Errorf("%s of %s: %v; want %q", sets, text, err, want)
		}
	}
	ask("Array((0..9, 0..6))", pairs, "")
	ask("Array((Int, Int))", pairs, "")
	ask("(Int, Array((0..3, 0..6)))", "(n, "+pairs+")", "")
	ask("Array(record { x ∈ 0..3, y ∈ -3..3 })", "array { record { x : i, y : i - n } : i ∈ 0..3 }", "")
	// a part outside its own set and inside the hull, and nothing said of what is not known
	ask("Array((0..9, 0..5))", pairs, "that its result is in Array(0..9 × 0..5)")
	// and a map's values that are pairs, one in another too
	const kept = "var m := map(3); m[n] := (n, n); m"
	ask("Map(Int, (0..9, 0..9))", kept, "")
	ask("Map(Int, ((0..9, Int), record { a ∈ 0..3, b ∈ 0..3 }))", "var m := map(3); m[n] := ((n, 1), record { a : n, b : n }); m", "")
	ask("Map(Int, (0..9, 0..2))", kept, "that its result is in Map(Int, 0..9 × 0..2)")
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		plant     *bool
		set, body string
	}{
		{&eval.PlantRowsUnflattened, "Array((0..9, 0..6))", pairs},
		{&eval.PlantRowsUnflattened, "Map(Int, record { a ∈ 0..9, b ∈ 0..9 })", "var m := map(3); m[n] := record { a : n, b : n }; m"},
		{&ir.PlantFactorsWhole, "Map(Int, (0..9, 0..9))", kept},
	} {
		*c.plant = true
		_, err := onGo(t, of(c.set, c.body))
		*c.plant = false
		if err == nil {
			t.Errorf("%s with the fault: accepted; the test sees nothing", c.set)
		}
	}
	ir.PlantIntervalOfAName = true
	_, err := onGo(t, of("Array((0..9, 0..5))", pairs))
	ir.PlantIntervalOfAName = false
	if err == nil || strings.HasSuffix(strings.TrimSpace(err.Error()), "Array(0..9 × 0..5)") {
		t.Errorf("with the interval of a name its rule reads said to be its elements': %v; the test sees nothing", err)
	}
}

// A HANDLE BY ANOTHER OF THE TARGET'S NAMES, `pub set RAS_SERVER_HANDLE = winnt.HANDLE`, is that handle where an entry point is given it, as where a definition is: compared, it was "W5: … flows into (eq …), which is int".
func TestAnEntryTakesAHandleByAnotherName(t *testing.T) {
	planted.Beside(t)
	src := map[string]string{"p.oro": "use windows/mprapi\nexport fn f(h ∈ mprapi.RAS_SERVER_HANDLE, k ∈ mprapi.RAS_SERVER_HANDLE) (Int) { if h == k { 1 } else { 0 } }\n"}
	if _, err := surfaceGen(t, "windows", src); err != nil {
		t.Error(err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantOtherNameDeclared = true
	defer func() { eval.PlantOtherNameDeclared = false }()
	if _, err := surfaceGen(t, "windows", src); err == nil || !strings.Contains(err.Error(), "W5") {
		t.Errorf("declared by the name written: %v; the test sees nothing", err)
	}
}
