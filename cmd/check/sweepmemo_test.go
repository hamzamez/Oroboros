package main

import (
	"debug/buildinfo"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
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
	o, ok := m.recall(k, out, time.Time{})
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
	// A CONTINUED RUN READS WHAT WAS COMPILED TODAY, and a run from scratch nothing
	reads := func(c *checker, days int) bool {
		since, any := c.memoSince(time.Now().AddDate(0, 0, days))
		_, ok := m.recall(k, out, since)
		return any && ok
	}
	for _, c := range []struct {
		what string
		c    checker
		days int
		want bool
	}{
		{"a plain run, two days after", checker{incremental: true}, 2, true},
		{"a run that continues another, at once", checker{incremental: true, resuming: true}, 0, true},
		{"a run that continues another, two days after", checker{incremental: true, resuming: true}, 2, false},
		{"a run from scratch", checker{}, 0, false},
		{"-timing", checker{incremental: true, timing: true}, 0, false},
	} {
		if got := reads(&c.c, c.days); got != c.want {
			t.Errorf("%s: read %v, want %v", c.what, got, c.want)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantContinuedReadsAny = true
	if !reads(&checker{incremental: true, resuming: true}, 2) {
		t.Error("PlantContinuedReadsAny: an old entry is not read still, so this test cannot see it")
	}
	PlantContinuedReadsAny = false
	PlantSweepMemoNoFolder = true
	defer func() { PlantSweepMemoNoFolder = false }()
	_, p0 := memoWith(nil, "gen 1")
	if _, p := memoWith(map[string]string{"examples/hash/m.oro": "pub fn k() (Int) { 5 }\n"}, "gen 1"); p != p0 {
		t.Error("keyed on the program alone, a sibling's change should leave the key, so the witness can fail")
	}
}

// THE GENERATOR IS ITS CODE ALONE (emission.go's buildGenerator): built as the sweep builds it, cmd/gen carries no version control
// stamp, so its bytes, which key every run of the sweep's memo, change with its code and not with a commit or an edited document.
// Planted: built stamped, its build information names the commit.
func TestTheGeneratorIsItsCodeAlone(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	stamped := func() bool {
		gen := filepath.Join(t.TempDir(), "gen.exe")
		if err := buildGenerator(root, gen); err != nil {
			t.Fatal(err)
		}
		info, err := buildinfo.ReadFile(gen)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range info.Settings {
			if strings.HasPrefix(s.Key, "vcs.") {
				return true
			}
		}
		return false
	}
	if stamped() {
		t.Error("the sweep's generator carries a version control stamp: every commit moves every key of its memo")
	}
	if !planted.Due(t) {
		return
	}
	PlantGeneratorStamped = true
	defer func() { PlantGeneratorStamped = false }()
	if !stamped() {
		t.Error("built stamped, the generator should name its commit, so the witness can fail")
	}
}

// A STEP'S FACTORS ARE KEPT BY THEIR INPUTS (sweepmemo.go's itemMemo): a factor of ir, assemble or the eval gate is keyed on the
// step's reads without the corpus and on the factor's own text, so a program added to examples/ leaves every other factor's key,
// a change to the step's code moves them all, and a factor stored is recalled. Planted: the memo never read.
func TestAStepsFactorsAreKeptByTheirInputs(t *testing.T) {
	dir := t.TempDir()
	keysWith := func(edit map[string]string) treeKeys {
		files := map[string]string{"ir/i.go": "a", "examples/a/p.oro": "export fn main() { 1 }\n"}
		for p, v := range edit {
			files[p] = v
		}
		var paths []string
		for p := range files {
			paths = append(paths, p)
		}
		return keysOf(paths, func(p string) ([]byte, bool) { return []byte(files[p]), true }, "salt")
	}
	keyWith := func(edit map[string]string, text string) (*itemMemo, string) {
		c := &checker{work: dir, keys: keysWith(edit), incremental: true}
		m := c.newItemMemo("ir", true)
		return m, m.key("go", text)
	}
	m, k0 := keyWith(nil, "(ir 1)")
	if _, k := keyWith(map[string]string{"examples/b/q.oro": "export fn main() { 2 }\n"}, "(ir 1)"); k != k0 {
		t.Error("a program added to the corpus moved another program's factor")
	}
	if _, k := keyWith(map[string]string{"ir/i.go": "b"}, "(ir 1)"); k == k0 {
		t.Error("the step's code changed and a factor's key did not")
	}
	if _, k := keyWith(nil, "(ir 2)"); k == k0 {
		t.Error("a factor's own text changed and its key did not")
	}
	m.store(k0, irItem{Funcs: 3})
	var got irItem
	if !m.recall(k0, &got) || got.Funcs != 3 {
		t.Errorf("a stored factor is not recalled: %+v", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantItemMemoUnread = true
	defer func() { PlantItemMemoUnread = false }()
	m2, _ := keyWith(nil, "(ir 1)")
	if m2.recall(k0, &got) {
		t.Error("with the memo unread, a stored factor should not be recalled, so the witness can fail")
	}
}
