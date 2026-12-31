package main

// THE COMPILER STEP, SPLIT (CLAUDE.md plan item 0, hamza 2026-11-20).
//
// One `go test` over the compiler's packages runs each package's tests in one
// process, one after another, so the step's wall time was its longest
// package's, cmd/build's: 1,930 s of a 62-minute check. The step is now a
// schedule.
//
// THE PROBLEM is makespan scheduling, P||Cmax: jobs, the top-level tests, each
// of a measured weight wᵢ; machines, the processes run at once. No schedule on
// m machines finishes before
//
//	τ = max(maxᵢ wᵢ, Σᵢ wᵢ / m),
//
// a test being indivisible and the work conserved. P||Cmax is NP-hard, and
// Graham's LPT rule (1969), the heaviest job first, each to the machine then
// lightest, is within (4/3 − 1/(3m)) of the optimum. Here a machine is a
// `go test -run '^(A|B|…)$' PKG` process, so a group holds tests of one package:
// a package of weight Wₚ is split into kₚ = ⌈Wₚ/τ⌉ groups by LPT, and the
// packages light enough for one group share one `go test`, which runs them in
// parallel itself. Every group is its own process, so a planted fault one test
// sets is never another group's (ADR: no switch leaks).
//
// THE PARTITION IS CHECKED, since a schedule that drops a test is a check that
// runs less while reporting a pass (CLAUDE.md: a path nothing runs is a path
// nothing checks). Every test `go test -list` names is in exactly one group,
// and every planned test reports pass, fail or skip in its group's -json
// stream; a test that does not report fails the step.
//
// THE WEIGHTS are gauntlet/check/testtimes.txt, measured by this step's own
// runs and re-recorded with -accept -retest; a test the table does not know
// weighs the table's median. The weights choose the groups and nothing else:
// a verdict is the same under every partition.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"maps"
	"math"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// compilerPackages are the step's packages, as `go test` patterns. eval and presburger joined it 2026-12-07: the evaluator has
// been the compiler since 2026-12-05 and its own tests ran nowhere but TestGate, and four failed unseen, three planted faults
// reaching their programs no more (TestEveryTestedPackageIsChecked).
var compilerPackages = []string{"./planted/", "./core/", "./emit/", "./ir/...", "./cmd/...", "./eval/", "./presburger/", "./library/", "./gauntlet/stdlib/webidl/"}

// otherSteps are the tests of the step's packages another step runs: the eval step's gate, four targets' sweep each. A
// package holding one is run by its test list, never whole, so the test runs once.
var otherSteps = map[string]map[string]bool{"github.com/hamzamez/oroboros/eval": {"TestGate": true}}

// stepPackages are the tested packages no `go test` pattern of the step names, each another step's: the tooling's surveys.
var stepPackages = map[string]string{"github.com/hamzamez/oroboros/gauntlet/stdlib": "tooling"}

// testKey names a top-level test of a package.
type testKey struct{ pkg, test string }

// group is one `go test` process: tests of one package, or whole packages.
type group struct {
	pkgs  []string // whole packages, run together
	pkg   string   // or one package's tests,
	tests []string // these
	load  float64  // its planned seconds
	wide  int      // how many of its tests run at once: 0, as they come, of tests that may set what is the process's
	short bool     // each of shortTest or less, and asked before the rest
}

// SHORT TESTS ARE ASKED FIRST (shortfirst-2026-12-26). The longest first is the shortest schedule (Graham), and it has a test of no time at all speak last: one that counts a struct's fields said after two hours that a field was new. Two tests of three take three seconds or less, 19 minutes of the 258 of one
// processor, so they are groups of their own, before the others, each half longest first. A list schedule ends within total/m + the longest whatever its order, so it costs the last processors' idling and no more.
const shortTest = 3.0

// PlantLongestFirst asks the longest first whatever they are, as before (TestShortTestsAreAskedFirst).
var PlantLongestFirst bool

// inOrder puts groups in the order they are asked in.
func inOrder(groups []group) {
	sort.SliceStable(groups, func(i, j int) bool {
		if a, b := groups[i], groups[j]; a.short != b.short {
			return a.short
		}
		return groups[i].load > groups[j].load
	})
}

// TESTS SIDE BY SIDE (sideby-2026-12-23). A process was one test at a time, since a test that plants a fault changes the compiler for all, and each held its own copy of the targets and the library: the memory let two or three run, on
// sixteen processors. A compile holds nothing of its process now, so the tests that set nothing (planted.Setters, which TestATestBesideOthersSetsNothing holds them to) are groups of their own, besideWide of them at once in one process and
// its memory: eight took 2.0 GB with the programs they start, where eight processes take 7.
const besideWide = 6

// PlantEveryTestBeside puts a test that sets what is the process's in a group of those that run at once (TestATestThatSetsRunsInNoWideGroup).
var PlantEveryTestBeside bool

// widened is each package's tests that run beside others.
func widened(root string, listed map[string][]string) map[testKey]bool {
	out := map[testKey]bool{}
	for p := range listed {
		all, err := planted.Setters(filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(p, "github.com/hamzamez/oroboros/"))))
		if err != nil {
			continue // the package does not parse, which its run says
		}
		for n, s := range all {
			if s.Says != "" && !s.Sets || PlantEveryTestBeside {
				out[testKey{p, n}] = true
			}
		}
	}
	return out
}

// GO'S TEST CACHE IS A VERIFYING TRACE (docs/check-research.md, item 4): `go
// test` records every file a test opens, stats or lists through the os package,
// with its size and time, and every environment variable it reads, and answers
// a later run from the cache while those and the test binary are unchanged.
// Its blind spot is a subprocess: what a child process reads is not recorded.
// So the cache is a sound memo for a package none of whose tests starts a
// process that reads the repository: `go` (run or build of the tree's code) or
// `git` (the corpus listed by the index). Those are tracedPackages, kept true
// by TestATracedPackageStartsNoReader; every other package runs with
// -count=1. A host toolchain run on a test's own temporary file reads nothing
// of the tree, and the toolchain's version is the daily run's to see. `ir` left
// the set when its tests began reading the compiler that ships through cmd/gen,
// a child process (gauntlet/results/viagen-2026-12-06.md).
var tracedPackages = map[string]bool{
	"github.com/hamzamez/oroboros/ir/llvm": true, "github.com/hamzamez/oroboros/ir/golang": true, "github.com/hamzamez/oroboros/ir/js": true,
	"github.com/hamzamez/oroboros/ir/java": true, "github.com/hamzamez/oroboros/ir/plan": true, "github.com/hamzamez/oroboros/cmd/gen": true,
}

