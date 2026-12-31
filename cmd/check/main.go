// Command check runs every check this repository has, in one command, with
// nothing excluded.
//
//	go run ./cmd/check                   every step
//	go run ./cmd/check -skip tooling     every step but the host surveys
//	go run ./cmd/check -only emission    one step, or a comma-separated list
//	go run ./cmd/check -accept "why"     keep this run's emission as the baseline, and log why
//	go run ./cmd/check -timing           judge compile time, on a quiet machine (quiet.go)
//	go run ./cmd/check -regen DIR        write the gauntlet's generated files under DIR, and exit
//
// THE STEPS. Every step runs, whatever the others did, so one run reports
// everything. They run AT ONCE, each a verdict no load changes, the ir step
// reading the emission step's output (differential-2026-11-13). Under -timing,
// -accept or a budget under 8 GB the emission step runs FIRST AND ALONE: the
// compile-time gate measures CPU time, which a neighbour's load moves
// (compiletime.go):
//
//	vet          go vet ./...
//	compiler     go test ./core/ ./emit/ ./ir/... ./cmd/..., its tests scheduled
//	             onto -testprocs processes by their measured weights (groups.go)
//	emission     every .oro under examples/, lib/ and the differential cases, on
//	             every target, compared with the baseline committed in gauntlet/check/
//	gauntlet     the files the gauntlet's harnesses call, regenerated from
//	             gauntlet/regen.txt and compared byte for byte with the committed copies
//	ir           every program that emitted, lowered to the IR and verified; the
//	             canonical printing round-trips (docs/spec/ir.md §11)
//	assemble     every windows file the sweep emitted, through clang -O2 -c
//	differential gauntlet/differential: build, RUN and agree on four targets, and
//	             every skipped case × target run, its skip a claim checked
//	book         every committed chapter of docs/book, re-run by docs/book/check.go
//	tooling      gauntlet/stdlib: the surveys twice, the pins, the acceptance programs
//
// THE RULE FOR EMISSION (gauntlet/check/README.md). Emitted code is compared byte
// for byte with the baseline. A difference is neither a pass nor a failure: it is
// a CHANGE, reported for review. A change is KEPT when the new result is correct
// and no slower — the suites pass, and a benchmark covering the program does not
// regress — and `-accept` then makes it the baseline and logs the reason. A change
// that is not an improvement is a regression, and the code is fixed instead.
//
// `-accept` is refused unless the compiler and differential steps ran and passed
// IN THE SAME RUN: the reason is written by a person, the correctness evidence is
// not.
//
// It exists because this repository's checks were a list run by hand, and the
// list had a hole in it: the emission sweep skipped examples/tally, which is how
// tally's refusal reached the tooling suite unseen (hex-2026-09-14 §4).
package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hamzamez/oroboros/emit"
)

type status string

const (
	pass   status = "pass"
	fail   status = "FAIL"
	review status = "REVIEW"
	skip   status = "skip"
)

type result struct {
	status status
	detail string
	took   time.Duration
	log    string // a failing command's tail, printed under its header
	reused bool   // the verdict is a prior run's, under this step's key (keys.go)
}

type step struct {
	name string
	run  func(c *checker) result
}

type checker struct {
	// pairCPU is the logical processor a pair is pinned to, -1 for none, and
	oldCommands map[string]bool // the compilers asked as before cmd/oro's commands (pairAt)
	// pinNote how the report says so (affinity.go)
	pairCPU int
	pinNote string

	root    string // the repository root
	work    string // .check/, git-ignored: this run's emission and every log
	base    string // the baseline's directory under root; "" is gauntlet/check
	tier    string // "" for the four targets; "windows32" for the second tier
	jobs    int
	results map[string]result
	// testProcs is m, the processes the compiler step's schedule assumes at
	// once (groups.go)
	testProcs int
	// memory is the budget of memory.go, 0 for none
	memory uint64
	pool   *pool
	began  time.Time // when its work did

	// What the emission step found, for -accept to act on once every step has run.
	emitted     []outcome
	changes     []change
	short       bool   // -short: the tests the change does not reach are left to the night (short.go)
	leftToNight string // which it left, and the packages that have one
	leftOf      map[string]bool
	testsSeen   map[testKey]seenTest // and what the compiler step found of each test it ran, for sayShort
	summary     string               // the sweep's counts, without any verdict
	noBaseline  bool
	emissionRan bool

	// What the compile-time gate found (compiletime.go).
	times     map[timeKey]time.Duration // the per-compile minimum of this run's sweeps
	timesHigh map[timeKey]time.Duration // their maximum, once two sweeps have run
	timeBase  map[timeKey]time.Duration // the table this run was screened against
	medDrift  float64                   // the median of now/base, the machine's speed
	slow      []slowCompile
	cleared   []slowCompile // suspects a pair cleared, whose entries -accept corrects
	fast      []slowCompile // compiles read faster; at -accept, those a pair confirmed
	retime    bool          // -retime: re-record the time baseline though nothing crossed the rule
	retest    bool          // -retest: re-record the compiler step's test weights from this run
	slowOnes  []testKey     // those tests
	slowTests bool          // the compiler step's review is its tests' times alone (groups.go, slowTests)
	timing    bool          // -timing: judge compile time; the plain check only notes it (quiet.go)
	unquiet   string        // in -timing, why the machine is not quiet, and so nothing was judged
	// The memo (keys.go): this tree's keys, the prior record, whether this run
	// may reuse a verdict, and the book's chapters as this run left them.
	keys            treeKeys
	prior           runRecord
	incremental     bool
	everything      bool              // every step was asked for, none by -only or -skip
	draws           map[string]string // what each random search draws from (draw.go)
	resuming        bool              // a run from scratch that continues a failed one (verdict.go)
	night           bool              // the night's run: every planted fault, every random search whole (faults.go)
	witnesses       bool              // the compiler step's tests that plant a fault, each fault planted, and nothing else (witnesses.go)
	lightTier       bool              // a plain run: the heavy tests left to the run from scratch (groups.go)
	askedFirst      bool              // the tree's rules were asked before anything ran (rulesfirst.go)
	sweepDied       int               // the sweep's runs whose compiler died, each asked again alone (emission.go)
	sweepHits       int               // the sweep's runs read from its memo (sweepmemo.go)
	testKeys        map[string]string // each compiler test's key, "package test" (testcorpus.go)
	testsPassed     map[string]bool   // and whether it passed in this run
	testReach       map[string]reach  // the target files a test can reach, where they are not all, and its key on them (testreads.go)
	narrow          map[string]string
	strangers       map[string][]string // the files each package's tests opened that its key leaves out, this run's and those of the record
	testsReused     string              // what reusing them reused
	sweepUnmemoized bool                // a sweep run twice to compare: no memo read or written
	heavySkipped    string              // what the light tier left
	packageRuns     map[string]bool     // each compiler package run, and whether its tests all passed
	chapterRuns     map[string]chapterRecord
	chaptersReused  int
	found           *soFar        // what has ended, written as it does (stopped.go)
	medianMovedBy   float64       // in -timing, the paired ratio at the median when the compiler moved it (quiet.go)
	calibration     time.Duration // in -timing, the calibration's CPU on one P-core
	timeNote        string
	noTimeBaseline  bool
	swept2          bool     // a second sweep has run, so c.times is a minimum of two
	phases          []string // the emission step's phases and what each took
}

