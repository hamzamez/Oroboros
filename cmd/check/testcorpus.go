package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// A TEST IS KEYED ON THE CORPUS ONLY WHERE IT READS IT (checktrim-2026-12-18). The compiler step's reuse was by package, and
// nearly every package's tests walk examples/ somewhere, so a program added reran all of them: 852 tests for one file. Of the 1,464
// tests, 131 reach the corpus; the others compile programs written in them, and their verdicts cannot change with it. So a test is
// keyed on its package's reads without the corpus where nothing it reaches names the corpus, by its path or by the files that list
// it, and on the whole otherwise; its pass, under that key, is reused (runRecord.Tests).
//
// The reach is read off the source: a function reaches the corpus where it holds a string naming it (corpusMarks), or names a
// function of its package that does, or calls by name a function of the module that does (an over-approximation, so the error is
// toward reading the corpus). A path built from no such string, at run time, is what the run from scratch, daily, is the oracle of.

// corpusMarks are the strings by which a test reaches the corpus: its folder, and the files that list its programs.
var corpusMarks = []string{"examples", "outcomes.txt", "testdata/emitted", "regen.txt", "book-outcomes", ".check"}

// moduleMarked is the names of the module's functions that hold a corpus mark themselves, in any package.
func moduleMarked(root string) map[string]bool {
	out := map[string]bool{}
	filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && (strings.HasPrefix(d.Name(), ".") || d.Name() == "gauntlet" || d.Name() == "experiments" || d.Name() == "docs") && p != root {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(p, ".go") {
			for name, body := range funcsOf(p) {
				if marked(body) {
					out[name] = true
				}
			}
		}
		return nil
	})
	return out
}

// funcsOf is a file's functions by name, their bodies.
func funcsOf(file string) map[string]*ast.BlockStmt {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	f, err := parser.ParseFile(token.NewFileSet(), file, b, 0)
	if err != nil {
		return nil
	}
	out := map[string]*ast.BlockStmt{}
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil {
			out[fd.Name.Name] = fd.Body
		}
	}
	return out
}

// marked says a body holds a string naming the corpus.
func marked(body ast.Node) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
			for _, m := range corpusMarks {
				if strings.Contains(l.Value, m) {
					found = true
				}
			}
		}
		return !found
	})
	return found
}

// corpusTests is which tests of the package in dir reach the corpus; global is moduleMarked's.
func corpusTests(dir string, global map[string]bool) map[string]bool {
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	bodies := map[string]*ast.BlockStmt{}
	for _, f := range files {
		for n, b := range funcsOf(f) {
			bodies[n] = b
		}
	}
	reach := map[string]bool{}
	for n, b := range bodies {
		if marked(b) {
			reach[n] = true
		}
	}
	refs := func(b *ast.BlockStmt) map[string]bool {
		out := map[string]bool{}
		ast.Inspect(b, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				out[x.Name] = true
			case *ast.SelectorExpr:
				if global[x.Sel.Name] {
					out["\x00"+x.Sel.Name] = true
				}
			}
			return true
		})
		return out
	}
	named := map[string]map[string]bool{}
	for n, b := range bodies {
		named[n] = refs(b)
	}
	for grew := true; grew; {
		grew = false
		for n, rs := range named {
			if reach[n] {
				continue
			}
			for r := range rs {
				if reach[r] || strings.HasPrefix(r, "\x00") {
					reach[n], grew = true, true
					break
				}
			}
		}
	}
	out := map[string]bool{}
	for n := range bodies {
		if strings.HasPrefix(n, "Test") && reach[n] && !PlantEveryTestCorpusFree {
			out[n] = true
		}
	}
	return out
}

// PlantEveryTestCorpusFree keys every test without the corpus, as if none read it: a program edited, the tests that compile it
// are reused (TestATestReadsTheCorpusOnlyWhereItNamesIt).
var PlantEveryTestCorpusFree bool

// pkgFree is the key of what a package's tests read but the corpus.
func (k treeKeys) pkgFree(p string) string {
	return k.over(func(f string) bool { return packageReads(p, f) && !isCorpus(f) }, func(string) bool { return readsProgramsAsText(p) })
}
