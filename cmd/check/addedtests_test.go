package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// TestTheCheckSaysWhatItsNewTestsCost: a run says how many of its tests have no recorded weight, what they cost, and which of them are long; a test whose weight is recorded is none of them, however long.
func TestTheCheckSaysWhatItsNewTestsCost(t *testing.T) {
	seen := map[testKey]float64{{"m/cmd/build", "TestOld"}: 90, {"m/cmd/build", "TestNew"}: 50, {"m/ir", "TestShort"}: 10}
	was := map[testKey]float64{{"m/cmd/build", "TestOld"}: 80}
	ask := func() string { return addedTests(seen, was) }
	got := ask()
	for _, want := range []string{"2 of them new", "1 minutes", "1 of 20s or more", "build.TestNew 50 s"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q does not say %q", got, want)
		}
	}
	if strings.Contains(got, "TestOld") || strings.Contains(got, "TestShort") {
		t.Errorf("%q names a test that is not both new and long", got)
	}
	if s := addedTests(was, was); s != "" {
		t.Errorf("a run with no new test says %q", s)
	}
	if !planted.Due(t) {
		return
	}
	PlantLongTestUnnamed = true
	defer func() { PlantLongTestUnnamed = false }()
	if strings.Contains(ask(), "TestNew") {
		t.Error("with no long test named it still names one")
	}
}
