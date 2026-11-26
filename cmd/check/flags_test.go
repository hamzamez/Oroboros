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
