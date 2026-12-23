package build

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const treeHead = `use go
use go/fmt
use go/strings
use go/go/token
use go/go/parser
use go/go/ast
use go/go/ast/File
use go/go/ast/GenDecl
use go/go/ast/TypeSpec
use go/go/ast/StructType
use go/go/ast/FieldList
use go/go/ast/FuncDecl
use go/go/ast/Ident
use go/go/ast/ImportSpec
use go/go/ast/BasicLit
fn gen(f) {
    ds = File.Decls(f)
    if len(ds) == 0 { 'none } else { go.as(ast.Decl, ast.GenDecl)(ds[0]) }
}
fn spec(g) {
    ss = GenDecl.Specs(g)
    if len(ss) == 0 { 'none } else { go.as(ast.Spec, ast.TypeSpec)(ss[0]) }
}
fn fields(st) { len(FieldList.List(StructType.Fields(st))) }
fn parse(text) {
    (f, e) = parser.ParseFile(token.NewFileSet(), "a.go", text, 0)
    ignore(e)
    f
}
`

// A TREE'S READ IS A FUNCTION OF THE TREE AS IT IS (ADR 0256, as 0261 amends it). A read of go/ast is declared pure, and FilterFile, FileExports
// and SortImports change what the nodes of one tree share, so a CHILD held from before answers otherwise after a change made through its PARENT:
// a struct's fields filtered through the file, its declarations, its imports sorted. Each read stands before and after its change in one program,
// and the answers are those of the same calls in Go: a second read merged with the first would give the first's.
func TestAReadOfATreeStandsWhereItIsWritten(t *testing.T) {
	t.Parallel()
	src := treeHead + `
fn twice(text, change) {
    case parse(text) {
        'none -> ()
        'some(f) -> case gen(f) {
            'none -> ()
            'some(g) -> case spec(g) {
                'none -> ()
                'some(s) -> case go.as(ast.Expr, ast.StructType)(TypeSpec.Type(s)) {
                    'none -> ()
                    'some(st) -> {
                        a = fields(st)
                        d = len(File.Decls(f))
                        k = change(f)
                        ignore(fmt.Println(a, d, k, fields(st), len(File.Decls(f))))
                        ignore(fmt.Println(StructType.Incomplete(st)))
                    }
                }
            }
        }
    }
}
export fn main() {
    text = "package p\ntype T struct { A int; b int; c int }\ntype u int\nfunc g() {}\nfunc H() {}\n"
    twice(text, fn(f) { ast.FilterFile(f, fn(n) { strings.Compare(n, "b") == 0 }) })
    twice(text, fn(f) { ast.FilterFile(f, fn(n) { strings.Compare(n, "g") != 0 }) })
    twice(text, fn(f) { ast.FileExports(f) })
    fset = token.NewFileSet()
    (f, e) = parser.ParseFile(fset, "a.go", "package p\nimport (\n\t\"os\"\n\t\"fmt\"\n)\n", 0)
    ignore(e)
    case f {
        'none -> ()
        'some(f) -> {
            is = File.Imports(f)
            if len(is) == 2 {
                before = BasicLit.Value(ImportSpec.Path(is[0]))
                ast.SortImports(fset, f)
                after = File.Imports(f)
                if len(after) == 2 { ignore(fmt.Println(before, BasicLit.Value(ImportSpec.Path(after[0])))) } else { () }
            } else { () }
        }
    }
}
`
	got, err := runOnMayFail(t, src, "go")
	if err != nil {
		t.Fatal(err)
	}
	if want := treeByHand(t); got != want {
		t.Errorf("the reads answer\n%s\nand Go's\n%s", got, want)
	}
}

// treeByHand is TestAReadOfATreeStandsWhereItIsWritten's program written in Go.
func treeByHand(t *testing.T) string {
	var out []string
	say := func(xs ...any) { out = append(out, strings.TrimSpace(fmt.Sprintln(xs...))) }
	text := "package p\ntype T struct { A int; b int; c int }\ntype u int\nfunc g() {}\nfunc H() {}\n"
	for _, change := range []func(*ast.File) bool{
		func(f *ast.File) bool { return ast.FilterFile(f, func(n string) bool { return n == "b" }) },
		func(f *ast.File) bool { return ast.FilterFile(f, func(n string) bool { return n != "g" }) },
		ast.FileExports,
	} {
		f, err := parser.ParseFile(token.NewFileSet(), "a.go", text, 0)
		if err != nil {
			t.Fatal(err)
		}
		st := f.Decls[0].(*ast.GenDecl).Specs[0].(*ast.TypeSpec).Type.(*ast.StructType)
		a, d := len(st.Fields.List), len(f.Decls)
		k := change(f)
		say(a, d, k, len(st.Fields.List), len(f.Decls))
		say(st.Incomplete)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "a.go", "package p\nimport (\n\t\"os\"\n\t\"fmt\"\n)\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	before := f.Imports[0].Path.Value
	ast.SortImports(fset, f)
	say(before, f.Imports[0].Path.Value)
	return strings.Join(out, " ")
}
