package main

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// EVERY SEARCH DRAWS FROM THE CODE IT READS (planted.Seed). A test that draws from Go's own seed fails a run from scratch, is asked again by the same command, draws other cases and passes: the merge's verdict was
// luck in 26 of them (reviewed-2026-12-25). So no test calls the shared generator of math/rand, whose seed is the process's.
func TestEverySearchDrawsFromPlantedSeed(t *testing.T) {
	const theirs = "package p\nimport \"math/rand\"\nvar x = rand.Intn(4)\nvar y = rand.New(rand.NewSource(7)).Intn(4)\n"
	if got := sharedDraws(t, "x_test.go", theirs); len(got) != 1 {
		t.Fatalf("a draw from the shared generator and one of a seed: found %v", got)
	}
	root := filepath.Join("..", "..")
	n := 0
	err := filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && p != root {
			return nil // another test's folder, ended while this one walks
		}
		if err != nil {
			return err
		}
		if e.IsDir() && (strings.HasPrefix(e.Name(), ".") && p != root || e.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(p, "_test.go") || strings.Contains(filepath.ToSlash(p), "/gauntlet/go/") {
			return nil
		}
		n++
		for _, at := range sharedDraws(t, p, nil) {
			t.Errorf("%s draws from the process's own seed: take rand.New(rand.NewSource(planted.Seed(t)))", at)
		}
		return nil
	})
	if err != nil || n < 500 {
		t.Fatalf("%d test files read, %v", n, err)
	}
}

// sharedDraws are a file's calls to math/rand's functions that draw, each by its place.
func sharedDraws(t *testing.T, p string, src any) (at []string) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, p, src, parser.SkipObjectResolution)
	if err != nil {
		return nil // another toolchain's, or a program meant not to parse
	}
	name := ""
	for _, i := range f.Imports {
		if v := strings.Trim(i.Path.Value, `"`); v == "math/rand" || v == "math/rand/v2" {
			if name = "rand"; i.Name != nil {
				name = i.Name.Name
			}
		}
	}
	if name == "" {
		return nil
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectorExpr); ok {
			if x, ok := s.X.(*ast.Ident); ok && x.Name == name && !strings.HasPrefix(s.Sel.Name, "New") && !randTypes[s.Sel.Name] {
				at = append(at, fset.Position(s.Pos()).String())
			}
		}
		return true
	})
	return at
}

// randTypes are the names of math/rand that are types, and draw nothing.
var randTypes = map[string]bool{"Rand": true, "Source": true, "Source64": true, "Zipf": true, "PCG": true, "ChaCha8": true}