// PlantCacheEverywhere lets the cache answer every group, those whose tests
// start a reader too (TestATracedPackageStartsNoReader).
var PlantCacheEverywhere bool

// cached says whether Go's test cache may answer group g: in an incremental run,
// and only for a traced group.
func cached(g group, incremental bool) bool {
	return incremental && (g.traced() || PlantCacheEverywhere)
}

// traced reports a group whose every package is traced.
func (g group) traced() bool {
	pkgs := g.pkgs
	if g.pkg != "" {
		pkgs = []string{g.pkg}
	}
	for _, p := range pkgs {
		if !tracedPackages[p] {
			return false
		}
	}
	return len(pkgs) > 0
}

func (g group) name() string {
	if g.pkg == "" {
		return fmt.Sprintf("%d packages", len(g.pkgs))
	}
	at := ""
	if g.wide > 0 {
		at = fmt.Sprintf(", %d at once", g.wide)
	}
	return fmt.Sprintf("%s (%d tests%s)", strings.TrimPrefix(g.pkg, "github.com/hamzamez/oroboros/"), len(g.tests), at)
}

// PlantGroupDropsATest leaves one planned test out of its group: the step must
// then fail, naming it (TestTheSplitCompilerStepRunsEveryTest).
var PlantGroupDropsATest bool

// lpt is Graham's LPT schedule of the weighted jobs onto k machines: the
// heaviest first, each to the machine then lightest (ties to the lowest index,
// so the schedule is a function of its input).
func lpt(jobs []string, w map[string]float64, k int) ([][]string, []float64) {
	order := append([]string(nil), jobs...)
	sort.SliceStable(order, func(i, j int) bool {
		if w[order[i]] != w[order[j]] {
			return w[order[i]] > w[order[j]]
		}
		return order[i] < order[j]
	})
	out := make([][]string, k)
	load := make([]float64, k)
	for _, j := range order {
		best := 0
		for m := 1; m < k; m++ {
			if load[m] < load[best] {
				best = m
			}
		}
		out[best] = append(out[best], j)
		load[best] += w[j]
	}
	for m := range out {
		sort.Strings(out[m])
	}
	return out, load
}

// plan is the schedule of every listed test onto m machines.
func plan(listed map[string][]string, times map[testKey]float64, m int, byList map[string]bool, beside, apart map[testKey]bool) []group {
	// A TEST NEVER SEEN WEIGHS THE MEDIAN OF ITS PACKAGE'S: of all tests it is a quarter of a second, and a new one of cmd/build takes ten (check-time, 2026-12-25)
	median := map[string]float64{"": medianTime(times)}
	weight := func(k testKey) float64 {
		if t, ok := times[k]; ok {
			return t
		}
		x, ok := median[k.pkg]
		if !ok {
			own := map[testKey]float64{}
			for j, t := range times {
				if j.pkg == k.pkg && j.test != widthKey {
					own[j] = t
				}
			}
			x = median[""]
			if len(own) > 0 && !PlantNewTestLight {
				x = medianTime(own)
			}
			median[k.pkg] = x
		}
		return x
	}
	var pkgs []string
	total, heaviest := 0.0, 0.0
	wp := map[string]float64{}
	for p, ts := range listed {
		pkgs = append(pkgs, p)
		for _, t := range ts {
			x := weight(testKey{p, t})
			wp[p] += x
			total += x
			heaviest = math.Max(heaviest, x)
		}
	}
	sort.Strings(pkgs)
	tau := math.Max(heaviest, total/float64(max(m, 1)))
	var out []group
	small := group{}
	for _, p := range pkgs {
		k := int(math.Ceil(wp[p] / tau))
		if otherSteps[p] != nil || byList[p] {
			k = max(k, 1) // run by its list: run whole, it would run another step's test too, or a heavy one the tier leaves
		} else if k <= 1 {
			small.pkgs = append(small.pkgs, p)
			small.load = math.Max(small.load, wp[p])
			continue
		}
		w := map[string]float64{}
		for _, t := range listed[p] {
			w[t] = weight(testKey{p, t})
		}
		// its tests that run beside others, and the rest, of both those that open the targets themselves, and of all four the short ones, each split so that no group is much past τ
		for i := range 8 {
			wide, alone, short := []int{besideWide, 0}[i%2], i/2%2 == 1, i > 3
			if short && PlantLongestFirst {
				break
			}
			var ts []string
			sum := 0.0
			for _, t := range listed[p] {
				if beside[testKey{p, t}] == (wide > 0) && apart[testKey{p, t}] == alone && (w[t] <= shortTest && !PlantLongestFirst) == short {
					ts, sum = append(ts, t), sum+w[t]
				}
			}
			at := reached(times, p, wide)
			parts, loads := lpt(ts, w, max(1, int(math.Ceil(sum/at/tau))))
			for i, ts := range parts {
				if len(ts) > 0 {
					out = append(out, group{pkg: p, tests: ts, load: loads[i] / at, wide: wide, short: short})
				}
			}
		}
	}
	if len(small.pkgs) > 0 {
		out = append([]group{small}, out...)
	}
	if PlantGroupDropsATest {
		for i := range out {
			if len(out[i].tests) > 0 {
				out[i].tests = out[i].tests[1:]
				if len(out[i].tests) == 0 {
					out = append(out[:i], out[i+1:]...)
				}
				break
			}
		}
	}
	return out
}

// widthKey names, among a package's times, how many of its tests ran at once in its groups of those that may.
const widthKey = "~width"

// reached is how many tests at once a group of p that runs wide of them is planned at: what the last run reached, and not what it was given. Six at once of cmd/build were 2.7, and a group planned at
// 3 minutes took 18, the run's longest (check-time, 2026-12-25).
func reached(times map[testKey]float64, p string, wide int) float64 {
	at := float64(max(wide, 1))
	if w, ok := times[testKey{p, widthKey}]; ok && wide > 0 && !PlantWidthAsGiven {
		return min(at, max(w, 1))
	}
	return at
}

// widths are what a run's groups reached, each package's: its tests' seconds over its processes'.
func widths(took map[string]time.Duration, tests map[string]float64) map[testKey]float64 {
	out := map[testKey]float64{}
	for p, t := range took {
		if t >= time.Minute { // of less, what is seen is the program's start
			out[testKey{p, widthKey}] = tests[p] / t.Seconds()
		}
	}
	return out
}

