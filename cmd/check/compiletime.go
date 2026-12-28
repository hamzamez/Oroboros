package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// COMPILE TIME, GATED AGAINST THE BASELINE — gauntlet/check/README.md, "The rule
// for compile time", and compiletime-2026-09-21.
//
// It exists because the tokeniser went from 117 ms to 1,361 ms at 7e36002 and
// nothing noticed: two results each said "no slower", measured against the
// commit before, and the sweep's TOTAL did not move because one slow program
// among 456 parallel compilations is invisible in a sum.
//
// WHAT IS MEASURED is the CPU time — user plus system — of each `gen` process in
// the emission sweep. That is not the serial time a person waits for: the sweep
// runs 16 compilations at once on a hybrid P/E-core machine, and the tokeniser
// costs about 2.5x its serial time there. It is REPEATABLE on a quiet machine,
// because the job order is fixed and so is the contention it meets: across three
// sweeps of one compiler the heavy compiles varied by at most 1.21x (max/min),
// and the sweep's total by 0.6%. It is NOT repeatable against a neighbour's
// load, which moves a long compile between P- and E-cores and changes how many
// idle cores Go's collector soaks up: freq read 1.63x in two consecutive sweeps
// with the compiler unchanged (compiletime-2026-09-25). So the sweep SCREENS,
// and a suspect it keeps twice is decided by a pair against the baseline's own
// binary (paired.go).
//
// THE NOISE MODEL. An observation is t(c)·m·κ·(1+ε): the compiler's work, the
// machine's speed that day (the same binary measured 7.0 s on 2026-09-17 and
// 8.8 s on 2026-09-21: m moved 26%), this compile's MODE in the sweep, and ε ≥ 0,
// the interference that only ever adds time. Within one mode the MINIMUM over
// repeated observations is the consistent estimator (Chen & Revels, "Robust
// benchmarking in noisy environments", 2016), which is why a suspect must survive
// a second sweep. Across modes it is not: κ takes two values about 1.5× apart,
// P-cores and E-cores, and the table's own history shows them, big-bits on windows
// recorded at 83, 86, 58, 85, 76 and 48 s with no change to explain it
// (gaterule-2026-11-23). The rule's ratio is 1.5, so a baseline taken in the low
// mode calls every ordinary run a regression.
//
// So THE TABLE MOVES ONLY ON EVIDENCE about t(c), and a pair is that evidence: it
// measures r = t(now)/t(base) with m and κ cancelled. recordTimes is the rule.

const (
	// A compile is SLOWER when both hold. Measured, not chosen:
	//   - 1.5 sits above the largest max/min seen between identical sweeps for a
	//     compile over 300 ms (1.21), and below the smallest regression this gate
	//     exists for (freq, 1.67x at 7e36002);
	//   - 250 ms sits above what Windows' 15.6 ms CPU-time tick does to a small
	//     program, where 16 ms against 47 ms is one tick against three and a ratio
	//     means nothing.
	// Against the sweeps either side of 7e36002 the rule flags six compiles; against
	// every ordering of three identical sweeps it flags none.
	slowRatio = 1.5
	slowDelta = 250 * time.Millisecond

	// gatedFloor is where a ratio starts to mean something, for the drift figure:
	// below it the 100-300 ms compiles varied by up to 1.74x between identical
	// sweeps. The rule above needs no floor of its own, because slowDelta is one —
	// which is what lets it catch a SMALL program that became slow (the tokeniser's
	// baseline was 234 ms, under this floor).
	gatedFloor = 300 * time.Millisecond

	// driftNote is where the median ratio says the machine, rather than one
	// program, has changed speed since the baseline.
	driftNote = 1.3
)

// timeKey orders compiles as the outcomes are ordered: by source, then target.
type timeKey struct{ source, target string }

func (k timeKey) String() string { return k.source + " " + k.target }

func timesOf(list []outcome) map[timeKey]time.Duration {
	m := make(map[timeKey]time.Duration, len(list))
	for _, o := range list {
		m[timeKey{o.Source, o.Target}] = o.CPU
	}
	return m
}

// minTimes is the per-compile minimum of two sweeps — the estimator under
// positive noise.
func minTimes(a, b map[timeKey]time.Duration) map[timeKey]time.Duration {
	out := make(map[timeKey]time.Duration, len(a))
	for k, v := range a {
		out[k] = v
		if w, ok := b[k]; ok && w < v {
			out[k] = w
		}
	}
	for k, w := range b {
		if _, ok := a[k]; !ok {
			out[k] = w
		}
	}
	return out
}

