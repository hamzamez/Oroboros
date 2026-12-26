package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

const module = "github.com/hamzamez/oroboros/"

// THE EVIDENCE IS THE SURVEYS' ALONE (keys.go's surveys, measured). A line of it edited moves the steps and the packages that read it and no other; and no package whose key leaves it out names a file of it, by the strings of its own Go and by what it calls of the surveys'. The faults: everything keyed on it, as
// before; and the gauntlet's programs taken for evidence too, which tests do name.
func TestTheEvidenceIsTheSurveysAlone(t *testing.T) {
	base := []string{"gauntlet/stdlib/win32/prose.tsv", "gauntlet/stdlib/coverage.go", "gauntlet/windows/gen_wordcount.ll", "gauntlet/results/times.csv", "gauntlet/stdlib/acceptance/a.oro", "gauntlet/differential/cases/q.oro", "gauntlet/notbuilt.txt", "ir/i.go"}
	keys := func(edited string) treeKeys {
		return keysOf(slices.Clone(base), func(p string) ([]byte, bool) {
			if p == edited {
				return []byte("edited"), true
			}
			return []byte("a"), true
		}, "salt")
	}
	steps := []string{"emission", "gauntlet", "ir", "assemble", "differential", "book", "eval", "vet", "compiler", "tooling", "acceptance"}
	pkgs := []string{"ir", "cmd/build", "cmd/gen", "eval", "emit", "core", "cmd/check", "gauntlet/stdlib/webidl"}
	moved := func(edited string) string {
		var out []string
		was, now := keys(""), keys(edited)
		for _, s := range steps {
			if was.of(s) != now.of(s) {
				out = append(out, s)
			}
		}
		for _, p := range pkgs {
			if was.pkg(module+p) != now.pkg(module+p) {
				out = append(out, p)
			}
		}
		return strings.Join(out, " ")
	}
	for edited, want := range map[string]string{
		"gauntlet/stdlib/win32/prose.tsv":   "compiler tooling acceptance cmd/check gauntlet/stdlib/webidl",
		"gauntlet/stdlib/coverage.go":       "vet compiler tooling acceptance eval emit core cmd/check gauntlet/stdlib/webidl", // these three read the repository's Go as text
		"gauntlet/windows/gen_wordcount.ll": "emission gauntlet ir assemble differential book eval compiler acceptance cmd/check gauntlet/stdlib/webidl",
		"gauntlet/results/times.csv":        "emission gauntlet ir assemble differential book eval compiler acceptance cmd/check gauntlet/stdlib/webidl",
		"gauntlet/notbuilt.txt":             "emission gauntlet ir assemble differential book eval compiler acceptance ir cmd/build cmd/gen eval emit core cmd/check gauntlet/stdlib/webidl",
		"gauntlet/differential/cases/q.oro": "emission gauntlet ir assemble differential book eval compiler acceptance ir cmd/build cmd/gen eval emit core cmd/check gauntlet/stdlib/webidl",
		"gauntlet/stdlib/acceptance/a.oro":  "emission gauntlet ir assemble differential book eval compiler tooling acceptance ir cmd/build cmd/gen eval emit core cmd/check gauntlet/stdlib/webidl",
	} {
		if got := moved(edited); got != want {
			t.Errorf("%s edited moves\n%s; want\n%s", edited, got, want)
		}
	}
	if strangers := namesOutsideTheirKeys(t); len(strangers) > 0 {
		t.Errorf("a test names a file that its package's key leaves out (packageReads), so an edit of it would leave the test's verdict standing: %s", strings.Join(strangers, "; "))
	}
	if !planted.Due(t) {
		return
	}
	PlantEvidenceKeyed = true
	got := moved("gauntlet/stdlib/win32/prose.tsv")
	PlantEvidenceKeyed = false
	if !strings.Contains(got, "emission") || !strings.Contains(got, "cmd/build") {
		t.Errorf("PlantEvidenceKeyed moves %s, so the first half cannot fail", got)
	}
	PlantProgramsAreEvidence = true
	left := namesOutsideTheirKeys(t)
	PlantProgramsAreEvidence = false
	if len(left) < 10 {
		t.Errorf("PlantProgramsAreEvidence is seen by %d names, so the second half cannot fail", len(left))
	}
}

