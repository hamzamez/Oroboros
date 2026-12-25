package main

import (
	"archive/tar"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// A SUSPECT IS TIMED AGAINST THE BASELINE'S OWN BINARY, PAIRED — compiletime-2026-09-25.
//
// The sweep compares this run's CPU time with a number recorded on another day,
// under whatever else the machine was doing then. On a hybrid machine that is
// not one quantity (compiletime-2026-09-25):
//
//   - the same compile of freq costs 1.6x the CPU on an E-core as on a P-core,
//     and which one it gets depends on the rest of the machine's load;
//   - Go's collector runs idle mark workers on every idle P, so a GC-heavy
//     compile's CPU time also grows with how many cores happen to be idle.
//
// Under a neighbour's load both moved at once and freq read 1.63x the baseline
// in two consecutive sweeps, with a serial measurement of the same binaries
// identical. A second sweep cannot clear that, because it samples the same
// afternoon. A PAIRED measurement can: the baseline's binary and this one,
// alternating, serially, so that whatever the machine is doing it does to both,
// and the rule is applied to the ratio of the two minima.
//
// Serial alone is not enough: freq costs 0.68x its sweep time serially, so a
// serial time held against the SWEEP baseline would let a 1.47x regression
// through the 1.5 rule. Only a pair compares like with like.
//
// THE BASELINE'S BINARY is gen built from the commit that last wrote THE
// SUSPECT'S LINE of compiletime.txt — the commit whose compiler that number is
// of — in a tree extracted from it, where it reads its own target files and its
// own sources. A number is an entry's, so its commit is: read off the file's
// last commit, an accept that only added a new case's lines moved it for every
// entry, and a suspect was paired against the compiler under judgement, "0
// confirmed" of itself (timing-2026-12-12).

// pairRounds is how many (baseline, this) pairs are timed at most; the estimate
// for each side is the minimum, as everywhere else in this gate.
const pairRounds = 3

// pinnedAgreement is how close two rounds' ratios must be for a PINNED pair to
// stop after them. Four pinned rounds of big-bits lay within 0.2%, so 2% is a
// disturbance's width and not the measurement's (affinity.go).
const pinnedAgreement = 0.02

// pairEnv is the environment of a paired compile. gen is single-threaded, so one
// P changes how its collector is scheduled and not what it computes, and the
// idle mark workers that soak up otherwise idle cores are gone: CPU time is the
// compile's work (freq on Go: 12.3 s at GOMAXPROCS=1 against 17-19 s at 16).
//
// THE STORE OFF (hamza, 2026-12-10, set-aside-2026-12-09 §3): a target's instances are stored once a machine (ir/instcache.go),
// a memo of t(c) across processes, the machine's state and not the compiler's. A warm sweep measures its lookups and hides a
// regression in any instance it answers; a cold one measures its writes, contended. So a compile -timing judges, swept or
// paired, runs with ORO_NOCACHE=1, as the table was recorded before the store; the plain check keeps the store.
var pairEnv = []string{"GOMAXPROCS=1", noStore}

// noStore turns the instance store off in a compile -timing judges.
const noStore = "ORO_NOCACHE=1"

// sweepEnv is a sweep's compile's environment: the store off where -timing judges it, the process's own otherwise.
func sweepEnv(timing bool) []string {
	if !timing {
		// RESOLUTION ON THE TREES, COMPARED ON EVERY COMPILE (frontend-research step 3): gen prints a definition whose tree
		// and term resolve to different global names, and the sweep compares its output with the baseline's, so any
		// difference is the emission step's to see. Off under -timing, which measures the compile alone.
		// and every compile's states are named and kept (spec/states.md), one that is not a refusal the baseline does not have
		return append(os.Environ(), treeCompare, statesKept, hostsRun)
	}
	return append(os.Environ(), noStore)
}

// treeCompare has gen resolve each definition's tree beside its term (ORO_TREECOMPARE).
const treeCompare = "ORO_TREECOMPARE=1"

// statesKept has each compile name what its statements read and make, and check the order the passes leave by it.
const statesKept = "ORO_STATES=1"

// hostsRun has each function of a compile run against eight hosts that promise no more than their declarations say, the second judge of the order of
// things (spec/states.md §7): one that a run stops is a refusal the baseline does not have. The note on compile time is of a compile with it on.
const hostsRun = "ORO_RUN=8"

// pairTimer times one compile: the gen binary, the tree it runs in, the source
// and target. It is a variable so the decision can be tested without a compiler.
type pairTimer func(gen, root string, key timeKey) (time.Duration, error)

// pairedSide is the minimum of each side over the rounds.
type pairedSide struct{ base, now time.Duration }

// pairedTimes alternates the baseline's binary and this one over the suspects,
// round by round, and keeps each side's minimum. agree, when it is not nil, is how
// close two consecutive rounds' ratios must be for that compile to stop: it reads
// the pair's state at each round, so a pin that fails takes every round after it.
func pairedTimes(run pairTimer, baseGen, baseRoot, gen, root string, keys []timeKey, rounds int, agree func() float64) (map[timeKey]pairedSide, error) {
	out := map[timeKey]pairedSide{}
	last := map[timeKey]float64{}
	settled := map[timeKey]bool{}
	for r := 0; r < rounds; r++ {
		for _, k := range keys {
			if settled[k] {
				continue
			}
			b, err := run(baseGen, baseRoot, k)
			if err != nil {
				return nil, fmt.Errorf("the baseline's binary on %s: %v", k, err)
			}
			n, err := run(gen, root, k)
			if err != nil {
				return nil, fmt.Errorf("this binary on %s: %v", k, err)
			}
			p, seen := out[k]
			if !seen || b < p.base {
				p.base = b
			}
			if !seen || n < p.now {
				p.now = n
			}
			out[k] = p
			if b > 0 {
				ratio := float64(n) / float64(b)
				if q, ok := last[k]; ok && agree != nil && agree() > 0 && math.Abs(ratio/q-1) <= agree() {
					settled[k] = true
				}
				last[k] = ratio
			}
		}
	}
	return out, nil
}

// pairedVerdict applies the rule to each suspect's pair: those still slower are
// kept, with the paired ratio; the rest are cleared.
func pairedVerdict(suspects []slowCompile, pairs map[timeKey]pairedSide) (kept, cleared []slowCompile) {
	for _, s := range suspects {
		p, ok := pairs[s.key]
		if !ok {
			kept = append(kept, s)
			continue
		}
		s.pairBase, s.pairNow = p.base, p.now
		if len(slower(map[timeKey]time.Duration{s.key: p.base}, map[timeKey]time.Duration{s.key: p.now})) > 0 {
			kept = append(kept, s)
		} else {
			cleared = append(cleared, s)
		}
	}
	return kept, cleared
}

// entryCommits is the commit that last wrote each entry's line of base's compiletime.txt. A
// baseline with uncommitted changes has no binary to pair against.
func entryCommits(root, base string) (map[timeKey]string, error) {
	file := base + "/compiletime.txt"
	st, err := exec.Command("git", "-C", root, "status", "--porcelain", "--", file).Output()
	if err != nil {
		return nil, fmt.Errorf("git status: %v", err)
	}
	if len(strings.TrimSpace(string(st))) > 0 {
		return nil, fmt.Errorf("%s has uncommitted changes, so no commit holds its compiler", file)
	}
	out, err := exec.Command("git", "-C", root, "blame", "-l", "-s", "--root", "HEAD", "--", file).Output()
	if err != nil {
		return nil, fmt.Errorf("git blame: %v", err)
	}
	m := map[timeKey]string{}
	for _, line := range strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n") {
		head, text, ok := strings.Cut(line, ") ") // `<commit> <line>) <text>`
		if !ok || strings.HasPrefix(text, "#") {
			continue
		}
		h, f := strings.Fields(head), strings.Fields(text)
		if len(h) == 0 || len(f) < 3 {
			continue
		}
		m[timeKey{f[0], f[1]}] = h[0]
	}
	if len(m) == 0 {
		return nil, fmt.Errorf("%s was never committed", file)
	}
	return m, nil
}

