package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A SKIP IS NO PASS in a run from scratch, and is one by day, where a test may leave what the merge asks.
func TestASkipIsNoPass(t *testing.T) {
	root := t.TempDir()
	for p, s := range map[string]string{
		"go.mod":                       "module skipcheck\n\ngo 1.22\n",
		"p/p.go":                       "package p\n",
		"p/p_test.go":                  "package p\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\nfunc TestB(t *testing.T) { t.Skip(\"no node\") }\nfunc TestBook(t *testing.T) { t.Skip(\"by hand\") }\n",
		"gauntlet/check/testtimes.txt": "skipcheck/p TestA 0\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old := compilerPackages
	compilerPackages = []string{"./p/"}
	defer func() { compilerPackages = old }()
	run := func(everything bool) result {
		t.Helper()
		c := &checker{root: root, work: filepath.Join(root, ".check"), testProcs: 1, everything: everything}
		_ = os.RemoveAll(c.work)
		if err := os.MkdirAll(filepath.Join(c.work, "logs"), 0o755); err != nil {
			t.Fatal(err)
		}
		c.packageRuns = map[string]bool{}
		r := c.compilerStep()
		if everything && r.status == fail == c.packageRuns["skipcheck/p"] {
			t.Errorf("the step is %s, and its package passed: %v", r.status, c.packageRuns)
		}
		return r
	}
	if r := run(true); r.status != fail || !strings.Contains(r.detail, "1 test(s) of a run from scratch were skipped") || !strings.Contains(r.detail, "p.TestB") {
		t.Errorf("from scratch: %s, %s", r.status, r.detail)
	}
	if r := run(false); r.status != pass {
		t.Errorf("by day: %s, %s", r.status, r.detail)
	}
	if !planted.Due(t) {
		return
	}
	PlantASkipPasses = true
	defer func() { PlantASkipPasses = false }()
	if r := run(true); r.status != pass {
		t.Errorf("planted: %s, %s", r.status, r.detail)
	}
}

// NOTHING IS ACCEPTED BESIDE A FAILURE: any step's.
func TestNothingIsAcceptedBesideAFailure(t *testing.T) {
	for _, step := range []string{"vet", "ir", "assemble", "gauntlet", "book", "endings", "tooling"} {
		rs := map[string]result{"compiler": {status: pass}, "emission": {status: review}, step: {status: fail}}
		if got := failedStep(rs); got != step {
			t.Errorf("%s failed: %q", step, got)
		}
	}
	if got := failedStep(map[string]result{"compiler": {status: pass}, "emission": {status: review}, "book": {status: skip}}); got != "" {
		t.Errorf("none failed: %q", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantAcceptBesideAFailure = true
	defer func() { PlantAcceptBesideAFailure = false }()
	if got := failedStep(map[string]result{"vet": {status: fail}}); got != "" {
		t.Errorf("planted: %q", got)
	}
}
