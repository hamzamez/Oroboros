package main

// A TEST IS KEYED ON THE TARGET FILES ITS PROGRAMS CAN REACH (testreads-2026-12-25).
//
// A verdict is a function of what the test reads, v(t) = v(tree|R(t)), so a pass under a tree equal on any S ⊇ R(t) is this one's (Mokhov, Mitchell and Peyton Jones, "Build Systems à la Carte", verifying traces). Of targets/ the key took S to be all of it, and one browser declaration ran
// 2,185 tests again.
//
// WHAT A TEST CAN READ THERE IS WORKED OUT. A compile loads the part of its target that its program's text reaches (emit/loadpart.go), a closure monotone in the words it begins from. A test's programs are made of strings the test holds and of files its strings name: so the closure of all of
// them at once holds the closure of each. That is S(t): the files reached, whole, on every target, from the strings of the functions and variables the test names, as testimage.go follows them, of the files these name, and of the library's modules they mention.
//
// AND EACH RUN IS ASKED WHETHER IT HELD, since a path may be put together of pieces that no string is, a target may be loaded whole, and a test may open a file itself. The compiler writes each load it makes, for which test and of which files (core/opened.go), in the test's process and in each it
// starts; Go's own log of the test program's opens has those the compiler did not make. A test that read a file outside its S(t) keeps the key it had, on all of targets/, and one whose process was not asked likewise. So the closure decides nothing by itself: a verdict is
// kept under the narrow key only by a run that was seen to read no more. What neither sees is a load that a test shares with another by a table of its own, of a path no string says: the daily run from scratch is the oracle of that, as of every key.

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/hamzamez/oroboros/emit"
)

// PlantReachOfNoFile leaves out of a test's reach the programs in the files its strings name; PlantReachUnasked records the narrow key whatever the run read (TestATestIsKeyedOnTheTargetFilesItReaches, TestARunSaysWhatItRead).
var PlantReachOfNoFile, PlantReachUnasked bool

// wholeTargets are the names by which a test asks for a target whole.
var wholeTargets = map[string]bool{"LoadTargetLayers": true, "LoadTarget": true, "loadTarget": true, "loadTargetLayers": true}

// carriesLibrary are the packages whose tests' program holds the whole of targets/ and lib/ in it: none of their tests has a reach (TestATestIsKeyedOnTheTargetFilesItReaches asks go which these are).
var carriesLibrary = map[string]bool{"github.com/hamzamez/oroboros/library": true, "github.com/hamzamez/oroboros/cmd/oro": true}

// walkers are the calls that list a folder: of targets/ by its name, that is all of it. One given its folder by a variable is found out by the run.
var walkers = map[string]bool{"WalkDir": true, "Walk": true, "Glob": true, "ReadDir": true, "DirFS": true, "CopyFS": true, "OpenRoot": true}

// reach is what a test can read of targets/: these files, or all.
type reach struct {
	all   bool
	opens bool // it names a file or the folder of targets/ to open: nobody says for which test that is, so it runs apart from those that do not (plan)
	files map[string]bool
}

func (r reach) holds(p string) bool { return r.all || r.files[p] }

// reacher works out the reach of the tests of a tree at root.
type reacher struct {
	root    string
	files   []string // the tree's, in path order
	targets []string
	reads   []*emit.Reads // of each target; nil where a load of it is always whole
	library map[string]emit.Mentions
	mu      sync.Mutex
	said    map[string]emit.Mentions
	texts   map[string]string
}

