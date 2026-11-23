package main

import (
	"testing"
	"time"
)

// THE TABLE MOVES ONLY ON EVIDENCE (gaterule-2026-11-23). A compile's sweep time
// has two modes about 1.5× apart, so a reading is evidence about the machine until
// a pair, which cancels the machine, says it is about the compiler. These replay
// big-bits on windows, whose recorded entries were 83, 86, 58, 85, 76 and 48 s.

var bigBits = timeKey{"gauntlet/differential/cases/big-bits.oro", "windows"}

func table(v int64) map[timeKey]time.Duration {
	return map[timeKey]time.Duration{bigBits: ms(v)}
}

// a low-mode run accepted, then an ordinary run: with the sweep as the table the
// ordinary run is a suspect, which is the 26 minutes this rule removes.
func TestTheTableMovesOnlyOnEvidence(t *testing.T) {
	base, quiet, ordinary := table(76140), table(47640), table(76296)
	// the screen sees the low mode as faster; the pair says the compiler is the same
	screened := faster(base, quiet)
	if len(screened) != 1 {
		t.Fatalf("the screen should read the low mode as faster: %v", screened)
	}
	pairs := map[timeKey]pairedSide{bigBits: {base: ms(30000), now: ms(30100)}}
	confirmed, notReal := pairedFaster(screened, pairs)
	if len(confirmed) != 0 || len(notReal) != 1 {
		t.Fatalf("a pair at 1.00× confirms no gain: confirmed %v", confirmed)
	}
	rec := recordTimes(base, quiet, nil, nil, confirmed, 1, false)
	if rec[bigBits] != base[bigBits] {
		t.Errorf("an unconfirmed faster reading moved the entry: %v", rec[bigBits])
	}
	if s := slower(rec, ordinary); len(s) != 0 {
		t.Errorf("the ordinary run after it is a suspect: %v", s)
	}
	plantSweepIsTheTable = true
	rec = recordTimes(base, quiet, nil, nil, confirmed, 1, false)
	plantSweepIsTheTable = false
	if s := slower(rec, ordinary); len(s) != 1 {
		t.Error("with the sweep as the table the ordinary run should be a false suspect: the witness cannot fail")
	}
}

// A REAL GAIN IS STILL LOCKED IN: faster in both sweeps and in the pair.
func TestAConfirmedGainIsRecorded(t *testing.T) {
	base, sweep := table(80000), table(30000)
	pairs := map[timeKey]pairedSide{bigBits: {base: ms(50000), now: ms(20000)}}
	confirmed, _ := pairedFaster(faster(base, sweep), pairs)
	if len(confirmed) != 1 {
		t.Fatal("a pair at 0.40× is a real gain")
	}
	rec := recordTimes(base, sweep, nil, nil, confirmed, 1, false)
	if rec[bigBits] != ms(30000) {
		t.Errorf("a confirmed gain should be recorded, got %v", rec[bigBits])
	}
	if s := slower(rec, table(80000)); len(s) != 1 {
		t.Error("a regression back to the old time should be caught")
	}
}

// FASTER IN ONE SWEEP IS NOT FASTER: the larger of two must still be, and a whole
// machine running quicker is m, not a compile's gain.
func TestAFasterCandidateHoldsInBothSweeps(t *testing.T) {
	base := table(76000)
	if c := fastCandidates(base, maxTimes(table(47000), table(76000)), 1); len(c) != 0 {
		t.Errorf("faster in one sweep of two should be no candidate: %v", c)
	}
	if c := fastCandidates(base, maxTimes(table(47000), table(48000)), 1); len(c) != 1 {
		t.Errorf("faster in both sweeps should be a candidate: %v", c)
	}
	if c := fastCandidates(base, table(48000), 0.65); len(c) != 0 {
		t.Errorf("with the whole machine at 0.65× it is the machine: %v", c)
	}
}

// A CLEARED SUSPECT'S ENTRY IS CORRECTED, and the correction takes out both the
// compiler's real change and the machine's load.
func TestACorrectionKeepsTheRealChangeOut(t *testing.T) {
	for _, c := range []struct {
		name      string
		base, now int64
		r, d      float64
		want      int64
	}{
		{"the mode alone: the entry takes the ordinary time", 47640, 76296, 1.00, 1.00, 76296},
		{"a real 1.25× stays outside the entry", 47640, 100000, 1.25, 1.00, 80000},
		{"a machine 1.6× slower widens nothing", 50000, 80000, 1.00, 1.60, 50000},
		{"a quicker machine does not inflate it", 47640, 76296, 1.00, 0.90, 76296},
		{"an entry never falls here", 80000, 70000, 1.00, 1.00, 80000},
		{"a pair below 1 does not raise it past the sweep", 359, 654, 0.83, 1.00, 654},
	} {
		if got := corrected(ms(c.base), ms(c.now), c.r, c.d); got != ms(c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, ms(c.want))
		}
	}
	s := slowCompile{key: bigBits, base: ms(47640), now: ms(76296), pairBase: ms(30000), pairNow: ms(30000)}
	rec := recordTimes(table(47640), table(76296), nil, []slowCompile{s}, nil, 1, false)
	if got := slower(rec, table(78847)); len(got) != 0 {
		t.Errorf("after the correction the next ordinary run should be no suspect: %v", got)
	}
	if got := slower(rec, table(120000)); len(got) != 1 {
		t.Error("after the correction a real 1.5× over the ordinary time should still be caught")
	}
}

// AN ENTRY IN THE BAND KEEPS ITS VALUE, so slowdowns under the rule accumulate
// against it instead of each being re-recorded and forgotten. -retime raises an
// entry to the ordinary mode and never lowers one: a retime that ran in the low
// mode took stein from 131,234 to 88,812 ms, inside the band.
func TestAnEntryInTheBandStays(t *testing.T) {
	base := table(10000)
	step := int64(10000)
	for i := 0; i < 2; i++ {
		step = step * 13 / 10 // 1.3× a step, each under the rule
		if rec := recordTimes(base, table(step), nil, nil, nil, 1, false); rec[bigBits] != base[bigBits] {
			t.Fatalf("a compile in the band moved its entry to %v", rec[bigBits])
		}
	}
	if s := slower(base, table(step)); len(s) != 1 {
		t.Errorf("two 1.3× steps are 1.69× of the fixed entry and should be caught: %v", s)
	}
	if rec := recordTimes(table(131234), table(88812), nil, nil, nil, 1, true); rec[bigBits] != ms(131234) {
		t.Errorf("-retime in the low mode should not lower an entry, got %v", rec[bigBits])
	}
	if rec := recordTimes(table(47640), table(76296), nil, nil, nil, 1, true); rec[bigBits] != ms(76296) {
		t.Errorf("-retime should raise an entry taken in the low mode, got %v", rec[bigBits])
	}
	if rec := recordTimes(table(50000), table(80000), nil, nil, nil, 1.6, true); rec[bigBits] != ms(50000) {
		t.Errorf("-retime on a machine 1.6x slower should widen nothing, got %v", rec[bigBits])
	}
	if rec := recordTimes(base, map[timeKey]time.Duration{bigBits: ms(9000), {"new.oro", "go"}: ms(700)}, nil, nil, nil, 1, false); rec[timeKey{"new.oro", "go"}] != ms(700) {
		t.Errorf("a new compile takes the sweep's time, got %v", rec)
	}
}
