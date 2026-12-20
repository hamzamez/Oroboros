package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// readersStarted is every exec.Command in src whose program is `go` or `git`, a
// process that reads the tree where Go's test cache cannot see it.
func readersStarted(name, src string) ([]string, error) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, name, src, 0)
	if err != nil {
		return nil, err
	}
	var found []string
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || (sel.Sel.Name != "Command" && sel.Sel.Name != "CommandContext") {
			return true
		}
		arg := call.Args[0]
		if sel.Sel.Name == "CommandContext" && len(call.Args) > 1 {
			arg = call.Args[1]
		}
		switch a := arg.(type) {
		case *ast.BasicLit:
			if s, err := strconv.Unquote(a.Value); err == nil && (s == "go" || s == "git") {
				found = append(found, fs.Position(a.Pos()).String()+": "+s)
			}
		case *ast.Ident:
			// a variable naming the go tool (emit's gobin) is the go tool
			if l := strings.ToLower(a.Name); strings.Contains(l, "gobin") || l == "git" {
				found = append(found, fs.Position(a.Pos()).String()+": "+a.Name)
			}
		}
		return true
	})
	return found, nil
}

// A TRACED PACKAGE STARTS NO READER (groups.go): no Go file of a package whose
// groups Go's test cache answers starts `go` or `git`, the processes that read
// the tree unseen by the cache's trace. Planted: a group of cmd/build, whose
// tests run `go run ./cmd/gen`, answered by the cache anyway.
func TestATracedPackageStartsNoReader(t *testing.T) {
	if found, err := readersStarted("plant.go", "package p\nimport \"os/exec\"\nfunc f() { exec.Command(\"go\", \"run\", \"./cmd/gen\") }\n"); err != nil || len(found) != 1 {
		t.Fatalf("the scan should name a planted `go run`, got %v %v", found, err)
	}
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	for pkg := range tracedPackages {
		dir := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(pkg, "github.com/hamzamez/Oroboros/")))
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: no Go files at %s", pkg, dir)
		}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			found, err := readersStarted(f, string(b))
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range found {
				t.Errorf("%s is answered by Go's test cache, and starts a reader of the tree it cannot trace: %s", pkg, x)
			}
		}
	}
	ir := group{pkg: "github.com/hamzamez/Oroboros/ir/llvm", tests: []string{"TestX"}}
	build := group{pkg: "github.com/hamzamez/Oroboros/cmd/build", tests: []string{"TestY"}}
	mixed := group{pkgs: []string{"github.com/hamzamez/Oroboros/ir/plan", "github.com/hamzamez/Oroboros/core"}}
	if !cached(ir, true) || cached(ir, false) || cached(build, true) || cached(mixed, true) {
		t.Error("the cache answers a traced group in an incremental run and nothing else")
	}
	PlantCacheEverywhere = true
	defer func() { PlantCacheEverywhere = false }()
	if !cached(build, true) {
		t.Error("with the cache everywhere, cmd/build's group should be cached, so the witness can fail")
	}
}