func sortedKeys(m map[timeKey]time.Duration) []timeKey {
	order := map[string]int{}
	for i, t := range targets {
		order[t.name] = i
	}
	order["js"] = order["browser"] // the column's name in tables recorded before 2026-11-30
	keys := make([]timeKey, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].source != keys[j].source {
			return keys[i].source < keys[j].source
		}
		return order[keys[i].target] < order[keys[j].target]
	})
	return keys
}

const timesHeader = "# Compile time per source and target: the CPU time of the gen process in the\n" +
	"# emission sweep, in milliseconds. Written by -accept, which moves an entry only on\n" +
	"# evidence; the rule is in README.md, \"The rule for compile time\".\n"

func formatTimes(m map[timeKey]time.Duration) string {
	var b strings.Builder
	b.WriteString(timesHeader)
	for _, k := range sortedKeys(m) {
		fmt.Fprintf(&b, "%s %s %d\n", k.source, k.target, m[k]/time.Millisecond)
	}
	return b.String()
}

// formatRun is this run's times with the wall clock beside them, for .check/.
func formatRun(list []outcome) string {
	var b strings.Builder
	b.WriteString("# source target cpu_ms wall_ms\n")
	for _, o := range sorted(list) {
		fmt.Fprintf(&b, "%s %s %d %d\n", o.Source, o.Target, o.CPU/time.Millisecond, o.Wall/time.Millisecond)
	}
	return b.String()
}

func parseTimes(text string) (map[timeKey]time.Duration, error) {
	m := map[timeKey]time.Duration{}
	for n, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		f := strings.Fields(raw)
		if len(f) < 3 {
			return nil, fmt.Errorf("compiletime.txt line %d: malformed %q", n+1, raw)
		}
		ms, err := strconv.ParseInt(f[2], 10, 64)
		if err != nil || ms < 0 {
			return nil, fmt.Errorf("compiletime.txt line %d: bad milliseconds %q", n+1, f[2])
		}
		m[timeKey{f[0], f[1]}] = time.Duration(ms) * time.Millisecond
	}
	return m, nil
}

type slowCompile struct {
	key       timeKey
	base, now time.Duration

	// The paired measurement (paired.go), when one was made: the minimum of the
	// baseline's binary and of this one, timed alternately and serially.
	pairBase, pairNow time.Duration
}

func (s slowCompile) pairRatio() float64 {
	if s.pairBase <= 0 {
		return 0
	}
	return float64(s.pairNow) / float64(s.pairBase)
}

func (s slowCompile) ratio() float64 {
	if s.base <= 0 {
		return 0
	}
	return float64(s.now) / float64(s.base)
}

// slower is every compile the rule calls slower, in the outcomes' order. A
// compile with no baseline time is new and has nothing to be slower than.
func slower(base, now map[timeKey]time.Duration) []slowCompile {
	var out []slowCompile
	for _, k := range sortedKeys(now) {
		b, ok := base[k]
		if !ok {
			continue
		}
		n := now[k]
		if float64(n) >= slowRatio*float64(b) && n-b >= slowDelta {
			out = append(out, slowCompile{key: k, base: b, now: n})
		}
	}
	return out
}

// faster is slower's mirror: base ≥ 1.5·now AND base − now ≥ 250 ms.
//
// IT EXISTS BECAUSE THE BASELINE ONLY MOVED WHEN SOMETHING ELSE WAS ACCEPTED.
// A compile that got faster was never recorded, so the gate could not lock in a
// buy-back: the tokeniser went ~720 → ~405 ms (tokenize-compile-2026-09-23) and
// could have drifted all the way back without one compile being called slower.
// A gate is a ratchet, and it has to turn both ways to hold a gain. A faster
// compile is not a failure; it is reported, and -accept records it.
//
// The same two thresholds, for the same reasons, applied from the other side.
// This is the SCREEN. A faster reading is no more evidence than a slower one: a
// compile that lands in the low mode reads 0.63× with the compiler unchanged, so
// -accept records one only when confirmFaster has confirmed it.
func faster(base, now map[timeKey]time.Duration) []slowCompile {
	var out []slowCompile
	for _, k := range sortedKeys(now) {
		b, ok := base[k]
		if !ok {
			continue
		}
		n := now[k]
		if float64(b) >= slowRatio*float64(n) && b-n >= slowDelta {
			out = append(out, slowCompile{key: k, base: b, now: n})
		}
	}
	return out
}

