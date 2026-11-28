package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// TWO CHECKS, ONE FOR EACH KIND OF QUANTITY (timing-2026-11-24). Correctness is a
// function of the tree: the same tree gives the same emitted bytes, proofs,
// refusals and test verdicts on any machine at any time. Compile time is a function
// of the tree AND the machine's state, T = t(c) · m · κ · (1 + ε), m the load and κ
// the kind of core, and a verdict on it is a statistical claim whose worth is the
// conditions it was taken under. So the plain check judges correctness and only
// NOTES the sweep's times; `-timing`, run when the machine is quiet, judges them:
// two sweeps, the pairs, the table moved on evidence.
//
// QUIET IS MEASURED, NOT AGREED. The calibration is a fixed integer workload, the
// check binary itself (run with calibrateEnv set), pinned to one P-core, whose CPU time
// depends on the machine alone: no compiler change can move it. Pinned, a
// compile's CPU varies by 0.2% (pinned-2026-11-23). The machine is quiet when the
// calibration is within quietCalibration of its recorded reference, and the
// sweep's median compile within quietMedian of the table: m and κ near the
// table's. Otherwise the timing check says so and judges nothing, where it used
// to pair a hundred compiles against a slow afternoon.
//
// A MEDIAN PAST THE BAND UNDER A QUIET CALIBRATION IS AMBIGUOUS. The median
// reads the product t(c) · m, and the calibration m alone, on one core: a quiet
// calibration with a high median is either the compiler moving every compile
// (a cost they share, the target's load: golibtime-2026-11-28, where Go's
// compiles went 132 → 275 ms and the check said only "not quiet") or a load
// the one-core calibration cannot see (the sweep on every core, a package
// power limit). One observation cannot separate two factors; a PAIR can, the
// compiles at the median timed serially against the baseline's binary, where
// m is common to both sides and cancels. Paired at quietMedian or more, the
// compiler moved the median and the check says so, for review; below it, the
// sweep's machine, and nothing is judged, as before.

const (
	quietCalibration = 1.15
	quietMedian      = 1.25
	calibrationFile  = "calibration.txt"
	calibrationRuns  = 3
	// calibrateEnv makes the check binary run the workload and exit, as a test
	// binary does through TestMain
	calibrateEnv = "ORO_CHECK_CALIBRATE"
)

// calibrationWork is the workload: xorshift64 2²⁹ times, its result printed so
// the loop is not removed. Integer only, no allocation, no memory traffic.
func calibrationWork() {
	x := uint64(88172645463325252)
	for i := 0; i < 1<<29; i++ {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
	}
	fmt.Println(x)
}

// calibrate times the workload on the pair's core, the least of calibrationRuns.
func (c *checker) calibrate() (time.Duration, error) {
	self, err := os.Executable()
	if err != nil {
		return 0, err
	}
	cpu, ok := chooseCPU(systemCPUSets())
	if !ok {
		return 0, fmt.Errorf("the system listed no processor to pin the calibration to")
	}
	best := time.Duration(0)
	for i := 0; i < calibrationRuns; i++ {
		cmd := exec.Command(self)
		cmd.Env = append(os.Environ(), append(pairEnv, calibrateEnv+"=1")...)
		if err := cmd.Start(); err != nil {
			return 0, err
		}
		if err := pinProcess(cmd.Process.Pid, cpu); err != nil {
			cmd.Process.Kill()
			cmd.Wait()
			return 0, fmt.Errorf("pinning the calibration: %v", err)
		}
		if err := cmd.Wait(); err != nil {
			return 0, err
		}
		t := cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
		if best == 0 || t < best {
			best = t
		}
	}
	return best, nil
}

// readCalibration is the recorded reference, 0 if there is none.
func (c *checker) readCalibration() time.Duration {
	b, err := os.ReadFile(filepath.Join(c.root, c.baseRel(), calibrationFile))
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if ms, err := strconv.ParseInt(strings.TrimSpace(line), 10, 64); err == nil && ms > 0 {
			return time.Duration(ms) * time.Millisecond
		}
	}
	return 0
}

// writeCalibration records the reference, the least observed.
func (c *checker) writeCalibration(t time.Duration) error {
	if old := c.readCalibration(); old > 0 && old < t {
		t = old
	}
	text := "# The calibration workload's CPU time on one P-core, in ms: the machine quiet\n" +
		"# (cmd/check/quiet.go). Written by `-timing -accept`. Do not edit by hand.\n" +
		strconv.FormatInt(int64(t/time.Millisecond), 10) + "\n"
	return os.WriteFile(filepath.Join(c.root, c.baseRel(), calibrationFile), []byte(text), 0o644)
}

// plantQuietAlways takes every machine for quiet, as before the split: a busy
// afternoon then judges the table again (TestTheTimingCheckAsksTheMachineFirst).
var plantQuietAlways bool

// calibrationQuiet reports the calibration within its band of the reference.
func calibrationQuiet(calib, ref time.Duration) bool {
	return ref <= 0 || float64(calib) <= quietCalibration*float64(ref)
}

// medianPairs is how many compiles at the median a quiet calibration's high
// median pairs: five, a minute's pairing at most.
const medianPairs = 5

// medianKeys are the k compiles over the floor whose ratio to the table lies
// nearest the sweep's median, ties by name: the compiles the median is read off.
func medianKeys(base, now map[timeKey]time.Duration, median float64, k int) []timeKey {
	type kr struct {
		k timeKey
		d float64
	}
	var all []kr
	for key, n := range now {
		b, ok := base[key]
		if !ok || b <= 0 || (b < gatedFloor && n < gatedFloor) {
			continue
		}
		all = append(all, kr{key, math.Abs(float64(n)/float64(b) - median)})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].d != all[j].d {
			return all[i].d < all[j].d
		}
		return all[i].k.String() < all[j].k.String()
	})
	var out []timeKey
	for i := 0; i < len(all) && i < k; i++ {
		out = append(out, all[i].k)
	}
	return out
}

// plantMedianUnpaired reads a paired median as the machine's whatever it is, the
// rule before golibtime-2026-11-28: a compiler that moved every compile is then
// never judged (TestAQuietCalibrationsHighMedianIsPaired).
var plantMedianUnpaired bool

// medianMoved is the pairs' median ratio, and whether it says the compiler moved
// the median: at quietMedian or more, the same factor the unpaired median was
// held to, now with the machine cancelled.
func medianMoved(pairs map[timeKey]pairedSide) (float64, bool) {
	var rs []float64
	for _, p := range pairs {
		if p.base > 0 {
			rs = append(rs, float64(p.now)/float64(p.base))
		}
	}
	if len(rs) == 0 {
		return 0, false
	}
	sort.Float64s(rs)
	r := rs[len(rs)/2]
	if len(rs)%2 == 0 {
		r = (rs[len(rs)/2-1] + rs[len(rs)/2]) / 2
	}
	return r, r >= quietMedian && !plantMedianUnpaired
}

// quietVerdict is why the machine is not quiet, or "": the calibration against its
// reference and the sweep's median against the table.
func quietVerdict(calib, ref time.Duration, median float64) string {
	if plantQuietAlways {
		return ""
	}
	var why []string
	if !calibrationQuiet(calib, ref) {
		why = append(why, fmt.Sprintf("the calibration took %d ms on one P-core, %.2fx its recorded %d ms",
			calib/time.Millisecond, float64(calib)/float64(ref), ref/time.Millisecond))
	}
	if median > quietMedian {
		why = append(why, fmt.Sprintf("the median compile is %.2fx the table", median))
	}
	return strings.Join(why, ", and ")
}