// flagConflict is why a combination of flags is refused, or "": -retime moves
// the compile-time table, which only -timing judges; -retest re-records the
// compiler step's test weights, which -timing never measures, since it runs
// the emission step alone.
func flagConflict(retime, retest, timing bool) string {
	switch {
	case retime && !timing:
		return "-retime moves the compile-time table, which only -timing judges"
	case retest && timing:
		return "-retest re-records the compiler step's test weights, and -timing runs no compiler step"
	}
	return ""
}

var stepNames = []string{"vet", "endings", "compiler", "emission", "gauntlet", "ir", "assemble", "differential", "book", "tooling", "acceptance", "eval"}

// THE SECOND TIER (CLAUDE.md, hamza 2026-11-19: windows32 "a second tier
// platform, check less often than the others"): `-tier2` adds windows32's
// emission, against its own baseline in gauntlet/check/windows32/, and its
// differential, every case built and run on windows32 alone. Run at each
// assessment and before accepting a change to the LLVM layer, lib/rt or
// windows32's targets.
var tier2Steps = []string{"emission-windows32", "differential-windows32"}

// baseRel is the baseline's directory, relative to the root.
func (c *checker) baseRel() string {
	if c.base == "" {
		return "gauntlet/check"
	}
	return c.base
}

// emissionStep and differentialStep are the steps whose results this checker's
// -accept reads.
func (c *checker) emissionStep() string {
	if c.tier == "" {
		return "emission"
	}
	return "emission-" + c.tier
}

func (c *checker) differentialStep() string {
	if c.tier == "" {
		return "differential"
	}
	return "differential-" + c.tier
}

// tier2Checker is c for windows32: its own work directory and baseline, its
// results the run's.
func (c *checker) tier2Checker() *checker {
	return &checker{
		root:    c.root,
		work:    filepath.Join(c.work, "windows32"),
		base:    "gauntlet/check/windows32",
		tier:    "windows32",
		jobs:    c.jobs,
		results: c.results,
		retime:  c.retime,
	}
}

// withTargets runs f with the emission sweep's targets set to ts, restoring
// them after: the second tier's sweep runs alone, so nothing reads them at once.
func withTargets(ts []struct{ name, ext string }, f func()) {
	old := targets
	targets = ts
	defer func() { targets = old }()
	f()
}

