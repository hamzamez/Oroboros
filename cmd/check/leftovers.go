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
var leftoverName = regexp.MustCompile(`^(book|differential|go-build|irgen|oro-build-|oro-portable-|oro-tooling-|oroimpl|win32sizes|win32enums|Test[A-Z][A-Za-z0-9_]*?)[0-9]+$`)

// leftoverOurs are those of them no other program makes: what is removed from the system's temporary folder, where a test run by hand leaves its own (2026-12-22: 476 of ir's binaries, 8 GB).
var leftoverOurs = regexp.MustCompile(`^(irgen|oro-build-|oro-check-|oro-run-|oro-portable-|oro-tooling-|oroimpl)[0-9]+$`)

// leftoverAge is past any run's end, so a run beside this one keeps its own.
const leftoverAge = 6 * time.Hour

// sweepLeftovers removes from dir the directories of those names that nothing
// has written for leftoverAge, and is how many.
func sweepLeftovers(dir string, names *regexp.Regexp, now time.Time) int {
	es, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range es {
		if !e.IsDir() || !names.MatchString(e.Name()) {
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

// unscanned is the folder oroboros-tmp for a tree at root: beside it, or the one the tree is itself in, as a merge's worktree is. Looked for beside alone, every run from scratch had the system's, which is scanned:
// a new executable's first run takes 435 ms there and 71 to 114 here (reviewed-2026-12-25). PlantUnscannedBesideOnly.
func unscanned(root string) string {
	for at := root; filepath.Dir(at) != at; at = filepath.Dir(at) {
		if side := filepath.Join(filepath.Dir(at), "oroboros-tmp"); dirExists(side) {
			return side
		}
		if PlantUnscannedBesideOnly {
			break
		}
	}
	return ""
}

// PlantUnscannedBesideOnly looks beside the tree and nowhere above it.
var PlantUnscannedBesideOnly bool
