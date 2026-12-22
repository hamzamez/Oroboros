package main

import (
	"os"
	"path/filepath"
	"testing"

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
		_, ok := m.recall("k", [3]string{})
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
	if !planted.Due(t) {
		return
	}
	PlantDiedIsRefused = true
	defer func() { PlantDiedIsRefused = false }()
	if o := ends("2"); o.Died || !kept(o) {
		t.Errorf("PlantDiedIsRefused: %+v, kept %v; the plant unseen", o, kept(o))
	}
}
