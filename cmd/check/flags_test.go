package main

import "testing"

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
// paired compile carry ORO_NOCACHE=1, and the plain check's sweep keeps the process's own environment, the store on.
func TestTimingJudgesWithTheStoreOff(t *testing.T) {
	has := func(env []string) bool {
		for _, kv := range env {
			if kv == "ORO_NOCACHE=1" {
				return true
			}
		}
		return false
	}
	if !has(sweepEnv(true)) {
		t.Error("a -timing sweep's compile keeps the instance store")
	}
	if sweepEnv(false) != nil {
		t.Error("the plain check's sweep changes its compile's environment")
	}
	if !has(pairEnv) {
		t.Error("a paired compile keeps the instance store")
	}
}
