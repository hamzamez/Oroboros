package main

import (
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
	if a <= 0 || b <= 0 || float64(max(a, b)) > quietCalibration*float64(min(a, b)) {
		t.Errorf("two calibrations of one quiet machine: %v and %v", a, b)
	}
	t.Logf("calibration %v, %v", a, b)
}