// PlantWidthAsGiven plans a group at the width it was given, as before (TestAGroupIsPlannedAtTheWidthItReached).
var PlantWidthAsGiven bool

// PlantNewTestLight weighs a test never seen by the median of all tests, as before (TestANewTestWeighsAsItsPackages).
var PlantNewTestLight bool

func medianTime(times map[testKey]float64) float64 {
	if len(times) == 0 {
		return 1
	}
	var xs []float64
	for k, t := range times {
		if k.test != widthKey {
			xs = append(xs, t)
		}
	}
	if len(xs) == 0 {
		return 1
	}
	sort.Float64s(xs)
	return xs[len(xs)/2]
}

// readTestTimes reads "package test seconds" lines.
func readTestTimes(path string) map[testKey]float64 {
	out := map[testKey]float64{}
	b, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) != 3 || strings.HasPrefix(l, "#") {
			continue
		}
		if s, err := strconv.ParseFloat(f[2], 64); err == nil {
			out[testKey{f[0], f[1]}] = s
		}
	}
	return out
}

func writeTestTimes(path string, times map[testKey]float64) error {
	return writeTestTable(path, "# gauntlet/check/testtimes.txt — each compiler test's seconds, the weights the compiler\n"+
		"# step schedules by (cmd/check/groups.go). Written by -accept -retest. Do not edit by hand.\n", times)
}

// writeTestTable writes "package test number" lines under their head, as readTestTimes reads them.
func writeTestTable(path, head string, times map[testKey]float64) error {
	var keys []testKey
	for k := range times {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].pkg != keys[j].pkg {
			return keys[i].pkg < keys[j].pkg
		}
		return keys[i].test < keys[j].test
	})
	var b strings.Builder
	b.WriteString(head)
	for _, k := range keys {
		fmt.Fprintf(&b, "%s %s %.2f\n", k.pkg, k.test, times[k])
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// listTests is every top-level test, example and fuzz target of the step's
// packages, by `go test -list` (benchmarks do not run in a test run).
func (c *checker) listTests() (map[string][]string, error) {
	args := append([]string{"list", "-f", "{{.ImportPath}} {{len .TestGoFiles}} {{len .XTestGoFiles}}"}, compilerPackages...)
	cmd := exec.Command("go", args...)
	cmd.Dir = c.root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %v", err)
	}
	listed := map[string][]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	var firstErr error
	four := make(chan struct{}, 4) // go links a package's test program to list it, 200 MB each: sixteen at once ended two checks that no test had failed (checkmemory-2026-12-25)
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Fields(l)
		if len(f) != 3 || f[1] == "0" && f[2] == "0" {
			continue // no tests
		}
		p := f[0]
		wg.Add(1)
		go func() {
			defer wg.Done()
			four <- struct{}{}
			defer func() { <-four }()
			cmd := exec.Command("go", "test", "-list", ".", p)
			cmd.Dir = c.root
			b, err := cmd.Output()
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = fmt.Errorf("go test -list %s: %v\n%s", p, err, b)
				}
				return
			}
			for _, name := range strings.Split(string(b), "\n") {
				name = strings.TrimSpace(name)
				if (strings.HasPrefix(name, "Test") || strings.HasPrefix(name, "Example") || strings.HasPrefix(name, "Fuzz")) &&
					!otherSteps[p][name] {
					listed[p] = append(listed[p], name)
				}
			}
		}()
	}
	wg.Wait()
	return listed, firstErr
}

// testEvent is one line of `go test -json`.
type testEvent struct {
	Action  string
	Package string
	Test    string
	Elapsed float64
	Output  string
	Time    time.Time
}

// editedTests are the test files the working tree changes, by `;`: a commit's own, and the
// last commit's when nothing is changed since, so a run after a commit asks what one before
// it would have.
func (c *checker) editedTests() string {
	names := func(args ...string) []string {
		cmd := exec.Command("git", args...)
		cmd.Dir = c.root
		b, err := cmd.Output()
		if err != nil {
			return nil
		}
		var out []string
		for _, p := range strings.Split(string(b), "\n") {
			if p = strings.TrimSpace(p); strings.HasSuffix(p, "_test.go") {
				out = append(out, p)
			}
		}
		return out
	}
	all := append(names("diff", "--name-only", "HEAD"), names("ls-files", "-o", "--exclude-standard")...)
	if len(all) == 0 {
		all = names("diff", "--name-only", "HEAD~1", "HEAD")
	}
	sort.Strings(all)
	return strings.Join(all, ";")
}

// observedTimes is the table of what this machine's last run of this kind saw. A run from scratch draws each random test whole and plants its faults, and
// took 10,095 s where a plain run's weights say 4,272: scheduled by those, a test of 227 s was 19 and began last (slots-2026-12-19).
func (c *checker) observedTimes() string {
	if c.incremental {
		return "testtimes.txt"
	}
	return "testtimes-scratch.txt"
}

// groupsPerProc is how many groups the schedule makes for each process. The groups run as many at once as the memory holds, which is fewer than the
// processors: ten groups of seventeen minutes on five slots are two rounds of them. Cut finer, the last to end is at most a group behind (Graham 1966:
// the makespan is at most the work over the slots, and the longest job).
func (c *checker) groupsPerProc() int {
	if c.lightTier {
		return 1
	}
	return 3
}