func main() {
	skipList := flag.String("skip", "", "comma-separated steps to skip")
	onlyList := flag.String("only", "", "comma-separated steps to run, and no others")
	accept := flag.String("accept", "", "keep this run's emission as the baseline; the argument is the reason, logged in gauntlet/check/ACCEPTED.md")
	jobs := flag.Int("jobs", runtime.NumCPU(), "parallel compilations in the emission sweep")
	// A GAIN BELOW THE GATE'S RESOLUTION CAN STILL BE LOCKED IN, deliberately.
	// The rule is 1.5x either way, and in the sweep a real 1.78x serial speed-up
	// measured 1.48x (tokenize-compile-2026-09-23). Left alone, the baseline would
	// keep the old cost, and a regression all the way back would pass unflagged.
	regen := flag.String("regen", "", "write the gauntlet's generated files (gauntlet/regen.txt) under this directory, `.` for the gauntlet itself, and exit")
	retime := flag.Bool("retime", false, "with -accept: raise each compile-time entry to this run's time, the machine's drift taken out, even when no compile crossed the rule; an entry falls only when a pair confirms it")
	retest := flag.Bool("retest", false, "with -accept: re-record the compiler step's test weights, gauntlet/check/testtimes.txt, from the run whose verdicts the accept uses, every test having run (cmd/check/groups.go)")
	tier2 := flag.Bool("tier2", false, "add the second tier, windows32: its emission against gauntlet/check/windows32/ and its differential")
	timing := flag.Bool("timing", false, "judge compile time, and run only the emission step: two sweeps, a calibration that the machine is quiet, the pairs, and with -accept the table moved on evidence; the plain check only notes the times (cmd/check/quiet.go)")
	testProcs := flag.Int("testprocs", max(runtime.NumCPU()/2, 1), "m, the processes the compiler step's tests are scheduled onto (cmd/check/groups.go)")
	full := flag.Bool("full", false, "run every step from scratch, reusing no verdict; a plain run is one when the last run from scratch is a day old (cmd/check/keys.go)")
	witnesses := flag.Bool("witnesses", false, "run the compiler step's tests that plant a fault, every fault planted, and no other step or test: whether a change has blinded a witness, before a run from scratch says so (cmd/check/witnesses.go); it records no verdict")
	short := flag.Bool("short", false, "a merge's check: -full, but for the tests that gauntlet/check/when.txt leaves to the night and the change does not reach (cmd/check/short.go)")
	alone := flag.Bool("alone", false, "nobody works at the machine: keep a tenth of its memory for its user, and not a quarter")
	night := flag.Bool("night", false, "-full, with every planted fault, every random search whole and the tests left to the night, where -full plants the faults the branch affects and draws a quarter (cmd/check/faults.go)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: check [-skip S,…] [-only S,…] [-accept REASON]\n"+
			"steps: %s\n", strings.Join(stepNames, ", "))
		flag.PrintDefaults()
	}
	if os.Getenv(calibrateEnv) == "1" {
		calibrationWork() // the timing check's calibration, run pinned (quiet.go)
		return
	}
	flag.Parse()
	if msg := flagConflict(*retime, *retest, *timing); msg != "" {
		fmt.Fprintln(os.Stderr, "check: "+msg)
		os.Exit(2)
	}
	if *timing && *onlyList == "" {
		*onlyList = "emission"
	}

	root, err := repoRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "check:", err)
		os.Exit(1)
	}
	jobsSet := false
	flag.Visit(func(f *flag.Flag) { jobsSet = jobsSet || f.Name == "jobs" })
	c := &checker{
		root:    root,
		work:    filepath.Join(root, ".check"),
		jobs:    sweepJobsFor(*timing, jobsSet, *jobs),
		results: map[string]result{},
		retime:  *retime,
		retest:  *retest,
		timing:  *timing,

		testProcs: *testProcs,
	}
	if err := os.MkdirAll(filepath.Join(c.work, "logs"), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "check:", err)
		os.Exit(1)
	}
	// TEMPORARY FILES WHERE THE REAL-TIME SCAN DOES NOT LOOK (docs/check-research.md):
	// each test builds fresh executables in t.TempDir(), and a fresh executable's
	// first run took 435–502 ms where the scan looks and 71–114 in a folder it
	// excludes (hamza, 2026-11-28). A test's temporary directory must stay
	// OUTSIDE the repository: the reader finds a root by its go.mod, and a
	// temporary lib/ under the repository was shadowed by the repository's own
	// lib/ (the retraction test's result module). And t.TempDir() follows
	// GOTMPDIR when it is set, so neither may name a folder inside. So TMP, TEMP
	// and GOTMPDIR are the sibling folder oroboros-tmp when it exists, a folder
	// the machine's owner chose to exclude; otherwise the system's, as before.
	go emit.TrimIndexes() // beside the steps: a cache's files that nobody reads (emit/partindex.go)
	side := unscanned(c.root)
	if side == "" {
		fmt.Printf("── temporary files in %s, which a real-time scan may read: no folder oroboros-tmp stands beside the tree\n", os.TempDir())
	} else {
		sweepLeftovers(os.TempDir(), leftoverOurs, time.Now())
		for _, k := range []string{"TMP", "TEMP", "TMPDIR", "GOTMPDIR"} {
			os.Setenv(k, side)
		}
		if n := sweepLeftovers(side, leftoverName, time.Now()); n > 0 {
			fmt.Printf("── %d director(ies) earlier runs left in %s removed\n", n, side)
		}
	}
	var c32 *checker
	if *tier2 {
		stepNames = append(stepNames, tier2Steps...)
		c32 = c.tier2Checker()
		if err := os.MkdirAll(filepath.Join(c32.work, "logs"), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "check:", err)
			os.Exit(1)
		}
	}
	// the timing check runs at its own priority: a compile's time is judged there
	if *alone {
		keptShare = keptAlone
	}
	c.memory = takeMemory(!*timing)
	if c.memory > 0 {
		c.pool, c.began = newPool(c.memory), time.Now()
		c.pool.size -= min(c.pool.size/2, ownMemory)
		c.pool.held = func() uint64 { return jobMemory(0) }
		go watchMemory(c.memory, c.pool, yields)
		c.jobs = sweepJobs(c.jobs, c.memory)
		fmt.Printf("── memory: at most %.1f GB, at most %d compiles at once\n", float64(c.memory)/gigabyte, c.jobs)
	}
	if *regen != "" {
		if err := c.regenInto(*regen); err != nil {
			fmt.Fprintln(os.Stderr, "check:", err)
			os.Exit(1)
		}
		return
	}

	steps := []step{
		{"vet", func(c *checker) result {
			if r := c.command("vet", c.root, "go", "vet", "./..."); r.status != pass {
				return r
			}
			return c.formatted()
		}},
		{"endings", (*checker).endings},
		{"compiler", (*checker).compilerStep},
		{"emission", (*checker).emission},
		{"gauntlet", (*checker).gauntlet},
		{"ir", (*checker).ir},
		{"assemble", (*checker).assemble},
		{"differential", func(c *checker) result {
			// its builds as many at once as the emission's compiles, the memory budget's (memory.go): its own default, half the
			// machine's processors, passed a 6 GB budget with the compiler step's tests beside it
			dir, jobs := filepath.Join(c.root, "gauntlet", "differential"), strconv.Itoa(max(c.jobs, 1))
			r := c.command("differential", dir, "go", "run", "run.go", "-j", jobs)
			if c.lightTier || r.status != pass {
				return r
			}
			// and from scratch each case again at its inputs written out, which the compiler computes itself (hidden-2026-12-19)
			lit := c.command("differential-literal", dir, "go", "run", "run.go", "-literal", "-j", jobs)
			lit.detail = r.detail + ", " + lit.detail
			return lit
		}},
		{"book", (*checker).book},
		// THE SURVEYS ARE TWO STEPS (checktrim-2026-12-18): the declarations held to their hosts, which read the loader and the
		// targets alone and are keyed on them (keys.go's toolingReads), and the acceptance programs, built by cmd/build, which read
		// the whole compiler. One step, a change to the IR reran the declarations' 70 s with the programs' 145.
		{"tooling", func(c *checker) result {
			skip := acceptanceTests
			if c.askedFirst {
				skip += "|^(" + strings.Join(rules[ledgers], "|") + ")$"
			}
			return c.commandIn(c.surveyEnv("tooling"), "tooling", c.root, "go", "test", "-count=1", "-timeout", "60m", "-skip", skip, ledgers)
		}},
		{"acceptance", func(c *checker) result {
			return c.commandIn(c.surveyEnv("acceptance"), "acceptance", c.root, "go", "test", "-count=1", "-timeout", "60m", "-run", acceptanceTests, "./gauntlet/stdlib/")
		}},
		{"eval", (*checker).evalGate},
	}
	if c32 != nil {
		steps = append(steps,
			step{"emission-windows32", func(c *checker) result {
				var r result
				withTargets([]struct{ name, ext string }{{"windows32", "ll"}}, func() { r = c32.emission() })
				return r
			}},
			step{"differential-windows32", func(c *checker) result {
				return c.command("differential-windows32", filepath.Join(c.root, "gauntlet", "differential"),
					"go", "run", "run.go", "-targets", "windows32")
			}})
	}
	if *witnesses {
		if *onlyList != "" || *accept != "" || *timing || *full || *night {
			fmt.Fprintln(os.Stderr, "check: -witnesses is a run of its own, with no -only, -accept, -timing, -full or -night")
			os.Exit(2)
		}
		*onlyList = "compiler"
	}
	if *short {
		if *full || *night || *witnesses || *timing || *onlyList != "" || *skipList != "" {
			fmt.Fprintln(os.Stderr, "check: -short is a merge's run, every step from scratch, with no -full, -night, -witnesses, -timing, -only or -skip")
			os.Exit(2)
		}
		*full = true
	}
	only, err := stepSet(*onlyList)
	if err != nil {
		fmt.Fprintln(os.Stderr, "check:", err)
		os.Exit(2)
	}
	skipped, err := stepSet(*skipList)
	if err != nil {
		fmt.Fprintln(os.Stderr, "check:", err)
		os.Exit(2)
	}

	// THE INPUT'S KEYS (keys.go). A plain run reuses each step whose key passed;
	// an accept of a tree whose base's last run passed reuses that run's
	// verdicts, running the emission step alone for its baselines (verdict.go)
	keys, hashErr := c.treeKeys(*tier2)
	began := keys.tree
	c.keys = keys
	prior, havePrior := c.readVerdict()
	onDisk := prior.When
	if v, ok := c.readSoFar(onDisk); ok && resumes(v, *full, *night, time.Now()) {
		prior, havePrior = v, true // stopped.go
	}
	c.prior = prior
	if c32 != nil {
		c32.keys, c32.prior = keys, prior
	}
	var reused *runRecord
	if c.night = *night; c.night {
		os.Setenv("ORO_FALSE", "whole") // every run of the claims of each compile (ir/runfalse.go), a tenth of them by day
	}
	c.witnesses, c.short = *witnesses, *short
	scratchWhy := fromScratch(prior, havePrior, *full || *night, time.Now())
	c.everything = len(only) == 0 && len(skipped) == 0 && !*timing && !*witnesses
	if c.everything && hashErr == nil && havePrior && resumes(prior, *full, *night, time.Now()) {
		c.resuming, c.incremental, scratchWhy = true, true, ""
		how := "that ended " + prior.Attempt + " failed"
		if prior.Stopped {
			how = "stopped after " + prior.When
		}
		fmt.Printf("── the run from scratch %s, and is continued: what passed there under its key passed, and the rest runs\n", how)
	}
	if c.everything && hashErr == nil && (c.resuming || *full || *night) {
		c.saves(onDisk, *tier2)
	}
	switch {
	case hashErr != nil || *accept != "" || *timing || c.resuming:
	case *witnesses:
		fmt.Println("── the witnesses: the compiler's tests that plant a fault, every fault planted, from scratch")
	case scratchWhy != "":
		fmt.Printf("── every step runs, from scratch: %s\n", scratchWhy)
	default:
		c.incremental = true
	}
	// AN ACCEPT REUSES VERDICTS as a plain run does: a step, a package or a chapter that
	// passed under its key passed, whatever the run is for. Until 2026-11-30 an accept with
	// no passing run of its tree ran everything from scratch
	if *accept != "" && hashErr == nil && scratchWhy == "" {
		c.incremental = true
	}
	// AN ACCEPT FROM SCRATCH IS ONE RUN (hamza, 2026-12-21): under -full or -night an accept reuses no verdict, so the merge's check
	// from scratch keeps its baselines in the same run, where it was an accept and then a -full. PlantAcceptReusesUnderFull.
	if acceptReuses(*accept, hashErr == nil, scratchWhy) {
		if v, ok := prior, havePrior; ok {
			if why := reuseRefusal(v, began, c, c32); why == "" {
				reused = &v
				fmt.Printf("── reusing the verdict of the run of this tree that ended %s: the emission step runs, every other step's verdict is that run's\n", v.When)
			} else {
				fmt.Printf("── every step runs: %s\n", why)
			}
		} else {
			fmt.Println("── every step runs: no run of this tree is recorded")
		}
	}

	if c.everything && !c.memoized() { // rulesfirst.go
		if said := brokenRules(c.root); said != "" {
			fmt.Printf("── the tree breaks a rule of its own, and nothing else ran (cmd/check/rulesfirst.go)\n%s\n", said)
			os.Exit(1)
		}
		c.askedFirst = true
	}

	// THE EMISSION STEP ALONE, then every other step at once, each reported as it
	// finishes; a step's own lines on a failure come before its result.
	var mu sync.Mutex
	runStep := func(s step) {
		start := time.Now()
		r := s.run(c)
		r.took = time.Since(start).Round(time.Second)
		mu.Lock()
		c.results[s.name] = r
		c.foundStep(s.name, r)
		fmt.Printf("── %s\n", s.name)
		if r.log != "" {
			fmt.Println(r.log)
		}
		fmt.Printf("   %s  %s  %s\n", r.status, r.took, r.detail)
		mu.Unlock()
	}
	// A STEP KEYED ON THE BASE IS REUSED when it passed under this base (keys.go);
	// the emission step runs whenever a step reading its outcomes does
	memo := map[string]bool{}
	if c.incremental {
		for _, s := range steps {
			if isBaseStep(s.name) && reusedStep(prior, s.name, keys.of(s.name)) && !requiredStep(s.name, *timing, *accept != "") {
				memo[s.name] = true
			}
		}
		for _, s := range steps {
			if needsEmission[s.name] && !memo[s.name] && !((len(only) > 0 && !only[s.name]) || skipped[s.name]) {
				delete(memo, "emission")
				delete(memo, "emission-windows32")
			}
		}
		if n := len(memo); n > 0 {
			fmt.Printf("── %d step(s) unchanged since a run they passed, their verdicts reused\n", n)
		}
	}
	early := map[string]bool{}
	if c.askedFirst { // rulesfirst.go
		var wg sync.WaitGroup
		for _, s := range steps {
			if quickSteps[s.name] && !memo[s.name] && !skipped[s.name] && (len(only) == 0 || only[s.name]) && reused == nil {
				early[s.name] = true
				wg.Add(1)
				go func() { defer wg.Done(); runStep(s) }()
			}
		}
		wg.Wait()
		for _, s := range steps {
			if early[s.name] && c.results[s.name].status != pass {
				fmt.Printf("── %s: nothing else ran (cmd/check/rulesfirst.go)\n", s.name)
				os.Exit(1)
			}
		}
	}
	var rest, emissionLater []step
	for _, s := range steps {
		switch {
		case early[s.name]:
		case (len(only) > 0 && !only[s.name]) || skipped[s.name]:
			c.results[s.name] = result{status: skip}
		case memo[s.name]:
			when := prior.Ran[s.name]
			if when == "" {
				when = prior.When
			}
			c.results[s.name] = result{status: pass, reused: true, detail: "unchanged since its run of " + when + " — " + prior.Details[s.name]}
		case reused != nil && s.name != "emission" && s.name != "emission-windows32":
			c.results[s.name] = result{status: reused.Steps[s.name], detail: "reused — " + reused.Details[s.name]}
		case (s.name == "emission" || s.name == "emission-windows32") && (*timing || *accept != "" || c.short || c.memory > 0 && c.memory < sweepBesideLeast):
			fmt.Printf("── %s, alone\n", s.name)
			runStep(s)
		case s.name == "emission" || s.name == "emission-windows32":
			// THE SWEEP BESIDE THE OTHER STEPS where nothing judges its times (checktrim-2026-12-18): it ran alone so that its gate
			// timed compiles on a quiet machine, which only `-timing` does; the plain check notes the times and judges nothing.
			// What reads its outcomes waits for it (needsEmission).
			emissionLater = append(emissionLater, s)
		default:
			rest = append(rest, s)
		}
	}
	if !c.incremental && len(rest) > 1 {
		// BUILT AND VETTED ONCE, BEFORE ANYTHING RUNS BESIDE ANYTHING: with Go's cache empty each of twenty go commands vetted the standard library at once, 160 processes of 6.2 GB, and the check ended in its first
		// minute (yield-2026-12-20). Half a minute then, a second where the cache has it. What it says of a package that does not build, the steps say.
		warm := exec.Command("go", "test", "-p", "6", "-run", "^$", "./...")
		warm.Dir = c.root
		_ = warm.Run()
	}
	if len(rest) > 0 {
		names := make([]string, len(rest))
		for i, s := range rest {
			names[i] = s.name
		}
		fmt.Printf("── at once: %s\n", strings.Join(names, ", "))
	}
	swept := make(chan struct{})
	var wg sync.WaitGroup
	if len(emissionLater) > 0 {
		fmt.Printf("── the sweep beside them: %d step(s) reading it wait for it\n", len(emissionLater))
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer close(swept)
			defer c.pool.take(sweepClaim)()
			for _, s := range emissionLater {
				runStep(s)
			}
		}()
	} else {
		close(swept)
	}
	for _, s := range rest {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if needsEmission[s.name] {
				<-swept
			}
			defer c.pool.take(stepClaims[s.name])()
			runStep(s)
		}()
	}
	wg.Wait()

	c.saved()
	c.askSlowAgain()

	// A REUSED VERDICT HOLDS ONLY IF THE EMISSION IS THE ONE IT REVIEWED
	if reused != nil {
		for _, e := range []struct {
			name string
			c    *checker
		}{{"emission", c}, {"emission-windows32", c32}} {
			if e.c == nil || !e.c.emissionRan {
				continue
			}
			if !sameEmission(*reused, e.name, emissionDigest(e.c.emitted)) {
				c.results[e.name] = result{status: fail, detail: "the emission is not the one the reused run reviewed: " +
					"the emitter is not a function of its input, or the tree changed — run the check again"}
			}
		}
	}
	record := func() {
		digests := map[string]string{}
		if c.emissionRan {
			digests["emission"] = emissionDigest(c.emitted)
		}
		if c32 != nil && c32.emissionRan {
			digests["emission-windows32"] = emissionDigest(c32.emitted)
		}
		c.recordRun(began, *tier2, digests, c.everything && c.wholeRun())
	}
	if *accept == "" && hashErr == nil && !*witnesses { // a run of the witnesses is part of a step, and no verdict of it
		record()
	}

	if *accept != "" {
		c.acceptRun(*accept)
		if hashErr == nil && c.everything && !c.wholeRun() {
			record() // an accept refused wrote nothing, so what passed is this tree's; one that wrote moved the base, and records nothing
		}
		if c32 != nil {
			withTargets([]struct{ name, ext string }{{"windows32", "ll"}}, func() { c32.acceptRun(*accept) })
		}
		// its verdicts are of the tree before the baseline it wrote, and are not kept; that every step ran and passed, and every fault was planted, is (yield-2026-12-20)
		if c.everything && c.wholeRun() {
			_ = c.writeVerdict(c.ran(c.prior, time.Now()))
		}
	}

	lastFaults := prior.Faults
	if v, ok := c.readVerdict(); ok {
		lastFaults = v.Faults
	}
	fmt.Println("\n── " + faultsSaid(lastFaults, time.Now()))
	if c.leftToNight != "" {
		fmt.Println("── short: " + c.leftToNight)
	} else {
		c.sayShort()
	}
	fmt.Println("── summary")
	code := 0
	for _, name := range stepNames {
		r := c.results[name]
		fmt.Printf("   %-13s %-7s %s\n", name, r.status, r.detail)
		switch r.status {
		case fail:
			code = 1
		case review:
			if code == 0 {
				code = 2
			}
		}
	}
	if code == 2 && c.results["compiler"].status == review {
		fmt.Println("\n   A test took past its budget. Make it faster, or keep its time with -accept \"reason\" -retest.")
	}
	if code == 2 && c.results[c.emissionStep()].status == review {
		fmt.Println("\n   Emission changed. Review it (gauntlet/check/README.md). Keep it with -accept \"reason\"\n" +
			"   only if it is correct and nothing a benchmark covers got slower; otherwise fix the code.")
	}
	if m := peakMemory(0); m > 0 {
		fmt.Printf("── memory: %.1f GB at the most, of the %.1f it may use\n", float64(m)/gigabyte, float64(c.memory)/gigabyte)
		heldMost.Lock()
		fmt.Printf("   at %.1f GB: %s\n", float64(heldMost.bytes)/gigabyte, heldMost.by)
		heldMost.Unlock()
		if c.pool != nil {
			fmt.Print(spent(jobTime(0), time.Since(c.began), c.pool.waited, runtime.NumCPU()))
		}
	}
	os.Exit(code)
}