// drift is the median of now/base over the compiles heavy enough for a ratio to
// mean something. A regression moves a few of them; the machine moves all of
// them, so a median well above 1 says "the machine", and a list of slower
// compiles under a median near 1 says "the compiler".
func drift(base, now map[timeKey]time.Duration) (float64, int) {
	var rs []float64
	for k, n := range now {
		b, ok := base[k]
		if !ok || b <= 0 || (b < gatedFloor && n < gatedFloor) {
			continue
		}
		rs = append(rs, float64(n)/float64(b))
	}
	if len(rs) == 0 {
		return 1, 0
	}
	sort.Float64s(rs)
	if len(rs)%2 == 1 {
		return rs[len(rs)/2], len(rs)
	}
	return (rs[len(rs)/2-1] + rs[len(rs)/2]) / 2, len(rs)
}

// maxTimes is the per-compile maximum of two sweeps: a compile is called faster
// only if it was faster in both, the mirror of a slower one surviving the minimum.
func maxTimes(a, b map[timeKey]time.Duration) map[timeKey]time.Duration {
	out := make(map[timeKey]time.Duration, len(a))
	for k, v := range a {
		out[k] = v
		if w, ok := b[k]; ok && w > v {
			out[k] = w
		}
	}
	for k, w := range b {
		if _, ok := a[k]; !ok {
			out[k] = w
		}
	}
	return out
}

// fastCandidates are the compiles still faster in the larger of two sweeps, with
// the machine's own speed taken out: when the median says the whole machine is
// quicker (d < 1), that is m and no compile's gain.
func fastCandidates(base, high map[timeKey]time.Duration, d float64) []slowCompile {
	scaled := high
	if d > 0 && d < 1 {
		scaled = make(map[timeKey]time.Duration, len(high))
		for k, v := range high {
			scaled[k] = time.Duration(float64(v) / d)
		}
	}
	return faster(base, scaled)
}

// pairedFaster keeps the candidates the pair also calls faster.
func pairedFaster(candidates []slowCompile, pairs map[timeKey]pairedSide) (confirmed, cleared []slowCompile) {
	for _, s := range candidates {
		p, ok := pairs[s.key]
		if !ok {
			cleared = append(cleared, s)
			continue
		}
		s.pairBase, s.pairNow = p.base, p.now
		if len(faster(map[timeKey]time.Duration{s.key: p.base}, map[timeKey]time.Duration{s.key: p.now})) > 0 {
			confirmed = append(confirmed, s)
		} else {
			cleared = append(cleared, s)
		}
	}
	return confirmed, cleared
}

// corrected is a cleared suspect's new entry. The pair found the compiler's own
// change r small, so the sweep's excess over the baseline is the mode's or the
// machine's. N/r is what the BASELINE's compiler would read in this sweep, so a
// real slowdown the pair measured stays outside the entry; dividing by the median
// drift d (when the machine is slower) keeps a loaded afternoon from widening the
// gate. r is at least 1 here: an r below 1 is a gain or a clock tick (281 against
// 234 ms), and dividing by it would raise the entry past anything observed. An
// entry never falls here: that takes a confirmed gain.
func corrected(base, now time.Duration, r, d float64) time.Duration {
	if r <= 0 {
		return base
	}
	e := time.Duration(float64(now) / (math.Max(r, 1) * math.Max(d, 1)))
	if e < base {
		return base
	}
	return e
}

// plantSweepIsTheTable records the sweep's minimum for every compile, as before
// gaterule-2026-11-23: a low-mode reading then becomes the baseline
// (TestTheTableMovesOnlyOnEvidence).
var plantSweepIsTheTable bool

// recordTimes is what -accept writes. An entry moves only on evidence:
//   - a new compile takes the sweep's time;
//   - a compile accepted slower, or confirmed faster, takes the sweep's time;
//   - a suspect the pair cleared is corrected (above);
//   - every other compile keeps its entry, so a run in the low mode changes
//     nothing, and a slowdown under the rule accumulates against a fixed entry
//     where re-recording every accept hid it;
//   - -retime corrects every entry with r = 1, so an entry taken in the low mode
//     rises to the ordinary one. It never lowers one: a retime in the low mode
//     took stein from 131 s to 89 s, inside the band, with the compiler unchanged.
func recordTimes(base, sweep map[timeKey]time.Duration, slow, cleared, fast []slowCompile, d float64, retime bool) map[timeKey]time.Duration {
	if plantSweepIsTheTable {
		return sweep
	}
	out := make(map[timeKey]time.Duration, len(sweep))
	for k, n := range sweep {
		b, known := base[k]
		switch {
		case !known:
			out[k] = n
		case retime:
			out[k] = corrected(b, n, 1, d)
		default:
			out[k] = b
		}
	}
	for _, s := range slow {
		out[s.key] = sweep[s.key]
	}
	for _, s := range fast {
		out[s.key] = sweep[s.key]
	}
	for _, s := range cleared {
		if n, ok := sweep[s.key]; ok {
			out[s.key] = corrected(s.base, n, s.pairRatio(), d)
		}
	}
	return out
}