// compilerStep runs the schedule, every group at once.
func (c *checker) compilerStep() result {
	c.lightTier = c.memoized() && !c.retest // the tier, before any verdict is reused (below)
	listed, err := c.listTests()
	if err != nil {
		return result{status: fail, detail: err.Error()}
	}
	// A PACKAGE WHOSE TESTS PASSED under the key of what they read has that verdict
	// (keys.go); a run from scratch reuses none
	c.packageRuns = map[string]bool{}
	var reused []string
	for p := range listed {
		if c.incremental && len(c.keys.files) > 0 && c.prior.Packages[p] != "" && c.reusesPackage(c.prior.Packages[p], p) {
			reused = append(reused, strings.TrimPrefix(p, "github.com/hamzamez/oroboros/"))
			delete(listed, p)
		}
	}
	sort.Strings(reused)
	if len(listed) == 0 {
		return result{status: pass, detail: "every package's tests passed under this key"}
	}
	if c.witnesses {
		witnessesOnly(listed, func(p string) map[string]bool { return witnessTests(c.root, p) })
	}
	// the table, and over it what this machine's last run observed
	times := readTestTimes(filepath.Join(c.root, "gauntlet", "check", "testtimes.txt"))
	for k, t := range readTestTimes(filepath.Join(c.work, c.observedTimes())) {
		times[k] = t
	}
	// THE PLAIN RUN IS THE LIGHT TIER (hamza, 2026-12-18: "yes"; checktrim-2026-12-18). A heavy test, its recorded weight
	// heavyAt or more, runs in the run from scratch, before every merge into main, and in a plain run only where its own test file
	// is edited; the light tests, the sweep of every program on every target byte for byte, the book and the differential run
	// at every commit. Replayed over sixty commits, a selection by each heavy test's recorded dependencies reran 99% of their time
	// at the median: every one runs the compiler's whole path. -retest, which records every test's weight, runs both tiers.
	byList := map[string]bool{}
	if c.lightTier {
		var heavy int
		var dropped float64
		byList, heavy, dropped = lightTier(listed, times, c.editedTests(), func(p string) map[string]string { return testFiles(c.root, p) })
		c.heavySkipped = fmt.Sprintf("%d heavy tests (%.0f s) left to the run from scratch", heavy, dropped)
	}
	if c.short {
		var no error
		if byList, no = c.leaveToNight(listed, times); no != nil {
			return result{status: fail, detail: no.Error()}
		}
	}
	// EACH TEST BY ITS OWN KEY (testcorpus.go): a test that reaches no corpus file is keyed without the corpus, and a pass recorded
	// under its key is reused; a run from scratch reuses none
	c.testKeys = map[string]string{}
	c.testReach, c.narrow = map[string]reach{}, map[string]string{}
	apart := map[testKey]bool{}
	if len(c.keys.files) > 0 {
		global := moduleMarked(c.root)
		reacher := newReacher(c.root, c.keys.files)
		reused := 0
		for p, ts := range listed {
			dir := filepath.Join(c.root, filepath.FromSlash(strings.TrimPrefix(p, "github.com/hamzamez/oroboros/")))
			corpus := corpusTests(dir, global)
			own := testImages(dir)
			ks := map[bool]string{false: c.keys.pkgCode(p, false), true: c.keys.pkgCode(p, true)}
			var rest map[bool]string
			var reaches map[string]reach
			if readsOwnTests(p) && !carriesLibrary[p] {
				rest = map[bool]string{false: c.keys.pkgNoTarget(p, false), true: c.keys.pkgNoTarget(p, true)}
				reaches = reacher.tests(strings.TrimPrefix(p, "github.com/hamzamez/oroboros/"), ts)
			}
			also := c.keys.also(c.prior.Strangers[p])
			var keep []string
			for _, t := range ts {
				k := c.keys.pkgFree(p)
				if corpus[t] {
					k = c.keys.pkg(p)
				}
				if img := own[t]; img != "" && readsOwnTests(p) {
					k = ks[corpus[t]] + img      // its own code, and not its neighbours' (testimage.go)
					if r := reaches[t]; !r.all { // and the target files its programs can reach, where a run was seen to read no other (testreads.go)
						c.testReach[p+" "+t] = r
						c.narrow[p+" "+t] = rest[corpus[t]] + img + c.keys.reached(r)
					}
				}
				c.testKeys[p+" "+t] = k
				if had := c.prior.Tests[p+" "+t]; c.incremental && (had == k+also || c.narrow[p+" "+t] != "" && had == c.narrow[p+" "+t]+also) {
					reused++
					byList[p] = true
					continue
				}
				keep = append(keep, t)
				if reaches[t].opens {
					apart[testKey{p, t}] = true
				}
			}
			if len(keep) == 0 {
				delete(listed, p)
				continue
			}
			listed[p] = keep
		}
		if reused > 0 {
			c.testsReused = fmt.Sprintf("%d tests passed under their keys before, their verdicts reused", reused)
		}
	}
	if len(listed) == 0 {
		return result{status: pass, detail: "every test passed under its key before; " + c.testsReused}
	}
	groups := planByMemory(listed, times, readTestTimes(c.memoryPath()), c.testProcs*c.groupsPerProc(), byList, widened(c.root, listed), apart)
	type ran struct {
		g      group
		text   string
		err    error
		report map[testKey]testEvent
		took   time.Duration
	}
	runs := make([]ran, len(groups))
	held := readTestTimes(c.memoryPath())
	var measured sync.Mutex
	mostHeld := maps.Clone(held)
	bins, err := c.linkTests(groups)
	if err != nil {
		return result{status: fail, detail: err.Error()}
	}
	faultsOf, everyFault := c.faultFiles()
	diff, _ := c.sinceMain()
	changed := strings.Join(diff, ";") // planted.Nightly
	asked := c.newAsked()
	var wg sync.WaitGroup
	// THE LONGEST ASKS FIRST, of the short tests' groups and then of the rest: three to seven of twenty run at once, and Graham's bound is of a list in that order. Each asked when its goroutine began, in no order
	inOrder(groups)
	for i, g := range groups {
		wg.Add(1)
		first := &claimed{n: g.claimOf(held), yields: true}
		place := c.pool.ask(first, false)
		go func() {
			defer wg.Done()
			args := []string{"test", "-count=1", "-json", "-timeout", "40m"}
			// AN INCREMENTAL RUN LETS GO'S TEST CACHE ANSWER a group whose packages'
			// reads it sees whole (traced, below); a run from scratch caches nothing
			if cached(g, c.memoized()) {
				args = append(args[:1], args[2:]...)
			}
			if g.pkg == "" {
				// FOUR PACKAGES AT ONCE: go links a test program for each, one a processor unless told, and fifteen links held 2.9 GB where the group
				// claims 1.2, so a check reached its cap (stdmerge-2026-12-22)
				args = append(append(args, "-p", "4"), g.pkgs...)
			} else {
				if g.wide > 0 {
					args = append(args, "-parallel", strconv.Itoa(g.wide))
				}
			}
			left := g.tests
			// A GROUP STOPPED FOR THE MEMORY RUNS AGAIN, its claim twice what it was, so that it ends by running alone (memory.go, yielder)
			once := func(claim uint64) (text string, err error, report map[testKey]testEvent, took time.Duration, stopped bool) {
				mine, granted := first, place
				if granted == nil {
					mine = &claimed{n: claim, yields: true}
					granted = c.pool.ask(mine, false)
				}
				place = nil
				defer granted()()
				var reads, opens string // where it says what it read, "" where nobody asks it
				cmd := exec.Command("go", args...)
				cmd.Dir = c.root
				if g.pkg != "" {
					cmd = exec.Command("go", append(args[:len(args):len(args)], "-run", only(left), g.pkg)...)
					cmd.Dir = c.root
					if bin := bins[g.pkg]; bin != "" && !cached(g, c.memoized()) {
						if readsOwnTests(g.pkg) && !carriesLibrary[g.pkg] {
							reads, opens = asked.folder()
						}
						cmd = linkedTest(c.root, g, bin, left, opens)
					}
				}
				cmd.WaitDelay = 10 * time.Second // a stopped group's children hold its output
				cmd.Env = c.testEnv(g, faultsOf, everyFault, changed)
				if reads != "" {
					cmd.Env = askedEnv(cmd.Env, reads)
				}
				out := running{claim: mine}
				t0 := time.Now()
				done, err2 := watched(cmd, &out)
				if err = err2; err != nil {
					return
				}
				w := yields.enter(func() { stopTree(cmd.Process) })
				err = cmd.Wait()
				done()
				stopped = yields.leave(w)
				if g.pkg != "" && !stopped && !cached(g, c.memoized()) { // one stopped did not come to its most, and one answered from Go's cache ran nothing
					measured.Lock()
					for t, mb := range out.most {
						mostHeld[testKey{g.pkg, t}] = mb
					}
					measured.Unlock()
				}
				took = time.Since(t0).Round(time.Second)
				text, report = readTestJSON(out.said.Bytes())
				if stopped {
					dropAfter(yields.at(w), report)
				}
				if reads != "" && !stopped { // one stopped did not say all it read
					asked.took(g.pkg, cmd.Dir, reads, opens, report)
				}
				return
			}
			// WHAT A STOPPED GROUP HAD SAID STANDS: each test that reported has its verdict, and the rest of them run (checkmemory-2026-12-25). It began again from its first, eight times in one run
			var before string
			said := map[testKey]testEvent{}
			var spent time.Duration
			again := 0
			for claim := g.claimOf(held); ; claim *= 2 {
				text, err, report, took, stopped := once(claim)
				if err != nil && !stopped && again < 2 && diedForMemory(text) {
					again++
					stopped = true
					fmt.Printf("── memory: a group died for want of it, and runs again: %s\n", g.name())
				}
				if err != nil && !stopped && g.pkg != "" && outOfTime(text) {
					stopped = true
					claim /= 2 // it did not want for memory
					fmt.Printf("── time: a group came to the end of its forty minutes with no test stuck, and goes on: %s\n", g.name())
				}
				if g.pkg != "" {
					if stopped {
						dropKilled(text, report)
					}
					maps.Copy(said, report)
					before, spent = before+text, spent+took
					left = unsaid(g, said)
					if stopped && len(left) == 0 {
						stopped, err = false, nil
					}
					text, report, took = before, said, spent
					if err == nil && anyFailed(said) {
						err = errors.New("a test failed before the group was stopped")
					}
				}
				if !stopped || g.pkg != "" {
					c.foundTests(asked, report) // stopped.go
				}
				if !stopped {
					runs[i] = ran{g, text, err, report, took}
					if err != nil { // said when it happens: the rest runs on, and the fix need not wait for it
						var names []string
						for k, e := range report {
							if e.Action == "fail" {
								names = append(names, k.test)
							}
						}
						sort.Strings(names)
						fmt.Printf("── ALREADY FAILED, the rest runs on: %s (%s)\n", strings.Join(names, ", "), g.name())
						for _, n := range names[:min(len(names), 6)] {
							if why := whyFailed(text, n); why != "" {
								fmt.Println(why)
							}
						}
					}
					return
				}
			}
		}()
	}
	wg.Wait()
	_ = writeTestTable(c.memoryPath(), "# the megabytes each test's group held at most while it ran (cmd/check/testmemory.go), of this machine.\n", mostHeld)
	readsSaid := asked.end()

	// every listed test reports, in exactly the group it was planned in
	var log strings.Builder
	var failed []string
	var skipped []string
	seen := map[testKey]bool{}
	observed := map[testKey]float64{}
	for i, r := range runs {
		fmt.Fprintf(&log, "══ group %d: %s, planned %.0f s, took %s\n", i+1, r.g.name(), r.g.load, r.took)
		log.WriteString(r.text)
		for k, e := range r.report {
			seen[k] = true
			if e.Action == "pass" || e.Action == "fail" {
				observed[k] = e.Elapsed
				if c.testsSeen == nil {
					c.testsSeen = map[testKey]seenTest{}
				}
				c.testsSeen[k] = seenTest{e.Elapsed, e.Action == "fail"}
			}
			if c.testsPassed == nil {
				c.testsPassed = map[string]bool{}
			}
			c.testsPassed[k.pkg+" "+k.test] = e.Action == "pass" // a test's own verdict, whatever its group's others did
			if mayNotSkip(c, k, e) {
				skipped = append(skipped, strings.TrimPrefix(k.pkg, "github.com/hamzamez/oroboros/")+"."+k.test)
			}
		}
		if r.err != nil {
			failed = append(failed, fmt.Sprintf("group %d (%s): %v", i+1, r.g.name(), r.err))
		}
	}
	var missing []string
	for p, ts := range listed {
		for _, t := range ts {
			if !seen[testKey{p, t}] {
				missing = append(missing, strings.TrimPrefix(p, "github.com/hamzamez/oroboros/")+"."+t)
			}
		}
	}
	sort.Strings(missing)
	// what each package's tests said: all of them reported, and none failed
	for p := range listed {
		c.packageRuns[p] = true
	}
	for p, ts := range listed {
		for _, t := range ts {
			if !seen[testKey{p, t}] {
				c.packageRuns[p] = false
			}
		}
	}
	for _, r := range runs {
		for k, e := range r.report {
			if e.Action == "fail" || mayNotSkip(c, k, e) {
				c.packageRuns[k.pkg] = false
			}
		}
		if r.err != nil && r.g.pkg != "" {
			c.packageRuns[r.g.pkg] = false // a group that ended otherwise: a timeout, a crash
		}
		if r.err != nil && r.g.pkg == "" && !anyFailed(r.report) {
			for _, p := range r.g.pkgs {
				c.packageRuns[p] = false
			}
		}
	}
	logPath := filepath.Join(c.work, "logs", "compiler.log")
	_ = os.Rename(logPath, filepath.Join(c.work, "logs", "compiler-before.log")) // a run continued says what the one before it said
	_ = os.WriteFile(logPath, []byte(log.String()), 0o644)
	weights := maps.Clone(observed) // what ran, which alone is judged below: a test reused had its old time judged again
	for k, t := range times {       // a package reused keeps the weights it had
		if _, ran := observed[k]; !ran {
			weights[k] = t
		}
	}
	wideTook, wideTests := map[string]time.Duration{}, map[string]float64{}
	for _, r := range runs {
		if r.g.wide > 0 {
			wideTook[r.g.pkg] += r.took
			for _, e := range r.report {
				wideTests[r.g.pkg] += e.Elapsed
			}
		}
	}
	maps.Copy(weights, widths(wideTook, wideTests))
	_ = writeTestTimes(filepath.Join(c.work, c.observedTimes()), weights)
	rel, _ := filepath.Rel(c.root, logPath)
	n := 0
	for _, ts := range listed {
		n += len(ts)
	}
	longest := 0
	for i, r := range runs {
		if r.took > runs[longest].took {
			longest = i
		}
	}
	detail := fmt.Sprintf("%d tests in %d processes, the longest %s (%s) — %s", n, len(groups),
		runs[longest].took, runs[longest].g.name(), filepath.ToSlash(rel))
	if len(reused) > 0 {
		detail = strings.Join(reused, ", ") + " reused; " + detail
	}
	if len(missing) > 0 {
		return result{status: fail, detail: fmt.Sprintf("%d test(s) did not run: %s — %s",
			len(missing), strings.Join(first(missing, 5), ", "), filepath.ToSlash(rel))}
	}
	if len(skipped) > 0 {
		sort.Strings(skipped)
		return result{status: fail, detail: fmt.Sprintf("%d test(s) of a run from scratch were skipped, and may not be (a tool missing from the path? maySkip): %s — %s",
			len(skipped), strings.Join(first(skipped, 5), ", "), filepath.ToSlash(rel))}
	}
	if len(failed) > 0 {
		var tails []string
		for _, r := range runs {
			if r.err != nil {
				tails = append(tails, tail(failedLines(r.text), 30))
			}
		}
		return result{status: fail, detail: strings.Join(failed, "; ") + " — " + filepath.ToSlash(rel),
			log: strings.Join(tails, "\n")}
	}
	// A TEST'S TIME IS JUDGED (hamza, 2026-12-15): one that took past its budget is a review, kept only by re-recording the weights, `-accept "why" -retest`. A test of the claims' prover took 25 minutes
	// in a check that passed, and nothing asked why (polybox-2026-12-15)
	if slow := slowTests(observed, readTestTimes(filepath.Join(c.root, "gauntlet", "check", "testtimes.txt"))); len(slow) > 0 {
		c.slowTests, c.slowOnes = true, slowKeys(observed, readTestTimes(filepath.Join(c.root, "gauntlet", "check", "testtimes.txt")))
		return result{status: review, detail: fmt.Sprintf("%d test(s) past their budget (%s, and %d times their recorded weight): %s; keep their times with -accept \"why\" -retest — %s",
			len(slow), testBudget, testBudgetRatio, strings.Join(first(slow, 6), "; "), detail)}
	}
	if new := addedTests(observed, readTestTimes(filepath.Join(c.root, "gauntlet", "check", "testtimes.txt"))); new != "" {
		detail += "; " + new
	}
	if c.leftToNight != "" {
		detail += "; " + c.leftToNight
	}
	if c.heavySkipped != "" {
		detail += "; " + c.heavySkipped
	}
	if c.testsReused != "" {
		detail += "; " + c.testsReused
	}
	if readsSaid != "" {
		detail += "; " + readsSaid
	}
	return result{status: pass, detail: detail}
}