// acceptRun applies -accept after every step has run, because the evidence it
// requires — the differential suite — runs after the emission step.
func (c *checker) acceptRun(reason string) {
	es := c.emissionStep()
	r := c.results[es]
	// A FASTER COMPILE IS CONFIRMED BEFORE ANYTHING IS RECORDED (compiletime.go),
	// here, with every other step finished and the machine quiet for the pair
	if c.emissionRan && r.status != fail && c.timing && c.unquiet == "" {
		if err := c.confirmFaster(); err != nil {
			c.results[es] = result{status: fail, detail: "confirming a faster compile: " + err.Error()}
			return
		}
	}
	switch {
	case !c.emissionRan:
		fmt.Println("\n── accept: refused — the emission step did not run")
		c.results[es] = result{status: fail, detail: "-accept needs the emission step"}
		return
	case r.status == fail:
		fmt.Println("\n── accept: refused — the emission step failed")
		return
	case len(c.changes) == 0 && !c.noBaseline && len(c.slow) == 0 && len(c.fast) == 0 && len(c.cleared) == 0 && !c.noTimeBaseline && !c.retime && !c.retest &&
		!(c.timing && c.readCalibration() == 0):
		fmt.Println("\n── accept: nothing to accept — emission is byte-identical to the baseline and no compile is slower or faster")
		return
	}
	// A TIMING ACCEPT MOVES ONLY THE TABLE, on a tree whose emission is the
	// baseline's: its correctness is the last plain check's, so it needs no other
	// step, and it is refused on a machine that is not quiet
	if c.timing {
		switch {
		case len(c.changes) > 0 || c.noBaseline:
			fmt.Println("\n── accept: refused — -timing accepts compile times only, on a tree whose emission is the baseline's; accept the emission with a plain check first")
			c.results[es] = result{status: review, detail: r.detail + " — NOT accepted: emission changed"}
			return
		case c.unquiet != "":
			fmt.Println("\n── accept: refused — the machine is not quiet: " + c.unquiet)
			c.results[es] = result{status: review, detail: r.detail + " — NOT accepted: the machine is not quiet"}
			return
		}
	}
	for _, need := range []string{"compiler", c.differentialStep()} {
		if c.timing {
			break
		}
		// a compiler step whose only review is its tests' times is accepted by recording them
		if got := c.results[need]; got.status != pass && !(need == "compiler" && got.status == review && c.slowTests && c.retest) {
			fmt.Printf("\n── accept: refused — %s must pass in the same run, and it is %s\n", need, got.status)
			c.results[es] = result{status: review,
				detail: r.detail + fmt.Sprintf(" — NOT accepted: %s is %s", need, got.status)}
			return
		}
	}
	// NOTHING IS ACCEPTED BESIDE A STEP THAT FAILED (reviewed-2026-12-25): it asked two steps, and a baseline was written where the IR's text, the assembler, the gauntlet, vet or the book had failed. PlantAcceptBesideAFailure.
	if name := failedStep(c.results); name != "" && !c.timing {
		fmt.Printf("\n── accept: refused — the step %s failed in the same run\n", name)
		c.results[es] = result{status: review, detail: r.detail + " — NOT accepted: " + name + " failed"}
		return
	}
	tooling := c.results["tooling"].status
	if c.results["acceptance"].status == fail {
		tooling = fail
	}
	if tooling == fail {
		fmt.Println("\n── accept: refused — the tooling or the acceptance step failed")
		c.results[es] = result{status: review, detail: r.detail + " — NOT accepted: tooling failed"}
		return
	}
	if err := c.acceptBaseline(reason, tooling); err != nil {
		c.results[es] = result{status: fail, detail: "accepting: " + err.Error()}
		return
	}
	if c.retest && c.tier == "" && (c.results["compiler"].status == pass || c.results["compiler"].status == review && c.slowTests) {
		// THE COMPILER STEP'S WEIGHTS, re-recorded from the run whose verdicts
		// this accept uses: its compiler step passed, so every test ran and
		// was timed (groups.go). Under -retime, which needs -timing and so runs
		// no compiler step, this copied a stale file
		if b, err := os.ReadFile(filepath.Join(c.work, c.observedTimes())); err == nil {
			_ = os.WriteFile(filepath.Join(c.root, "gauntlet", "check", "testtimes.txt"), b, 0o644)
		}
	}
	fmt.Printf("\n── accept: the baseline is this run's emission; logged in %s/ACCEPTED.md\n", c.baseRel())
	what := fmt.Sprintf("ACCEPTED %d change(s)", len(c.changes))
	if len(c.fast) > 0 {
		what += fmt.Sprintf(" and %d faster compile(s)", len(c.fast))
	}
	if len(c.slow) > 0 {
		what += fmt.Sprintf(" and %d slower compile(s)", len(c.slow))
	}
	if len(c.cleared) > 0 {
		what += fmt.Sprintf(", %d compile-time entr(ies) corrected", len(c.cleared))
	}
	if c.noBaseline {
		what = "ACCEPTED as the initial baseline"
	} else if c.noTimeBaseline && len(c.changes) == 0 {
		what = "ACCEPTED the initial compile-time baseline"
	}
	c.results[es] = result{status: pass, detail: what + " — " + c.summary}
}