// newReacher is one of the files of a tree, as the check hashed them.
func newReacher(root string, files []fileSum) *reacher {
	r := &reacher{root: root, library: map[string]emit.Mentions{}, said: map[string]emit.Mentions{}, texts: map[string]string{}}
	named := map[string]bool{}
	for _, f := range files {
		r.files = append(r.files, f.path)
		if rest, ok := strings.CutPrefix(f.path, "targets/"); ok {
			n, _, dir := strings.Cut(rest, "/")
			if n = strings.TrimSuffix(n, ".oro"); (dir || strings.HasSuffix(rest, ".oro")) && !named[n] {
				named[n] = true
				r.targets = append(r.targets, n)
			}
		}
	}
	sort.Strings(r.targets)
	lib := filepath.Join(root, "lib")
	for m, t := range emit.LibraryTexts(lib) {
		r.library[m] = emit.MentionsOf(t)
	}
	r.reads = make([]*emit.Reads, len(r.targets))
	r.each(func(i int) {
		r.reads[i] = emit.ReadsOf(r.targets[i], []string{filepath.Join(root, "targets")}, []string{lib})
	})
	return r
}

// each does f for every target, beside each other.
func (r *reacher) each(f func(int)) {
	var wg sync.WaitGroup
	for i := range r.targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f(i)
		}()
	}
	wg.Wait()
}

// of is what t says of a target, and what the library's modules it mentions say.
func (r *reacher) of(t string) []emit.Mentions {
	m, ok := r.said[t]
	if !ok {
		m = emit.MentionsOf(t)
		r.said[t] = m
	}
	out := []emit.Mentions{m}
	for _, ws := range [][]string{m.Words, m.Paths} {
		for _, w := range ws {
			if l, ok := r.library[w]; ok {
				out = append(out, l)
			}
		}
	}
	return out
}

// text is the programs of the file or the folder at p: every .oro file, what a document of docs/ shows, and a file named by itself whatever it is.
func (r *reacher) text(p string) string {
	if t, ok := r.texts[p]; ok {
		return t
	}
	var b strings.Builder
	at, _ := slices.BinarySearch(r.files, p)
	for _, f := range r.files[at:] {
		if f != p && !strings.HasPrefix(f, p+"/") {
			if f > p+"0" { // past the folder, "0" the byte after "/"
				break
			}
			continue
		}
		if f == p || strings.HasSuffix(f, ".oro") || strings.HasPrefix(f, "docs/") {
			t, _ := os.ReadFile(filepath.Join(r.root, filepath.FromSlash(f)))
			b.Write(t)
			b.WriteByte('\n')
		}
	}
	r.texts[p] = b.String()
	return r.texts[p]
}

// named is the path of the tree that a string of a test in dir names, a pattern the folder it is of; "" where it names none.
func (r *reacher) named(dir, s string) string {
	s = filepath.ToSlash(s)
	if i := strings.IndexAny(s, "*%?["); i >= 0 {
		s = s[:strings.LastIndexByte(s[:i], '/')+1]
	}
	if s == "" || len(s) > 300 || strings.ContainsAny(s, "\n\t \"`") {
		return ""
	}
	for _, base := range []string{dir, "."} {
		p := path.Join(base, s)
		if p == "." || p == dir || strings.HasPrefix(p, "..") {
			continue
		}
		at, ok := slices.BinarySearch(r.files, p)
		if !ok { // a folder
			at, _ = slices.BinarySearch(r.files, p+"/")
			ok = at < len(r.files) && strings.HasPrefix(r.files[at], p+"/")
		}
		if ok {
			return p
		}
	}
	return ""
}

