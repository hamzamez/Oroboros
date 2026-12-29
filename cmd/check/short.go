package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// WHAT A SHORT CHECK WOULD HAVE DONE, said by each full one (check.md §8, the fifth proposal; hamza, 2026-12-27: "I agree to the proposals in check.md"). A merge is to be decided by what the change can
// affect, and the rest asked at night; first, for a few batches, a full check says of each of its tests whether the short one would have run it, so what it would have missed is known and nothing is run
// twice to know it.
//
// gauntlet/check/when.txt says when each test is asked, a line a test: its package, its name, `merge`, `own` or `night`, and the files it is about. One it does not name is asked in each merge.
type when struct {
	tier string
	own  []string // a file, or a folder ending in /
}

const module = "github.com/hamzamez/oroboros/"

func readWhen(path string) (map[testKey]when, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := map[testKey]when{}
	for n, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) == 0 || f[0] == "#" {
			continue
		}
		if len(f) < 3 || f[2] != "merge" && f[2] != "own" && f[2] != "night" || f[2] == "own" && len(f) == 3 {
			return nil, fmt.Errorf("%s:%d: want PACKAGE TEST merge, or own or night and the files it is about: %s", filepath.Base(path), n+1, l)
		}
		out[testKey{module + f[0], f[1]}] = when{f[2], f[3:]}
	}
	return out, nil
}

// touched says one of w's files is among those that changed.
func (w when) touched(changed []string) bool {
	for _, f := range changed {
		for _, o := range w.own {
			if f == o || strings.HasSuffix(o, "/") && strings.HasPrefix(f, o) {
				return true
			}
		}
	}
	return false
}

// shortRuns says a short check runs test k: one of each merge, one whose own files changed, one written or edited in the change, and one that is about a program or a library file whose emitted code is not
// what it was, whatever changed it.
func shortRuns(k testKey, whens map[testKey]when, changed, emitted []string, edited func(testKey) bool) bool {
	w, said := whens[k]
	if !said || w.tier == "merge" || edited(k) || w.touched(changed) {
		return true
	}
	return !PlantShortReadsNoEmission && w.touched(emitted)
}

// PlantShortReadsNoEmission has the short check ask of files alone, and not of the code the compiler gives for them (TestAShortCheckRunsWhatAChangeAffects).
var PlantShortReadsNoEmission bool

// editedIn says of a test whether a test file that changed holds it.
func editedIn(root string, changed []string) func(testKey) bool {
	held := map[string]string{} // a package's changed test files together
	for _, f := range changed {
		if strings.HasSuffix(f, "_test.go") {
			if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f))); err == nil {
				held[module+filepath.ToSlash(filepath.Dir(f))] += string(b)
			}
		}
	}
	return func(k testKey) bool { return strings.Contains(held[k.pkg], "func "+k.test+"(") }
}

// seenTest is what a run found of a test.
type seenTest struct {
	seconds float64
	failed  bool
}

// shortSays is the line a full run ends with.
func shortSays(seen map[testKey]seenTest, runs func(testKey) bool) string {
	n, of, all := 0, 0.0, 0.0
	var missed []string
	for k, s := range seen {
		all += s.seconds
		if runs(k) {
			n++
			of += s.seconds
		} else if s.failed {
			missed = append(missed, strings.TrimPrefix(k.pkg, module)+"."+k.test)
		}
	}
	said := fmt.Sprintf("a short check would have run %d of these %d tests, %.0f of %.0f minutes of their own time", n, len(seen), of/60, all/60)
	if len(missed) == 0 {
		return said + ", and missed no failure"
	}
	sort.Strings(missed)
	return said + ", AND MISSED " + strings.Join(missed, ", ")
}

// shortRule is which tests a short check runs of this change; ok is false where that is not known, and every test is to run.
func (c *checker) shortRule() (runs func(testKey) bool, ok bool, err error) {
	whens, err := readWhen(filepath.Join(c.root, "gauntlet", "check", "when.txt"))
	if err != nil {
		return nil, false, err
	}
	changed, ok := c.sinceMain()
	if !ok || baseMoved(changed) {
		return nil, false, nil
	}
	// what the sweep found changed: a short run's sweep has run alone before any test does (main.go)
	var texts []string
	for _, ch := range c.changes {
		if ch.kind != textRenamed {
			texts = append(texts, strings.Fields(ch.key)[0])
		}
	}
	edited := editedIn(c.root, changed)
	return func(k testKey) bool { return shortRuns(k, whens, changed, texts, edited) }, true, nil
}

// baseMoved says the branch has accepted an emission of its own already: what changed is then not what differs from the baseline, and no test can be left out by it.
func baseMoved(changed []string) bool {
	return !PlantShortTrustsAMovedBase && slices.Contains(changed, "gauntlet/check/ACCEPTED.md")
}

// PlantShortTrustsAMovedBase leaves tests out by a baseline that is the branch's own (TestAShortCheckLeavesTheRestToTheNight).
var PlantShortTrustsAMovedBase bool

// sayShort prints what a short check would have done, where the tests ran and the table is there.
func (c *checker) sayShort() {
	if len(c.testsSeen) == 0 {
		return
	}
	runs, ok, err := c.shortRule()
	if err != nil && !os.IsNotExist(err) {
		fmt.Println("── short:", err)
	}
	if ok {
		fmt.Println("── short: " + shortSays(c.testsSeen, runs))
	}
}

// THE SHORT CHECK DECIDES A MERGE (hamza, 2026-12-29: "Yes to the short check"), three batches after it was first said beside the full one, where it missed no failure (short-2026-12-28). It is a run from scratch of every step; of
// the compiler's tests those the change does not reach are left to the night, whose run has them all. What code the compiler gives now is asked first, for which tests are reached is read from it.
//
// leaveToNight takes them from listed, and says which packages are then run by their lists.
func (c *checker) leaveToNight(listed map[string][]string, times map[testKey]float64) (byList map[string]bool, err error) {
	runs, ok, err := c.shortRule()
	if err != nil {
		return nil, err
	}
	if !ok {
		fmt.Println("── short: what the change reaches is not known, so every test runs")
		return map[string]bool{}, nil
	}
	left, of := 0, 0.0
	c.leftOf = without(listed, runs, func(k testKey) { left, of = left+1, of+times[k] })
	c.leftToNight = fmt.Sprintf("%d tests, %.0f minutes of their own time, are not reached by the change and are left to `-night`", left, of/60)
	return maps.Clone(c.leftOf), nil
}

// without takes from listed the tests that are not run, each told, and answers the packages that had one.
func without(listed map[string][]string, runs func(testKey) bool, tell func(testKey)) map[string]bool {
	had := map[string]bool{}
	for p, ts := range listed {
		var keep []string
		for _, t := range ts {
			if k := (testKey{p, t}); runs(k) {
				keep = append(keep, t)
			} else {
				had[p] = true
				tell(k)
			}
		}
		if listed[p] = keep; len(keep) == 0 {
			delete(listed, p)
		}
	}
	return had
}
