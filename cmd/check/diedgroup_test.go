package main

import "testing"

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