// command runs one external step, logs everything it prints to .check/logs, and
// shows the tail of the log when it fails.
func (c *checker) command(name, dir string, argv ...string) result {
	return c.commandIn(nil, name, dir, argv...)
}

// commandIn is command in an environment, or in this one where env is nil.
func (c *checker) commandIn(env []string, name, dir string, argv ...string) result {
	logPath := filepath.Join(c.work, "logs", name+".log")
	var out bytes.Buffer
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	_ = os.WriteFile(logPath, out.Bytes(), 0o644)
	rel, _ := filepath.Rel(c.root, logPath)
	if err != nil {
		return result{status: fail, detail: fmt.Sprintf("%v — %s", err, filepath.ToSlash(rel)), log: tail(out.String(), 30)}
	}
	return result{status: pass, detail: filepath.ToSlash(rel)}
}

// WHAT IS PROVEN IS RUN (readers-2026-12-10). The check is a function of the tree that compiles each program once and lets
// every observer read that compile: the emission step's `gen -claims` writes each compile's proven functions, and so do the
// book's files, compiled here on the targets gauntlet/check/book-outcomes.txt names and held to its outcomes, which no other
// step reads. Each target's functions are then run over ℤ in a process of its own (eval/gate_test.go). This was ADR 0207's
// gate, which compiled everything a second time, one program at a time, to compare it with the baseline while the compiler
// was rewritten; the emission step compares every program, and the gate's list of differences (eval.txt) had become empty.
func (c *checker) evalGate() result {
	if !c.emissionRan {
		return result{status: skip, detail: "needs the emission sweep"}
	}
	dir := claimsDir(c.work)
	var index strings.Builder
	seen := map[string]bool{}
	for _, o := range c.emitted {
		fmt.Fprintf(&index, "%s\t%s\t%s\n", emittedName(o.Source, o.Target)+".claims", o.Source, o.Target)
		seen[o.Target] = true
	}
	// the book's files, each compiled once, four at a time beside the compiler step
	gen := filepath.Join(c.work, "bin", "gen")
	if runtime.GOOS == "windows" {
		gen += ".exe"
	}
	text, err := os.ReadFile(filepath.Join(c.root, "gauntlet", "check", "book-outcomes.txt"))
	if err != nil {
		return result{status: fail, detail: err.Error()}
	}
	type bookJob struct {
		target, src string
		emitted     bool
	}
	var jobs []bookJob
	for _, l := range strings.Split(strings.TrimSpace(string(text)), "\n") {
		w := strings.SplitN(l, "\t", 4)
		if len(w) >= 3 {
			jobs = append(jobs, bookJob{w[0], w[1], w[2] == "0"})
		}
	}
	if len(jobs) < 100 {
		return result{status: fail, detail: fmt.Sprintf("book-outcomes.txt names %d compiles: the book is read by nothing", len(jobs))}
	}
	book := filepath.Join(dir, "book")
	if err := os.MkdirAll(book, 0o755); err != nil {
		return result{status: fail, detail: err.Error()}
	}
	diffs := make([]string, len(jobs))
	names := make([]string, len(jobs))
	work := make(chan int)
	var bw sync.WaitGroup
	// EACH BOOK COMPILE BY ITS INPUTS (sweepmemo.go): a compile is the sweep's kind, keyed as the sweep's runs are, and its exit, its
	// message and its claims kept where it compiled or was refused
	reads := c.memoized() && !c.timing
	sm := c.newSweepMemo(gen)
	bookMemo := c.newItemMemo("evalbook", reads)
	for w := 0; w < 4; w++ {
		bw.Add(1)
		go func() {
			defer bw.Done()
			for i := range work {
				j := jobs[i]
				name := strings.ReplaceAll(strings.TrimSuffix(j.src, ".oro"), "/", "_") + "." + j.target
				names[i] = filepath.ToSlash(filepath.Join("book", name+".claims"))
				claims := filepath.Join(book, name+".claims")
				k := ""
				if sm != nil {
					k = bookMemo.key(sm.key(j.src, j.target+"#book", false))
				}
				var it bookCompile
				code, errText := 0, ""
				if k != "" && bookMemo.recall(k, &it) && (!it.Claims || copyFile(filepath.Join(bookMemo.dir, k+".claims"), claims) == nil) {
					code, errText = it.Code, it.Stderr
				} else {
					os.Remove(claims)
					cmd := exec.Command(gen, genArgs(j.src, j.target, filepath.Join(book, name+".out"), "-claims", claims)...)
					cmd.Dir = c.root
					var stderr bytes.Buffer
					cmd.Stderr = &stderr
					err := cmd.Run()
					if err != nil {
						code = -1
						if cmd.ProcessState != nil {
							code = cmd.ProcessState.ExitCode()
						}
					}
					errText = stderr.String()
					if k != "" && (code == 0 || code == 1) {
						_, statErr := os.Stat(claims)
						kept := bookCompile{Code: code, Stderr: errText, Claims: statErr == nil}
						if !kept.Claims || copyFile(claims, filepath.Join(bookMemo.dir, k+".claims")) == nil {
							bookMemo.store(k, kept)
						}
					}
				}
				last := strings.TrimSpace(errText)
				if k := strings.LastIndex(last, "\n"); k >= 0 {
					last = last[k+1:]
				}
				switch {
				case code != 0 && code != 1: // a refusal is 1; a crash is no outcome, refused or not
					// its whole text is kept, and its first line shown: what died is said there, and the last is the end of a stack (sieve-2026-12-13)
					log := filepath.Join(c.work, "logs", "eval-crash-"+name+".log")
					if err := os.WriteFile(log, []byte(errText), 0o644); err != nil {
						log = err.Error()
					}
					first, _, _ := strings.Cut(strings.TrimSpace(errText), "\n")
					diffs[i] = fmt.Sprintf("%s on %s crashed (exit %d): %s — %s", j.src, j.target, code, first, filepath.ToSlash(log))
				case code == 1 && j.emitted:
					diffs[i] = fmt.Sprintf("%s on %s is refused, and the book has it emitted: %s", j.src, j.target, last)
				case code == 0 && !j.emitted:
					diffs[i] = fmt.Sprintf("%s on %s is emitted, and the book has it refused", j.src, j.target)
				}
			}
		}()
	}
	for i := range jobs {
		work <- i
	}
	close(work)
	bw.Wait()
	bookMemo.trim()
	var bad []string
	for i, d := range diffs {
		if d != "" {
			bad = append(bad, d)
		}
		fmt.Fprintf(&index, "%s\t%s\t%s\n", names[i], jobs[i].src, jobs[i].target)
		seen[jobs[i].target] = true
	}
	if len(bad) > 0 {
		return result{status: fail, detail: fmt.Sprintf("%d of the book's %d compiles are not its outcomes", len(bad), len(jobs)), log: strings.Join(bad, "\n")}
	}
	// THE GATE'S FACTORS: a claims file that held under its key, the gate's code and its own text, is left out of the index; a
	// target with none left runs no gate (its test refuses an index that names nothing for it)
	gate := c.newItemMemo("gate", reads)
	var kept strings.Builder
	keysOf := map[string][]string{}
	left := map[string]int{}
	for _, row := range strings.Split(strings.TrimRight(index.String(), "\n"), "\n") {
		f := strings.Split(row, "\t")
		if len(f) != 3 {
			continue
		}
		text, _ := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f[0])))
		k := gate.key(f[2], string(text))
		var held bool
		if gate.recall(k, &held) {
			continue
		}
		keysOf[f[2]] = append(keysOf[f[2]], k)
		left[f[2]]++
		kept.WriteString(row + "\n")
	}
	indexPath := filepath.Join(dir, "index.tsv")
	if err := os.WriteFile(indexPath, []byte(kept.String()), 0o644); err != nil {
		return result{status: fail, detail: err.Error()}
	}
	var targets []string
	for _, t := range []string{"go", "java", "browser", "windows"} {
		if seen[t] && left[t] > 0 {
			targets = append(targets, t)
		}
	}
	rs := make([]result, len(targets))
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer c.pool.take(gateClaim)()
			logPath := filepath.Join(c.work, "logs", "eval-"+t+".log")
			var out bytes.Buffer
			cmd := exec.Command("go", "test", "./eval", "-run", "TestGate", "-count=1", "-timeout", "90m", "-v")
			cmd.Dir = c.root
			cmd.Env = append(os.Environ(), "ORO_GATE="+t, "ORO_CLAIMS="+indexPath, "GOMEMLIMIT=1700MiB")
			cmd.Stdout, cmd.Stderr = &out, &out
			err := cmd.Run()
			_ = os.WriteFile(logPath, out.Bytes(), 0o644)
			rel, _ := filepath.Rel(c.root, logPath)
			if err != nil {
				rs[i] = result{status: fail, detail: fmt.Sprintf("%s: %v — %s", t, err, filepath.ToSlash(rel)), log: tail(out.String(), 30)}
				return
			}
			for _, k := range keysOf[t] {
				gate.store(k, true)
			}
			rs[i] = result{status: pass, detail: filepath.ToSlash(rel)}
		}()
	}
	wg.Wait()
	gate.trim()
	if len(targets) == 0 {
		return result{status: pass, detail: "every claims file held under its key before; nothing to run"}
	}
	var details []string
	for _, r := range rs {
		if r.status != pass {
			return r
		}
		details = append(details, r.detail)
	}
	return result{status: pass, detail: strings.Join(details, ", ")}
}

