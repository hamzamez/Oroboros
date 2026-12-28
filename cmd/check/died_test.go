package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// A COMPILE THAT DIED IS NO REFUSAL (sweepdied-2026-12-22). A sweep beside eight other sessions met Windows' `errno=1455`, the page file full: eighteen compiles were killed by Go's runtime, reported as refusals, and kept by the memo, which would have said
// so of the same tree at every sweep after. The compiler refuses with 1; anything else is no answer, and nothing keeps it.
func TestACompileThatDiedIsNoRefusal(t *testing.T) {
	dir := t.TempDir()
	c := &checker{root: dir, work: dir}
	ends := func(code string) outcome {
		gen := filepath.Join(dir, "ends"+code+".bat")
		if err := os.WriteFile(gen, []byte("@echo said 1>&2\r\n@exit /b "+code+"\r\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return c.compile(gen, dir, "examples/a.oro", "go", false)
	}
	kept := func(o outcome) bool {
		m := &sweepMemo{dir: filepath.Join(dir, "memo"), used: map[string]bool{}}
		os.RemoveAll(m.dir)
		m.store("k", o, [3]string{})
		_, ok := m.recall("k", [3]string{}, time.Time{})
		return ok
	}
	if o := ends("1"); o.Died || o.Emitted || !kept(o) {
		t.Errorf("refused: %+v, kept %v", o, kept(o))
	}
	if o := ends("2"); !o.Died || kept(o) {
		t.Errorf("killed by its runtime: %+v, kept %v", o, kept(o))
	}
	if o := c.compile(filepath.Join(dir, "nothing.exe"), dir, "examples/a.oro", "go", false); !o.Died || kept(o) {
		t.Errorf("never started: %+v, kept %v", o, kept(o))
	}
	if err := silent([]outcome{{Source: "a", Target: "go"}, {Source: "b", Target: "go", Died: true}}); err == nil || !strings.Contains(err.Error(), "b go") || strings.Contains(err.Error(), "a go") {
		t.Errorf("one of two compiles died: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	PlantDiedIsRefused = true
	defer func() { PlantDiedIsRefused = false }()
	if o := ends("2"); o.Died || !kept(o) {
		t.Errorf("PlantDiedIsRefused: %+v, kept %v; the plant unseen", o, kept(o))
	}
}

// A COMPILE THAT NEVER ENDS IS STOPPED, and is no refusal, though what Windows stops ends with a refusal's code.
func TestACompileThatNeverEndsIsStopped(t *testing.T) {
	dir := t.TempDir()
	c := &checker{root: dir, work: dir}
	gen := filepath.Join(dir, "never.bat")
	if err := os.WriteFile(gen, []byte("@echo off\r\n:a\r\ngoto a\r\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	was := compileLimit
	defer func() { compileLimit = was }()
	compileLimit = time.Second
	start := time.Now()
	o := c.compile(gen, dir, "examples/a.oro", "go", false)
	if took := time.Since(start); !o.Stopped || !o.Died || took > 20*time.Second {
		t.Errorf("after %s: %+v, want it stopped", took, o)
	}
	if err := silent([]outcome{o}); err == nil || !strings.Contains(err.Error(), "examples/a.oro go: not done in 1s") {
		t.Errorf("it is said to be %v", err)
	}
	if !planted.Due(t) {
		return
	}
	PlantStoppedIsRefused = true
	defer func() { PlantStoppedIsRefused = false }()
	if o := c.compile(gen, dir, "examples/a.oro", "go", false); o.Died {
		t.Errorf("PlantStoppedIsRefused is not seen: %+v", o)
	}
}
