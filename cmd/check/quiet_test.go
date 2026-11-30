package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestMain runs the calibration's workload when the timing check starts this
// binary for it, as the check binary does in main.
func TestMain(m *testing.M) {
	if os.Getenv(calibrateEnv) == "1" {
		calibrationWork()
		return
	}
	os.Exit(m.Run())
}

// THE TIMING CHECK ASKS THE MACHINE FIRST (quiet.go): a calibration past its
// reference, or a median compile past the table, is a machine that is not quiet,
// and nothing is judged on it. Taking every machine for quiet, the old rule, lets a
// busy afternoon judge the table.
func TestTheTimingCheckAsksTheMachineFirst(t *testing.T) {
	ref := 800 * time.Millisecond
	for _, c := range []struct {
		calib  time.Duration
		median float64
		quiet  bool
	}{
		{800 * time.Millisecond, 1.00, true},
		{900 * time.Millisecond, 1.10, true},  // 1.125x and 1.10x: the noise
		{960 * time.Millisecond, 1.00, false}, // 1.2x: a loaded or a slowed core
		{800 * time.Millisecond, 1.40, false}, // the sweep on the E-cores
		{1300 * time.Millisecond, 1.60, false},
	} {
		if got := quietVerdict(c.calib, ref, c.median) == ""; got != c.quiet {
			t.Errorf("calibration %v, median %.2f: quiet %v, want %v", c.calib, c.median, got, c.quiet)
		}
	}
	if why := quietVerdict(1300*time.Millisecond, ref, 1.6); !strings.Contains(why, "1.62x its recorded 800 ms") || !strings.Contains(why, "median compile is 1.60x") {
		t.Errorf("the reason should name both measurements: %q", why)
	}
	if quietVerdict(1300*time.Millisecond, 0, 1.0) != "" {
		t.Error("with no reference recorded, the calibration cannot say the machine is slow")
	}
	plantQuietAlways = true
	defer func() { plantQuietAlways = false }()
	if quietVerdict(1300*time.Millisecond, ref, 1.6) == "" {
		return
	}
	t.Error("with every machine taken for quiet, a busy one should pass: the witness cannot fail")
}

// THE CALIBRATION MEASURES THE MACHINE: the real workload, pinned to a P-core, twice,
// within the rule's band of itself.
func TestTheCalibrationIsStable(t *testing.T) {
	if runtime.GOOS != "windows" || testing.Short() {
		t.Skip("the calibration is pinned on Windows")
	}
	c := &checker{}
	a, err := c.calibrate()
	if err != nil {
		t.Fatal(err)
	}
	b, err := c.calibrate()
	if err != nil {
		t.Fatal(err)
	}
	// THE STABILITY IS A QUIET MACHINE'S, and this step fills the machine: what the test
	// can say here is that a calibration measures something. A machine known to be quiet
	// is asked for the rest (ORO_QUIET=1), as the timing judgement is asked for apart
	if os.Getenv("ORO_QUIET") == "" {
		if a <= 0 || b <= 0 {
			t.Errorf("a calibration of nothing: %v and %v", a, b)
		}
		return
	}
	if a <= 0 || b <= 0 || float64(max(a, b)) > quietCalibration*float64(min(a, b)) {
		t.Errorf("two calibrations of one quiet machine: %v and %v", a, b)
	}
	t.Logf("calibration %v, %v", a, b)
}

// A QUIET CALIBRATION'S HIGH MEDIAN IS PAIRED (quiet.go, golibtime-2026-11-28):
// the median reads t(c)·m and the calibration m on one core, so under a quiet
// calibration a high median is the compiler or a load one core cannot see,
// and the pairs at the median, the machine cancelled, decide. The night of the
// Go library moved every Go compile (132 → 275 ms, the target read whole) and
// the check said only "not quiet"; with the pair it says the compiler moved.
func TestAQuietCalibrationsHighMedianIsPaired(t *testing.T) {
	ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
	k := func(s string) timeKey { return timeKey{s, "go"} }
	// the sweep: five compiles at 2x, the rest near 1x; the median is 2x
	base := map[timeKey]time.Duration{}
	now := map[timeKey]time.Duration{}
	for i, r := range []float64{2.0, 2.1, 1.9, 2.0, 2.2, 1.0, 1.05, 2.0, 2.0} {
		key := k(fmt.Sprintf("p%d.oro", i))
		base[key] = ms(400)
		now[key] = time.Duration(r * float64(ms(400)))
	}
	med, _ := drift(base, now)
	keys := medianKeys(base, now, med, medianPairs)
	if len(keys) != medianPairs {
		t.Fatalf("%d keys at the median, want %d", len(keys), medianPairs)
	}
	for _, key := range keys {
		if r := float64(now[key]) / float64(base[key]); r < 1.85 {
			t.Errorf("%s at %.2fx is not at the median %.2fx", key, r, med)
		}
	}
	compiler := map[timeKey]pairedSide{}
	load := map[timeKey]pairedSide{}
	for _, key := range keys {
		compiler[key] = pairedSide{base: ms(130), now: ms(275)}
		load[key] = pairedSide{base: ms(1745), now: ms(1724)}
	}
	if r, moved := medianMoved(compiler); !moved || r < 2 {
		t.Errorf("pairs at 2.1x read %.2fx, moved %v: the compiler that moved every compile is not seen", r, moved)
	}
	if r, moved := medianMoved(load); moved {
		t.Errorf("pairs at %.2fx read as the compiler: the sweep's load is not the compiler's", r)
	}
	plantMedianUnpaired = true
	defer func() { plantMedianUnpaired = false }()
	if _, moved := medianMoved(compiler); moved {
		t.Error("with the median unpaired, the compiler that moved should go unseen: the witness cannot fail")
	}
}