// testEnv is the environment of the run of group g.
func (c *checker) testEnv(g group, faultsOf string, everyFault bool, changed string) []string {
	// THE COLLECTOR RUNS A QUARTER AS OFTEN, bounded: it was half of a compiling
	// test's CPU, and with every processor taken that is the step's time
	// (six at once: 555 → 316 s of CPU; checktime-2026-11-30)
	room := "1200"
	if g.wide > 0 {
		room = "2000"
	}
	// the test program says the bound again as more lives in it (planted/room.go); what it starts, and one of the few that read no planted fault, keep it
	env := append(os.Environ(), "GOGC=400", "GOMEMLIMIT="+room+"MiB", planted.RoomEnv+"="+room)
	// EACH RANDOM SEARCH DRAWS A QUARTER, but at night, when it draws its fixed seed whole (hamza, 2026-12-19)
	if !c.night {
		env = append(env, "ORO_PROPERTY=sample", "ORO_CHANGED="+changed)
		// drawn from the key of what the tests read, so that a verdict is a function of it (planted.Seed)
		from := g.pkg
		if from == "" {
			from = "github.com/hamzamez/oroboros/cmd/build" // which reads the whole compiler
		}
		env = append(env, "ORO_DRAW="+c.drawOf(from, c.keys.pkgCode(from, false)))
	}
	if !everyFault { // faults.go; planted.Due asks it
		env = append(env, "ORO_FAULTS=edited", "ORO_FAULT_FILES="+faultsOf)
	}
	return env
}

