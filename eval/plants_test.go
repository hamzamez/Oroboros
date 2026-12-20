package eval

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/core"
)

// EVERY EVALUATOR FAULT IS REGISTERED (natmemo-2026-11-28): a memo keys on the active switches, so a switch no registry holds
// is no input of a compile's key, and a test that turns it on is answered from before. cmd/plants registered core, emit, ir and
// presburger alone, while the evaluator became the compiler; ir's TestEveryPlantIsRegistered cannot see eval, which it does
// not link, so this is its half.
func TestEveryEvalPlantIsRegistered(t *testing.T) {
	registered := map[string]bool{}
	for _, n := range core.PlantNames() {
		registered[n] = true
	}
	files, _ := filepath.Glob("*.go")
	seen := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range af.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, s := range g.Specs {
				for _, n := range s.(*ast.ValueSpec).Names {
					if strings.HasPrefix(n.Name, "Plant") || strings.HasPrefix(n.Name, "plant") {
						seen++
						if !registered["eval."+n.Name] {
							t.Errorf("%s declares %s, which no registry holds: run go run ./cmd/plants", f, n.Name)
						}
					}
				}
			}
		}
	}
	if seen == 0 {
		t.Fatal("no planted fault found, so this test cannot fail")
	}
}