// extractCommit writes the tree of commit into dir, from `git archive`: no
// worktree, so nothing in .git changes.
func extractCommit(root, commit, dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return extractTar(exec.Command("git", "-C", root, "archive", "--format=tar", commit), dir)
}

// extractTar writes the tar that cmd prints into dir.
func extractTar(cmd *exec.Cmd, dir string) error {
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	// THE PIPE IS DRAINED BEFORE Wait, on every path. The tar reader stops at
	// the end-of-archive marker, but git pads the archive to a 10 KiB record
	// and blocks writing the rest into a pipe nobody reads; Wait then waits for
	// git forever. os/exec says as much ("it is incorrect to call Wait before
	// all reads from the pipe have completed"), and Windows' small pipe buffer
	// made it happen: `check` sat idle for 53 minutes with every file already
	// extracted (irstep4b-2026-09-26).
	defer func() {
		io.Copy(io.Discard, pipe)
		cmd.Wait()
	}()
	tr := tar.NewReader(pipe)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		p := filepath.Join(dir, filepath.FromSlash(h.Name))
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(p, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return err
			}
			f, err := os.Create(p)
			if err != nil {
				return err
			}
			_, err = io.Copy(f, tr)
			f.Close()
			if err != nil {
				return err
			}
		}
	}
	if _, err := io.Copy(io.Discard, pipe); err != nil {
		return err
	}
	return cmd.Wait()
}

