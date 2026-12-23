package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"sort"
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
		whole bool // it names a test file as a file
	}
	funcs, always := map[string]*fn{}, []string{}
	alwaysNames := map[string]bool{}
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
			ast.Inspect(d, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.Ident:
					names[x.Name] = true
				case *ast.BasicLit:
					whole = whole || x.Kind == token.STRING && strings.Contains(x.Value, "_test.go")
				}
				return true
			})
			body := f.Name.Name + "\x00" + strings.Join(imports, ";") + "\x00" + text(d)
			if isFunc && g.Recv == nil && g.Name.Name != "init" && g.Name.Name != "TestMain" {
				if old := funcs[g.Name.Name]; old != nil { // of the package and of its external tests: both
					body, whole = old.text+body, whole || old.whole
					for n := range old.names {
						names[n] = true
					}
				}
				funcs[g.Name.Name] = &fn{body, names, whole}
				continue
			}
			if gen, ok := d.(*ast.GenDecl); ok && gen.Tok == token.IMPORT {
				continue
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
		}
		out[t] = hex.EncodeToString(h.Sum(nil))
	}
	return out
}

// PlantImageOfTheTestAlone leaves what a test calls out of its image: a helper edited, its tests are reused (TestATestIsKeyedOnItsOwnCode).
var PlantImageOfTheTestAlone bool

// pkgCode is the key of what a package's tests read but its test files, with the corpus or without.
func (k treeKeys) pkgCode(p string, corpus bool) string {
	return k.over(func(f string) bool {
		return packageReads(p, f) && !strings.HasSuffix(f, "_test.go") && (corpus || !isCorpus(f))
	}, func(string) bool { return readsProgramsAsText(p) })
}