func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	for i, l := range lines {
		lines[i] = "   │ " + l
	}
	return strings.Join(lines, "\n")
}

func stepSet(list string) (map[string]bool, error) {
	known := map[string]bool{}
	for _, s := range stepNames {
		known[s] = true
	}
	set := map[string]bool{}
	for _, s := range strings.Split(list, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if !known[s] {
			return nil, fmt.Errorf("no step named %q (steps: %s)", s, strings.Join(stepNames, ", "))
		}
		set[s] = true
	}
	return set, nil
}

// repoRoot walks up from the working directory to the go.mod that declares
// module github.com/hamzamez/oroboros.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		f, err := os.Open(filepath.Join(dir, "go.mod"))
		if err == nil {
			sc := bufio.NewScanner(f)
			isRoot := sc.Scan() && strings.TrimSpace(sc.Text()) == "module github.com/hamzamez/oroboros"
			f.Close()
			if isRoot {
				return dir, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("not inside the oroboros repository (no go.mod declaring module github.com/hamzamez/oroboros)")
		}
		dir = parent
	}
}

// timingJobs is -timing's sweep (hamza, 2026-12-11, by the algebra, set-aside-2026-12-10 §1): a compile's time is a function of
// the compile, so its measurement holds the rest fixed, and with the instance store off a sweep of more compiles at once loads the
// machine itself, the gate then judging the machine (1.69× at 12, "not quiet", its pairs 1.00×; 0.51× at 4, timing-2026-12-10).
// Four is the largest number at which the sweep and the pairs agree here. The plain check keeps its concurrency: it only notes.
const timingJobs = 4