// under is what of a folder a test names where it says the folder and the rest apart, "../examples/" + name: the files there that its other strings name, and the whole folder where none does. A test that takes one it says no name of is found out by the run.
func (r *reacher) under(p string, held map[string]bool) []string {
	at, ok := slices.BinarySearch(r.files, p)
	if ok { // a file
		return []string{p}
	}
	in := r.files[at:]
	for i, f := range in {
		if f > p+"0" {
			in = in[:i]
			break
		}
	}
	var out []string
	for l := range held {
		if l = strings.Trim(filepath.ToSlash(l), "/"); l == "" || l == "." || strings.Contains(l, "..") || len(l) > 300 {
			continue
		}
		q := p + "/" + l
		if i, ok := slices.BinarySearch(in, q); ok {
			out = append(out, q)
		} else if i, _ = slices.BinarySearch(in, q+"/"); i < len(in) && strings.HasPrefix(in[i], q+"/") {
			out = append(out, r.under(q, held)...)
		}
	}
	if len(out) == 0 {
		return []string{p}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// mention is a function, a variable or a type of a package: what it names and the strings it holds.
type mention struct {
	names map[string]bool
	lits  []string
	walks []string // those in a call that lists a folder
}

// runsTests is whether it starts the tests of a package, in a process that nobody asks what it opens.
func (m *mention) runsTests() bool {
	return m.names["Command"] && slices.Contains(m.lits, "go") && slices.Contains(m.lits, "test")
}

// always names what acts without being named: init, TestMain, and a variable called _.
const always = "\x00"

// mentionsOf is each of the package in dir by its name, its tests' files and its own.
func mentionsOf(dir string) map[string]*mention {
	out := map[string]*mention{}
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, file := range files {
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			return nil
		}
		add := func(name string, d ast.Node) {
			if name == "init" || name == "TestMain" || name == "_" {
				name = always
			}
			m := out[name]
			if m == nil {
				m = &mention{names: map[string]bool{}}
				out[name] = m
			}
			ast.Inspect(d, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.Ident:
					m.names[x.Name] = true
				case *ast.CallExpr:
					if f, ok := x.Fun.(*ast.SelectorExpr); ok && walkers[f.Sel.Name] {
						for _, a := range x.Args {
							ast.Inspect(a, func(n ast.Node) bool {
								if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
									if s, err := strconv.Unquote(l.Value); err == nil {
										m.walks = append(m.walks, s)
									}
								}
								return true
							})
						}
					}
				case *ast.BasicLit:
					if s, err := strconv.Unquote(x.Value); err == nil && x.Kind == token.STRING {
						m.lits = append(m.lits, s)
					}
				}
				return true
			})
		}
		for _, d := range f.Decls {
			switch g := d.(type) {
			case *ast.FuncDecl:
				add(g.Name.Name, g)
			case *ast.GenDecl:
				for _, s := range g.Specs {
					switch v := s.(type) {
					case *ast.ValueSpec:
						for _, n := range v.Names {
							add(n.Name, v)
						}
					case *ast.TypeSpec:
						add(v.Name.Name, v)
					}
				}
			}
		}
	}
	return out
}

// tests is the reach of each test of the package in dir, "cmd/gen".
func (r *reacher) tests(dir string, tests []string) map[string]reach {
	r.mu.Lock()
	defer r.mu.Unlock()
	of := mentionsOf(filepath.Join(r.root, filepath.FromSlash(dir)))
	out := map[string]reach{}
	said := map[string][]emit.Mentions{}
	for _, t := range tests {
		if of[t] == nil {
			out[t] = reach{all: true}
			continue
		}
		seen, next := map[string]bool{}, []string{always, t}
		all, opens := false, false
		own, paths, held := map[string]bool{}, map[string]bool{}, map[string]bool{}
		var says []emit.Mentions
		for len(next) > 0 {
			n := next[len(next)-1]
			next = next[:len(next)-1]
			if seen[n] {
				continue
			}
			seen[n] = true
			all = all || wholeTargets[n]
			m := of[n]
			if m == nil {
				continue
			}
			for x := range m.names {
				next = append(next, x)
			}
			for _, l := range m.lits {
				if held[l] {
					continue
				}
				held[l] = true
				says = append(says, r.of(l)...)
				for _, m := range corpusMarks { // the lists of the corpus's programs
					if p := r.named(dir, l); strings.Contains(l, m) && p != "examples" && !strings.HasPrefix(p, "examples/") {
						paths["examples"], paths["gauntlet/differential/cases"] = true, true
					}
				}
				switch p := r.named(dir, l); {
				case p == "" || p == "targets" || p == "lib" || p == "cmd" || p == "gauntlet":
				case strings.HasPrefix(p, "targets/"):
					for _, f := range r.files {
						if f == p || strings.HasPrefix(f, p+"/") {
							own[f] = true
						}
					}
				default:
					paths[p] = true
				}
			}
			walks := slices.ContainsFunc(m.walks, func(l string) bool { return isTarget(r.named(dir, l) + "/") })
			all, opens = all || m.runsTests() || walks, opens || walks
		}
		if all {
			out[t] = reach{all: true, opens: opens || len(own) > 0}
			continue
		}
		if !PlantReachOfNoFile {
			for p := range paths {
				for _, q := range r.under(p, held) {
					if !paths[q] || q == p {
						says = append(says, r.of(r.text(q))...)
					}
				}
			}
		}
		out[t], said[t] = reach{files: own, opens: len(own) > 0}, says
	}
	got := make([]map[string][]string, len(r.targets))
	r.each(func(i int) {
		got[i] = map[string][]string{}
		for t, says := range said {
			if r.reads[i] != nil {
				got[i][t] = r.reads[i].Of(says)
			}
		}
	})
	at := filepath.ToSlash(r.root) + "/"
	for t := range said {
		for i, n := range r.targets {
			if r.reads[i] == nil { // a small target, every load of which has all of it
				for _, f := range r.files {
					if f == "targets/"+n+".oro" || strings.HasPrefix(f, "targets/"+n+"/") {
						out[t].files[f] = true
					}
				}
			}
			for _, f := range got[i][t] {
				out[t].files[strings.TrimPrefix(filepath.ToSlash(f), at)] = true
			}
		}
	}
	return out
}

