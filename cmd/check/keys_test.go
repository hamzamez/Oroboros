package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
		"LICENSE":                    "the terms",
		"lib/vendored/LICENSE.TXT":   "a translation's terms",
		"lib/vendored/NOTICE.md":     "what was changed",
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
	for _, p := range []string{"CLAUDE.md", "docs/note-research.md", "gauntlet/results/r.md", "docs/book/site/build.mjs", ".github/workflows/book.yml",
		"LICENSE", "lib/vendored/LICENSE.TXT", "lib/vendored/NOTICE.md"} {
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
	PlantLicenseInTheBase = true
	k0 = keys()
	files["lib/vendored/LICENSE.TXT"] += " again"
	if keys().base == k0.base {
		t.Error("with a license in the base, a license's edit should move the base, so the witness can fail")
	}
	PlantLicenseInTheBase = false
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
		"eval/v.go": "a", "eval/v_test.go": "a",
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
	steps := []string{"emission", "gauntlet", "ir", "assemble", "differential", "book", "tooling", "vet", "compiler", "eval"}
	pkgs := []string{"github.com/hamzamez/oroboros/cmd/build", "github.com/hamzamez/oroboros/ir", "github.com/hamzamez/oroboros/emit", "github.com/hamzamez/oroboros/core", "github.com/hamzamez/oroboros/cmd/check"}
	moved := func(edited string) (out []string) {
		k := keysWith(edited)
		for _, s := range steps {
			if k.of(s) != k0.of(s) {
				out = append(out, s)
			}
		}
		for _, p := range pkgs {
			if k.pkg(p) != k0.pkg(p) {
				out = append(out, strings.TrimPrefix(p, "github.com/hamzamez/oroboros/"))
			}
		}
		if k.chapters["docs/book/01-tour.md"] != k0.chapters["docs/book/01-tour.md"] {
			out = append(out, "chapter")
		}
		return out
	}
	all := strings.Join(append(append([]string(nil), steps...), "cmd/build", "ir", "emit", "core", "cmd/check", "chapter"), " ")
	for edited, want := range map[string]string{
		"cmd/build/b_test.go":       "vet compiler cmd/build emit core cmd/check",
		"cmd/check/c_test.go":       "vet compiler emit core cmd/check",
		"ir/i_test.go":              "vet compiler ir emit core cmd/check",
		"gauntlet/stdlib/s_test.go": "tooling vet compiler emit core cmd/check",
		// the declarations' step reads neither (toolingReads)
		"gauntlet/differential/run.go": "emission gauntlet ir assemble differential book vet compiler eval emit core cmd/check chapter",
		"cmd/check/c.go":               "emission gauntlet ir assemble differential book vet compiler eval emit core cmd/check chapter",
		"eval/v_test.go":               "vet compiler eval emit core cmd/check",
		"core/x.go":                    all,
		"emit/e.go":                    all,
		// a program read by vet's key no more: go vet and gofmt read Go alone (keys.go)
		"targets/go/go.oro":                 strings.Replace(all, " vet", "", 1),
		"lib/io.oro":                        strings.Replace(all, " vet", "", 1),
		"gauntlet/differential/cases/q.oro": strings.Replace(strings.Replace(all, " tooling", "", 1), " vet", "", 1),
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
	PlantEvalReadsEveryTest = true
	got = strings.Join(moved("cmd/build/b_test.go"), " ")
	PlantEvalReadsEveryTest = false
	if !strings.Contains(got, "eval") {
		t.Errorf("the eval step keyed on every test: cmd/build's edit should move it, got %s", got)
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

// A COMMENT RERUNS ONLY WHAT READS IT (keys.go: a program is read by its tokens). A comment's edit in a program moves the
// keys of the chapter that quotes it and of the check's own tests, which read programs as text, and no other; a
// directive's edit moves every key that reads the program, the differential's with it; a token's, every one. The faults:
// every step keyed on the bytes; the directives dropped from the image; the book keyed on the image; emit's tests keyed
// on the bytes.
func TestACommentRerunsOnlyWhatReadsIt(t *testing.T) {
	prog := "// a case\n// expect: 7\nexport fn main() { // the entry\n    print(7)\n}\n"
	base := map[string]string{
		"core/x.go": "a", "emit/e.go": "a", "ir/i.go": "a", "cmd/build/b.go": "a", "cmd/check/c.go": "a",
		"gauntlet/differential/cases/q.oro": prog, "docs/book/01-tour.md": "a",
		"docs/book/02-quote.md": "<!-- part gauntlet/differential/cases/q.oro -->",
	}
	keysWith := func(src string) treeKeys {
		var paths []string
		for p := range base {
			paths = append(paths, p)
		}
		return keysOf(paths, func(p string) ([]byte, bool) {
			if p == "gauntlet/differential/cases/q.oro" {
				return []byte(src), true
			}
			return []byte(base[p]), true
		}, "salt")
	}
	steps := []string{"emission", "gauntlet", "ir", "assemble", "differential", "book", "tooling", "vet", "compiler"}
	pkgs := []string{"github.com/hamzamez/oroboros/cmd/build", "github.com/hamzamez/oroboros/ir", "github.com/hamzamez/oroboros/emit", "github.com/hamzamez/oroboros/core", "github.com/hamzamez/oroboros/cmd/check"}
	moved := func(src string) string {
		k0, k := keysWith(prog), keysWith(src)
		var out []string
		for _, s := range steps {
			if k.of(s) != k0.of(s) {
				out = append(out, s)
			}
		}
		for _, p := range pkgs {
			if k.pkg(p) != k0.pkg(p) {
				out = append(out, strings.TrimPrefix(p, "github.com/hamzamez/oroboros/"))
			}
		}
		if k.chapters["docs/book/01-tour.md"] != k0.chapters["docs/book/01-tour.md"] {
			out = append(out, "chapter")
		}
		if k.chapters["docs/book/02-quote.md"] != k0.chapters["docs/book/02-quote.md"] {
			out = append(out, "quoting")
		}
		return strings.Join(out, " ")
	}
	comment := strings.Replace(prog, "// the entry", "// where it starts, said again", 1)
	directive := strings.Replace(prog, "// expect: 7", "// expect: 8", 1)
	tok := strings.Replace(prog, "print(7)", "print(8)", 1)
	all := "emission gauntlet ir assemble differential book compiler cmd/build ir emit core cmd/check chapter quoting" // no tooling: a case is no declaration; no vet: it reads Go alone
	for what, c := range map[string]struct{ src, want string }{
		"a comment":   {comment, "cmd/check quoting"},
		"a directive": {directive, all},
		"a token":     {tok, all},
	} {
		if got := moved(c.src); got != c.want {
			t.Errorf("%s edited moves %s; want %s", what, got, c.want)
		}
	}
	for _, f := range []struct {
		plant *bool
		src   string
		step  string
		moves bool
	}{
		{&PlantCommentsKeyed, comment, "emission", true},
		{&PlantDirectivesDropped, directive, "differential", false},
		{&PlantBookReadsTokens, comment, "quoting", false},
		{&PlantEmitReadsBytes, comment, "emit", true},
	} {
		*f.plant = true
		got := strings.Contains(" "+moved(f.src)+" ", " "+f.step+" ")
		*f.plant = false
		if got != f.moves {
			t.Errorf("a planted fault should change whether %s's key moves (want %v), so the witness can fail", f.step, f.moves)
		}
	}
}

// commentReads is every string literal in src that begins, after white space, with `//` and is no directive (keys.go):
// what a harness could match against a comment of a program that the image drops.
func commentReads(name, src string) ([]string, error) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, name, src, 0)
	if err != nil {
		return nil, err
	}
	var found []string
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		v, err := strconv.Unquote(lit.Value)
		if err != nil {
			return true
		}
		v = strings.TrimLeft(v, " \t\n")
		if m := directive.FindStringIndex(v); strings.HasPrefix(v, "//") && (m == nil || m[0] != 0) {
			found = append(found, fmt.Sprintf("%s: %q", filepath.ToSlash(fs.Position(lit.Pos()).Filename), v))
		}
		return true
	})
	return found, nil
}