// sweepJobsFor is the sweep's concurrency: -jobs where it is given, else timingJobs under -timing, else n, the machine's.
func sweepJobsFor(timing, set bool, n int) int {
	if timing && !set {
		return timingJobs
	}
	return n
}

// formatted is gofmt over the module's own Go files: what `go vet` does not judge, and what CLAUDE.md reads `gofmt -l` for. A
// file of another module (the gauntlet's, an experiment's, each with its own go.mod) is that module's. emit/segment.go was
// unformatted for a day with every check passing (targetforms-2026-12-11).
func (c *checker) formatted() result {
	out, err := exec.Command("git", "-C", c.root, "ls-files", "*.go").Output()
	if err != nil {
		return result{status: fail, detail: fmt.Sprintf("git ls-files: %v", err)}
	}
	var files []string
	for _, f := range strings.Fields(string(out)) {
		// a testdata directory is data, as the go tool has it: the emission baseline's Go is the compiler's output, kept
		// byte for byte
		if !inOtherModule(c.root, f) && !strings.Contains("/"+f, "/testdata/") {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		return result{status: fail, detail: "no Go file is tracked, so nothing is formatted"}
	}
	bad := unformatted(c.root, files)
	if len(bad) > 0 {
		return result{status: fail, detail: fmt.Sprintf("%d file(s) not gofmt'd: %s", len(bad), strings.Join(bad, ", "))}
	}
	return result{status: pass, detail: fmt.Sprintf("go vet; gofmt over %d files", len(files))}
}

// unformatted is the files gofmt -l lists, in batches the command line holds.
func unformatted(root string, files []string) []string {
	var bad []string
	for i := 0; i < len(files); i += 200 {
		j := min(i+200, len(files))
		cmd := exec.Command("gofmt", append([]string{"-l"}, files[i:j]...)...)
		cmd.Dir = root
		out, _ := cmd.Output()
		bad = append(bad, strings.Fields(string(out))...)
	}
	return bad
}

// inOtherModule says a file lies under a directory, below the root, that holds a go.mod of its own.
func inOtherModule(root, file string) bool {
	for d := filepath.Dir(filepath.FromSlash(file)); d != "." && d != string(filepath.Separator); d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(root, d, "go.mod")); err == nil {
			return true
		}
	}
	return false
}

