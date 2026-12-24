package build

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A VISITOR OF THE PROGRAM'S OWN answers the one below it, or nobody (ADR 0289): what examples/gosrc/deep.oro finds in this repository's own files is what a walk by hand, each node with its parents, finds.
func TestAVisitorAnswersVisitors(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "gosrc/deep.oro")
	files, err := filepath.Glob("../../eval/c*.go")
	if err != nil || len(files) < 5 {
		t.Fatal(files, err)
	}
	for _, most := range []int{0, 3, 6} {
		var want strings.Builder
		for _, name := range files {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			var above []ast.Node
			ast.Inspect(f, func(n ast.Node) bool {
				if n == nil {
					above = above[:len(above)-1]
					return true
				}
				above = append(above, n)
				depth := 0
				counts := func(i int) bool {
					switch above[i].(type) {
					case *ast.IfStmt:
						up, ok := above[max(i-1, 0)].(*ast.IfStmt)
						return i == 0 || !ok || up.Else != above[i]
					case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
						return true
					}
					return false
				}
				for i := range above {
					if _, ok := above[i].(*ast.FuncLit); ok {
						depth = 0
					} else if counts(i) {
						depth++
					}
				}
				if counts(len(above)-1) && depth > most {
					fmt.Fprintf(&want, "%s: %d deep\n", fset.Position(n.Pos()), depth)
				}
				return true
			})
		}
		got, err := exec.Command(exe, append([]string{fmt.Sprint(most)}, files...)...).Output()
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want.String() || most < 6 && len(got) == 0 {
			t.Errorf("over %d it finds\n%.500s\nand a walk by hand\n%.500s", most, got, want.String())
		}
	}
}
