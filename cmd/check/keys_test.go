package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// A PROSE CHANGE LEAVES EVERY KEY (keys.go): the base hashes no prose, a chapter's
// key moves with the chapter and the base only, and a file of the base moves
// every key. Planted: prose hashed into the base, as the single tree hash did.
func TestAProseChangeLeavesEveryKey(t *testing.T) {
	files := map[string]string{
		"a.oro":                      "one",
		"CLAUDE.md":                  "state",
		"docs/note-research.md":      "a note",
		"gauntlet/results/r.md":      "a result",
		"docs/spec/j.md":             "the surface",
		"docs/book/01-tour.md":       "chapter one",
		"docs/book/02-fn.md":         "chapter two",
		"docs/book/code/tour/x.oro":  "an example",
		"docs/book/site/build.mjs":   "the site's builder",
		".github/workflows/book.yml": "the site's workflow",
	}
	keys := func() treeKeys {
		var paths []string
		for p := range files {
			paths = append(paths, p)
		}
		return keysOf(paths, func(p string) ([]byte, bool) { s, ok := files[p]; return []byte(s), ok }, "salt")
	}
	k0 := keys()
	if k := keys(); k.tree != k0.tree || k.base != k0.base {
		t.Fatal("the keys are not a function of the tree")
	}
	for _, p := range []string{"CLAUDE.md", "docs/note-research.md", "gauntlet/results/r.md", "docs/book/site/build.mjs", ".github/workflows/book.yml"} {
		files[p] += " edited"
		k := keys()
		if k.base != k0.base || k.chapters["docs/book/01-tour.md"] != k0.chapters["docs/book/01-tour.md"] {
			t.Errorf("an edit of the prose %s moved a verdict's key", p)
		}
		if k.tree == k0.tree {
			t.Errorf("an edit of %s left the tree's hash, which a run's record is of", p)
		}
		k0 = k
	}
	files["docs/book/02-fn.md"] += " edited"
	k := keys()
	if k.base != k0.base || k.chapters["docs/book/01-tour.md"] != k0.chapters["docs/book/01-tour.md"] ||
		k.chapters["docs/book/02-fn.md"] == k0.chapters["docs/book/02-fn.md"] {
		t.Error("a chapter's edit should move its own key alone")
	}
	k0 = k
	for _, p := range []string{"docs/spec/j.md", "a.oro", "docs/book/code/tour/x.oro"} {
		files[p] += " edited"
		k := keys()
		if k.base == k0.base || k.chapters["docs/book/01-tour.md"] == k0.chapters["docs/book/01-tour.md"] {
			t.Errorf("an edit of %s, which the compiler's steps read, left a key", p)
		}
		k0 = k
	}
	PlantSiteInTheBase = true
	k0 = keys()
	files["docs/book/site/build.mjs"] += " again"
	if keys().base == k0.base {
		t.Error("with the site in the base, a site edit should move the base, so the witness can fail")
	}
	PlantSiteInTheBase = false
	PlantProseInTheBase = true
	defer func() { PlantProseInTheBase = false }()
	k0 = keys()
	files["CLAUDE.md"] += " again"
	if keys().base == k0.base {
		t.Error("with prose in the base, a prose edit should move the base, so the witness can fail")
	}
}

// A STEP IS REUSED ONLY UNDER ITS KEY, AND ONLY WHERE IT PASSED.
func TestAStepIsReusedOnlyUnderItsKey(t *testing.T) {
	v := runRecord{Steps: map[string]status{"ir": pass, "compiler": fail}, Keys: map[string]string{"ir": "B1", "compiler": "B1"}}
	if !reusedStep(v, "ir", "B1") {
		t.Error("a step that passed under this key should be reused")
	}
	if reusedStep(v, "ir", "B2") {
		t.Error("a step was reused under another key")
	}
	if reusedStep(v, "compiler", "B1") {
		t.Error("a step that failed was reused")
	}
	if reusedStep(v, "tooling", "B1") {
		t.Error("a step the record does not hold was reused")
	}
	PlantKeyIgnored = true
	defer func() { PlantKeyIgnored = false }()
	if !reusedStep(v, "ir", "B2") {
		t.Error("with the key ignored, another key's verdict should be reused, so the witness can fail")
	}
}

// THE MEMO RUNS FROM SCRATCH DAILY: its oracle (keys.go).
func TestTheMemoRunsFromScratchDaily(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	at := func(d time.Duration) runRecord { return runRecord{Scratch: now.Add(-d).Format(time.RFC3339)} }
	if why := fromScratch(at(time.Hour), true, false, now); why != "" {
		t.Errorf("an hour after a run from scratch, the memo should be trusted: %s", why)
	}
	for _, c := range []struct {
		v          runRecord
		have, full bool
		name       string
	}{
		{at(25 * time.Hour), true, false, "a day and an hour"},
		{at(time.Hour), true, true, "-full"},
		{runRecord{}, false, false, "no record"},
		{runRecord{When: "x"}, true, false, "no run from scratch"},
	} {
		if fromScratch(c.v, c.have, c.full, now) == "" {
			t.Errorf("%s: the run should be from scratch", c.name)
		}
	}
}

