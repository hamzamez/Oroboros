package main

import (
	"os"
	"path/filepath"
	"testing"

	"oroboros/planted"
)

// A RUN OF THE SWEEP IS REUSED WHERE ITS INPUTS ARE (sweepmemo.go): a run's key moves with a sibling of its program, a target's
// file and the generator's bytes, and not with a program of another folder; a run stored is recalled with its files. Planted: the
// key of a program alone, so a sibling module's change is missed.
func TestTheSweepReusesARunOfTheSameInputs(t *testing.T) {
	dir := t.TempDir()
	gen := filepath.Join(dir, "gen.exe")
	files := map[string]string{
		"examples/hash/a.oro": "export fn main() { 1 }\n", "examples/hash/m.oro": "pub fn k() (Int) { 2 }\n",
		"examples/io/b.oro": "export fn main() { 3 }\n", "targets/go/go.oro": "word\n", "core/x.go": "a",
	}
	memoWith := func(edit map[string]string, genBytes string) (*sweepMemo, string) {
		var paths []string
		for p := range files {
			paths = append(paths, p)
		}
		k := keysOf(paths, func(p string) ([]byte, bool) {
			if v, ok := edit[p]; ok {
				return []byte(v), true
			}
			return []byte(files[p]), true
		}, "salt")
		os.WriteFile(gen, []byte(genBytes), 0o644)
		c := &checker{work: dir, keys: k, incremental: true}
		m := c.newSweepMemo(gen)
		return m, m.key("examples/hash/a.oro", "go", false)
	}
	_, k0 := memoWith(nil, "gen 1")
	for _, c := range []struct {
		what  string
		edit  map[string]string
		gen   string
		moves bool
	}{
		{"a sibling module", map[string]string{"examples/hash/m.oro": "pub fn k() (Int) { 5 }\n"}, "gen 1", true},
		{"a target's file", map[string]string{"targets/go/go.oro": "word 2\n"}, "gen 1", true},
		{"the generator", nil, "gen 2", true},
		{"a program of another folder", map[string]string{"examples/io/b.oro": "export fn main() { 9 }\n"}, "gen 1", false},
		{"a comment in the program", map[string]string{"examples/hash/a.oro": "export fn main() { 1 } // one\n"}, "gen 1", false},
	} {
		if _, k := memoWith(c.edit, c.gen); (k != k0) != c.moves {
			t.Errorf("%s changed: the run's key moved %v, want %v", c.what, k != k0, c.moves)
		}
	}
	// stored, then recalled with its files
	m, k := memoWith(nil, "gen 1")
	out := [3]string{filepath.Join(dir, "e", "a.go"), filepath.Join(dir, "ir", "a.ir"), filepath.Join(dir, "claims", "a.claims")}
	for i, f := range out[:2] {
		os.MkdirAll(filepath.Dir(f), 0o755)
		os.WriteFile(f, []byte{byte('x' + i)}, 0o644)
	}
	m.store(k, outcome{Source: "examples/hash/a.oro", Target: "go", Emitted: true, Hash: "h"}, out)
	for _, f := range out[:2] {
		os.Remove(f)
	}
	o, ok := m.recall(k, out)
	if !ok || o.Hash != "h" {
		t.Fatalf("a stored run is not recalled: %v %+v", ok, o)
	}
	for i, f := range out[:2] {
		if b, err := os.ReadFile(f); err != nil || string(b) != string([]byte{byte('x' + i)}) {
			t.Errorf("the run's file %s is not restored: %q %v", f, b, err)
		}
	}
	if _, err := os.Stat(out[2]); err == nil {
		t.Error("a file the run did not make is made by its recall")
	}
	if !planted.Due(t) {
		return
	}
	PlantSweepMemoNoFolder = true
	defer func() { PlantSweepMemoNoFolder = false }()
	_, p0 := memoWith(nil, "gen 1")
	if _, p := memoWith(map[string]string{"examples/hash/m.oro": "pub fn k() (Int) { 5 }\n"}, "gen 1"); p != p0 {
		t.Error("keyed on the program alone, a sibling's change should leave the key, so the witness can fail")
	}
}
