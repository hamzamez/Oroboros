package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// A FAILED RUN FROM SCRATCH IS CONTINUED (resume-2026-12-23): what passed in it under its key is not run again, what failed, or was not reached, or reads what was edited since, is; and when the last passes, every test has passed on
// this tree within the day, which is what a run from scratch says. One failing test of 1,859 cost all of them again before.
func TestAFailedRunFromScratchIsContinued(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	at := func(d time.Duration, kind string) runRecord {
		return runRecord{Attempt: now.Add(-d).Format(time.RFC3339), Resumable: kind}
	}
	for _, c := range []struct {
		what        string
		v           runRecord
		full, night bool
		want        bool
	}{
		{"-full after a -full that failed", at(time.Hour, "full"), true, false, true},
		{"-full after a -night that failed", at(time.Hour, "night"), true, false, true},
		{"-night after a -night that failed", at(time.Hour, "night"), false, true, true},
		{"-night after a -full, which planted fewer faults", at(time.Hour, "full"), false, true, false},
		{"-full after one that passed", at(time.Hour, ""), true, false, false},
		{"-full after one a day and an hour old", at(25*time.Hour, "full"), true, false, false},
		{"a plain run", at(time.Hour, "full"), false, false, false},
		{"nothing recorded", runRecord{}, true, false, false},
	} {
		if got := resumes(c.v, c.full, c.night, now); got != c.want {
			t.Errorf("%s: continues %v, want %v", c.what, got, c.want)
		}
	}
	if why := fromScratch(at(time.Hour, "full"), true, false, now); why != "" {
		t.Errorf("a plain run an hour after a failed run from scratch starts over: %s", why)
	}

	// the record: tests a and b passed yesterday; the run from scratch fails a and never reaches b, passing c; its continuation passes a and b
	root := t.TempDir()
	git := exec.Command("git", "init", "-q")
	git.Dir = root
	if out, err := git.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(root, "a.oro"), []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(root, ".check-test")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(resuming bool, compiler status, passed map[string]bool) runRecord {
		t.Helper()
		c := &checker{root: root, work: work, everything: true, resuming: resuming, incremental: resuming, testsPassed: passed,
			testKeys: map[string]string{"p a": "K", "p b": "K", "p c": "K"}, results: map[string]result{
				"ir": {status: pass, reused: resuming}, "compiler": {status: compiler}}}
		c.prior, _ = c.readVerdict()
		k, err := c.treeKeys(false)
		if err != nil {
			t.Fatal(err)
		}
		c.keys = k
		c.recordRun(k.tree, false, nil, c.wholeRun())
		v, ok := c.readVerdict()
		if !ok {
			t.Fatal("nothing recorded")
		}
		return v
	}
	older := func() {
		c := &checker{root: root, work: work}
		if err := c.writeVerdict(runRecord{Tests: map[string]string{"p a": "K", "p b": "K"}, Scratch: "2026-12-22T00:00:00Z"}); err != nil {
			t.Fatal(err)
		}
	}
	older()
	v := run(false, fail, map[string]bool{"p a": false, "p c": true})
	if v.Resumable != "full" || v.Scratch != "2026-12-22T00:00:00Z" {
		t.Errorf("a failed run from scratch is to be continued and is no whole run: %q, %q", v.Resumable, v.Scratch)
	}
	if len(v.Tests) != 1 || v.Tests["p c"] != "K" {
		t.Errorf("of it only what passed in it stands: %v", v.Tests)
	}
	first := v.Attempt
	if v = run(true, pass, map[string]bool{"p a": true, "p b": true}); len(v.Tests) != 3 || v.Resumable != "" || v.Scratch != first {
		t.Errorf("continued and passed, it is a whole run as old as its first verdict: %v, %q, %q", v.Tests, v.Resumable, v.Scratch)
	}

	if !planted.Due(t) {
		return
	}
	PlantResumeAnyAge = true
	if !resumes(at(25*time.Hour, "full"), true, false, now) {
		t.Error("PlantResumeAnyAge: an old run is not continued still, so this test cannot see it")
	}
	PlantResumeAnyAge = false
	PlantResumeKeepsOld = true
	defer func() { PlantResumeKeepsOld = false }()
	older()
	if v := run(false, fail, map[string]bool{"p a": false, "p c": true}); v.Tests["p b"] == "" {
		t.Error("PlantResumeKeepsOld: a test the run did not reach has no verdict still, so this test cannot see it")
	}
}