// namesOutsideTheirKeys are the strings of the compiler's packages that name a file, or a folder of files, which their keys leave out, and what they call of the surveys' packages that may read one.
func namesOutsideTheirKeys(t *testing.T) (out []string) {
	t.Helper()
	k, err := (&checker{root: "../.."}).treeKeys(false)
	if err != nil {
		t.Fatal(err)
	}
	r := &reacher{root: "../.."}
	for _, f := range k.files {
		r.files = append(r.files, f.path)
	}
	dirs := map[string]bool{}
	for _, f := range k.files {
		if d := filepath.ToSlash(filepath.Dir(f.path)); strings.HasSuffix(f.path, ".go") && !strings.HasPrefix(d, "cmd/check") && !strings.HasPrefix(d, "gauntlet") && !strings.HasPrefix(d, "docs") && !strings.HasPrefix(d, "experiments") && d != "." {
			dirs[d] = true
		}
	}
	if len(dirs) < 12 {
		t.Fatalf("%d packages looked at", len(dirs))
	}
	for d := range dirs {
		files, _ := filepath.Glob(filepath.Join("../..", filepath.FromSlash(d), "*.go"))
		for _, file := range files {
			f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			surveyed := map[string]bool{}
			for _, i := range f.Imports {
				if p, _ := strconv.Unquote(i.Path.Value); strings.HasPrefix(p, module+"gauntlet/stdlib/") {
					surveyed[p[strings.LastIndexByte(p, '/')+1:]] = true
				}
			}
			ast.Inspect(f, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.SelectorExpr:
					if i, ok := x.X.(*ast.Ident); ok && surveyed[i.Name] && x.Sel.Name != "ReadHand" { // which reads targets/ alone
						out = append(out, fmt.Sprintf("%s calls %s.%s", filepath.ToSlash(file), i.Name, x.Sel.Name))
					}
				case *ast.BasicLit:
					s, err := strconv.Unquote(x.Value)
					if err != nil || x.Kind != token.STRING {
						return true
					}
					p := r.named(d, s)
					if !strings.HasPrefix(p, "gauntlet/") || strings.HasPrefix(p, "gauntlet/check") { // the baseline is keyed by what a test names of it (testimage.go)
						return true
					}
					for _, f := range r.files {
						if (f == p || strings.HasPrefix(f, p+"/")) && !packageReads(module+d, f) && !strings.HasSuffix(f, ".go") {
							out = append(out, fmt.Sprintf("%s names %s", filepath.ToSlash(file), f))
							break
						}
					}
				}
				return true
			})
		}
	}
	return out
}

// readsTree is a small tree: a target w of three modules, one that takes nothing, what belongs to all of it, a program and a package of tests.
var readsTree = map[string]string{
	"targets/w/base.oro": "backend go\nset Int = host \"int\"\nrepr -2^63..2^63-1 word\n\nmodule w {\n    pub fn all() (Int) pure { host expr \"all()\" }\n}\n",
	"targets/w/a.oro":    "module w/a {\n    pub fn f() (Int) pure { host expr \"f()\" }\n}\n",
	"targets/w/b.oro":    "module w/b {\n    use w/c\n    pub fn g() (Int) pure { host expr \"g()\" }\n    pub fn h(x ∈ c.S) (Int) pure { host expr \"h(${x})\" }\n}\n",
	"targets/w/c.oro":    "module w/c {\n    pub set S = 0..3\n    pub fn i() (Int) pure { host expr \"i()\" }\n}\n",
	"targets/w/d.oro":    "module w/d {\n    pub fn j() (Int) pure { host expr \"j()\" }\n}\n",
	"targets/other.oro":  "module other {\n    pub fn k() (Int) pure { host expr \"k()\" }\n}\n",
	"lib/m.oro":          "use w/d\n\npub fn n() (Int) { d.j() }\n",
	"examples/x/p.oro":   "use w/b\n\nexport fn f() (Int) { b.h(1) }\n",
	"p/p.go":             "package p\n",
	"p/p_test.go": `package p

import "testing"

var table = []string{"use w/a\n"}

func TestA(t *testing.T)     { compile("use w/a\n\nexport fn f() (Int) { a.f() }\n") }
func TestTable(t *testing.T) { for _, s := range table { compile(s) } }
func TestFile(t *testing.T)  { compile(read("../examples/x/p.oro")) }
func TestLib(t *testing.T)   { compile("use m\n\nexport fn f() (Int) { m.n() }\n") }
func TestNone(t *testing.T)  { compile("export fn f() (Int) { 1 }\n") }
func TestWhole(t *testing.T) { LoadTargetLayers("w") }
func TestWalk(t *testing.T)  { filepath.WalkDir("../targets", nil) }
func TestOne(t *testing.T)   { read("../targets/w/c.oro") }
func TestTidy(t *testing.T)  { read("../targets"); compile("use w/a\n"); tidy(".") }
func TestRuns(t *testing.T)  { exec.Command("go", "test", "./q") }

func tidy(d string) { filepath.WalkDir(d, nil) } // a folder of its own, whatever its caller names

func compile(string)     {}
func read(string) string { return "" }
`,
}

