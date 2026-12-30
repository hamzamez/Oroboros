package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// THE EMISSION SWEEP, AND WHAT A BASELINE RECORDS.
//
// Every .oro file under examples/, lib/ and gauntlet/differential/cases/ is
// compiled for every target, and the OUTCOME is recorded whether it emits or
// not. The sweep this replaces deleted a file that failed to emit, so a program
// that STOPPED emitting simply vanished from the comparison; and it excluded
// examples/tally, which is how tally's refusal went unseen.
//
// An outcome is:
//   - whether the program emitted,
//   - the SHA-256 of what it emitted,
//   - every line the compiler printed: the notes, which carry the per-program
//     proof counts ("N of M integer operations bounded; K of L loops proven
//     terminating"), and, for a refusal, the refusal itself.
//
// So a weaker proof shows as a change in the notes before it shows as a
// refusal, a new refusal shows as a change of outcome, and a diagnostic that
// changed its wording shows too.

var targets = []struct{ name, ext string }{
	{"go", "go"}, {"browser", "mjs"}, {"java", "java"}, {"windows", "ll"},
}

type outcome struct {
	Source  string
	Target  string
	Emitted bool
	Hash    string   // hex SHA-256 of the emitted text; "" when refused
	Lines   []string // everything the compiler printed on stderr, normalised
	Died    bool     // the compiler ended without an answer (died): no outcome of the program
	Stopped bool     // and it was stopped, having taken compileLimit
	Yielded bool     // or was put aside for the memory it and what ran beside it held, to run again (putAside)

	// What the compile COST, which is not part of an outcome: outcomes.txt must
	// be byte-identical across runs, and a time never is. See compiletime.go.
	CPU  time.Duration // user + system time of the gen process
	Wall time.Duration
}

func (o outcome) key() string { return o.Source + " " + o.Target }

// emittedName is the file an outcome's text is stored under.
func emittedName(source, target string) string {
	stem := strings.ReplaceAll(strings.TrimSuffix(source, ".oro"), "/", "_")
	for _, t := range targets {
		if t.name == target {
			return stem + "." + target + "." + t.ext
		}
	}
	return stem + "." + target
}

// needsChecked says whether a source is compiled with -checked.
//
// Two sources of truth, and no guess. The differential runner builds every case
// with -checked (gauntlet/differential/run.go), so its cases are swept the same
// way. An example that needs it says so on its FIRST line, in the form four of
// them already use: "; BUILT WITH `-checked`".
func needsChecked(source string, firstLine string) bool {
	if strings.HasPrefix(source, "gauntlet/differential/cases/") {
		return true
	}
	return strings.Contains(firstLine, "BUILT WITH `-checked`")
}

