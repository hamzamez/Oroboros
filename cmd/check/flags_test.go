package main

import (
	"os"
	"path/filepath"
	"testing"
)

// THE TWO RE-RECORDINGS ARE APART: -retime moves the compile-time table, which
// only -timing judges; -retest re-records the compiler step's test weights,
// which -timing never measures, its run the emission step alone. So -retest
// with -accept on a plain run is accepted, and with -timing refused; -retime
// without -timing refused, as before. A new test the table does not know is
// weighed at the median (groups.go), and a fourteen-minute one so placed ran
// a group past go test's forty minutes (claimabove-2026-11-26).
func TestTheTwoReRecordingsAreApart(t *testing.T) {
	for _, c := range []struct {
		retime, retest, timing bool
		refused                bool
	}{
		{false, true, false, false},
		{false, true, true, true},
		{true, false, true, false},
		{true, false, false, true},
		{true, true, true, true},
		{false, false, false, false},
	} {
		if got := flagConflict(c.retime, c.retest, c.timing) != ""; got != c.refused {
			t.Errorf("-retime=%v -retest=%v -timing=%v: refused %v, want %v", c.retime, c.retest, c.timing, got, c.refused)
		}
	}
}

// -TIMING JUDGES WITH THE STORE OFF (set-aside-2026-12-09 §3, hamza 2026-12-10): a sweep's compile under -timing and every
// paired compile carry ORO_NOCACHE=1, and the plain check's sweep keeps the store on; it, and not -timing's, compares
// resolution on the trees with the terms' on every compile (ORO_TREECOMPARE, frontend-research step 3).
func TestTimingJudgesWithTheStoreOff(t *testing.T) {
	has := func(env []string, want string) bool {
		for _, kv := range env {
			if kv == want {
				return true
			}
		}
		return false
	}
	if !has(sweepEnv(true), "ORO_NOCACHE=1") {
		t.Error("a -timing sweep's compile keeps the instance store")
	}
	if has(sweepEnv(false), "ORO_NOCACHE=1") {
		t.Error("the plain check's sweep turns the instance store off")
	}
	if !has(sweepEnv(false), treeCompare) || has(sweepEnv(true), treeCompare) {
		t.Error("the plain sweep compares resolution on the trees, and -timing's does not")
	}
	if !has(sweepEnv(false), hostsRun) || has(sweepEnv(true), hostsRun) {
		t.Error("the plain sweep runs each function against made-up hosts, and -timing's does not")
	}
	if !has(pairEnv, "ORO_NOCACHE=1") {
		t.Error("a paired compile keeps the instance store")
	}
}

// -timing SWEEPS AT FOUR AT ONCE unless -jobs says otherwise (set-aside-2026-12-10 §1): the plain check keeps the machine's.
func TestTimingSweepsAtFourAtOnce(t *testing.T) {
	if n := sweepJobsFor(true, false, 12); n != timingJobs {
		t.Errorf("-timing's sweep: %d at once, want %d", n, timingJobs)
	}
	if n := sweepJobsFor(true, true, 7); n != 7 {
		t.Errorf("-timing -jobs 7: %d at once, want 7", n)
	}
	if n := sweepJobsFor(false, false, 12); n != 12 {
		t.Errorf("the plain check: %d at once, want the machine's 12", n)
	}
}

// THE VET STEP JUDGES FORMAT TOO: an unformatted file of the module is listed, and one of another module (its own go.mod) is
// that module's.
func TestTheVetStepListsAnUnformattedFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n\n\nvar x = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.go"), []byte("package a\n\nvar y = 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if bad := unformatted(dir, []string{"a.go", "b.go"}); len(bad) != 1 || bad[0] != "a.go" {
		t.Errorf("gofmt's list: want [a.go], got %v", bad)
	}
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "go.mod"), []byte("module sub\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !inOtherModule(dir, "sub/c.go") || inOtherModule(dir, "a.go") {
		t.Errorf("a file under sub/go.mod is that module's, and a.go the root's")
	}
}