// timeCompile is the real pairTimer: one gen process, serially, with pairEnv.
func (c *checker) timeCompile(gen, root string, key timeKey) (time.Duration, error) {
	first := ""
	if b, err := os.ReadFile(filepath.Join(root, key.source)); err == nil {
		first, _, _ = strings.Cut(string(b), "\n")
	} else {
		return 0, err
	}
	var args []string
	if needsChecked(key.source, first) {
		args = append(args, "-checked")
	}
	out := filepath.Join(c.work, "paired", emittedName(key.source, key.target))
	if c.oldCommands[gen] { // a compiler of before cmd/oro's commands (ADR 0259), the baseline's
		args = append(args, key.source, key.target, out)
	} else {
		args = genArgs(key.source, key.target, out, args...)
	}
	cmd := exec.Command(gen, args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), pairEnv...)
	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("did not run: %v", err)
	}
	// ONE CORE FOR BOTH SIDES (affinity.go). A pin that fails leaves a pair the
	// old kind: it is noted, and it takes all of its rounds.
	if c.pairCPU >= 0 {
		if err := pinProcess(cmd.Process.Pid, c.pairCPU); err != nil {
			c.pairCPU, c.pinNote = -1, "; unpinned: "+err.Error()
		}
	}
	_ = cmd.Wait() // a refusal costs time too, and the sweep has already judged the outcome
	if cmd.ProcessState == nil {
		return 0, fmt.Errorf("did not run")
	}
	return cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime(), nil
}

// pairSuspects times every suspect against the baseline's binary and returns
// the ones the pair confirms, the ones it clears, and a sentence for the note.
// When no pair can be made the suspects stand, and the note says why.
func (c *checker) pairSuspects(suspects []slowCompile) (kept, cleared []slowCompile, note string) {
	var keys []timeKey
	for _, s := range suspects {
		keys = append(keys, s.key)
	}
	pairs, commits, why := c.pairMeasure(keys)
	if pairs == nil {
		return suspects, nil, why
	}
	kept, cleared = pairedVerdict(suspects, pairs)
	note = fmt.Sprintf("; paired serially, each against the compiler its number is of (%s)%s, %d confirmed",
		commits, c.pinNote, len(kept))
	for _, s := range cleared {
		note += fmt.Sprintf(", %s cleared at %.2fx paired", s.key, s.pairRatio())
	}
	return kept, cleared, note
}

