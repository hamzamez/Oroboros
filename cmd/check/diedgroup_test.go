package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A GROUP THE SYSTEM GAVE NO MEMORY RUNS AGAIN, and one with a test that failed does not, whatever else it says.
func TestAGroupThatDiedForMemoryIsNoFailure(t *testing.T) {
	for _, c := range []struct {
		text string
		died bool
	}{
		{"=== RUN   TestA\nfatal error: runtime: cannot allocate memory\n\nruntime stack:\n", true},
		{"runtime: out of memory: cannot allocate 4194304-byte block\nfatal error: out of memory\n", true},
		{"--- FAIL: TestA (0.10s)\nfatal error: out of memory\n", false},
		{"panic: runtime error: index out of range [3] with length 3\n", false},
		{"", false},
	} {
		if got := diedForMemory(c.text); got != c.died {
			t.Errorf("%q: died for want of memory: %v, and it is %v", c.text, got, c.died)
		}
	}
}

// A GROUP THAT CAME TO THE END OF ITS TIME WITH NO TEST STUCK GOES ON with those that have not reported, and the test that happened to be running is not the failure; one stuck is.
func TestAGroupOutOfTimeGoesOn(t *testing.T) {
	const passed = "--- PASS: TestB (6.62s)\n=== CONT  TestA\n"
	const ended = "panic: test timed out after 40m0s\n\trunning tests:\n\t\tTestA (2s)\n\t\tTestC (%s)\n\ngoroutine 8583 [running]:\n"
	ran := func(said, c string) bool { return outOfTime(said + strings.Replace(ended, "%s", c, 1)) }
	if !ran(passed, "5m22s") {
		t.Error("a group with work done and no test stuck is a failure")
	}
	if ran(passed, "31m4s") {
		t.Error("a test that ran for half an hour is not stuck, and runs for another forty minutes")
	}
	if ran("=== RUN   TestA\n", "5m22s") {
		t.Error("a group that has done nothing goes on for ever")
	}
	if outOfTime(passed + "panic: runtime error: index out of range [3] with length 3\n") {
		t.Error("a crash is taken for the end of a group's time")
	}
	if !planted.Due(t) {
		return
	}
	PlantOutOfTimeIsFailed = true
	defer func() { PlantOutOfTimeIsFailed = false }()
	if ran(passed, "5m22s") {
		t.Error("the fault does nothing")
	}
}
