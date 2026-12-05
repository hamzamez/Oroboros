package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A TABLE OF CONSTANTS IS NEVER RELEASED (consttables-research §3 item 2): a definition answering one of two literal tables, read by
// another, on windows by both compilers. Static data is never a birth, so nothing frees it; a release of one would free the
// executable's read-only data and stop the program. Release is decided on the program inlined, before the evaluator's blocks are
// functions, so no function's result is a global its caller would release.
func TestTablesOfConstantsAreNeverReleased(t *testing.T) {
	was := useEval
	defer func() { useEval = was }()
	src, err := os.ReadFile(filepath.Join("testdata", "tables-returned.oro"))
	if err != nil {
		t.Fatal(err)
	}
	for _, ev := range []bool{false, true} {
		useEval = ev
		out, err := runOn(t, string(src), "windows")
		useEval = was // the switch as this test found it (5(d)(ii): a reset to false ran the rest on the old path)
		if err != nil || out != "14 20 14 20" {
			t.Errorf("evaluator %v: %q, %v; want 14 20 14 20", ev, out, err)
		}
	}
}