// askSlowAgain times the tests past their budget again, by themselves, once every step has ended: beside a sweep and nine other groups a test takes three to six times what it takes alone, and one such time was enough to refuse an
// accept, whose run then began again (stopped-2026-12-28). One that is past its budget still is a review. PlantSlowOnce.
func (c *checker) askSlowAgain() {
	r := c.results["compiler"]
	if !c.slowTests || c.retest || r.status != review || PlantSlowOnce {
		return
	}
	faultsOf, everyFault := c.faultFiles()
	diff, _ := c.sinceMain()
	again := map[testKey]float64{}
	for _, k := range c.slowOnes {
		g := group{pkg: k.pkg, tests: []string{k.test}}
		cmd := linkedTest(c.root, g, c.testBin(k.pkg), g.tests, "")
		cmd.Env = c.testEnv(g, faultsOf, everyFault, strings.Join(diff, ";"))
		t0 := time.Now()
		if cmd.Run() != nil {
			fmt.Printf("── %s, asked for its time again, failed\n", k.test)
			return // it stays what it was, a review
		}
		again[k] = time.Since(t0).Seconds()
	}
	if slow := slowTests(again, readTestTimes(filepath.Join(c.root, "gauntlet", "check", "testtimes.txt"))); len(slow) > 0 {
		r.detail = "alone, still: " + strings.Join(slow, "; ") + " — " + r.detail
		c.results["compiler"] = r
		return
	}
	c.slowTests = false
	c.results["compiler"] = result{status: pass, took: r.took, detail: fmt.Sprintf("%d test(s) slow beside the rest and within their budget alone; %s", len(again), r.detail)}
	fmt.Printf("── compiler: %d test(s) past their budget beside the rest are within it alone\n", len(again))
}

