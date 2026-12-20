package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/Oroboros/planted"
)

// A TEST READS THE CORPUS ONLY WHERE IT NAMES IT (testcorpus.go): of a package's tests, one that compiles its own program is keyed
// without the corpus; one that walks examples/ through a helper, one that reads the sweep's outcomes, and one that calls another
// package's helper which names the corpus are keyed with it. A program added moves the second key and not the first. Planted:
// every test keyed without the corpus, so one that walks it is reused when a program changes.
func TestATestReadsTheCorpusOnlyWhereItNamesIt(t *testing.T) {
	dir := t.TempDir()
	src := `package p
import "testing"
func walk() []string { return list("../../examples") }
func list(d string) []string { return nil }
func TestOwn(t *testing.T) { compile("export fn main() { 1 }") }
func TestWalk(t *testing.T) { for range walk() {} }
func TestData(t *testing.T) { read("../../gauntlet/check/outcomes.txt") }
func TestCross(t *testing.T) { other.Programs() }
func compile(s string) {}
func read(s string) {}
`
	if err := os.WriteFile(filepath.Join(dir, "p_test.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	global := map[string]bool{"Programs": true} // a function of another package that names the corpus
	got := corpusTests(dir, global)
	for name, want := range map[string]bool{"TestOwn": false, "TestWalk": true, "TestData": true, "TestCross": true} {
		if got[name] != want {
			t.Errorf("%s reads the corpus %v by the scan, want %v", name, got[name], want)
		}
	}
	files := map[string]string{"cmd/build/b.go": "a", "examples/hash/a.oro": "export fn main() { 1 }\n"}
	keysWith := func(added bool) treeKeys {
		paths := []string{"cmd/build/b.go", "examples/hash/a.oro"}
		if added {
			paths = append(paths, "examples/hash/new.oro")
		}
		return keysOf(paths, func(p string) ([]byte, bool) {
			if v, ok := files[p]; ok {
				return []byte(v), true
			}
			return []byte("export fn main() { 2 }\n"), true
		}, "salt")
	}
	k0, k1 := keysWith(false), keysWith(true)
	if k0.pkgFree("github.com/hamzamez/Oroboros/cmd/build") != k1.pkgFree("github.com/hamzamez/Oroboros/cmd/build") || k0.pkg("github.com/hamzamez/Oroboros/cmd/build") == k1.pkg("github.com/hamzamez/Oroboros/cmd/build") {
		t.Error("a program added should move the package's key and leave its key without the corpus")
	}
	if !planted.Due(t) {
		return
	}
	PlantEveryTestCorpusFree = true
	defer func() { PlantEveryTestCorpusFree = false }()
	if corpusTests(dir, global)["TestWalk"] {
		t.Error("with every test keyed without the corpus, TestWalk should read as free of it, so the witness can fail")
	}
}
