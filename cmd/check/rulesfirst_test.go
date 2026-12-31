package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// THE RULES ASKED FIRST ARE TESTS THERE ARE (rulesfirst.go): `go test -run` of a name no test has passes, so a rule renamed would be asked no more.
func TestTheRulesAskedFirstAreTests(t *testing.T) {
	t.Parallel()
	missing := func(pkg string, tests []string) (out []string) {
		files := testFiles(filepath.Join("..", ".."), "github.com/hamzamez/oroboros/"+strings.Trim(pkg, "./"))
		if len(files) == 0 {
			return tests
		}
		for _, n := range tests {
			if n != "." && files[n] == "" {
				out = append(out, n)
			}
		}
		return out
	}
	for pkg, tests := range rules {
		if m := missing(pkg, tests); len(m) > 0 {
			t.Errorf("%s has no test %v", pkg, m)
		}
	}
	if len(missing("./cmd/check/", []string{"TestNoSuchRule"})) == 0 {
		t.Error("a name no test has should be missing, so the test can fail")
	}
}

// A STOPPED GROUP GOES ON (groups.go): the tests that had reported keep their verdicts and are run once, and what ran when it was stopped runs again. A test of a module of three marks each start in a file; the second waits, its first time, until the group is stopped.
func TestAStoppedGroupGoesOn(t *testing.T) {
	root := t.TempDir()
	write := func(p, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	marks := filepath.Join(root, "marks.txt")
	write("go.mod", "module stopcheck\n\ngo 1.22\n")
	write("p/p.go", "package p\n")
	write("p/p_test.go", `package p

import (
	"os"
	"strings"
	"testing"
	"time"
)

func mark(s string) string {
	b, _ := os.ReadFile(os.Getenv("STOP_MARKS"))
	_ = os.WriteFile(os.Getenv("STOP_MARKS"), append(b, s...), 0o644)
	return string(b) + s
}

func TestA(t *testing.T) { mark("A") }
func TestB(t *testing.T) {
	if strings.Count(mark("B"), "B") == 1 {
		time.Sleep(time.Minute)
	}
}
func TestC(t *testing.T) { mark("C") }
`)
	write("gauntlet/check/testtimes.txt", "stopcheck/p TestA 0\nstopcheck/p TestB 1\nstopcheck/p TestC 0\n") // one group, all of them short
	t.Setenv("STOP_MARKS", marks)
	old := compilerPackages
	compilerPackages = []string{"./p/"}
	otherSteps["stopcheck/p"] = map[string]bool{"TestNone": true} // so that it is run by its list
	first := yields.enter(func() {})                              // a work alone is not stopped
	defer func() {
		compilerPackages = old
		delete(otherSteps, "stopcheck/p")
		yields.leave(first)
	}()
	run := func() (string, result, []string) {
		t.Helper()
		_ = os.Remove(marks)
		_ = os.RemoveAll(filepath.Join(root, ".check"))
		c := &checker{root: root, work: filepath.Join(root, ".check"), testProcs: 1}
		if err := os.MkdirAll(filepath.Join(c.work, "logs"), 0o755); err != nil {
			t.Fatal(err)
		}
		done := make(chan struct{})
		go func() { // stopped once, when B has begun
			for {
				select {
				case <-done:
					return
				case <-time.After(20 * time.Millisecond):
				}
				if b, _ := os.ReadFile(marks); strings.Contains(string(b), "B") {
					yields.yield()
					return
				}
			}
		}()
		r := c.compilerStep()
		close(done)
		b, _ := os.ReadFile(marks)
		var passed []string
		for n, ok := range c.testsPassed {
			if ok {
				passed = append(passed, n)
			}
		}
		slices.Sort(passed)
		return string(b), r, passed
	}
	got, r, passed := run()
	if got != "ABBC" || r.status != pass || len(passed) != 3 {
		t.Errorf("stopped in B, the group ran %q, its step %s (%s), and passed %v; want ABBC, all three", got, r.status, r.detail, passed)
	}
	if !planted.Due(t) {
		return
	}
	PlantStoppedGroupStartsOver = true
	defer func() { PlantStoppedGroupStartsOver = false }()
	if got, _, _ := run(); got == "ABBC" {
		t.Error("started over, the group should run A again, so the test can fail")
	}
}

// A TEST THAT WAS KILLED HAS NOT FAILED: a stopped group's stream as test2json ends it where the test's program is killed and test2json is not. A failed by its own word, and B was running.
func TestAKilledTestHasNotFailed(t *testing.T) {
	const stream = `{"Action":"run","Package":"p","Test":"TestA"}
{"Action":"output","Package":"p","Test":"TestA","Output":"--- FAIL: TestA (0.01s)\n"}
{"Action":"fail","Package":"p","Test":"TestA","Elapsed":0.01}
{"Action":"run","Package":"p","Test":"TestB"}
{"Action":"output","Package":"p","Test":"TestB","Output":"=== RUN   TestB\n"}
{"Action":"fail","Package":"p","Test":"TestB","Elapsed":0.4}
{"Action":"fail","Package":"p","Elapsed":0.5}
`
	left := func() []string {
		text, report := readTestJSON([]byte(stream))
		if len(report) != 2 {
			t.Fatalf("the stream says %d tests, want 2", len(report))
		}
		dropKilled(text, report)
		return unsaid(group{pkg: "p", tests: []string{"TestA", "TestB"}}, report)
	}
	if got := left(); !slices.Equal(got, []string{"TestB"}) {
		t.Errorf("run again: %v, want TestB", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantKilledIsFailed = true
	defer func() { PlantKilledIsFailed = false }()
	if got := left(); len(got) != 0 {
		t.Errorf("planted, %v is run again: the test cannot fail", got)
	}
}

// WHAT A GROUP SAYS WHILE IT IS STOPPED IS NO VERDICT: its tree is ended a process at a time, and a test whose program ended first says itself that it failed.
func TestWhatIsSaidWhileStoppingIsNoVerdict(t *testing.T) {
	const stream = `{"Time":"2026-12-26T09:00:00Z","Action":"output","Package":"p","Test":"TestA","Output":"--- FAIL: TestA (0.01s)\n"}
{"Time":"2026-12-26T09:00:00Z","Action":"fail","Package":"p","Test":"TestA","Elapsed":0.01}
{"Time":"2026-12-26T09:00:05Z","Action":"output","Package":"p","Test":"TestB","Output":"--- FAIL: TestB (0.40s)\n"}
{"Time":"2026-12-26T09:00:05Z","Action":"fail","Package":"p","Test":"TestB","Elapsed":0.4}
`
	left := func() []string {
		text, report := readTestJSON([]byte(stream))
		dropAfter(time.Date(2026, 12, 26, 9, 0, 4, 0, time.UTC), report)
		dropKilled(text, report)
		return unsaid(group{pkg: "p", tests: []string{"TestA", "TestB"}}, report)
	}
	if got := left(); !slices.Equal(got, []string{"TestB"}) {
		t.Errorf("run again: %v, want TestB, which spoke after the stop", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantSaidWhileStopping = true
	defer func() { PlantSaidWhileStopping = false }()
	if got := left(); len(got) != 0 {
		t.Errorf("planted, %v is run again: the test cannot fail", got)
	}
}

// THE BUDGET GROWS WITH WHAT IS FREE, and never falls.
func TestTheBudgetGrowsWithWhatIsFree(t *testing.T) {
	const total = 32 * gigabyte
	l := memoryBudget(total, 13*gigabyte) // 5
	ask := func(avail, held uint64) uint64 { return grown(l, total, avail*gigabyte, held*gigabyte) / gigabyte }
	if a, b, c := ask(16, 4), ask(9, 4), ask(2, 4); a != 12 || b != 5 || c != 5 {
		t.Errorf("of 16 free with 4 held %d, of 9 %d and of 2 %d; want 12, 5 and 5", a, b, c)
	}
	keptShare = keptAlone // nobody works at it: 17 free gave 9, and give 13
	alone := memoryBudget(total, 17*gigabyte) / gigabyte
	keptShare = keptWithUser
	if with := memoryBudget(total, 17*gigabyte) / gigabyte; alone != 13 || with != 9 {
		t.Errorf("of 17 free, %d where nobody works at the machine and %d where somebody does; want 13 and 9", alone, with)
	}
	if !planted.Due(t) {
		return
	}
	PlantBudgetFixed = true
	defer func() { PlantBudgetFixed = false }()
	if a := ask(16, 4); a != 5 {
		t.Errorf("planted, the budget is %d: the test cannot fail", a)
	}
}