// treeAt writes the files, one of them edited, and gives the keys of the tree and a reacher over it.
func treeAt(t *testing.T, edited, with string) (treeKeys, *reacher) {
	t.Helper()
	root := t.TempDir()
	var paths []string
	all := maps.Clone(readsTree)
	if edited != "" {
		all[edited] = with
	}
	for p, s := range all {
		at := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}
	k := keysOf(paths, func(p string) ([]byte, bool) { return []byte(all[p]), true }, "salt")
	return k, newReacher(root, k.files)
}

// A TEST IS KEYED ON THE TARGET FILES IT REACHES (testreads.go): by its own strings, a variable's it names, a program's in a file it names and a library module's; what a module uses is reached with it; what belongs to the whole target is every test's; one that asks for the whole, or walks the folder, has all of it. The fault
// leaves out the programs in files, and the test of one keeps its key when what that program uses is edited.
func TestATestIsKeyedOnTheTargetFilesItReaches(t *testing.T) {
	tests := []string{"TestA", "TestTable", "TestFile", "TestLib", "TestNone", "TestWhole", "TestWalk", "TestOne", "TestTidy", "TestRuns"}
	of := func(edited, with string) map[string]string {
		k, r := treeAt(t, edited, with)
		out := map[string]string{}
		for n, x := range r.tests("p", tests) {
			out[n] = k.reached(x)
		}
		return out
	}
	was := of("", "")
	moved := func(edited, with string) string {
		var out []string
		now := of(edited, with)
		for _, n := range tests {
			if now[n] != was[n] {
				out = append(out, strings.TrimPrefix(n, "Test"))
			}
		}
		return strings.Join(out, " ")
	}
	edit := func(p string) string { return strings.Replace(readsTree[p], "(Int)", "(0..9)", 1) }
	for _, c := range []struct{ edited, with, want string }{
		{"targets/w/a.oro", edit("targets/w/a.oro"), "A Table Whole Walk Tidy Runs"},
		{"targets/w/b.oro", edit("targets/w/b.oro"), "File Whole Walk Runs"},
		{"targets/w/c.oro", edit("targets/w/c.oro"), "File Whole Walk One Runs"},
		{"targets/w/d.oro", edit("targets/w/d.oro"), "Lib Whole Walk Runs"},
		{"targets/w/d.oro", "// a comment\n" + readsTree["targets/w/d.oro"], "Lib Whole Walk Runs"},                                                     // its lines move
		{"targets/w/d.oro", strings.TrimSuffix(readsTree["targets/w/d.oro"], "\n") + " // a comment\n", ""},                                             // read by its tokens
		{"targets/w/new.oro", "module w/new {\n    pub fn l() (Int) pure { host expr \"l()\" }\n}\n", "Whole Walk Runs"},                                // a module nobody says
		{"targets/w/new.oro", "module w/a {\n    pub fn f2() (Int) pure { host expr \"l()\" }\n}\n", "A Table Whole Walk Tidy Runs"},                    // more of one that some do
		{"targets/w/base.oro", edit("targets/w/base.oro"), "A Table File Lib None Whole Walk One Tidy Runs"},                                            // the whole target's
		{"targets/other.oro", edit("targets/other.oro"), "A Table File Lib None Whole Walk One Tidy Runs"},                                              // a target of one file
		{"targets/fresh.oro", "module fresh {\n    pub fn o() (Int) pure { host expr \"o()\" }\n}\n", "A Table File Lib None Whole Walk One Tidy Runs"}, // one more target
	} {
		if got := moved(c.edited, c.with); got != c.want {
			t.Errorf("%s edited moves %q, want %q", c.edited, got, c.want)
		}
	}
	// AND THE REPOSITORY'S OWN HAVE ONE. Names are followed without scopes, so a name for a helper of every test can take them all: a walk of any folder did, for 752 of cmd/build's 769 and all of ir's, and every case above held.
	k, err := (&checker{root: "../.."}).treeKeys(false)
	if err != nil {
		t.Fatal(err)
	}
	root, _ := filepath.Abs("../..")
	real, n, whole := newReacher(root, k.files), 0, 0
	for _, d := range []string{"cmd/build", "cmd/gen", "ir"} {
		var ts []string
		for f := range mentionsOf(filepath.Join(root, d)) {
			if strings.HasPrefix(f, "Test") && len(f) > 4 && f[4] >= 'A' && f[4] <= 'Z' {
				ts = append(ts, f)
			}
		}
		for _, x := range real.tests(d, ts) {
			if n++; x.all {
				whole++
			}
		}
	}
	t.Logf("%d tests, %d of them on all of targets/", n, whole)
	if n < 1000 || whole*10 > n {
		t.Errorf("of %d tests %d are keyed on all of targets/, more than a tenth: some name that many reach is taken for a read of it", n, whole)
	}
	// a compiler that a test starts is told to say what it reads: no test makes an environment of its own, but for a program that is none, and says so
	envs := 0
	for _, d := range []string{"cmd/build", "cmd/gen", "ir", "ir/*", "presburger"} {
		files, _ := filepath.Glob(filepath.Join(root, d, "*.go"))
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for l := range strings.Lines(string(b)) {
				if _, e, ok := strings.Cut(l, ".Env = "); ok {
					envs++
					if !strings.Contains(e, "os.Environ()") && !strings.Contains(e, "witnessEnv(") && !strings.Contains(e, "// no compiler: ") && !strings.Contains(e, ".Env,") {
						t.Errorf("%s starts a process in an environment that is not this one's and more, so nobody would hear what a compiler reads there: %s", f, strings.TrimSpace(l))
					}
				}
			}
		}
	}
	if envs < 10 {
		t.Errorf("%d environments seen: the scan cannot see what it guards", envs)
	}
	// a package whose tests' program carries the targets has no reach
	for p, has := range map[string]bool{"./cmd/build": false, "./cmd/gen": false, "./ir/...": false, "./presburger": false, "./library": true, "./cmd/oro": true} {
		out, err := exec.Command("go", "list", "-deps", "-test", "-f", "{{.ImportPath}}", strings.Replace(p, "./", module, 1)).Output()
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains("\n"+strings.ReplaceAll(string(out), "\r", ""), "\n"+strings.TrimSuffix(module, "/")+"\n"); got != has {
			t.Errorf("%s holds the library: %v, and carriesLibrary says %v", p, got, has)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantReachOfNoFile = true
	defer func() { PlantReachOfNoFile = false }()
	was = of("", "")
	if got := moved("targets/w/b.oro", edit("targets/w/b.oro")); got != "Whole Walk Runs" {
		t.Errorf("PlantReachOfNoFile: b edited moves %q, so this test cannot see it", got)
	}
}

// the helper's programs run where ORO_READS_TREE names a tree: each reads it as a test of the compiler might.
func readsHelper(t *testing.T) (root string) {
	if root = os.Getenv("ORO_READS_TREE"); root == "" {
		t.Skip("run by TestARunSaysWhatItRead")
	}
	helperPlants()
	t.Parallel()
	return root
}

func loadsOf(t *testing.T, root, src string) {
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := emit.LoadTargetOf(p, "w", []string{filepath.Dir(p), filepath.Join(root, "targets")}, []string{filepath.Dir(p), filepath.Join(root, "lib")}); err != nil {
		t.Fatal(err)
	}
}

var (
	readsOnce    sync.Once
	helperPlants = sync.OnceFunc(core.PlantsFromEnv) // before any load
)

func TestReadsHelperA(t *testing.T) {
	loadsOf(t, readsHelper(t), "use w/a\n\nexport fn f() (Int) { a.f() }\n")
}
func TestReadsHelperBuilt(t *testing.T) {
	root, m := readsHelper(t), "d"
	t.Run("sub", func(t *testing.T) {
		done := make(chan bool)
		go func() { defer close(done); loadsOf(t, root, "use w/"+m+"\n\nexport fn f() (Int) { "+m+".j() }\n") }()
		<-done
	})
}
func TestReadsHelperOnce(t *testing.T) {
	root := readsHelper(t)
	readsOnce.Do(func() { loadsOf(t, root, "use w/d\n\nexport fn f() (Int) { d.j() }\n") })
}
func TestReadsHelperOpens(t *testing.T) {
	if _, err := os.ReadFile(filepath.Join(readsHelper(t), "targets", "w", "d.oro")); err != nil {
		t.Fatal(err)
	}
}
func TestReadsHelperLists(t *testing.T) {
	at := filepath.Join(readsHelper(t), "targets")
	if err := filepath.WalkDir(at, func(string, os.DirEntry, error) error { return nil }); err != nil {
		t.Fatal(err)
	}
}
func TestReadsHelperWhole(t *testing.T) {
	if _, err := emit.LoadTargetLayers("w", []string{filepath.Join(readsHelper(t), "targets")}); err != nil {
		t.Fatal(err)
	}
}
func TestReadsHelperChild(t *testing.T) { // the load is another process's, which is told for whom it is
	c := exec.Command(os.Args[0], "-test.run=^TestReadsHelperBuilt$")
	readsHelper(t)
	c.Env = append(os.Environ(), planted.ReadsBy(t))
	if b, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
}

// A RUN SAYS WHAT IT READ (core/opened.go, askReads): a process of tests run together, each keyed on w/a and what is all the target's. The one that reads that keeps the narrow key; one whose program's path is made of two strings, one that starts a compiler, and one that loads the target whole are each found out, and they alone;
// a load made once for whoever comes first, and a file a test opens itself, are of nobody known, and no test of the process keeps the narrow key; and a log cut short says nothing. The faults: a load made once is the first's, and what the run read is not asked.
func TestARunSaysWhatItRead(t *testing.T) {
	keys, r := treeAt(t, "", "")
	reaches := reach{files: map[string]bool{}}
	for f := range r.tests("p", []string{"TestA"})["TestA"].files {
		reaches.files[f] = true
	}
	files := map[string]bool{}
	for _, f := range keys.files {
		files[f.path] = true
	}
	run := func(plant string, tests ...string) string {
		dir := t.TempDir()
		opens := filepath.Join(dir, "opens.txt")
		theirs, args := map[string]bool{}, make([]string, len(tests))
		for i, n := range tests {
			args[i] = "TestReadsHelper" + n
			theirs[args[i]] = true
		}
		cmd := exec.Command(os.Args[0], "-test.run="+only(args), "-test.parallel=6", "-test.testlogfile="+opens)
		cmd.Env = append(askedEnv(os.Environ(), dir), "ORO_READS_TREE="+r.root, "ORO_PLANTS="+plant, "ORO_CACHE_DIR="+t.TempDir())
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", tests, err, b)
		}
		cwd, _ := os.Getwd()
		said, whole := askReads(r.root, cwd, dir, opens)
		if !whole {
			t.Fatalf("%v: its log is not whole", tests)
		}
		var out []string
		for i, n := range tests {
			if p := said.outside(args[i], reaches, theirs, files); p != "" {
				out = append(out, n+" "+p)
			}
		}
		return strings.Join(out, "; ")
	}
	for _, c := range []struct {
		tests string
		want  string
	}{
		{"A", ""},
		{"A Built", "Built targets/w/d.oro"},
		{"A Child", "Child targets/w/d.oro"},
		{"A Whole", "Whole targets, whole"},
		{"A Lists", "A targets, listed; Lists targets, listed"},
		{"A Once", "A targets/w/d.oro; Once targets/w/d.oro"},
		{"A Opens", "A targets/w/d.oro; Opens targets/w/d.oro"},
		{"A Opens Built", "A targets/w/d.oro; Opens targets/w/d.oro; Built targets/w/d.oro"}, // the compiler opened it once, and somebody else once
	} {
		if got := run("", strings.Fields(c.tests)...); got != c.want {
			t.Errorf("%s together: %q read more than their keys, want %q", c.tests, got, c.want)
		}
	}
	if _, whole := askReads(r.root, ".", t.TempDir(), filepath.Join(t.TempDir(), "none")); whole {
		t.Error("a run that left no log is taken for one that read nothing")
	}
	if !planted.Due(t) {
		return
	}
	if got := run("core.PlantOnceIsOneTests", "A", "Once"); strings.Contains(got, "A targets") {
		t.Errorf("PlantOnceIsOneTests: %q, so this test cannot see it", got)
	}
	PlantReachUnasked = true
	defer func() { PlantReachUnasked = false }()
	if got := run("", "A", "Built"); got != "" {
		t.Errorf("PlantReachUnasked: %q, so this test cannot see it", got)
	}
}

