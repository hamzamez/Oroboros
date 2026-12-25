package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// A run removes the directories earlier runs left, by the names its own programs make: not
// a file, not a directory of another name, and not one a run beside it may be using.
func TestARunSweepsItsLeftovers(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	old := now.Add(-2 * leftoverAge)
	mk := func(name string, at time.Time) {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Join(p, "in"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	gone := []string{"book123", "differential9", "go-build77", "irgen5", "oro-build-5", "TestAVersionIsOneValue42", "oro-tooling-1"}
	kept := []string{"q-real-backup", "book", "books1", "old", "Test9", "oro-buildx5", "headcore"}
	for _, n := range append(append([]string(nil), gone...), kept...) {
		mk(n, old)
	}
	mk("book456", now)
	if err := os.WriteFile(filepath.Join(dir, "book789"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if n := sweepLeftovers(dir, leftoverName, now); n != len(gone) {
		t.Errorf("removed %d, want %d", n, len(gone))
	}
	for _, n := range gone {
		if _, err := os.Stat(filepath.Join(dir, n)); err == nil {
			t.Errorf("%s is there still", n)
		}
	}
	for _, n := range append(kept, "book456", "book789") {
		if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
			t.Errorf("%s was removed", n)
		}
	}
	for _, n := range append([]string{"irgen6", "oro-run-7"}, gone...) {
		mk(n, old)
	}
	if n := sweepLeftovers(dir, leftoverOurs, now); n != 5 { // irgen5 and 6, oro-build-5, oro-tooling-1, oro-run-7
		t.Errorf("removed %d of the system's folder, want 5", n)
	}
	for _, n := range []string{"book123", "go-build77", "TestAVersionIsOneValue42"} {
		if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
			t.Errorf("%s, which may be another program's, was removed", n)
		}
	}
}

// A WORKTREE IN THE FOLDER THE SCAN LEAVES OUT USES IT, as a tree beside it does; a tree with none has none.
func TestAWorktreeFindsTheFolderNotScanned(t *testing.T) {
	dir := t.TempDir()
	side := filepath.Join(dir, "oroboros-tmp")
	for _, d := range []string{filepath.Join(side, "wt-a"), filepath.Join(dir, "oroboros")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if got := unscanned(d); got != side {
			t.Errorf("%s: %q, want %s", d, got, side)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantUnscannedBesideOnly = true
	defer func() { PlantUnscannedBesideOnly = false }()
	if got := unscanned(filepath.Join(side, "wt-a")); got == side {
		t.Error("looked for beside the tree alone, it is found")
	}
}