// EVERY COMMENT READ IS A DIRECTIVE (keys.go): no literal in the code of a step keyed on a program's image begins a
// comment the image drops, so a comment's edit cannot change what such a step reads. The scan reads literals, so a
// comment matched another way passes it unseen; the daily run from scratch is the oracle for that. Planted: a harness
// reading `// note`, which the scan must name.
func TestEveryCommentReadIsADirective(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	if found, err := commentReads("plant.go", "package p\nimport \"strings\"\nfunc f(s string) bool { return strings.Contains(s, \"// note\") }\n"); err != nil || len(found) != 1 {
		t.Fatalf("the scan should name a planted read of // note, got %v %v", found, err)
	}
	if found, _ := commentReads("plant.go", "package p\nvar a, b = \"// expect: 7\", \"// skip: go\"\n"); len(found) != 0 {
		t.Fatalf("a directive is no comment the image drops, got %v", found)
	}
	cmd := exec.Command("git", "ls-files", "--", "*.go")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	// the code of the steps keyed on an image: the compiler's packages but core's, emit's and the check's tests, the
	// differential's runner, the surveys, and the check's own steps
	run := []string{"ir/", "presburger/", "eval/", "planted/", "cmd/build/", "cmd/gen/", "cmd/oro/", "library/",
		"gauntlet/differential/", "gauntlet/stdlib/", "cmd/check/"}
	// each reads or writes the text of something else than a program, and must still be found, so none outlives its literal
	exempt := []struct{ at, why string }{
		{`cmd/build/gosrc_test.go: "//"`, "Go's comments, which a program of go/scanner's is given"},
		{`cmd/build/gosrc_test.go: "// +build a`, "Go's build lines, which a program of go/build/constraint's is given"},
		{`cmd/build/gosrc_test.go: "//go:build "`, "Go's build lines, which a program of go/build/constraint's is given"},
		{`cmd/build/others_test.go: "// refused: "`, "the marks of the programs the test itself holds"},
		{`gauntlet/stdlib/golib_net_test.go: "// %s`, "Go the test writes"},
		{`cmd/check/keys.go: "//[ \\t]*(?:`, "the directive's own pattern"},
		{`gauntlet/stdlib/coverage.go: "//deprecated"`, "Go's API files, read for deprecations"},
		{`gauntlet/stdlib/golib_test.go: "//x//"`, "a path, cleaned by path.Clean"},
		{`gauntlet/stdlib/jdecl/jdecl.go: "//\n"`, "J the declarations' writer writes"},
		{`gauntlet/stdlib/jdecl/jdecl.go: "// "`, "J the declarations' writer writes"},
		{`cmd/build/page_script_test.go: "// "`, "the marks of the programs the test itself writes"},
		{`gauntlet/stdlib/survey.go: "//"`, "a Go struct's field, read from Go's source"},
		{`gauntlet/stdlib/survey.go: "// GENERATED by gauntlet/stdlib/survey.go`, "Go the survey writes"},
		{`gauntlet/stdlib/survey.go: "//\n"`, "Go the survey writes"},
		{`gauntlet/stdlib/winhdr/fn.go: "// its text is read in the system's code page`, "J the declarations' writer writes"},
		{`gauntlet/stdlib/survey.go: "// Every (implements T I) edge`, "Go the survey writes"},
		{`gauntlet/stdlib/survey.go: "// Go assignment.`, "Go the survey writes"},
		{`gauntlet/stdlib/survey.go: "// %d edges;`, "Go the survey writes"},
		{`cmd/build/draft_test.go: "//go:build go1.1`, "a Go file the survey is given"},
		{`gauntlet/stdlib/tooling_test.go: "//deprecated"`, "the mark of Go's own API manifest"},
		{`gauntlet/stdlib/webidl/page.go: "// `, "J the browser's declarations are drafted in"},
		{`gauntlet/stdlib/win32.go: "//[^\\n]*"`, "C's comments, taken out of the SDK's headers"},
		{`gauntlet/stdlib/win32.go: "//"`, "win32.oro's comment lines, dropped before its link line is read"},
		{`gauntlet/stdlib/winhdr/draft.go: "//"`, "a hand declaration's comment, passed over"},
		{`gauntlet/stdlib/capital_test.go: "//"`, "a hand declaration's comment, passed over"},
		{`gauntlet/stdlib/winhdr/draft.go: "// "`, "J the generator writes"},
		{`gauntlet/stdlib/winhdr/evidence.go: "// "`, "J the generator writes"},
		{`gauntlet/stdlib/winhdr/evidence.go: "// COM's "`, "J the generator writes"},
		{`gauntlet/stdlib/winhdr/com.go: "// left out: "`, "J the generator writes"},
		{`gauntlet/stdlib/winhdr/com.go: "// a new one, `, "J the generator writes"},
		{`gauntlet/stdlib/winhdr/com.go: "// the same object, `, "J the generator writes"},
		{`gauntlet/stdlib/win32five_test.go: "// ---- drafted"`, "the line the generator writes before what it drafted, and a generator's change is read"},
		{`gauntlet/stdlib/winhdr/fn.go: "// left out, "`, "J the generator writes"},
		{`gauntlet/stdlib/winhdr/fn.go: "// "`, "J the generator writes"},
		{`gauntlet/stdlib/winhdr/freed.go: "// "`, "J the generator writes"},
		{`gauntlet/stdlib/win32d3d11_test.go: "// ---- drafted off"`, "J the generator writes"},
		{`gauntlet/stdlib/winhdr/classes.go: "//[^\\n]*"`, "a C header's comments"},
		{`cmd/check/quotes.go: "// gone"`, "the endings step's, which reads every file and is never reused"},
		{`cmd/build/win_link_test.go: "//other.example/z"`, "a link with no scheme"},
		{`ir/changed_test.go: "//[^\\n]*"`, "a program's comments, blanked before its claims are mutated"},
		{`cmd/gen/edited_test.go: "// a comment\n\n"`, "an edit of a program, a line above it that means nothing"},
		{`ir/java/double.go: "// THE QUOTIENT OF A 128-BIT NATURAL`, "Java the printer writes"},
	}
	exempted := func(f string) (string, bool) {
		for _, e := range exempt {
			// a prefix ending in its closing quote is the whole literal
			if strings.HasPrefix(f, e.at) {
				return e.at, true
			}
		}
		return "", false
	}
	used := map[string]bool{}
	scanned := 0
	for _, p := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		inRun := false
		for _, r := range run {
			inRun = inRun || strings.HasPrefix(p, r)
		}
		if !inRun || strings.HasPrefix(p, "cmd/check/") && strings.HasSuffix(p, "_test.go") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		found, err := commentReads(p, string(b))
		if err != nil {
			t.Fatal(err)
		}
		scanned++
		for _, f := range found {
			if at, ok := exempted(f); ok {
				used[at] = true
				continue
			}
			t.Errorf("a step keyed on a program's image reads a comment it drops: %s; make it a directive or key the reader on bytes", f)
		}
	}
	for _, e := range exempt {
		if !used[e.at] {
			t.Errorf("the exemption %s (%s) matches no literal: remove it", e.at, e.why)
		}
	}
	if scanned < 300 {
		t.Fatalf("scanned %d files: the scan cannot see the code it guards", scanned)
	}
}