// pairMeasure times keys on the baseline's binary and this one, each key on the compiler its own number is of. With no pair to
// be made it returns nil and a sentence saying why; a key no entry holds is left unpaired, and stands.
func (c *checker) pairMeasure(keys []timeKey) (pairs map[timeKey]pairedSide, commits, why string) {
	of, err := entryCommits(c.root, c.baseRel())
	if err != nil {
		return nil, "", "; not paired against the baseline's binary: " + err.Error()
	}
	by := map[string][]timeKey{}
	for _, k := range keys {
		if h := of[k]; h != "" {
			by[h] = append(by[h], k)
		}
	}
	var order []string
	for h := range by {
		order = append(order, h)
	}
	sort.Strings(order)
	gen := filepath.Join(c.work, "bin", "gen")
	if runtime.GOOS == "windows" {
		gen += ".exe"
	}
	if err := os.MkdirAll(filepath.Join(c.work, "paired"), 0o755); err != nil {
		return nil, "", "; not paired: " + err.Error()
	}
	c.pairCPU, c.pinNote = -1, "; unpinned: the system listed no processor"
	if cpu, ok := chooseCPU(systemCPUSets()); ok {
		c.pairCPU, c.pinNote = cpu, fmt.Sprintf(" on logical processor %d", cpu)
	}
	agree := func() float64 {
		if c.pairCPU < 0 {
			return 0
		}
		return pinnedAgreement
	}
	pairs = map[timeKey]pairedSide{}
	var said []string
	for _, commit := range order {
		ks := by[commit]
		sort.Slice(ks, func(i, j int) bool { return ks[i].String() < ks[j].String() })
		got, err := c.pairAt(commit, gen, ks, agree)
		if err != nil {
			// this commit's entries stand unpaired, the rest are still measured
			said = append(said, commit[:7]+" not paired: "+err.Error())
			continue
		}
		for k, p := range got {
			pairs[k] = p
		}
		said = append(said, fmt.Sprintf("%s for %d", commit[:7], len(ks)))
	}
	if len(pairs) == 0 {
		return nil, "", "; not paired: " + strings.Join(said, "; ")
	}
	return pairs, strings.Join(said, ", "), ""
}

// pairAt pairs keys against the compiler of one commit, built in its own tree.
func (c *checker) pairAt(commit, gen string, keys []timeKey, agree func() float64) (map[timeKey]pairedSide, error) {
	tb := time.Now()
	tree := filepath.Join(c.work, "baseline-tree")
	defer os.RemoveAll(tree)
	if err := extractCommit(c.root, commit, tree); err != nil {
		return nil, fmt.Errorf("extracting: %v", err)
	}
	baseGen := filepath.Join(c.work, "bin", "gen-baseline")
	if runtime.GOOS == "windows" {
		baseGen += ".exe"
	}
	if _, err := os.Stat(filepath.Join(tree, "library")); err != nil {
		if c.oldCommands == nil {
			c.oldCommands = map[string]bool{}
		}
		c.oldCommands[baseGen] = true
		build := exec.Command("go", "build", "-o", baseGen, "./cmd/gen")
		build.Dir = tree
		if out, err := build.CombinedOutput(); err != nil {
			return nil, fmt.Errorf("building gen: %v %s", err, strings.TrimSpace(string(out)))
		}
	} else if err := buildGenerator(tree, baseGen); err != nil {
		return nil, err
	}
	c.phases = append(c.phases, fmt.Sprintf("gen of %s extracted and built %s", commit[:7], time.Since(tb).Round(time.Second)))
	return pairedTimes(c.timeCompile, baseGen, tree, gen, c.root, keys, pairRounds, agree)
}

// pairedText is the pair's figure for a report line, or nothing if none was made.
func (s slowCompile) pairedText() string {
	if s.pairBase <= 0 && s.pairNow <= 0 {
		return ""
	}
	t := fmt.Sprintf("; paired %d → %d ms", s.pairBase/time.Millisecond, s.pairNow/time.Millisecond)
	if s.pairBase > 0 {
		t += fmt.Sprintf(", %.2fx", s.pairRatio())
	}
	return t
}