func (c *checker) sources() ([]string, error) {
	var out []string
	for _, dir := range []string{"examples", "lib", "gauntlet/differential/cases"} {
		err := filepath.WalkDir(filepath.Join(c.root, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(p, ".oro") {
				rel, err := filepath.Rel(c.root, p)
				if err != nil {
					return err
				}
				out = append(out, filepath.ToSlash(rel))
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(out)
	return out, nil
}

// sweep compiles every source for every target into dir and returns the outcomes.
func (c *checker) sweep(dir string) ([]outcome, error) {
	if err := os.RemoveAll(dir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	if err := os.RemoveAll(irDir(c.work)); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(irDir(c.work), 0o755); err != nil {
		return nil, err
	}
	if err := os.RemoveAll(claimsDir(c.work)); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(claimsDir(c.work), 0o755); err != nil {
		return nil, err
	}
	gen := filepath.Join(c.work, "bin", "gen")
	if runtime.GOOS == "windows" {
		gen += ".exe"
	}
	if err := buildGenerator(c.root, gen); err != nil {
		return nil, err
	}
	srcs, err := c.sources()
	if err != nil {
		return nil, err
	}

	type job struct {
		i       int
		source  string
		target  string
		checked bool
	}
	var jobs []job
	for _, s := range srcs {
		first := ""
		if b, err := os.ReadFile(filepath.Join(c.root, s)); err == nil {
			first, _, _ = strings.Cut(string(b), "\n")
		}
		for _, t := range targets {
			jobs = append(jobs, job{len(jobs), s, t.name, needsChecked(s, first)})
		}
	}
	var memo *sweepMemo
	if !c.sweepUnmemoized {
		memo = c.newSweepMemo(gen)
	}
	since, reads := c.memoSince(time.Now())
	outs := make([]outcome, len(jobs))
	pool := func(is []int, n int) {
		work := make(chan job)
		var wg sync.WaitGroup
		for w := 0; w < max(1, n); w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := range work {
					files := c.runFiles(dir, j.source, j.target)
					var k string
					if memo != nil {
						k = memo.key(j.source, j.target, j.checked)
					}
					if reads {
						if o, ok := memo.recall(k, files, since); ok {
							outs[j.i] = o
							continue
						}
					}
					outs[j.i] = c.compile(gen, dir, j.source, j.target, j.checked)
					if memo != nil {
						memo.store(k, outs[j.i], files)
					}
				}
			}()
		}
		for _, i := range is {
			work <- jobs[i]
		}
		close(work)
		wg.Wait()
	}
	// NO TARGET STANDS BESIDE ANOTHER since `node` was archived (ADR 0223): a program the browser refuses, one that reads
	// files, is that refusal, and its JavaScript is no outcome
	all := make([]int, len(jobs))
	for i := range all {
		all[i] = i
	}
	pool(all, c.jobs)
	putAside(outs, c.jobs, pool)
	// A COMPILE THAT DIED IS NO REFUSAL (sweepdied-2026-12-22): killed for want of memory it says nothing of the program. Asked again alone, and one that dies twice is said to have, kept by no memo.
	for i, o := range outs {
		if !o.Died || o.Stopped { // one that never ends is not asked again
			continue
		}
		j, files := jobs[i], c.runFiles(dir, jobs[i].source, jobs[i].target)
		if outs[i] = c.compile(gen, dir, j.source, j.target, j.checked); outs[i].Died {
			outs[i].Lines = append([]string{"check: the compiler died twice, the second time alone; this is no refusal"}, outs[i].Lines...)
		} else if memo != nil {
			memo.store(memo.key(j.source, j.target, j.checked), outs[i], files)
		}
		c.sweepDied++
	}
	if memo != nil {
		memo.trim()
		c.sweepHits += memo.hits
	}
	return outs, nil
}

// putAside runs again what was stopped for the memory, half as many at once each time, down to one, which is not stopped. TEN COMPILES THAT GREW TOGETHER ENDED THE CHECK, after 13 minutes, where a test's group would have been put aside
// (2026-12-30): how many run at once is by what a compile holds as a rule, and a budget is what is free at the start. PlantYieldedKept.
func putAside(outs []outcome, n int, run func(is []int, n int)) {
	for {
		var is []int
		for i, o := range outs {
			if o.Yielded {
				is = append(is, i)
			}
		}
		if len(is) == 0 || PlantYieldedKept {
			return
		}
		n = max(1, n/2)
		fmt.Printf("── memory: %d compile(s) put aside for it run again, at most %d at once\n", len(is), n)
		run(is, n)
	}
}

// PlantYieldedKept leaves such a compile without an answer (TestACompilePutAsideRunsAgain).
var PlantYieldedKept bool

func (c *checker) compile(gen, dir, source, target string, checked bool) outcome {
	o := outcome{Source: source, Target: target}
	file := filepath.Join(dir, emittedName(source, target))
	var args []string
	if checked {
		args = append(args, "-checked")
	}
	args = append(args, "-ir", filepath.Join(irDir(c.work), irName(source, target)))
	args = append(args, "-claims", filepath.Join(claimsDir(c.work), emittedName(source, target)+".claims"))
	ctx, cancel := context.WithTimeout(context.Background(), compileLimit)
	defer cancel()
	cmd := exec.CommandContext(ctx, gen, genArgs(source, target, file, args...)...)
	cmd.Dir, cmd.WaitDelay = c.root, time.Second
	cmd.Env = sweepEnv(c.timing)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	start := time.Now()
	aside := yields.enter(cancel)
	err := cmd.Run()
	o.Yielded = yields.leave(aside) && err != nil
	o.Wall = time.Since(start)
	if cmd.ProcessState != nil {
		o.CPU = cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
	}
	o.Lines = normalise(stderr.String(), c.root, dir)
	if err != nil {
		_ = os.Remove(file)
		o.Stopped = !o.Yielded && ctx.Err() != nil && !PlantStoppedIsRefused
		o.Died = o.Stopped || o.Yielded || died(cmd.ProcessState)
		return o
	}
	text, rerr := os.ReadFile(file)
	if rerr != nil {
		o.Lines = append(o.Lines, "check: emitted file unreadable: "+rerr.Error())
		return o
	}
	sum := sha256.Sum256(text)
	o.Emitted, o.Hash = true, hex.EncodeToString(sum[:])
	return o
}

// compileLimit is how long one compile of the sweep may take: the longest, examples/text/expenses.oro on java, takes 4 to 7 minutes of a busy machine, and took more than 10 beside other work (2026-12-30). One that never ends had held a check for 37 minutes, and nothing said so (2026-12-25).
// PlantStoppedIsRefused reads one that was stopped by its exit code, which is a refusal's on Windows (TestACompileThatNeverEndsIsStopped).
var compileLimit = 20 * time.Minute

var PlantStoppedIsRefused bool

// silent names the runs whose compiler gave no answer: no baseline is made of them, whoever accepts it.
func silent(outs []outcome) error {
	var said []string
	for _, o := range outs {
		switch {
		case o.Stopped:
			said = append(said, fmt.Sprintf("%s: not done in %s, and stopped", o.key(), compileLimit))
		case o.Died:
			said = append(said, o.key()+": the compiler died twice")
		}
	}
	if len(said) == 0 {
		return nil
	}
	return fmt.Errorf("%d compile(s) gave no answer:\n%s", len(said), strings.Join(said, "\n"))
}

// died reports that the compiler ended without an answer: it was not started, or its exit code is neither 0, compiled, nor 1, refused; Go's runtime ends with 2 when it panics or finds no memory.
func died(s *os.ProcessState) bool {
	return !PlantDiedIsRefused && (s == nil || s.ExitCode() != 1)
}

// PlantDiedIsRefused reads a compile that died as one that was refused, as before: remembered, and said of the program at every sweep after (TestACompileThatDiedIsNoRefusal).
var PlantDiedIsRefused bool

// normalise makes compiler output comparable across machines and runs: line
// endings, trailing space, blank lines, and any absolute path of this checkout
// or of the work directory.
func normalise(s, root, work string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	for _, p := range []string{work, root} {
		for _, form := range []string{p, filepath.ToSlash(p)} {
			if form != "" {
				s = strings.ReplaceAll(s, form, "<root>")
			}
		}
	}
	var out []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimRight(l, " \t")
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// ---------------------------------------------------------------- the baseline

const outcomesHeader = `# gauntlet/check/outcomes.txt — written by "go run ./cmd/check -accept". Do not edit by hand.
# One block per source and target: "== SOURCE TARGET emitted HASH" or "== SOURCE TARGET refused",
# then every line the compiler printed. The emitted text itself is in gauntlet/check/testdata/emitted/.
`

func formatOutcomes(list []outcome) string {
	var b strings.Builder
	b.WriteString(outcomesHeader)
	for _, o := range sorted(list) {
		if o.Emitted {
			fmt.Fprintf(&b, "== %s %s emitted %s\n", o.Source, o.Target, o.Hash)
		} else {
			fmt.Fprintf(&b, "== %s %s refused\n", o.Source, o.Target)
		}
		for _, l := range o.Lines {
			b.WriteString("   " + l + "\n")
		}
	}
	return b.String()
}

func parseOutcomes(text string) ([]outcome, error) {
	var out []outcome
	for n, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		switch {
		case raw == "" || strings.HasPrefix(raw, "#"):
		case strings.HasPrefix(raw, "== "):
			f := strings.Fields(raw[3:])
			if len(f) < 3 {
				return nil, fmt.Errorf("outcomes.txt line %d: malformed header %q", n+1, raw)
			}
			o := outcome{Source: f[0], Target: f[1]}
			switch {
			case f[2] == "emitted" && len(f) == 4:
				o.Emitted, o.Hash = true, f[3]
			case f[2] == "refused" && len(f) == 3:
			default:
				return nil, fmt.Errorf("outcomes.txt line %d: malformed header %q", n+1, raw)
			}
			out = append(out, o)
		case strings.HasPrefix(raw, "   "):
			if len(out) == 0 {
				return nil, fmt.Errorf("outcomes.txt line %d: a line before any header", n+1)
			}
			out[len(out)-1].Lines = append(out[len(out)-1].Lines, raw[3:])
		default:
			return nil, fmt.Errorf("outcomes.txt line %d: unrecognised %q", n+1, raw)
		}
	}
	return out, nil
}

func sorted(list []outcome) []outcome {
	order := map[string]int{}
	for i, t := range targets {
		order[t.name] = i
	}
	cp := append([]outcome(nil), list...)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].Source != cp[j].Source {
			return cp[i].Source < cp[j].Source
		}
		return order[cp[i].Target] < order[cp[j].Target]
	})
	return cp
}

