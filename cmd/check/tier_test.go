package main

import (
	"testing"

	"github.com/hamzamez/Oroboros/planted"
)

// A PLAIN RUN IS THE LIGHT TIER (groups.go's lightTier, verdict.go's reusesPackage; hamza, 2026-12-18): a heavy test, its recorded
// weight heavyAt or more, is left to the run from scratch unless its own file is edited; a light test and one with no weight run;
// a package that loses one runs by its list, and one that loses all runs not at all. A package's verdict from the light tier is
// reused by another light tier and by no run of every test. The planted fault: the light tier's verdict reused whole.
func TestAPlainRunIsTheLightTier(t *testing.T) {
	listed := map[string][]string{
		"github.com/hamzamez/Oroboros/ir":      {"TestHeavy", "TestLight", "TestNew", "TestHeavyEdited"},
		"github.com/hamzamez/Oroboros/cmd/gen": {"TestOnlyHeavy"},
	}
	times := map[testKey]float64{
		{"github.com/hamzamez/Oroboros/ir", "TestHeavy"}: 40, {"github.com/hamzamez/Oroboros/ir", "TestLight"}: 0.3, {"github.com/hamzamez/Oroboros/ir", "TestHeavyEdited"}: 9,
		{"github.com/hamzamez/Oroboros/cmd/gen", "TestOnlyHeavy"}: 3,
	}
	files := func(p string) map[string]string {
		return map[string]string{"TestHeavy": "ir/a_test.go", "TestLight": "ir/a_test.go", "TestNew": "ir/a_test.go",
			"TestHeavyEdited": "ir/b_test.go", "TestOnlyHeavy": "cmd/gen/c_test.go"}
	}
	byList, n, secs := lightTier(listed, times, "ir/b_test.go", files)
	want := []string{"TestLight", "TestNew", "TestHeavyEdited"}
	if got := listed["github.com/hamzamez/Oroboros/ir"]; len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("ir keeps %v; want %v", got, want)
	}
	if _, ok := listed["github.com/hamzamez/Oroboros/cmd/gen"]; ok || n != 2 || secs != 43 || !byList["github.com/hamzamez/Oroboros/ir"] {
		t.Errorf("cmd/gen kept %v, %d tests of %.0f s left, ir by its list %v; want cmd/gen gone, 2 of 43 s, ir by its list",
			listed["github.com/hamzamez/Oroboros/cmd/gen"], n, secs, byList["github.com/hamzamez/Oroboros/ir"])
	}
	c := &checker{}
	K := c.keys.pkg("github.com/hamzamez/Oroboros/ir")
	c.lightTier = true
	if !c.reusesPackage(K+lightMark, "github.com/hamzamez/Oroboros/ir") || !c.reusesPackage(K, "github.com/hamzamez/Oroboros/ir") {
		t.Error("a light tier reuses its own verdict and a whole run's")
	}
	c.lightTier = false
	if c.reusesPackage(K+lightMark, "github.com/hamzamez/Oroboros/ir") || !c.reusesPackage(K, "github.com/hamzamez/Oroboros/ir") {
		t.Error("a run of every test reuses a whole run's verdict and no light tier's")
	}
	if !planted.Due(t) {
		return
	}
	PlantLightReusedWhole = true
	defer func() { PlantLightReusedWhole = false }()
	if !c.reusesPackage(K+lightMark, "github.com/hamzamez/Oroboros/ir") {
		t.Error("with the light verdict reused whole, a run of every test should reuse it, so the witness can fail")
	}
}