// proseReads is every call in src that opens, lists or walks a path one of
// whose literal arguments is prose (keys.go's pathClass).
func proseReads(name, src string) ([]string, error) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, name, src, 0)
	if err != nil {
		return nil, err
	}
	opens := map[string]bool{"ReadFile": true, "Open": true, "OpenFile": true, "ReadDir": true, "Stat": true,
		"Lstat": true, "Walk": true, "WalkDir": true, "Command": true, "Join": true}
	var found []string
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !opens[sel.Sel.Name] {
			return true
		}
		for _, a := range call.Args {
			ast.Inspect(a, func(m ast.Node) bool {
				if lit, ok := m.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if s, err := strconv.Unquote(lit.Value); err == nil {
						p := filepath.ToSlash(s)
						for strings.HasPrefix(p, "../") || strings.HasPrefix(p, "./") {
							p = strings.TrimPrefix(strings.TrimPrefix(p, "../"), "./")
						}
						if pathClass(p) == "prose" {
							found = append(found, fs.Position(lit.Pos()).String()+": "+s)
						}
					}
				}
				return true
			})
		}
		return true
	})
	return found, nil
}

// NO VERDICT READS PROSE (keys.go): no file-opening call in the code the steps
// run names a prose path, so a prose edit moves no step's key soundly. The
// scan reads literals, so a path built from variables would pass it unseen;
// the daily run from scratch is the oracle for that. Planted: a read of
// CLAUDE.md, which the scan must name.
func TestNoVerdictReadsProse(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	if found, err := proseReads("plant.go", "package p\nimport \"os\"\nfunc f() { os.ReadFile(\"../../CLAUDE.md\") }\n"); err != nil || len(found) != 1 {
		t.Fatalf("the scan should name a planted read of CLAUDE.md, got %v %v", found, err)
	}
	for _, read := range []string{"../../docs/book/site/build.mjs", ".github/workflows/book.yml"} {
		src := "package p\nimport \"os\"\nfunc f() { os.ReadFile(\"" + read + "\") }\n"
		if found, err := proseReads("plant.go", src); err != nil || len(found) != 1 {
			t.Fatalf("the scan should name a planted read of %s, got %v %v", read, found, err)
		}
	}
	cmd := exec.Command("git", "ls-files", "--", "*.go")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	// the code a step runs: the compiler step's packages, the tooling's, the
	// differential's driver, the book's checker and this check
	run := []string{"core/", "emit/", "ir/", "presburger/", "cmd/", "gauntlet/stdlib/", "gauntlet/differential/", "docs/book/"}
	// A NAME A TEST WRITES IN ITS OWN TEMPORARY DIRECTORY is no file of the tree,
	// and a log the check appends is written, not read; each exemption must
	// still be found, so none outlives its call
	exempt := map[string]string{
		"emit/inventory_test.go: spec.md":    "TestTheInventoryCheckFails writes spec.md in t.TempDir()",
		"cmd/check/emission.go: ACCEPTED.md": "the accept's log, appended write-only, read by no step",
		"cmd/gen/specblocks_test.go: *.md":   "docs/spec alone, whose files are in the base and no prose (keys.go)",
		"cmd/check/claudemd.go: CLAUDE.md":   "the endings step's, which reads every file and is never reused",
	}
	if isBaseStep("endings") {
		t.Error("the endings step is reused on the base, which holds no prose, and it reads CLAUDE.md")
	}
	used := map[string]bool{}
	scanned := 0
	for _, p := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		inRun := false
		for _, r := range run {
			inRun = inRun || strings.HasPrefix(p, r)
		}
		if !inRun {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		found, err := proseReads(p, string(b))
		if err != nil {
			t.Fatal(err)
		}
		scanned++
		for _, f := range found {
			lit := f[strings.LastIndex(f, ": ")+2:]
			if _, ok := exempt[p+": "+lit]; ok {
				used[p+": "+lit] = true
				continue
			}
			t.Errorf("a step's code reads prose, so a prose edit could change its verdict: %s", f)
		}
	}
	for e, why := range exempt {
		if !used[e] {
			t.Errorf("the exemption %q (%s) matches no call: remove it", e, why)
		}
	}
	if scanned < 100 {
		t.Fatalf("scanned %d files: the scan cannot see the code it guards", scanned)
	}
}

