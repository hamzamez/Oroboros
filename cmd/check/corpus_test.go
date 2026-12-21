package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A CORPUS PROGRAM RERUNS ONLY WHAT READS IT (keys.go's corpusReads, checktrim-2026-12-18): a program added to examples/hash/ moves
// the keys of the sweep, the steps that read what it made, the compiler's packages, and a chapter that names a file of its folder;
// not the differential's, vet's, the surveys', the acceptance programs' (they build examples/os and examples/tally), the gauntlet's
// (examples/json and examples/native), the book's other chapters. Planted: the corpus in the base, every step reading it.
func TestACorpusProgramRerunsOnlyWhatReadsIt(t *testing.T) {
	base := map[string]string{
		"core/x.go": "a", "ir/i.go": "a", "cmd/build/b.go": "a", "cmd/check/c.go": "a", "emit/e.go": "a",
		"examples/hash/old.oro": "export fn main() { 1 }\n", "examples/native/g.oro": "export fn main() { 2 }\n",
		"gauntlet/differential/cases/q.oro": "export fn main() { 3 }\n",
		"docs/book/01-tour.md":              "<!-- run go gauntlet/differential/cases/q.oro -->",
		"docs/book/03-names.md":             "<!-- run go examples/hash/old.oro -->",
	}
	keysWith := func(added bool) treeKeys {
		var paths []string
		for p := range base {
			paths = append(paths, p)
		}
		if added {
			paths = append(paths, "examples/hash/new.oro")
		}
		return keysOf(paths, func(p string) ([]byte, bool) {
			if p == "examples/hash/new.oro" {
				return []byte("export fn main() { 4 }\n"), true
			}
			return []byte(base[p]), true
		}, "salt")
	}
	steps := []string{"emission", "gauntlet", "ir", "assemble", "eval", "compiler", "differential", "book", "tooling", "acceptance", "vet"}
	moved := func() string {
		k0, k := keysWith(false), keysWith(true)
		var out []string
		for _, s := range steps {
			if k.of(s) != k0.of(s) {
				out = append(out, s)
			}
		}
		for c := range k.chapters {
			if k.chapters[c] != k0.chapters[c] {
				out = append(out, filepath.Base(c))
			}
		}
		return strings.Join(out, " ")
	}
	if got, want := moved(), "emission ir assemble eval compiler 03-names.md"; got != want {
		t.Errorf("a program added to examples/hash/ moves %q; want %q", got, want)
	}
	if !planted.Due(t) {
		return
	}
	PlantCorpusInTheBase = true
	defer func() { PlantCorpusInTheBase = false }()
	if got := moved(); !strings.Contains(got, "differential") {
		t.Errorf("with the corpus in the base, the differential's key should move, so the witness can fail: %q", got)
	}
}

// EACH STEP READS THE CORPUS IT NAMES (keys.go's gauntletCorpus, acceptanceCorpus): the folders of examples/ a step's sources name
// are within the folders its key reads, read off the sources: gauntlet/regen.txt's for the gauntlet, the surveys' tests for the
// acceptance programs; and the differential's runner and the book's checker name none. A folder named and not read would be a
// change the step's verdict misses.
func TestEachStepReadsTheCorpusItNames(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	named := regexp.MustCompile(`examples/([a-z0-9_]+)|"examples",\s*"([a-z0-9_]+)"`)
	foldersIn := func(globs ...string) map[string]bool {
		out := map[string]bool{}
		for _, g := range globs {
			files, _ := filepath.Glob(filepath.Join(root, g))
			for _, f := range files {
				b, err := os.ReadFile(f)
				if err != nil {
					t.Fatal(err)
				}
				var code []string // a comment names a program and reads nothing
				for _, l := range strings.Split(string(b), "\n") {
					if !strings.HasPrefix(strings.TrimSpace(l), "//") {
						code = append(code, l)
					}
				}
				for _, m := range named.FindAllStringSubmatch(strings.Join(code, "\n"), -1) {
					d := m[1] + m[2]
					if d != "lib" { // balance_nodes.go's list of roots, no step's
						out["examples/"+d+"/"] = true
					}
				}
			}
		}
		return out
	}
	within := func(step string, got map[string]bool, read []string) {
		for d := range got {
			ok := false
			for _, r := range read {
				ok = ok || d == r
			}
			if !ok {
				t.Errorf("the %s step's sources name %s, which its key does not read", step, d)
			}
		}
	}
	g := foldersIn("gauntlet/regen.txt")
	a := foldersIn("gauntlet/stdlib/*_test.go")
	if len(g) == 0 || len(a) == 0 {
		t.Fatalf("the gauntlet names %v and the surveys %v: the scan cannot see what it guards", g, a)
	}
	within("gauntlet", g, gauntletCorpus)
	within("acceptance", a, acceptanceCorpus)
	within("differential", foldersIn("gauntlet/differential/*.go"), nil)
	within("book", foldersIn("docs/book/check.go"), nil)
}
