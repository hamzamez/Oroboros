package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// A TEST IS KEYED ON ITS OWN CODE, AND NOT ON ITS NEIGHBOURS' (resume-2026-12-23). A test of cmd/gen edited reran the package's other 600, 874 s of tests for eight lines that none of them reads. What a test runs of its package's test
// files is the functions its body names, and those theirs; so its key is the package's reads but the test files, and its image: those functions as the printer prints them, their files' imports, and what may act without being named,
// each package variable, type and constant, each method, init and TestMain. The names are matched without scopes, an over-approximation, so the error is toward running it. One that names a test file as a file is keyed on them all.

// readsOwnTests says the package's tests read of the repository's tests their own package's alone (packageReads): the others read every file as text, and are keyed on them.
func readsOwnTests(pkg string) bool { return !packageReads(pkg, "none/none_test.go") }

// testImages is each test of the package in dir with its image's hash, "" where it is keyed on every test file.
func testImages(dir string) map[string]string {
	files, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
	sort.Strings(files)
	type fn struct {
		text  string
		names map[string]bool
		whole bool     // it names a test file as a file
		lits  []string // its strings
	}
	funcs, always := map[string]*fn{}, []string{}
	alwaysNames := map[string]bool{}
	var ran [][2]string // the tests of other packages that this one's `witnesses` run, each by its folder
	for _, file := range files {
		set := token.NewFileSet()
		f, err := parser.ParseFile(set, file, nil, 0)
		if err != nil {
			return nil
		}
		text := func(n ast.Node) string {
			var b bytes.Buffer
			_ = printer.Fprint(&b, set, n)
			return b.String()
		}
		var imports []string
		for _, i := range f.Imports {
			imports = append(imports, text(i))
		}
		for _, d := range f.Decls {
			g, isFunc := d.(*ast.FuncDecl)
			names, whole := map[string]bool{}, false
			var lits []string
			ast.Inspect(d, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.Ident:
					names[x.Name] = true
				case *ast.BasicLit:
					whole = whole || x.Kind == token.STRING && strings.Contains(x.Value, "_test.go")
					if s, err := strconv.Unquote(x.Value); err == nil && x.Kind == token.STRING {
						lits = append(lits, s)
					}
				}
				return true
			})
			body := f.Name.Name + "\x00" + strings.Join(imports, ";") + "\x00" + text(d)
			if isFunc && g.Recv == nil && g.Name.Name != "init" && g.Name.Name != "TestMain" {
				if old := funcs[g.Name.Name]; old != nil { // of the package and of its external tests: both
					body, whole, lits = old.text+body, whole || old.whole, append(lits, old.lits...)
					for n := range old.names {
						names[n] = true
					}
				}
				funcs[g.Name.Name] = &fn{body, names, whole, lits}
				continue
			}
			if gen, ok := d.(*ast.GenDecl); ok && gen.Tok == token.IMPORT {
				continue
			}
			if names["witnesses"] && names["plant"] {
				for i := 0; i+2 < len(lits); i += 3 {
					ran = append(ran, [2]string{lits[i], lits[i+2]})
				}
			}
			always = append(always, body)
			for n := range names {
				alwaysNames[n] = true
			}
		}
	}
	out := map[string]string{}
	for t := range funcs {
		if !strings.HasPrefix(t, "Test") && !strings.HasPrefix(t, "Fuzz") && !strings.HasPrefix(t, "Example") {
			continue
		}
		reached, whole, next := map[string]bool{}, false, []string{t}
		for n := range alwaysNames {
			next = append(next, n)
		}
		for len(next) > 0 {
			n := next[len(next)-1]
			next = next[:len(next)-1]
			f := funcs[n]
			if f == nil || reached[n] {
				continue
			}
			reached[n], whole = true, whole || f.whole
			if !PlantImageOfTheTestAlone {
				for m := range f.names {
					next = append(next, m)
				}
			}
		}
		if whole {
			continue
		}
		names := make([]string, 0, len(reached))
		for n := range reached {
			names = append(names, n)
		}
		sort.Strings(names)
		h := sha256.New()
		for _, a := range always {
			h.Write([]byte(a + "\x00"))
		}
		for _, n := range names {
			h.Write([]byte(funcs[n].text + "\x00"))
			for _, l := range funcs[n].lits {
				h.Write(baselineNamed(dir, l))
			}
		}
		out[t] = hex.EncodeToString(h.Sum(nil))
	}
	// WHAT A TEST RUNS IS READ BY IT: the witnesses of other packages, whose code its own package's key does not hold
	if len(ran) > 0 && !PlantImageOfNoBaseline {
		theirs := map[string]map[string]string{}
		h := sha256.New()
		for _, w := range ran {
			at := filepath.Join(rootOf(dir), filepath.FromSlash(w[0]))
			of := theirs[w[0]]
			if of == nil {
				if of = out; filepath.Clean(at) != filepath.Clean(dir) {
					of = testImages(at)
				}
				theirs[w[0]] = of
			}
			h.Write([]byte(w[0] + "\x00" + w[1] + "\x00" + of[w[1]] + "\x00"))
		}
		of := hex.EncodeToString(h.Sum(nil))
		for t := range out {
			if f := funcs[t]; f != nil && f.names["witnesses"] {
				out[t] += of
			}
		}
	}
	return out
}

// rootOf is the repository's folder above dir: the one that holds gauntlet/check.
func rootOf(dir string) string {
	at, err := filepath.Abs(dir)
	for err == nil && filepath.Dir(at) != at {
		if dirExists(filepath.Join(at, "gauntlet", "check")) {
			return at
		}
		at = filepath.Dir(at)
	}
	return dir
}

// baselineNamed is the file of the check's baseline that a test's string names, `outcomes.txt` or a path to it: gauntlet/check is in no package's key, and a bound lowered in evalsize.txt left its test's verdict
// standing (reviewed-2026-12-25). PlantImageOfNoBaseline.
func baselineNamed(dir, s string) []byte {
	n := path.Base(filepath.ToSlash(s))
	if !strings.HasSuffix(n, ".txt") || PlantImageOfNoBaseline {
		return nil
	}
	b, _ := os.ReadFile(filepath.Join(rootOf(dir), "gauntlet", "check", n))
	return b
}

// PlantImageOfNoBaseline leaves out of a test's image the baseline's files it names and the witnesses it runs (TestATestIsKeyedOnTheBaselineItReads).
var PlantImageOfNoBaseline bool

// PlantImageOfTheTestAlone leaves what a test calls out of its image: a helper edited, its tests are reused (TestATestIsKeyedOnItsOwnCode).
var PlantImageOfTheTestAlone bool

// pkgCode is the key of what a package's tests read but its test files, with the corpus or without.
func (k treeKeys) pkgCode(p string, corpus bool) string {
	return k.over(func(f string) bool {
		return packageReads(p, f) && !strings.HasSuffix(f, "_test.go") && (corpus || !isCorpus(f))
	}, func(string) bool { return readsProgramsAsText(p) })
}
