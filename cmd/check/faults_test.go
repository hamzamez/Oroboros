package main

import (
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/Oroboros/planted"
)

// A MERGE PLANTS WHAT IT AFFECTS (faults.go): a changed test file's faults, and each test file's that names a fault a changed code file declares, in each way
// one is declared; not another file's, and not a fault of a file that did not change. Planted: the changed test files alone.
func TestAMergePlantsWhatItAffects(t *testing.T) {
	files := map[string]string{
		"ir/a.go":         "package ir\n\nvar PlantOne bool\n\nvar PlantTwo, PlantThree bool\n\nvar (\n\tPlantFour bool\n)\n",
		"ir/b.go":         "package ir\n\nvar PlantOther bool // beside PlantOne\n",
		"ir/one_test.go":  "ir.PlantOne = true",
		"ir/two_test.go":  "x(&ir.PlantThree)",
		"ir/four_test.go": `{"ir", "ir.PlantFour", "T"}`,
		"ir/none_test.go": "ir.PlantOther = true; ir.PlantOneMore = true",
		"ir/ed_test.go":   "nothing",
	}
	tests := []string{"ir/one_test.go", "ir/two_test.go", "ir/four_test.go", "ir/none_test.go", "ir/ed_test.go"}
	ask := func(changed ...string) string {
		return strings.Join(affected(changed, tests, func(p string) string { return files[p] }), " ")
	}
	const want = "ir/ed_test.go ir/four_test.go ir/one_test.go ir/two_test.go"
	if got := ask("ir/a.go", "ir/ed_test.go", "docs/x.md", "ir/gone.go"); got != want {
		t.Errorf("want %s\ngot  %s", want, got)
	}
	if got := ask("docs/x.md"); got != "" {
		t.Errorf("a document affects no fault, got %s", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantAffectedByFileAlone = true
	defer func() { PlantAffectedByFileAlone = false }()
	if got := ask("ir/a.go", "ir/ed_test.go"); got == want {
		t.Error("with the changed test files alone the choice is the same: the witness cannot fail")
	}
}

// AND THE NIGHT'S RUN IS NOT FORGOTTEN: the line says how long ago every fault was planted, and says it is overdue.
func TestTheNightsFaultsAreSaid(t *testing.T) {
	now := time.Now()
	at := func(h int) string { return now.Add(-time.Duration(h) * time.Hour).Format(time.RFC3339) }
	if s := faultsSaid(at(10), now); strings.Contains(s, "OVERDUE") || !strings.Contains(s, "10h") {
		t.Errorf("ten hours ago: %s", s)
	}
	for _, last := range []string{at(40), ""} {
		if s := faultsSaid(last, now); !strings.Contains(s, "-night") {
			t.Errorf("%q: want it asked for, got %s", last, s)
		}
	}
	// the night's run is recorded, one that accepts too, and only where every step ran and passed
	for _, c := range []struct {
		c     checker
		whole bool
	}{
		{checker{results: map[string]result{"vet": {status: pass}, "ir": {status: pass}}}, true},
		{checker{results: map[string]result{"vet": {status: pass}, "ir": {status: review}}}, false},
		{checker{results: map[string]result{"vet": {status: pass, reused: true}}}, false},
		{checker{incremental: true, results: map[string]result{"vet": {status: pass}}}, false},
	} {
		if got := c.c.wholeRun(); got != c.whole {
			t.Errorf("%+v: a whole run %v, want %v", c.c.results, got, c.whole)
		}
	}
	was := runRecord{Faults: at(40)}
	if v := (&checker{}).ran(was, now); v.Faults != was.Faults || v.Scratch == "" {
		t.Errorf("a run by day planted what its branch affects, and said it planted every fault: %+v", v)
	}
	if v := (&checker{night: true}).ran(was, now); strings.Contains(faultsSaid(v.Faults, now), "-night") {
		t.Errorf("the night's run is not recorded: %+v", v)
	}
}
