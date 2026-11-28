package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A PROSE EDIT DURING A RUN KEEPS ITS RECORD (verdict.go's recordRun): a run's
// verdicts are of its keys' parts of the tree, so a result written while the
// check runs, which no verdict reads, leaves them standing; an edit of the base
// does not. Planted: the whole tree's hash compared, as before the keys.
func TestAProseEditDuringARunKeepsItsRecord(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(p, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	write("a.oro", "one")
	write("notes.md", "a note")
	git("add", ".")
	run := func(edit func()) bool {
		t.Helper()
		c := &checker{root: root, work: filepath.Join(root, ".check-test"), results: map[string]result{
			"ir": {status: pass, detail: "ok"}}}
		if err := os.MkdirAll(c.work, 0o755); err != nil {
			t.Fatal(err)
		}
		_ = os.Remove(c.verdictPath())
		k, err := c.treeKeys(false)
		if err != nil {
			t.Fatal(err)
		}
		c.keys = k
		edit()
		c.recordRun(k.tree, false, nil, false)
		_, ok := c.readVerdict()
		return ok
	}
	if !run(func() { write("notes.md", "a note, edited during the run") }) {
		t.Error("a prose edit during the run discarded its record")
	}
	if run(func() { write("a.oro", "two") }) {
		t.Error("an edit of the base during the run was recorded")
	}
	PlantRecordOnTreeMove = true
	defer func() { PlantRecordOnTreeMove = false }()
	if run(func() { write("notes.md", "edited again") }) {
		t.Error("with the whole tree compared, a prose edit should discard the record, so the witness can fail")
	}
}