// knownTimes is the times of the compiles the table has.
func knownTimes(base, now map[timeKey]time.Duration) map[timeKey]time.Duration {
	out := map[timeKey]time.Duration{}
	for k, t := range now {
		if _, known := base[k]; known {
			out[k] = t
		}
	}
	return out
}

// confirmFaster decides, for -accept, which of the screen's faster compiles are
// real: faster in both sweeps, the machine's speed taken out, and faster in a pair
// against the baseline's own binary. Only those are recorded.
func (c *checker) confirmFaster() error {
	if len(c.fast) == 0 {
		return nil
	}
	if err := c.secondSweep(c.emitted); err != nil {
		return err
	}
	candidates := fastCandidates(c.timeBase, c.timesHigh, c.medDrift)
	screened := len(c.fast)
	c.fast = nil
	if len(candidates) == 0 {
		c.timeNote += fmt.Sprintf("; none of the %d faster compile(s) was faster in both sweeps", screened)
		return nil
	}
	keys := make([]timeKey, 0, len(candidates))
	for _, s := range candidates {
		keys = append(keys, s.key)
	}
	t0 := time.Now()
	pairs, commit, why := c.pairMeasure(keys)
	if pairs == nil {
		c.timeNote += "; a faster compile is recorded only when a pair confirms it, and none was made" + why
		return nil
	}
	c.phases = append(c.phases, fmt.Sprintf("%d faster pair(s), at most %d rounds, %s", len(keys), pairRounds, time.Since(t0).Round(time.Second)))
	var notReal []slowCompile
	c.fast, notReal = pairedFaster(candidates, pairs)
	c.timeNote += fmt.Sprintf("; of %d faster compile(s), %d confirmed against the baseline's binary (%s)", screened, len(c.fast), commit)
	for _, s := range notReal {
		c.timeNote += fmt.Sprintf(", %s not faster at %.2fx paired", s.key, s.pairRatio())
	}
	return nil
}