// PlantSlowOnce leaves them judged by the time they took beside the rest (TestASlowTestIsTimedAlone).
var PlantSlowOnce bool

// testBin is where the test program of package pkg is linked.
func (c *checker) testBin(pkg string) string {
	return filepath.Join(c.work, "tests", strings.ReplaceAll(strings.TrimPrefix(pkg, "github.com/hamzamez/oroboros/"), "/", "-")+".test.exe")
}

// only is the pattern of these tests alone.
func only(tests []string) string {
	quoted := make([]string, len(tests))
	for i, t := range tests {
		quoted[i] = regexp.QuoteMeta(t)
	}
	return "^(" + strings.Join(quoted, "|") + ")$"
}

// unsaid is the tests of g with no verdict yet.
func unsaid(g group, said map[testKey]testEvent) (left []string) {
	for _, t := range g.tests {
		if _, ok := said[testKey{g.pkg, t}]; !ok || PlantStoppedGroupStartsOver {
			left = append(left, t)
		}
	}
	return left
}

// dropKilled leaves out of a stopped group's report each test said to have failed that did not say so itself: test2json ends the one that was running as failed where its program is killed and it is not,
// and so a test that had only been stopped was a failure, and a commit refused for it (sentwords-2026-12-25). It is run again with the rest.
func dropKilled(text string, report map[testKey]testEvent) {
	for k, e := range report {
		if e.Action == "fail" && !strings.Contains(text, "--- FAIL: "+k.test+" ") && !PlantKilledIsFailed {
			delete(report, k)
		}
	}
}

// dropAfter leaves out what a group said once it was being stopped: its tree is ended a process at a time, and a test whose program was ended before it says in its own words that it failed
// (TestAGrammarReadBackwards, arms-2026-12-26).
func dropAfter(at time.Time, report map[testKey]testEvent) {
	for k, e := range report {
		if !e.Time.IsZero() && !e.Time.Before(at) && !PlantSaidWhileStopping {
			delete(report, k)
		}
	}
}

// PlantSaidWhileStopping believes a test that saw its own program ended (TestWhatIsSaidWhileStoppingIsNoVerdict).
var PlantSaidWhileStopping bool

// PlantKilledIsFailed takes a test that was stopped for one that failed (TestAKilledTestHasNotFailed).
var PlantKilledIsFailed bool

// PlantStoppedGroupStartsOver runs every test of a stopped group again, as before (TestAStoppedGroupGoesOn).
var PlantStoppedGroupStartsOver bool

// linkTests links each package's test program that the groups run by its tests, once: `go test` keeps no linked program, so each of a package's groups linked the same one again, sixteen at once in a check that then held 3.2 GB of linkers and ended
// itself (checkmemory-2026-12-25). Four at a time.
func (c *checker) linkTests(groups []group) (map[string]string, error) {
	bins := map[string]string{}
	var firstErr error
	var mu sync.Mutex
	var wg sync.WaitGroup
	four := make(chan struct{}, 4)
	dir := filepath.Join(c.work, "tests")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var code []string
	if isDir(filepath.Join(c.root, "cmd", "oro")) { // a tree of a test's own has no compiler for its programs to say they hold
		var err error
		if code, err = compilerCode(c.root, filepath.Join(dir, "oro.exe")); err != nil {
			return nil, err
		}
	}
	for _, g := range groups {
		if _, asked := bins[g.pkg]; asked || g.pkg == "" || cached(g, c.memoized()) {
			continue
		}
		bin := c.testBin(g.pkg)
		bins[g.pkg] = bin
		wg.Add(1)
		go func() {
			defer wg.Done()
			four <- struct{}{}
			defer func() { <-four }()
			cmd := exec.Command("go", append(append([]string{"test", "-c"}, code...), "-o", bin, g.pkg)...)
			cmd.Dir = c.root
			if b, err := cmd.CombinedOutput(); err != nil {
				mu.Lock()
				firstErr = fmt.Errorf("go test -c %s: %v\n%s", g.pkg, err, b)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return bins, firstErr
}

// linkedTest runs these tests of g's package by its linked program as `go test -json` does: in the package's directory, its events by test2json, its log of what it opens at opens where that is asked.
func linkedTest(root string, g group, bin string, tests []string, opens string) *exec.Cmd {
	args := []string{"tool", "test2json", "-t", "-p", g.pkg, bin, "-test.v=test2json", "-test.paniconexit0", "-test.timeout=40m", "-test.run=" + only(tests)}
	if g.wide > 0 {
		args = append(args, "-test.parallel="+strconv.Itoa(g.wide))
	}
	if opens != "" {
		args = append(args, "-test.testlogfile="+opens)
	}
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	if d := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(g.pkg, "github.com/hamzamez/oroboros/"))); isDir(d) {
		cmd.Dir = d
	}
	return cmd
}

func isDir(p string) bool {
	s, err := os.Stat(p)
	return err == nil && s.IsDir()
}

// testBudget and testBudgetRatio are a test's budget: past both, its time is a review. The ratio is over the recorded weight, a time measured in a check like this one, so a load that slows every test slows the
// weight too; the floor keeps a test of seconds from being judged by its noise.
const (
	testBudget      = 5 * time.Minute
	testBudgetRatio = 3
)

// slowTests are the tests observed past their budget, the slowest first: past the floor, and past the ratio over their recorded weight, or with none recorded.
func slowTests(observed, recorded map[testKey]float64) []string {
	var names []string
	for _, k := range slowKeys(observed, recorded) {
		w := "none recorded"
		if was := recorded[k]; was > 0 {
			w = fmt.Sprintf("%.0f s recorded", was)
		}
		names = append(names, fmt.Sprintf("%s.%s %.0f s, %s", path.Base(k.pkg), k.test, observed[k], w))
	}
	return names
}

func slowKeys(observed, recorded map[testKey]float64) []testKey {
	if PlantTestTimesUnjudged {
		return nil
	}
	var out []testKey
	for k, s := range observed {
		if s < testBudget.Seconds() {
			continue
		}
		if was, ok := recorded[k]; ok && s <= testBudgetRatio*was {
			continue
		}
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return observed[out[i]] > observed[out[j]] })
	return out
}

