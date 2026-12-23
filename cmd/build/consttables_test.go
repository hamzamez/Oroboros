package build

import (
	"os"
	"path/filepath"
	"testing"
)

// A TABLE OF CONSTANTS IS NEVER RELEASED (consttables-research §3 item 2): a definition answering one of two literal tables, read by
// another, on windows. Static data is never a birth, so nothing frees it; a release of one would free the
// executable's read-only data and stop the program. Release is decided on the program inlined, before the evaluator's blocks are
// functions, so no function's result is a global its caller would release.
func TestTablesOfConstantsAreNeverReleased(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile(filepath.Join("testdata", "tables-returned.oro"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := runOn(t, string(src), "windows"); err != nil || out != "14 20 14 20" {
		t.Errorf("%q, %v; want 14 20 14 20", out, err)
	}
}
