package main

import (
	"strings"
	"testing"
)

// A TEST PAST ITS BUDGET IS A REVIEW (groups.go, slowTests; hamza, 2026-12-15): past five minutes and three times its recorded weight, or with none recorded; a test that was always long, or is short, is not.
func TestATestPastItsBudgetIsAReview(t *testing.T) {
	recorded := map[testKey]float64{
		{"github.com/hamzamez/oroboros/cmd/gen", "TestLong"}:  600,
		{"github.com/hamzamez/oroboros/cmd/gen", "TestShort"}: 10,
	}
	observed := map[testKey]float64{
		{"github.com/hamzamez/oroboros/cmd/gen", "TestLong"}:     1200, // twice its weight: kept
		{"github.com/hamzamez/oroboros/cmd/gen", "TestShort"}:    290,  // 29 times its weight, under the floor: kept
		{"github.com/hamzamez/oroboros/cmd/gen", "TestSlower"}:   1481, // none recorded, past the floor: a review
		{"github.com/hamzamez/oroboros/ir", "TestNewAndQuick"}:   4,
		{"github.com/hamzamez/oroboros/cmd/build", "TestGrown"}:  400,
		{"github.com/hamzamez/oroboros/cmd/build", "TestGrown2"}: 2000,
	}
	recorded[testKey{"github.com/hamzamez/oroboros/cmd/build", "TestGrown"}] = 100   // four times: a review
	recorded[testKey{"github.com/hamzamez/oroboros/cmd/build", "TestGrown2"}] = 1000 // twice: kept
	got := slowTests(observed, recorded)
	if len(got) != 2 || !strings.HasPrefix(got[0], "gen.TestSlower 1481 s, none recorded") || !strings.HasPrefix(got[1], "build.TestGrown 400 s, 100 s recorded") {
		t.Errorf("slow tests: %q", got)
	}
	PlantTestTimesUnjudged = true
	defer func() { PlantTestTimesUnjudged = false }()
	if len(slowTests(observed, recorded)) == 2 {
		t.Error("with no test's time judged the two slow tests are still found, so the test cannot fail")
	}
}
