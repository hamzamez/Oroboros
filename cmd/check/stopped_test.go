package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// A RUN FROM SCRATCH THAT WAS STOPPED IS CONTINUED (stopped.go): what a group's tests and a step said before it stands under its key, a test that failed or was not reached runs, a file a package was seen to open is in its
// tests' keys, nothing is written once the tree moved, and a record written since is the one read.
func TestAStoppedRunIsContinued(t *testing.T) {
	const pkg = module + "ir"
	root := t.TempDir()
	git := exec.Command("git", "init", "-q")
	git.Dir = root
	if out, err := git.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, "a.oro"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// a run that began from the record on disk, found these, and was stopped; the edit was made while it ran
	stopped := func(resuming bool, prior runRecord, edit string, tests map[string]string) *checker {
		t.Helper()
		write("one")
		c := &checker{root: root, work: filepath.Join(root, ".check"), everything: true, resuming: resuming, incremental: resuming, prior: prior, results: map[string]result{},
			testKeys: map[string]string{pkg + " TestA": "A", pkg + " TestB": "B", pkg + " TestC": "C"}}
		if err := os.MkdirAll(c.work, 0o755); err != nil {
			t.Fatal(err)
		}
		k, err := c.treeKeys(false)
		if err != nil {
			t.Fatal(err)
		}
		c.keys = k
		onDisk, _ := c.readVerdict()
		c.saves(onDisk.When, false)
		defer c.saved()
		a := c.newAsked()
		a.odd[pkg] = map[string]bool{"a.oro": true}
		report := map[testKey]testEvent{}
		for n, act := range tests {
			report[testKey{pkg, n}] = testEvent{Action: act}
		}
		c.foundTests(a, report)
		c.foundStep("ir", result{status: pass, detail: "held"})
		c.foundStep("tooling", result{status: skip})
		c.foundStep("emission", result{status: pass})
		if edit != "" {
			write(edit)
		}
		c.save()
		return c
	}
	now := time.Now()
	yesterday := runRecord{When: "yesterday", Scratch: "then", Tests: map[string]string{pkg + " TestB": "B"}}
	fresh := func() *checker {
		t.Helper()
		c := &checker{root: root, work: filepath.Join(root, ".check")}
		_ = os.MkdirAll(c.work, 0o755)
		if err := c.writeVerdict(yesterday); err != nil {
			t.Fatal(err)
		}
		return stopped(false, yesterday, "", map[string]string{"TestA": "pass", "TestC": "fail"})
	}
	c := fresh()
	v, ok := c.readSoFar("yesterday")
	if !ok || !resumes(v, true, false, now) || resumes(v, false, true, now) || resumes(v, false, false, now) {
		t.Fatalf("it is not what the next -full, and it alone, continues: %v, %+v", ok, v)
	}
	seen := c.keys.also([]string{"a.oro"})
	if len(v.Tests) != 1 || v.Tests[pkg+" TestA"] != "A"+seen || seen == "" || v.Scratch != "then" {
		t.Errorf("of its tests only what passed in it stands, under its key and what was opened: %v", v.Tests)
	}
	if len(v.Steps) != 1 || v.Steps["ir"] != pass || v.Keys["ir"] != c.keys.of("ir") {
		t.Errorf("its steps: %v, %v", v.Steps, v.Keys)
	}
	if ok, _ := reusable(v, c.keys, "differential"); ok {
		t.Error("an accept is decided by a run that did not end")
	}

	// the continuation, stopped too: what both found, still from the record on disk
	v2 := v
	v2.Tests = copied(v.Tests)
	c = stopped(true, v2, "", map[string]string{"TestB": "pass"})
	w, ok := c.readSoFar("yesterday")
	if !ok || len(w.Tests) != 2 || w.Attempt != v.Attempt || w.Resumable != "full" {
		t.Errorf("stopped twice, both runs' stand, as old as the first: %v, %+v", ok, w)
	}

	// the tree moved while it ran: nothing more is written
	c = stopped(true, w, "two", map[string]string{"TestC": "pass"})
	if u, _ := c.readSoFar("yesterday"); u.Tests[pkg+" TestC"] != "" {
		t.Errorf("a test that may have read the edit is recorded: %v", u.Tests)
	}

	// a run that ended replaces it
	old, err := os.ReadFile(c.soFarPath())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.writeVerdict(runRecord{When: "today"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(c.soFarPath()); err == nil {
		t.Error("it is left beside the record that replaced it")
	}
	if err := os.WriteFile(c.soFarPath(), old, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.readSoFar("today"); ok {
		t.Error("what a run found is read over the record of a later one")
	}

	if !planted.Due(t) {
		return
	}
	PlantSoFarOfAnyRun = true
	if _, ok := c.readSoFar("today"); !ok {
		t.Error("PlantSoFarOfAnyRun: it is not read still, so this test cannot see it")
	}
	PlantSoFarOfAnyRun = false
	PlantSoFarOfAMovedTree = true
	defer func() { PlantSoFarOfAMovedTree = false }()
	fresh()
	c = stopped(true, w, "two", map[string]string{"TestC": "pass"})
	if u, _ := c.readSoFar("yesterday"); !strings.HasPrefix(u.Tests[pkg+" TestC"], "C") {
		t.Errorf("PlantSoFarOfAMovedTree: the test is not recorded still, so this one cannot see it: %v", u.Tests)
	}
}
