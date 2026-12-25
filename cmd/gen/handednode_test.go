package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A HOST HANDS A FUNCTION IS NOT THE FUNCTION'S OWN (states-2026-12-25): ast.Preorder's first node is the root itself, so a call that changes the root changes what was read of the node.
func TestWhatAHostHandsAFunctionIsNotItsOwn(t *testing.T) {
	planted.Beside(t)
	compile := func(body string) error {
		t.Helper()
		_, err := genTree(t, map[string]string{"p.oro": `use go
use go/fmt
use go/bytes
use go/go/token
use go/go/parser
use go/go/ast
use go/go/ast/Decl
use go/go/ast/File
export fn main() {
    (t, e) = parser.parsePath(token.NewFileSet(), "x.go", parser.SkipObjectResolution)
    case t {
        'none -> ()
        'some(f) -> ast.Preorder(f, fn(node) {
            case go.as(ast.Node, ast.File)(node) {
                'none -> ()
                'some(g) -> {
                    ds = File.Decls(g)
                    ` + body + `
                }
            }
            true
        })
    }
}
`})
		return err
	}
	const read = "if len(ds) > 0 { ignore(fmt.Println(Decl.Pos(ds[0]))) } else { () }"
	const changed = "ignore(ast.FileExports(f))"
	if err := compile(read + "\n                    " + changed); err != nil {
		t.Errorf("read before the change: %v", err)
	}
	late := changed + "\n                    " + read
	if err := compile(late); err == nil || !strings.Contains(err.Error(), "is a window") {
		t.Errorf("read after the change: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantGivenIsTheFunctions = true
	defer func() { ir.PlantGivenIsTheFunctions = false }()
	if compile(late) != nil {
		t.Error("under PlantGivenIsTheFunctions the program is still refused: the test is vacuous")
	}
}
