package main

import (
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// AN ACCEPT FROM SCRATCH REUSES NOTHING (hamza, 2026-12-21): -full -accept is the merge's one run, every step from scratch and the
// baselines kept in it; a plain accept reuses the last run's verdicts, as before. PlantAcceptReusesUnderFull reuses them under -full.
func TestAnAcceptFromScratchReusesNothing(t *testing.T) {
	why := fromScratch(runRecord{}, true, true, time.Now())
	if why == "" {
		t.Fatal("-full gives no reason to run from scratch")
	}
	if acceptReuses("why", true, why) {
		t.Error("-full -accept reuses the last run's verdicts: it is no run from scratch")
	}
	if !acceptReuses("why", true, "") {
		t.Error("a plain accept reuses no verdict, where it reused the last run's")
	}
	if acceptReuses("", true, "") {
		t.Error("a run that accepts nothing asks about reuse as an accept")
	}
	if !planted.Due(t) {
		return
	}
	PlantAcceptReusesUnderFull = true
	defer func() { PlantAcceptReusesUnderFull = false }()
	if !acceptReuses("why", true, why) {
		t.Error("with the fault planted, -full -accept reuses nothing still: the test cannot see it")
	}
}
