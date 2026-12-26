package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

func TestAFailureSaysWhyAtOnce(t *testing.T) {
	const text = "=== RUN   TestA\n=== PAUSE TestA\n=== RUN   TestB\n    b_test.go:3: another's\n=== CONT  TestA\nnote: main: 3 of 3\n    a_test.go:9: want 4\n        and 5\n=== RUN   TestA/deep\n    a_test.go:12: within\n--- FAIL: TestA (0.10s)\n    a_test.go:14: after\n--- FAIL: TestB (0.1s)\n    b_test.go:4: its own\n"
	got := whyFailed(text, "TestA")
	for _, want := range []string{"want 4", "and 5", "within", "after"} {
		if !strings.Contains(got, want) {
			t.Errorf("what TestA said has no %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "another's") || strings.Contains(got, "its own") || strings.Contains(got, "note:") {
		t.Errorf("another's words are taken for TestA's:\n%s", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantFailureByName = true
	defer func() { PlantFailureByName = false }()
	if got := whyFailed(text, "TestA"); got != "" {
		t.Error("said by its name alone it still says why: the witness cannot fail")
	}
}