// ---------------------------------------------------------------- comparing

type changeKind string

const (
	textChanged  changeKind = "emitted text changed"
	textRenamed  changeKind = "emitted text renamed (α)" // α-equivalent to the baseline's (alpha.go): one program, no slower by its form
	notesChanged changeKind = "compiler output changed"
	nowRefused   changeKind = "now REFUSED"
	nowEmitted   changeKind = "now emits"
	added        changeKind = "new source"
	removed      changeKind = "source removed"
)

type change struct {
	key  string
	kind changeKind
	old  outcome
	new  outcome
}

// renamings counts the changes that are a renaming alone.
func renamings(cs []change) int {
	n := 0
	for _, c := range cs {
		if c.kind == textRenamed {
			n++
		}
	}
	return n
}

// compare lists every difference between two sweeps, in a total order, so two
// runs of the check on one tree print the same report.
func compare(old, new []outcome) []change {
	om, nm := map[string]outcome{}, map[string]outcome{}
	var keys []string
	for _, o := range old {
		om[o.key()] = o
		keys = append(keys, o.key())
	}
	for _, o := range new {
		if _, ok := om[o.key()]; !ok {
			keys = append(keys, o.key())
		}
		nm[o.key()] = o
	}
	sort.Strings(keys)
	var out []change
	for _, k := range keys {
		o, inOld := om[k]
		n, inNew := nm[k]
		switch {
		case !inOld:
			out = append(out, change{k, added, o, n})
		case !inNew:
			out = append(out, change{k, removed, o, n})
		case o.Emitted && !n.Emitted:
			out = append(out, change{k, nowRefused, o, n})
		case !o.Emitted && n.Emitted:
			out = append(out, change{k, nowEmitted, o, n})
		default:
			if o.Hash != n.Hash {
				out = append(out, change{k, textChanged, o, n})
			}
			if strings.Join(o.Lines, "\n") != strings.Join(n.Lines, "\n") {
				out = append(out, change{k, notesChanged, o, n})
			}
		}
	}
	return out
}