// addedTests says what the tests cost that have no recorded weight, the ones written since the weights were last recorded: how many, their time together, and each of longTest or more by its name. THE CHECK GROWS BY ITS NEW TESTS, and each step that adds some should read what they
// cost (exchange/check-time-2026-12-25.md, C1: 157 tests are half of the time).
func addedTests(observed, recorded map[testKey]float64) string {
	n, sum, long := 0, 0.0, map[testKey]float64{}
	for k, s := range observed {
		if _, was := recorded[k]; was || k.test == "" {
			continue
		}
		n++
		if sum += s; s >= longTest.Seconds() {
			long[k] = s
		}
	}
	if n == 0 {
		return ""
	}
	said := fmt.Sprintf("%d of them new since the weights were recorded, %.0f minutes of their own time", n, sum/60)
	if len(long) == 0 || PlantLongTestUnnamed {
		return said
	}
	ks := slices.Collect(maps.Keys(long))
	sort.Slice(ks, func(i, j int) bool {
		return long[ks[i]] > long[ks[j]] || long[ks[i]] == long[ks[j]] && ks[i].test < ks[j].test
	})
	var names []string
	for _, k := range ks {
		names = append(names, fmt.Sprintf("%s.%s %.0f s", path.Base(k.pkg), k.test, long[k]))
	}
	return fmt.Sprintf("%s, %d of %s or more: %s", said, len(names), longTest, strings.Join(first(names, 8), ", "))
}

const longTest = 20 * time.Second

// PlantLongTestUnnamed names no new test for its time (TestTheCheckSaysWhatItsNewTestsCost).
var PlantLongTestUnnamed bool

// PlantTestTimesUnjudged judges no test's time, as before (TestATestPastItsBudgetIsAReview).
var PlantTestTimesUnjudged bool

// anyFailed says a group's stream reports a failed test.
func anyFailed(report map[testKey]testEvent) bool {
	for _, e := range report {
		if e.Action == "fail" {
			return true
		}
	}
	return false
}

func first(xs []string, n int) []string {
	if len(xs) > n {
		return append(xs[:n:n], "…")
	}
	return xs
}

// readTestJSON is a -json stream as the text `go test -v` prints, and each
// top-level test's last action.
func readTestJSON(b []byte) (string, map[testKey]testEvent) {
	var text strings.Builder
	report := map[testKey]testEvent{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		var e testEvent
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			text.Write(sc.Bytes()) // the build's own output, a compile error
			text.WriteString("\n")
			continue
		}
		text.WriteString(e.Output)
		if e.Test != "" && !strings.Contains(e.Test, "/") &&
			(e.Action == "pass" || e.Action == "fail" || e.Action == "skip") {
			report[testKey{e.Package, e.Test}] = e
		}
	}
	return text.String(), report
}

// failedLines keeps a failing group's text from its first failure on.
func failedLines(s string) string {
	if i := strings.Index(s, "--- FAIL"); i >= 0 {
		return s[i:]
	}
	return s
}

// heavyAt is the recorded weight from which a test is the heavy tier's, the run from scratch's: 490 tests, 91% of the step's time
// (checktrim-2026-12-18).
const heavyAt = 2.0

// testFiles is each test of package p by the repository path of the file declaring it.
func testFiles(root, p string) map[string]string {
	dir := strings.TrimPrefix(p, "github.com/hamzamez/oroboros/")
	out := map[string]string{}
	files, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(dir), "*_test.go"))
	decl := regexp.MustCompile(`(?m)^func (Test\w+)\(`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for _, m := range decl.FindAllSubmatch(b, -1) {
			out[string(m[1])] = dir + "/" + filepath.Base(f)
		}
	}
	return out
}

// lightTier takes from listed each heavy test, its weight heavyAt or more, whose file (files) is not among the edited, and says
// which packages are then run by their lists, how many tests it took and their seconds.
func lightTier(listed map[string][]string, times map[testKey]float64, edited string, files func(p string) map[string]string) (map[string]bool, int, float64) {
	byList := map[string]bool{}
	heavy, dropped := 0, 0.0
	for p, ts := range listed {
		of := files(p)
		var keep []string
		for _, t := range ts {
			if w, ok := times[testKey{p, t}]; ok && w >= heavyAt && !planted.Edited("/"+of[t], edited) {
				heavy++
				dropped += w
				byList[p] = true
				continue
			}
			keep = append(keep, t)
		}
		if len(keep) == 0 {
			delete(listed, p)
			continue
		}
		listed[p] = keep
	}
	return byList, heavy, dropped
}

// diedForMemory says a group ended because the system gave it no memory, which says nothing of its tests: the runtime's own words, and no test's verdict (batch-2026-12-24: a check of 81 minutes ended FAIL for 11 tests of
// ir that never ran).
func diedForMemory(text string) bool {
	if strings.Contains(text, "--- FAIL") {
		return false
	}
	return strings.Contains(text, "fatal error: runtime: cannot allocate memory") || strings.Contains(text, "fatal error: out of memory") || strings.Contains(text, "runtime: out of memory")
}

// outOfTime says a group came to its time limit with work done and no test stuck, which says nothing of its tests: 252 tests went past forty minutes on a crowded machine, and a check of 89 minutes
// ended FAIL for 41 that had not begun, naming one that had run for two seconds (2026-12-28). A test that ran for stuckAfter of it is stuck, and is the failure.
func outOfTime(text string) bool {
	_, after, timed := strings.Cut(text, "panic: test timed out after ")
	if !timed || !strings.Contains(text, "--- PASS: ") || PlantOutOfTimeIsFailed {
		return false
	}
	list, _, _ := strings.Cut(after, "\n\n")
	for l := range strings.Lines(list) {
		if name, for_, ok := strings.Cut(strings.TrimSpace(l), " ("); ok && strings.HasPrefix(name, "Test") {
			if d, err := time.ParseDuration(strings.TrimSuffix(for_, ")")); err != nil || d >= stuckAfter {
				return false
			}
		}
	}
	return true
}

const stuckAfter = 20 * time.Minute

// PlantOutOfTimeIsFailed takes a group's time limit for a failure of whatever test was running, as before (TestAGroupOutOfTimeGoesOn).
var PlantOutOfTimeIsFailed bool
