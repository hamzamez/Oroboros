package main

import (
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// THE CHECK'S OWN LEFTOVERS in the temporary folder it uses, oroboros-tmp: a runner that
// was killed, or stopped at a fault before its cleanup, leaves its directory, and 4.8 GB
// had collected in two days (2026-11-30). A run removes those of earlier runs, the names
// its own programs make and no other, once nothing can still be using them.
var leftoverName = regexp.MustCompile(`^(book|differential|go-build|oro-build-|oro-portable-|oro-tooling-|oroimpl|win32sizes|win32enums|Test[A-Z][A-Za-z0-9_]*?)[0-9]+$`)

// leftoverAge is past any run's end, so a run beside this one keeps its own.
const leftoverAge = 6 * time.Hour

// sweepLeftovers removes from dir the directories the check's programs made that nothing
// has written for leftoverAge, and is how many.
func sweepLeftovers(dir string, now time.Time) int {
	es, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range es {
		if !e.IsDir() || !leftoverName.MatchString(e.Name()) {
			continue
		}
		if i, err := e.Info(); err != nil || now.Sub(i.ModTime()) < leftoverAge {
			continue
		}
		if os.RemoveAll(filepath.Join(dir, e.Name())) == nil {
			n++
		}
	}
	return n
}