var proofRE = regexp.MustCompile(`(\d+) of (\d+) integer operations bounded; (\d+) of (\d+) loop\(s\) proven terminating`)

// proofTotals sums the proof counts every program's notes report.
func proofTotals(list []outcome) (bounded, ops, proven, loops int) {
	for _, o := range list {
		for _, l := range o.Lines {
			if m := proofRE.FindStringSubmatch(l); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				c, _ := strconv.Atoi(m[3])
				d, _ := strconv.Atoi(m[4])
				bounded, ops, proven, loops = bounded+a, ops+b, proven+c, loops+d
			}
		}
	}
	return
}

func countEmitted(list []outcome) (emitted, refused int) {
	for _, o := range list {
		if o.Emitted {
			emitted++
		} else {
			refused++
		}
	}
	return
}

// ---------------------------------------------------------------- the step

func (c *checker) emission() result {
	baseDir := filepath.Join(c.root, c.baseRel())
	newDir := filepath.Join(c.work, "emitted")
	t0 := time.Now()
	outs, err := c.sweep(newDir)
	if err != nil {
		return result{status: fail, detail: err.Error()}
	}
	c.phases = append(c.phases, fmt.Sprintf("sweep %s", time.Since(t0).Round(time.Second)))
	c.emissionRan, c.emitted = true, outs
	if err := os.WriteFile(filepath.Join(c.work, "outcomes.txt"), []byte(formatOutcomes(outs)), 0o644); err != nil {
		return result{status: fail, detail: err.Error()}
	}
	e, r := countEmitted(outs)
	b, ops, p, loops := proofTotals(outs)
	summary := fmt.Sprintf("%d runs: %d emitted, %d refused; %d of %d integer operations bounded, %d of %d loops proven",
		len(outs), e, r, b, ops, p, loops)
	if c.sweepDied > 0 {
		summary += fmt.Sprintf(" (%d compile(s) died and were asked again alone: is the machine short of memory?)", c.sweepDied)
	}
	if c.sweepHits > 0 {
		summary += fmt.Sprintf(" (%d of the runs read from the sweep's memo, their inputs unchanged)", c.sweepHits)
	}
	c.summary = summary
	if err := silent(outs); err != nil {
		return result{status: fail, detail: err.Error()}
	}
	if list, err := os.ReadFile(filepath.Join(baseDir, "refused.txt")); err == nil {
		if err := refusals(outs, string(list)); err != nil {
			return result{status: fail, detail: err.Error()}
		}
	}

	// COMPILE TIME, before the outcomes: it has to leave c.times set for -accept
	// whether or not an outcomes baseline exists yet.
	note, slow, err := c.compileTime(baseDir, outs)
	if err != nil {
		return result{status: fail, detail: err.Error()}
	}
	// WHERE THE STEP'S TIME WENT, phase by phase (differential-2026-11-13)
	note += "; the step's phases: " + strings.Join(c.phases, ", ")
	c.timeNote, c.slow = note, slow

	baseText, err := os.ReadFile(filepath.Join(baseDir, "outcomes.txt"))
	switch {
	case os.IsNotExist(err):
		c.noBaseline = true
		return result{status: review, detail: summary + " — no baseline yet; create one with -accept \"initial baseline\""}
	case err != nil:
		return result{status: fail, detail: err.Error()}
	}
	old, err := parseOutcomes(string(baseText))
	if err != nil {
		return result{status: fail, detail: err.Error()}
	}
	c.changes = compare(old, outs)
	// A RENAMING ALONE (alpha.go, rho-research §12): a text equal to the baseline's up to a bijection of its bound names is one
	// program, so the change is reported as such, and an accept of it needs no clock
	for i, ch := range c.changes {
		if ch.kind != textChanged {
			continue
		}
		name := emittedName(ch.new.Source, ch.new.Target)
		a, errA := os.ReadFile(filepath.Join(baseDir, "testdata", "emitted", name))
		b, errB := os.ReadFile(filepath.Join(newDir, name))
		if errA == nil && errB == nil && alphaEqual(name, string(a), string(b)) {
			c.changes[i].kind = textRenamed
		}
	}
	ob, oops, op, oloops := proofTotals(old)
	if ob != b || oops != ops || op != p || oloops != loops {
		fmt.Printf("   proof counts: %d of %d operations and %d of %d loops, against %d of %d and %d of %d in the baseline\n",
			b, ops, p, loops, ob, oops, op, oloops)
	}
	for _, ch := range c.changes {
		fmt.Printf("   %-24s %s\n", ch.kind, ch.key)
		if ch.kind == textChanged || ch.kind == textRenamed {
			name := emittedName(ch.new.Source, ch.new.Target)
			fmt.Printf("   %-24s git diff --no-index gauntlet/check/testdata/emitted/%s .check/emitted/%s\n", "", name, name)
		}
	}
	fmt.Printf("   %s\n", note)
	for _, s := range slow {
		fmt.Printf("   %-24s %s  %d → %d ms, %.2fx%s\n", "compiles SLOWER", s.key,
			s.base/time.Millisecond, s.now/time.Millisecond, s.ratio(), s.pairedText())
	}
	for _, s := range c.fast {
		fmt.Printf("   %-24s %s  %d → %d ms, %.2fx\n", "compiles faster", s.key,
			s.base/time.Millisecond, s.now/time.Millisecond, s.ratio())
	}
	var why []string
	if len(c.changes) > 0 {
		w := fmt.Sprintf("%d change(s) against the baseline", len(c.changes))
		if n := renamings(c.changes); n > 0 {
			w += fmt.Sprintf(", %d of them a renaming alone (α-equivalent: the same program, no slower by its form)", n)
		}
		why = append(why, w)
	}
	if c.medianMovedBy > 0 {
		why = append(why, fmt.Sprintf("the compiler moved the median compile %.2fx, paired (quiet.go)", c.medianMovedBy))
	} else if len(slow) > 0 {
		why = append(why, fmt.Sprintf("%d compile(s) slower than the baseline", len(slow)))
	}
	if c.noTimeBaseline {
		why = append(why, "no compile-time baseline yet")
	}
	if c.unquiet != "" {
		why = append(why, "the machine is not quiet, so compile time was not judged")
	}
	if len(why) > 0 {
		return result{status: review, detail: summary + " — " + strings.Join(why, "; ")}
	}
	return result{status: pass, detail: summary + " — byte-identical to the baseline; " + note}
}