// A FILE A PACKAGE'S TESTS OPENED AND ITS KEY LEAVES OUT IS IN THEIR KEYS FROM THEN ON (asked.end): the run that saw it says so, and an edit of the file then reruns them. The fault leaves it out all the same.
func TestAStrangerIsKeyedFromThenOn(t *testing.T) {
	const pkg = module + "ir"
	keys := func(text string) treeKeys {
		return keysOf([]string{"gauntlet/stdlib/win32/prose.tsv", "ir/i.go"}, func(p string) ([]byte, bool) {
			if strings.HasSuffix(p, ".tsv") {
				return []byte(text), true
			}
			return []byte("a"), true
		}, "salt")
	}
	reused := func(text string) (string, bool) {
		k := keys("a")
		c := &checker{root: t.TempDir(), work: t.TempDir(), keys: k, testKeys: map[string]string{pkg + " TestX": "K"}, testReach: map[string]reach{}, narrow: map[string]string{pkg + " TestX": "N"}}
		a := c.newAsked()
		dir, opens := a.folder()
		log := "# test log\nopen " + filepath.Join(c.root, "gauntlet", "stdlib", "win32", "prose.tsv") + "\nopen " + filepath.Join(c.root, "ir", "i.go") + "\n"
		if err := os.WriteFile(opens, []byte(log), 0o644); err != nil {
			t.Fatal(err)
		}
		a.took(pkg, filepath.Join(c.root, "ir"), dir, opens, map[testKey]testEvent{{pkg, "TestX"}: {Action: "pass"}})
		said := a.end()
		return said, c.testKeys[pkg+" TestX"] == "N"+keys(text).also(c.strangers[pkg])
	}
	if said, same := reused("a"); !same || !strings.Contains(said, "ir: gauntlet/stdlib/win32/prose.tsv") {
		t.Errorf("the file as it was: reused %v, %q", same, said)
	}
	if _, same := reused("b"); same {
		t.Error("the file edited, and the test's verdict stands")
	}
	if !planted.Due(t) {
		return
	}
	PlantStrangersUnkeyed = true
	defer func() { PlantStrangersUnkeyed = false }()
	if _, same := reused("b"); !same {
		t.Error("PlantStrangersUnkeyed reruns the test, so this one cannot fail")
	}
}