// AN EDITED TEST RERUNS ITS PACKAGE (checktime-2026-11-30): the steps that run the compiler
// and no test of its own keep their keys, the packages that do not read it keep theirs, and
// what each does read moves its key. The faults: every step keyed on every test; a package
// keyed on its own folder, which a change to the compiler then leaves.
func TestAnEditedTestRerunsItsPackage(t *testing.T) {
	base := map[string]string{
		"core/x.go": "a", "core/x_test.go": "a", "emit/e.go": "a", "emit/e_test.go": "a", "ir/i.go": "a", "ir/i_test.go": "a",
		"cmd/build/b.go": "a", "cmd/build/b_test.go": "a", "cmd/check/c.go": "a", "cmd/check/c_test.go": "a",
		"gauntlet/stdlib/s_test.go": "a", "gauntlet/differential/run.go": "a", "gauntlet/differential/cases/q.oro": "a",
		"targets/go/go.oro": "a", "lib/io.oro": "a", "gauntlet/check/outcomes.txt": "a", "docs/book/01-tour.md": "a",
	}
	keysWith := func(edited string) treeKeys {
		var paths []string
		for p := range base {
			paths = append(paths, p)
		}
		return keysOf(paths, func(p string) ([]byte, bool) {
			if p == edited {
				return []byte("edited"), true
			}
			return []byte(base[p]), true
		}, "salt")
	}
	k0 := keysWith("")
	steps := []string{"emission", "gauntlet", "ir", "assemble", "differential", "book", "tooling", "vet", "compiler"}
	pkgs := []string{"oroboros/cmd/build", "oroboros/ir", "oroboros/emit", "oroboros/core", "oroboros/cmd/check"}
	moved := func(edited string) (out []string) {
		k := keysWith(edited)
		for _, s := range steps {
			if k.of(s) != k0.of(s) {
				out = append(out, s)
			}
		}
		for _, p := range pkgs {
			if k.pkg(p) != k0.pkg(p) {
				out = append(out, strings.TrimPrefix(p, "oroboros/"))
			}
		}
		if k.chapters["docs/book/01-tour.md"] != k0.chapters["docs/book/01-tour.md"] {
			out = append(out, "chapter")
		}
		return out
	}
	all := strings.Join(append(append([]string(nil), steps...), "cmd/build", "ir", "emit", "core", "cmd/check", "chapter"), " ")
	for edited, want := range map[string]string{
		"cmd/build/b_test.go":               "vet compiler cmd/build emit core cmd/check",
		"cmd/check/c_test.go":               "vet compiler emit core cmd/check",
		"ir/i_test.go":                      "vet compiler ir emit core cmd/check",
		"gauntlet/stdlib/s_test.go":         "tooling vet compiler emit core cmd/check",
		"gauntlet/differential/run.go":      "emission gauntlet ir assemble differential book tooling vet compiler emit core cmd/check chapter",
		"cmd/check/c.go":                    "emission gauntlet ir assemble differential book tooling vet compiler emit core cmd/check chapter",
		"core/x.go":                         all,
		"emit/e.go":                         all,
		"targets/go/go.oro":                 all,
		"lib/io.oro":                        all,
		"gauntlet/differential/cases/q.oro": all,
	} {
		if got := strings.Join(moved(edited), " "); got != want {
			t.Errorf("%s edited moves %s; want %s", edited, got, want)
		}
	}
	PlantTestsReadByAll = true
	got := strings.Join(moved("cmd/build/b_test.go"), " ")
	PlantTestsReadByAll = false
	if !strings.Contains(got, "emission") {
		t.Errorf("every step keyed on every test: a test's edit should move the emission, got %s", got)
	}
	PlantPackageReadsItself = true
	k0 = keysWith("")
	got = strings.Join(moved("core/x.go"), " ")
	PlantPackageReadsItself = false
	if strings.Contains(got, "cmd/build") {
		t.Errorf("a package keyed on its folder alone should keep cmd/build's key when core moves, got %s", got)
	}
}

// THE ENVIRONMENT IS IN THE KEY (keys.go's envSalt): a compiler switch set is another input, so another key; an unrelated
// variable is none. Planted: no variable keyed, and the two runs share one key.
func TestTheEnvironmentIsInTheKey(t *testing.T) {
	plain := envSalt([]string{"PATH=x", "HOME=y"})
	if envSalt([]string{"PATH=x", "ORO_NOCACHE=1"}) == plain {
		t.Error("ORO_NOCACHE=1 keyed as its absence")
	}
	if envSalt([]string{"PATH=z"}) != plain {
		t.Error("a variable that is no compiler switch changed the key")
	}
	if envSalt([]string{"ORO_B=1", "ORO_A=2"}) != envSalt([]string{"ORO_A=2", "ORO_B=1"}) {
		t.Error("the key depends on the environment's order")
	}
	PlantEnvUnkeyed = true
	defer func() { PlantEnvUnkeyed = false }()
	if envSalt([]string{"ORO_NOCACHE=1"}) != envSalt(nil) {
		t.Error("with the environment unkeyed the switch should key as nothing, so the test can fail")
	}
}