// acceptBaseline makes this run's emission the committed baseline and appends
// the reason to the log.
func (c *checker) acceptBaseline(reason string, tooling status) error {
	baseDir := filepath.Join(c.root, c.baseRel())
	newDir := filepath.Join(c.work, "emitted")
	// Under testdata/, which the go tool never builds: the baseline holds one Go
	// file per program, all in `package main`, and `go vet ./...` read them as one
	// package with a hundred `GenMain`s.
	emittedDir := filepath.Join(baseDir, "testdata", "emitted")
	if err := os.RemoveAll(emittedDir); err != nil {
		return err
	}
	if err := os.MkdirAll(emittedDir, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(newDir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(newDir, e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(emittedDir, e.Name()), b, 0o644); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(baseDir, "outcomes.txt"), []byte(formatOutcomes(c.emitted)), 0o644); err != nil {
		return err
	}
	// THE COMPILE-TIME TABLE MOVES ONLY ON EVIDENCE (recordTimes). What a compile
	// does take from a sweep is the minimum of two: one sweep is an upper bound
	// under positive noise, and a baseline that happens to be slow HIDES a
	// regression (at the 1.21x measured between identical sweeps, a single slow
	// baseline would let freq's 1.67x through the 1.5 rule).
	// Without -timing, which alone judges them, no compile is run for its time and no entry is made of one: every program was compiled again at each accept, seven minutes, for a table nobody read
	// (stopped-2026-12-28). A program that is new has its entry from the next -timing accept.
	if c.timing || c.noTimeBaseline {
		if err := c.secondSweep(c.emitted); err != nil {
			return err
		}
	} else {
		c.times = knownTimes(c.timeBase, c.times)
	}
	recorded := recordTimes(c.timeBase, c.times, c.slow, c.cleared, c.fast, c.medDrift, c.retime)
	// THE CALIBRATION'S REFERENCE, recorded by a timing accept on a quiet machine
	if c.timing && c.unquiet == "" && c.calibration > 0 {
		if err := c.writeCalibration(c.calibration); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(baseDir, "compiletime.txt"), []byte(formatTimes(recorded)), 0o644); err != nil {
		return err
	}

	head := "unknown"
	if out, err := exec.Command("git", "-C", c.root, "rev-parse", "--short", "HEAD").Output(); err == nil {
		head = strings.TrimSpace(string(out))
	}
	if out, err := exec.Command("git", "-C", c.root, "status", "--porcelain").Output(); err == nil && len(out) > 0 {
		head += ", with uncommitted changes"
	}
	e, r := countEmitted(c.emitted)
	bnd, ops, p, loops := proofTotals(c.emitted)
	var b strings.Builder
	fmt.Fprintf(&b, "\n## %s — on %s\n\n**Reason:** %s\n\n", time.Now().UTC().Format("2006-01-02"), head, reason)
	fmt.Fprintf(&b, "%d runs: %d emitted, %d refused; %d of %d integer operations bounded, %d of %d loops proven. "+
		"compiler pass, %s pass, tooling %s.\n\n", len(c.emitted), e, r, bnd, ops, p, loops, c.differentialStep(), tooling)
	if c.noBaseline {
		b.WriteString("The initial baseline.\n")
	} else if len(c.changes) > 0 {
		fmt.Fprintf(&b, "%d change(s)", len(c.changes))
		if n := renamings(c.changes); n > 0 {
			fmt.Fprintf(&b, ", %d of them a renaming alone, α-equivalent to the baseline (alpha.go)", n)
		}
		b.WriteString(":\n\n")
		for _, ch := range c.changes {
			fmt.Fprintf(&b, "- %s — `%s`\n", ch.kind, ch.key)
		}
	}
	switch {
	case c.noTimeBaseline:
		b.WriteString("\nThe initial compile-time baseline, the minimum of two sweeps.\n")
	case c.retime && len(c.slow) == 0:
		fmt.Fprintf(&b, "\nThe compile-time baseline RE-RECORDED (-retime), the minimum of two sweeps — %s.\n", c.timeNote)
	case len(c.slow) > 0:
		fmt.Fprintf(&b, "\n%d compile(s) accepted SLOWER — %s:\n\n", len(c.slow), c.timeNote)
		for _, s := range c.slow {
			fmt.Fprintf(&b, "- `%s` %d → %d ms, %.2fx%s\n", s.key, s.base/time.Millisecond, s.now/time.Millisecond, s.ratio(), s.pairedText())
		}
	}
	if len(c.fast) > 0 {
		fmt.Fprintf(&b, "\n%d compile(s) recorded FASTER, each confirmed by a pair:\n\n", len(c.fast))
		for _, s := range c.fast {
			fmt.Fprintf(&b, "- `%s` %d → %d ms, %.2fx%s\n", s.key, s.base/time.Millisecond, recorded[s.key]/time.Millisecond, s.ratio(), s.pairedText())
		}
	}
	if len(c.cleared) > 0 {
		fmt.Fprintf(&b, "\n%d compile-time entr(ies) corrected, each cleared by a pair:\n\n", len(c.cleared))
		for _, s := range c.cleared {
			fmt.Fprintf(&b, "- `%s` %d → %d ms%s\n", s.key, s.base/time.Millisecond, recorded[s.key]/time.Millisecond, s.pairedText())
		}
	}
	logPath := filepath.Join(baseDir, "ACCEPTED.md")
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if fi, err := f.Stat(); err == nil && fi.Size() == 0 {
		if _, err := f.WriteString("# Accepted emission changes\n\nEvery change to the baseline in this directory, with its reason. " +
			"Written by `go run ./cmd/check -accept`; the rule is in [README.md](README.md).\n"); err != nil {
			return err
		}
	}
	_, err = f.WriteString(b.String())
	return err
}

// compilerCode is the linker's flags that write into a test program which compiler it holds, by the build ID of the command of the same tree, built at oro: what one of them proved, the others and the sweep read
// (ir.codeIs). PlantCodeUnsaid.
func compilerCode(root, oro string) ([]string, error) {
	if PlantCodeUnsaid {
		return nil, nil
	}
	if err := buildGenerator(root, oro); err != nil {
		return nil, err
	}
	id, err := exec.Command("go", "tool", "buildid", oro).Output()
	if err != nil {
		return nil, fmt.Errorf("the build ID of %s: %v", oro, err)
	}
	return []string{"-ldflags", "-X github.com/hamzamez/oroboros/ir.codeIs=" + strings.TrimSpace(string(id))}, nil
}

// PlantCodeUnsaid says none, and each test program keeps a store of its own (TestATestProgramReadsTheCommandsStore).
var PlantCodeUnsaid bool

// buildGenerator builds the compiler of this tree at gen: cmd/oro carrying no library (`-tags tree`), so that what it keeps by its own code (the instances) outlives an edit of `lib/`, and with no version control stamp: the sweep's memo
// keys each run on the generator's bytes (sweepmemo.go), and `go build` writes the commit and whether the tree is modified into every binary, so a commit or an edit of a
// Markdown file moved every key and the memo read nothing (checktrim-2026-12-18). PlantGeneratorStamped builds it stamped.
func buildGenerator(root, gen string) error {
	args := []string{"build", "-tags", "tree", "-buildvcs=false", "-o", gen, "./cmd/oro"}
	if PlantGeneratorStamped {
		args = []string{"build", "-tags", "tree", "-o", gen, "./cmd/oro"}
	}
	build := exec.Command("go", args...)
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("building cmd/oro: %v\n%s", err, out)
	}
	return nil
}

// genArgs asks the compiler of a tree, run at its root, for source's text on target in file: named and packaged as every recorded emission is.
func genArgs(source, target, file string, flags ...string) []string {
	args := []string{"gen", "-root=.", "-target=" + target, "-o=" + file}
	if !slices.Contains(flags, "-name") {
		args = append(args, "-name=")
	}
	if target == "go" && !slices.Contains(flags, "-package") {
		args = append(args, "-package=gauntlet")
	}
	return append(append(args, flags...), source)
}

// PlantGeneratorStamped builds the sweep's generator with Go's version control stamp, as before (TestTheGeneratorIsItsCodeAlone).
var PlantGeneratorStamped bool
