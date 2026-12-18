package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// THE SWEEP RUNS BESIDE WHAT DOES NOT READ IT (main.go, checktrim-2026-12-18): in a plain run the emission step starts with the
// other steps, and a step that reads what it made waits for it. So every step that reads the sweep, its outcomes (c.emitted,
// c.emissionRan) or the files it writes (irDir, claimsDir), through any method of the checker it calls, is in needsEmission; one
// that is not would read a sweep half made. Read off the source: each step of the table, the checker's methods it reaches. The
// planted fault: a step taken out of needsEmission is found.
func TestTheSweepRunsBesideWhatDoesNotReadIt(t *testing.T) {
	readers := sweepReaders(t)
	if !readers["ir"] || !readers["eval"] {
		t.Fatalf("the scan finds %v reading the sweep, not ir and eval: it cannot see what it guards", stepsOf(readers))
	}
	for s := range readers {
		if !needsEmission[s] && s != "emission" && s != "emission-windows32" {
			t.Errorf("the step %s reads the sweep and does not wait for it: add it to needsEmission", s)
		}
	}
	// planted: one taken out is found
	was := needsEmission["assemble"]
	delete(needsEmission, "assemble")
	defer func() { needsEmission["assemble"] = was }()
	if !readers["assemble"] || needsEmission["assemble"] {
		t.Error("with assemble out of needsEmission the rule should find it, so the witness can fail")
	}
}

func stepsOf(m map[string]bool) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// sweepReaders is each step of main.go's table whose function, or a checker method it reaches, names what the sweep makes.
func sweepReaders(t *testing.T) map[string]bool {
	t.Helper()
	fs := token.NewFileSet()
	files, _ := filepath.Glob("*.go")
	bodies := map[string]*ast.BlockStmt{} // the checker's methods
	var table *ast.CompositeLit
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fs, f, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncDecl:
				if x.Recv != nil && x.Body != nil {
					bodies[x.Name.Name] = x.Body
				}
			case *ast.CompositeLit:
				if a, ok := x.Type.(*ast.ArrayType); ok {
					if id, ok := a.Elt.(*ast.Ident); ok && id.Name == "step" && table == nil {
						table = x
					}
				}
			}
			return true
		})
	}
	if table == nil {
		t.Fatal("main.go's table of steps is not found")
	}
	sweep := map[string]bool{"emitted": true, "emissionRan": true, "irDir": true, "claimsDir": true}
	memo := map[string]bool{}
	var reads func(n ast.Node, seen map[string]bool) bool
	reads = func(n ast.Node, seen map[string]bool) bool {
		found := false
		ast.Inspect(n, func(m ast.Node) bool {
			if found {
				return false
			}
			switch x := m.(type) {
			case *ast.Ident:
				if sweep[x.Name] {
					found = true
				}
			case *ast.SelectorExpr:
				if sweep[x.Sel.Name] {
					found = true
				} else if b, ok := bodies[x.Sel.Name]; ok && !seen[x.Sel.Name] {
					seen[x.Sel.Name] = true
					if r, done := memo[x.Sel.Name]; done {
						found = r
					} else if reads(b, seen) {
						memo[x.Sel.Name], found = true, true
					}
				}
			}
			return true
		})
		return found
	}
	out := map[string]bool{}
	for _, e := range table.Elts {
		c, ok := e.(*ast.CompositeLit)
		if !ok || len(c.Elts) < 2 {
			continue
		}
		name, ok := c.Elts[0].(*ast.BasicLit)
		if !ok {
			continue
		}
		if reads(c.Elts[1], map[string]bool{}) {
			out[strings.Trim(name.Value, `"`)] = true
		}
	}
	return out
}