// isTarget says a path is a target's declarations.
func isTarget(p string) bool { return strings.HasPrefix(p, "targets/") }

// reached is the key of what r holds of targets/, and of which targets there are.
func (k treeKeys) reached(r reach) string {
	h := sha256.New()
	at := ""
	for _, f := range k.files {
		if !isTarget(f.path) {
			continue
		}
		if top, _, _ := strings.Cut(strings.TrimPrefix(f.path, "targets/"), "/"); top != at {
			at = top
			fmt.Fprintf(h, "%s\n", top)
		}
		if r.holds(f.path) {
			fmt.Fprintf(h, "%s\x00%s\n", f.path, f.image)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// pkgNoTarget is pkgCode without targets/, what a test's reach stands beside.
func (k treeKeys) pkgNoTarget(p string, corpus bool) string {
	return k.over(func(f string) bool {
		return packageReads(p, f) && !strings.HasSuffix(f, "_test.go") && (corpus || !isCorpus(f)) && !isTarget(f)
	}, func(string) bool { return readsProgramsAsText(p) })
}

// readsAsked is what a process of tests said it read, and those it started.
type readsAsked struct {
	loads  []saidLoad
	direct map[string]bool // the files and the folders of targets/ that something opened for no load, so nobody knows for which test
	opened map[string]bool // every file of the tree that the tests' own process opened
}

// saidLoad is a load a process said: the test it was for, "" where it did not know, and its files, or those of the folders it had whole.
type saidLoad struct {
	test  string
	whole bool
	files []string
}

// askReads reads what a run of a package's tests in cwd wrote in dir, its program's log of opens at log. False where that is not whole.
func askReads(root, cwd, dir, log string) (readsAsked, bool) {
	at := filepath.ToSlash(root) + "/"
	inTree := func(p string) (string, bool) {
		if len(p) < len(at) || !strings.EqualFold(p[:len(at)], at) {
			return "", strings.EqualFold(p+"/", at)
		}
		return p[len(at):], true
	}
	out := readsAsked{direct: map[string]bool{}, opened: map[string]bool{}}
	b, err := os.ReadFile(log)
	if err != nil || len(b) == 0 {
		return out, false
	}
	opens := map[string]int{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 1<<16), 1<<24)
	for sc.Scan() {
		op, name, _ := strings.Cut(sc.Text(), " ")
		if name == "" {
			continue
		}
		if !filepath.IsAbs(name) {
			name = filepath.Join(cwd, name)
		}
		switch op {
		case "chdir":
			cwd = filepath.Clean(name)
		case "open":
			if p, ok := inTree(filepath.ToSlash(filepath.Clean(name))); ok && p != "" {
				out.opened[p] = true
				opens[p]++
			}
		}
	}
	files, _ := filepath.Glob(filepath.Join(dir, "reads-*"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return out, false
		}
		mine := false
		said, opened := map[string]bool{}, map[string]bool{}
		for l := range strings.Lines(string(b)) {
			w := strings.Split(strings.TrimSuffix(l, "\n"), "\t")
			switch w[0] {
			case "process":
				mine = slices.ContainsFunc(w[1:], func(a string) bool {
					p, ok := strings.CutPrefix(a, "-test.testlogfile=")
					return ok && filepath.Clean(p) == filepath.Clean(log)
				})
			case "open", "listed":
				if p, ok := inTree(w[1]); ok {
					if mine {
						opens[p]--
					}
					if w[0] == "open" {
						opened[p] = true
					}
				}
			case "part", "whole":
				s := saidLoad{test: w[1], whole: w[0] == "whole"}
				for _, f := range w[2:] {
					if strings.Contains(f, "/oroboros/library/") { // the library a compiler carries, which is the tree's (package library)
						s.whole, s.files = true, append(s.files, "targets")
						continue
					}
					if p, ok := inTree(f); ok && (p == "" || p == "targets" || isTarget(p)) {
						s.files = append(s.files, p)
						said[p] = true
					}
				}
				if len(s.files) > 0 {
					out.loads = append(out.loads, s)
				}
			default:
				return out, false // cut short
			}
		}
		for p := range opened { // by the compiler, of no load it said: a theory of all targets
			if isTarget(p) && !said[p] && !said["targets"] && !said[p[:strings.LastIndexByte(p, '/')]] {
				out.direct[p] = true
			}
		}
	}
	for p, n := range opens {
		if (isTarget(p) || p == "targets") && n > 0 {
			out.direct[p] = true
		}
	}
	return out, true
}

// outside is a file that test t, whose reach is r, may have read and its reach has not, "" where there is none; theirs are the tests of its process.
func (a readsAsked) outside(t string, r reach, theirs map[string]bool, files map[string]bool) string {
	if r.all || PlantReachUnasked {
		return ""
	}
	for _, p := range slices.Sorted(maps.Keys(a.direct)) {
		if files[p] && !r.holds(p) {
			return p
		}
		for f := range files {
			if strings.HasPrefix(f, p+"/") { // a folder that a test listed
				return p + ", listed"
			}
		}
	}
	for _, l := range a.loads {
		if l.test != t && theirs[l.test] {
			continue
		}
		if l.whole {
			return l.files[0] + ", whole"
		}
		for _, p := range l.files {
			if !r.holds(p) {
				return p
			}
		}
	}
	return ""
}

// strangers are the files of the tree that a package's tests opened and its key does not hold. The baseline is not of them: a test is keyed on what it names of it (testimage.go).
func (a readsAsked) strangers(pkg string, files map[string]bool) []string {
	var out []string
	for p := range a.opened {
		if files[p] && !packageReads(pkg, p) && !strings.HasPrefix(p, "gauntlet/check/") && !strings.HasSuffix(p, "_test.go") {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

var reGodebug = regexp.MustCompile(`^GODEBUG=(.+)$`)

// askedEnv is env for a process of tests that is to say what it reads in dir.
func askedEnv(env []string, dir string) []string {
	debug := "tracebackancestors=1000"
	for _, kv := range env {
		if m := reGodebug.FindStringSubmatch(kv); m != nil {
			debug = m[1] + "," + debug
		}
	}
	return append(slices.Clip(env), "ORO_READS="+dir, "GODEBUG="+debug)
}

// asked gathers what the runs of a step said they read, and gives each test that read no more than its reach the narrow key.
type asked struct {
	c     *checker
	mu    sync.Mutex
	dir   string
	n     int
	files map[string]bool
	kept  int
	wide  map[string]string          // the tests that read more, and what
	odd   map[string]map[string]bool // each package's files that its key does not hold
}

func (c *checker) newAsked() *asked {
	a := &asked{c: c, dir: filepath.Join(c.work, "reads"), files: map[string]bool{}, wide: map[string]string{}, odd: map[string]map[string]bool{}}
	_ = os.RemoveAll(a.dir)
	for _, f := range c.keys.files {
		a.files[f.path] = true
	}
	return a
}

// folder is a run's, with where its log of opens goes; "" where it cannot be made, and the run is then asked nothing.
func (a *asked) folder() (reads, opens string) {
	a.mu.Lock()
	a.n++
	d := filepath.Join(a.dir, strconv.Itoa(a.n))
	a.mu.Unlock()
	if len(a.files) == 0 || os.MkdirAll(d, 0o755) != nil {
		return "", ""
	}
	return d, filepath.Join(d, "opens.txt")
}

// took reads what a run that ended by itself said, for the tests it reported. A run ended by a panic reported not all, and its log is not whole: that leaves its tests the key they had.
func (a *asked) took(pkg, cwd, dir, opens string, report map[testKey]testEvent) {
	said, whole := askReads(a.c.root, cwd, dir, opens)
	_ = os.RemoveAll(dir)
	if !whole {
		return
	}
	theirs := map[string]bool{}
	for k := range report {
		theirs[k.test] = true
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, p := range said.strangers(pkg, a.files) {
		if a.odd[pkg] == nil {
			a.odd[pkg] = map[string]bool{}
		}
		a.odd[pkg][p] = true
	}
	for k := range report {
		t := k.pkg + " " + k.test
		n := a.c.narrow[t]
		if n == "" {
			continue
		}
		if p := said.outside(k.test, a.c.testReach[t], theirs, a.files); p != "" {
			a.wide[strings.TrimPrefix(k.pkg, "github.com/hamzamez/oroboros/")+"."+k.test] = p
			continue
		}
		a.c.testKeys[t] = n
		a.kept++
	}
}

// seen is each package's strangers, the record's and those opened so far.
func (a *asked) seen() map[string][]string {
	out := map[string][]string{}
	maps.Copy(out, a.c.prior.Strangers)
	for p, fs := range a.odd {
		all := maps.Clone(fs)
		for _, f := range out[p] {
			all[f] = true
		}
		out[p] = slices.Sorted(maps.Keys(all))
	}
	return out
}

// end says what the runs read past their keys, and puts each package's strangers in the keys of its tests.
func (a *asked) end() string {
	_ = os.RemoveAll(a.dir)
	c := a.c
	c.strangers = a.seen()
	list := func(of []string) string { sort.Strings(of); return strings.Join(first(of, 6), ", ") }
	var odd []string
	for p, fs := range a.odd {
		for f := range fs {
			odd = append(odd, strings.TrimPrefix(p, "github.com/hamzamez/oroboros/")+": "+f)
		}
	}
	for t, k := range c.testKeys {
		p, _, _ := strings.Cut(t, " ")
		c.testKeys[t] = k + c.keys.also(c.strangers[p])
	}
	if a.n == 0 {
		return ""
	}
	out := fmt.Sprintf("%d tests keyed on the target files they reach", a.kept)
	if len(a.wide) > 0 {
		var l []string
		for t, p := range a.wide {
			l = append(l, t+" ("+p+")")
		}
		out += fmt.Sprintf(", %d that read another keyed on them all: %s", len(a.wide), list(l))
	}
	if len(odd) > 0 {
		out += fmt.Sprintf(", and %d files opened that packageReads leaves out of their package's key, in it from now on: %s", len(odd), list(odd))
	}
	return out
}

// also is the part of a package's key that is the files its tests were seen to open and packageReads leaves out, "" where there is none. PlantStrangersUnkeyed.
func (k treeKeys) also(files []string) string {
	if len(files) == 0 || PlantStrangersUnkeyed {
		return ""
	}
	return "+" + k.over(func(p string) bool { return slices.Contains(files, p) }, func(string) bool { return true })
}

// PlantStrangersUnkeyed leaves them out all the same (TestAStrangerIsKeyedFromThenOn).
var PlantStrangersUnkeyed bool