// compileTime screens this run against the baseline, confirms any suspect with a
// second sweep, and leaves the estimate -accept would record in c.times.
func (c *checker) compileTime(baseDir string, outs []outcome) (note string, slow []slowCompile, err error) {
	if err := os.WriteFile(filepath.Join(c.work, "compiletime.txt"), []byte(formatRun(outs)), 0o644); err != nil {
		return "", nil, err
	}
	now := timesOf(outs)
	c.times = now
	text, err := os.ReadFile(filepath.Join(baseDir, "compiletime.txt"))
	switch {
	case os.IsNotExist(err):
		c.noTimeBaseline = true
		return "no compile-time baseline yet; -accept records one", nil, nil
	case err != nil:
		return "", nil, err
	}
	base, err := parseTimes(string(text))
	if err != nil {
		return "", nil, err
	}
	c.timeBase = base
	// THE PLAIN CHECK NOTES compile time and judges nothing (quiet.go): no second
	// sweep, no pair, no entry moved; what read far from the table is listed
	if !c.timing {
		med, n := drift(base, now)
		c.medDrift = med
		note = fmt.Sprintf("compile time %.2fx the baseline (median of %d compiles over %d ms), noted and not judged; "+
			"`check -timing` judges it on a quiet machine", med, n, gatedFloor/time.Millisecond)
		if s := slower(base, now); len(s) > 0 {
			note += fmt.Sprintf("; %d compile(s) read %.1fx or more", len(s), slowRatio)
		}
		return note, nil, nil
	}
	// THE TIMING CHECK FIRST ASKS WHETHER THE MACHINE IS QUIET
	calib, err := c.calibrate()
	if err != nil {
		return "", nil, fmt.Errorf("the calibration: %v", err)
	}
	c.calibration = calib
	med0, _ := drift(base, now)
	if why := quietVerdict(calib, c.readCalibration(), med0); why != "" {
		c.medDrift = med0
		// A QUIET CALIBRATION WITH A HIGH MEDIAN IS PAIRED (quiet.go): the
		// compiles at the median against the baseline's binary, the machine
		// cancelled, say whether the compiler moved them
		if calibrationQuiet(calib, c.readCalibration()) {
			keys := medianKeys(base, now, med0, medianPairs)
			t1 := time.Now()
			pairs, commit, pwhy := c.pairMeasure(keys)
			c.phases = append(c.phases, fmt.Sprintf("%d pair(s) at the median, %s", len(keys), time.Since(t1).Round(time.Second)))
			if pairs == nil {
				why += pwhy
			} else if r, moved := medianMoved(pairs); moved {
				var at []slowCompile
				for _, k := range keys {
					p := pairs[k]
					at = append(at, slowCompile{key: k, base: base[k], now: now[k], pairBase: p.base, pairNow: p.now})
				}
				c.medianMovedBy = r
				return fmt.Sprintf("the calibration %d ms on one P-core is quiet and the median compile %.2fx the table; "+
					"paired serially against the baseline's binary (%s)%s, the compiles at the median read %.2fx: "+
					"the COMPILER moved every compile, not the machine", calib/time.Millisecond, med0, commit, c.pinNote, r), at, nil
			} else {
				why += fmt.Sprintf("; paired serially against the baseline's binary (%s)%s, the compiles at the median "+
					"read %.2fx: the sweep's load, which one core cannot see, not the compiler", commit, c.pinNote, r)
			}
		}
		c.unquiet = why
		return "the machine is not quiet, so compile time is not judged: " + why, nil, nil
	}
	confirmed := fmt.Sprintf("; the calibration %d ms on one P-core", calib/time.Millisecond)
	if first := len(slower(base, now)); first > 0 {
		// A SUSPECT EXPLAINS ITSELF before it is recorded: the same sweep again, the
		// per-compile minimum, and the rule applied to that. A real regression
		// survives; a neighbour's GC does not.
		t0 := time.Now()
		if err := c.secondSweep(outs); err != nil {
			return "", nil, err
		}
		now = c.times
		c.phases = append(c.phases, fmt.Sprintf("second sweep %s", time.Since(t0).Round(time.Second)))
		confirmed += fmt.Sprintf("; a second sweep kept %d of %d suspect(s)", len(slower(base, now)), first)
	}
	slow = slower(base, now)
	if len(slow) > 0 {
		// AND THEN AGAINST THE BASELINE'S OWN BINARY, PAIRED (paired.go). Both
		// sweeps sample the same afternoon; a pair measures both compilers in it.
		var cleared []slowCompile
		var pnote string
		t1 := time.Now()
		n := len(slow)
		slow, cleared, pnote = c.pairSuspects(slow)
		c.phases = append(c.phases, fmt.Sprintf("%d pair(s), at most %d rounds, %s", n, pairRounds, time.Since(t1).Round(time.Second)))
		confirmed += pnote
		// A cleared compile's entry is the one the pair showed to be wrong for
		// this sweep: -accept corrects it (recordTimes), and it stops being a
		// suspect every run pays for.
		c.cleared = cleared
	}
	c.fast = faster(base, now)
	med, n := drift(base, now)
	c.medDrift = med
	note = fmt.Sprintf("compile time %.2fx the baseline (median of %d compiles over %d ms)%s",
		med, n, gatedFloor/time.Millisecond, confirmed)
	if med >= driftNote {
		note += fmt.Sprintf(" — the median itself is %.2fx, so the MACHINE is slower than when the baseline was "+
			"taken; re-run idle and on mains power before reading the list as regressions", med)
	}
	if len(c.fast) > 0 {
		note += fmt.Sprintf("; %d compile(s) read FASTER than the baseline — -accept records those a "+
			"pair confirms, so a regression back to the old time is caught", len(c.fast))
	}
	return note, slow, nil
}

// secondSweep runs the sweep again, takes the per-compile minimum into c.times,
// and checks that emission did not change between the two — the emitter must be
// a function of its input (CLAUDE.md), and this is running it twice.
func (c *checker) secondSweep(first []outcome) error {
	if c.swept2 {
		return nil
	}
	c.sweepUnmemoized = true // running it twice is the point: each run compiled, none read back (sweepmemo.go)
	again, err := c.sweep(filepath.Join(c.work, "emitted-2"))
	c.sweepUnmemoized = false
	if err != nil {
		return err
	}
	if diff := compare(first, again); len(diff) > 0 {
		return fmt.Errorf("emission is not deterministic: two sweeps of one tree differ on %s (%s)",
			diff[0].key, diff[0].kind)
	}
	c.timesHigh = maxTimes(c.times, timesOf(again))
	c.times = minTimes(c.times, timesOf(again))
	c.swept2 = true
	return nil
}