// THE DECLARATIONS ARE KEYED ON WHAT THEY READ (keys.go's toolingReads): an edit of the IR leaves the tooling step's key and moves
// the acceptance step's, whose programs the whole compiler builds; an edit of a target moves both. PlantToolingReadsAll keys the
// declarations on the whole base.
func TestToolingIsKeyedOnWhatItReads(t *testing.T) {
	base := map[string]string{"ir/i.go": "a", "targets/go/x.oro": "a", "core/c.go": "a", "gauntlet/stdlib/s_test.go": "a", "eval/e.go": "a"}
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
	moved := func(edited, step string) bool { return keysWith(edited).of(step) != k0.of(step) }
	for _, c := range []struct {
		edited             string
		tooling, accepting bool
	}{
		{"ir/i.go", false, true},
		{"eval/e.go", false, true},
		{"targets/go/x.oro", true, true},
		{"core/c.go", true, true},
		{"gauntlet/stdlib/s_test.go", true, true},
	} {
		if moved(c.edited, "tooling") != c.tooling || moved(c.edited, "acceptance") != c.accepting {
			t.Errorf("%s edited: tooling moved %v (want %v), acceptance %v (want %v)", c.edited,
				moved(c.edited, "tooling"), c.tooling, moved(c.edited, "acceptance"), c.accepting)
		}
	}
	PlantToolingReadsAll = true
	defer func() { PlantToolingReadsAll = false }()
	k0 = keysWith("")
	if !moved("ir/i.go", "tooling") {
		t.Error("with the declarations keyed on the base, an IR edit should move their key, so the witness can fail")
	}
}