// THE STEP RUNS A TEST AGAIN WHERE WHAT IT READS CHANGED, AND NOT OTHERWISE, end to end: the compiler step over a module of one package whose three tests read a target's file by its name, another by a name put together, and none. The first run keeps each key by what it saw; then a file is edited and the step runs again
// with what the first one recorded. The one that hid its file's name reruns whatever is edited there. The fault records the narrow key unasked, and that test's verdict stands though what it read has changed.
func TestTheStepRunsWhatReadsTheEdit(t *testing.T) {
	was := compilerPackages
	compilerPackages = []string{"./presburger/"}
	otherSteps[module+"presburger"] = map[string]bool{} // run by its list, and not whole, as a small package is, which nobody asks what it read
	defer func() { compilerPackages = was; delete(otherSteps, module+"presburger") }()
	reran := func(edits ...string) (out []string) {
		root := t.TempDir()
		tree := map[string]string{
			"go.mod": "module " + strings.TrimSuffix(module, "/") + "\n\ngo 1.22\n", "presburger/p.go": "package presburger\n", "gauntlet/check/testtimes.txt": "\n",
			"presburger/p_test.go": `package presburger

import (
	"os"
	"testing"
)

var _ = os.Args

func TestNames(t *testing.T) { os.ReadFile("../targets/w/a.oro") }
func TestHides(t *testing.T) { n := "b"; os.ReadFile("../tar" + "gets/w/" + n + ".oro") }
func TestNone(t *testing.T)  {}
`}
		for p, s := range readsTree {
			if strings.HasPrefix(p, "targets/") {
				tree[p] = s
			}
		}
		step := func(prior runRecord) (runRecord, map[string]bool) {
			var paths []string
			for p, s := range tree {
				at := filepath.Join(root, filepath.FromSlash(p))
				if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(at, []byte(s), 0o644); err != nil {
					t.Fatal(err)
				}
				paths = append(paths, p)
			}
			c := &checker{root: root, work: filepath.Join(root, ".check"), testProcs: 1, incremental: true, prior: prior}
			if err := os.MkdirAll(filepath.Join(c.work, "logs"), 0o755); err != nil {
				t.Fatal(err)
			}
			c.keys = keysOf(paths, func(p string) ([]byte, bool) { return []byte(tree[p]), true }, "salt")
			if r := c.compilerStep(); r.status != pass {
				t.Fatalf("%s %s\n%s", r.status, r.detail, r.log)
			}
			rec := runRecord{Tests: maps.Clone(prior.Tests), Strangers: c.strangers}
			if rec.Tests == nil {
				rec.Tests = map[string]string{}
			}
			for n, ok := range c.testsPassed {
				if ok {
					rec.Tests[n] = c.testKeys[n]
				}
			}
			return rec, c.testsPassed
		}
		// each in a process of its own, as a first run of one test is: together, the one that hides takes the others' keys
		first := runRecord{Tests: map[string]string{}}
		src := tree["presburger/p_test.go"]
		for _, n := range []string{"TestNames", "TestHides", "TestNone"} {
			only := src
			for _, l := range strings.Split(src, "\n") {
				if strings.HasPrefix(l, "func Test") && !strings.HasPrefix(l, "func "+n+"(") {
					only = strings.Replace(only, l+"\n", "", 1)
				}
			}
			tree["presburger/p_test.go"] = only
			rec, _ := step(runRecord{})
			for x, k := range rec.Tests {
				first.Tests[x] = k
			}
		}
		tree["presburger/p_test.go"] = src
		if len(first.Tests) != 3 {
			t.Fatalf("%d verdicts recorded, want 3", len(first.Tests))
		}
		for _, e := range edits {
			had := tree[e]
			tree[e] = strings.Replace(had, "(Int)", "(0..9)", 1)
			_, ran := step(first)
			tree[e] = had
			var ns []string
			for n := range ran {
				ns = append(ns, n[strings.LastIndex(n, " Test")+5:])
			}
			slices.Sort(ns)
			out = append(out, strings.Join(ns, " "))
		}
		return out
	}
	edits, want := []string{"targets/w/a.oro", "targets/w/b.oro", "targets/w/d.oro"}, []string{"Hides Names", "Hides", "Hides"}
	if got := reran(edits...); !slices.Equal(got, want) {
		t.Errorf("%q edited, each, reruns %q; want %q", edits, got, want)
	}
	if !planted.Due(t) {
		return
	}
	PlantReachUnasked = true
	defer func() { PlantReachUnasked = false }()
	if got := reran("targets/w/b.oro"); got[0] != "" {
		t.Errorf("PlantReachUnasked: b edited reruns %q, so this test cannot see it", got)
	}
}
