package main

import (
	"strings"
	"testing"
)

// A test that quotes a sentence the branch took away is named before anything is compiled, and one that quotes a sentence that stands, moved or not, is not.
func TestAQuoteOfASentenceTakenAwayIsNamed(t *testing.T) {
	t.Parallel()
	file := func(lines ...string) []byte { return []byte("package p\n" + strings.Join(lines, "\n") + "\n") }
	old := map[string][]byte{"c.go": file("var c = `f ∈ fn(x ∈ String) (Result(String, String)) pure`"), "a.go": file("var a = \"%s is a buffer, and a callback's state is given a set\"", "var b = `the map's keys are 100%% its own`")}
	now := map[string][]byte{"a.go": file("var a = \"%s is a table that a kept function reads\""), "b.go": file("var b = `the map's keys are 100%% its own`")}
	tests := map[string][]byte{"a_test.go": file(
		"var x = \"holds a table|callback's state is given a set\"", // one of two alternatives
		"var y = \"map's keys are 100% its own\"",                   // it stands, in another file
		"var z = \"callback's state is given\" // gone",
		"var w = \"given a set\"",                       // too short to be told from others
		"var u = \"(String, String)\"",                  // a set written out, and no sentence
		"var v = \"a sentence that was never written\"", // the test's own
	)}
	got := staleQuotes(old, now, tests)
	if len(got) != 1 || !strings.HasPrefix(got[0], "a_test.go:2: ") {
		t.Errorf("want line 2 alone: %q", got)
	}
	if got := staleQuotes(now, now, tests); len(got) != 0 {
		t.Errorf("nothing taken away, and named: %q", got)
	}
}