// THE DECLARATIONS' STEP READS ITS DEPENDENCIES ALONE (keys.go's toolingReads): every package of the repository the surveys' tests
// link is in its read set, so a change outside it cannot change their verdict. The scan is `go list`'s; a file read by a path
// built at run time is the daily run from scratch's to catch.
func TestToolingReadsItsDependenciesAlone(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "list", "-deps", "-test", "-f", "{{.ImportPath}}", "./gauntlet/stdlib/")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, pkg := range strings.Fields(string(out)) {
		if !strings.HasPrefix(pkg, "github.com/hamzamez/oroboros/") || strings.Contains(pkg, "[") || strings.HasSuffix(pkg, ".test") {
			continue
		}
		n++
		dir := strings.TrimPrefix(pkg, "github.com/hamzamez/oroboros/") + "/x.go"
		if !toolingReads(dir) {
			t.Errorf("the surveys link %s, which the tooling step's key does not read", pkg)
		}
	}
	if n < 3 || toolingReads("ir/x.go") {
		t.Fatalf("%d packages, and ir read: the scan cannot see what it guards", n)
	}
}

// EVERY SURVEY THAT BUILDS A PROGRAM IS THE ACCEPTANCE STEP'S (keys.go's acceptanceTests): a test of gauntlet/stdlib that reaches
// cmd/build, by its helper oroBuild or a command naming ./cmd/, reads the whole compiler, so the tooling step, keyed on less, must
// not run it. Found by the tests' calls on their own source.
func TestEveryTestThatBuildsIsAcceptances(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(root, "gauntlet", "stdlib", "*_test.go"))
	bodies := map[string]string{}
	calls := map[string]map[string]bool{}
	call := regexp.MustCompile(`\b([A-Za-z_]\w*)\(`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, f, b, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil {
				body := string(b[fs.Position(fd.Body.Pos()).Offset:fs.Position(fd.Body.End()).Offset])
				bodies[fd.Name.Name] = body
				calls[fd.Name.Name] = map[string]bool{}
				for _, m := range call.FindAllStringSubmatch(body, -1) {
					calls[fd.Name.Name][m[1]] = true
				}
			}
		}
	}
	reach := map[string]bool{}
	for n, b := range bodies {
		if strings.Contains(b, "oroBuild(") || strings.Contains(b, "./cmd/") {
			reach[n] = true
		}
	}
	for grew := true; grew; {
		grew = false
		for n, cs := range calls {
			if reach[n] {
				continue
			}
			for c := range cs {
				if reach[c] {
					reach[n], grew = true, true
					break
				}
			}
		}
	}
	listed := regexp.MustCompile(acceptanceTests)
	found := 0
	for n := range bodies {
		if !strings.HasPrefix(n, "Test") {
			continue
		}
		if reach[n] {
			found++
		}
		if reach[n] != listed.MatchString(n) {
			t.Errorf("%s builds programs %v, and the acceptance step's list has it %v", n, reach[n], listed.MatchString(n))
		}
	}
	if found == 0 {
		t.Fatal("no survey found that builds: the scan cannot see what it guards")
	}
}
