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
		if want == "" && err != nil || want != "" && (err == nil || !strings.HasSuffix(strings.TrimSpace(err.Error()), want)) {
			t.Errorf("%s of %s: %v; want %q", sets, text, err, want)
		}
	}
	ask("Array((0..9, 0..6))", pairs, "")
	ask("Array((Int, Int))", pairs, "")
	ask("(Int, Array((0..3, 0..6)))", "(n, "+pairs+")", "")
	ask("Array(record { x ∈ 0..3, y ∈ -3..3 })", "array { record { x : i, y : i - n } : i ∈ 0..3 }", "")
	// a part outside its own set and inside the hull, and nothing said of what is not known
	ask("Array((0..9, 0..5))", pairs, "that its result is in Array(0..9 × 0..5)")
	if !planted.Due(t) {
		return
	}
	eval.PlantRowsUnflattened = true
	_, err := onGo(t, of("Array((0..9, 0..6))", pairs))
	eval.PlantRowsUnflattened = false
	if err == nil {
		t.Error("declared as pairs, which no yield is: accepted; the test sees nothing")
	}
	ir.PlantIntervalOfAName = true
	defer func() { ir.PlantIntervalOfAName = false }()
	if _, err := onGo(t, of("Array((0..9, 0..5))", pairs)); err == nil || !strings.Contains(err.Error(), "its elements are [0, 3]") {
		t.Errorf("the interval of n said of the elements: %v; the test sees nothing", err)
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