// sweepBesideLeast is the budget below which the sweep runs alone first, as before: starting every step at once builds each
// step's binaries together, twenty go and compile processes that no claim counts, and a budget of 3 GB ended there
// (checktrim-2026-12-18).
const sweepBesideLeast = 8 * gigabyte

// sweepClaim is what the sweep beside the other steps claims of the memory budget: its compiles, one a core, each a gen of up to
// a gigabyte (memory.go's stepClaims for the rest).
const sweepClaim = 3 * gigabyte

// bookCompile is a book file's compile, kept by the eval step's memo: its exit, its message, and whether it wrote claims.
type bookCompile struct {
	Code   int
	Stderr string
	Claims bool
}

// memoized is whether a step may take from the memos inside it: a run from scratch takes none, nor one that continues it.
func (c *checker) memoized() bool { return c.incremental && !c.resuming }

// acceptReuses is whether an accept reuses the last run's verdicts: a run asked from scratch (scratchWhy said) reuses none.
func acceptReuses(accept string, hashed bool, scratchWhy string) bool {
	return accept != "" && hashed && (scratchWhy == "" || PlantAcceptReusesUnderFull)
}

// PlantAcceptReusesUnderFull reuses the last run's verdicts under -full -accept, as before (TestAnAcceptFromScratchReusesNothing).
var PlantAcceptReusesUnderFull bool
