package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE READ OF AN OBJECT IS A WINDOW, THE READ PURE OR NOT (purewindow-2026-12-22, found declaring go/ast). A pure call of an object is of the object as it is (ADR 0256), so the table it answers may be the object's own memory: `File.Decls` read before
// FileExports and used after it gave another declaration. W18 asked it only of calls that are not pure. Refused: the table's entry read after what changes the object, directly, by a name of the object, and round a loop. Accepted: read before; read again after;
// one the declaration says is new; one it says is no part of the object; one of an object of no memory.
func TestATableReadOfAnObjectIsAWindow(t *testing.T) {
	planted.Beside(t)
	const reg = `provides go reg {
    pub set Buf = host "*bytes.Buffer"
    pub fn new() (b ∈ Buf) ensure b ↦ _ { host expr "bytes.NewBufferString(\"first\")" import "bytes" }
    pub fn held(b ∈ Buf) (Array(0..255)) pure { host expr "${b}.Bytes()" import "bytes" }
    pub fn copied(b ∈ Buf) (r ∈ Array(0..255)) pure ensure r ↦ _ { host expr "bytes.Clone(${b}.Bytes())" import "bytes" }
    pub fn part(b ∈ Buf, s ∈ Array(0..255)) (Array(0..255)) pure ensure b' ↦ _ { host expr "bytes.TrimPrefix(${s}, ${b}.Bytes())" import "bytes" }
    pub fn set(b ∈ Buf) () { host stmt "${b}.Reset(); ${b}.WriteString(\"SECOND\")" import "bytes" }
}
`
	compile := func(body string) error {
		t.Helper()
		_, err := genTree(t, map[string]string{"reg/go.oro": reg, "p.oro": "use reg\nuse go/fmt\nuse go/bytes\nexport fn main() {\n    b = reg.new()\n    " + body + "\n}\n"})
		return err
	}
	wrong := map[string]string{
		"read after the change":        "v = reg.held(b)\n    reg.set(b)\n    fmt.Println(bytes.Contains(v, utf8_encode(\"first\")))",
		"what is made of it":           "v = bytes.TrimSpace(reg.held(b))\n    reg.set(b)\n    fmt.Println(len(v), bytes.Count(v, utf8_encode(\"s\")))",
		"changed by a round before it": "v = reg.held(b)\n    loop i = 0 { i < 2 -> { fmt.Println(bytes.Count(v, utf8_encode(\"s\"))); reg.set(b); again(i + 1) }; else -> () }",
	}
	for name, body := range wrong {
		if err := compile(body); err == nil || !strings.Contains(err.Error(), "is a window into the host's memory") {
			t.Errorf("%s: want the window's refusal, got %v", name, err)
		}
	}
	for name, body := range map[string]string{
		"read before":           "v = reg.held(b)\n    fmt.Println(bytes.Count(v, utf8_encode(\"s\")))\n    reg.set(b)",
		"read again":            "fmt.Println(bytes.Count(reg.held(b), utf8_encode(\"s\")))\n    reg.set(b)\n    fmt.Println(bytes.Count(reg.held(b), utf8_encode(\"s\")))",
		"said new":              "v = reg.copied(b)\n    reg.set(b)\n    fmt.Println(bytes.Count(v, utf8_encode(\"s\")))",
		"said no part of it":    "v = reg.part(b, utf8_encode(\"first one\"))\n    reg.set(b)\n    fmt.Println(bytes.Count(v, utf8_encode(\"o\")))",
		"another thing's calls": "v = reg.held(b)\n    c = reg.new()\n    reg.set(c)\n    fmt.Println(bytes.Count(v, utf8_encode(\"s\")), len(reg.held(c)))",
	} {
		if err := compile(body); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantPureReadNoWindow = true
	defer func() { emit.PlantPureReadNoWindow = false }()
	for name, body := range wrong {
		if err := compile(body); err != nil {
			t.Errorf("PlantPureReadNoWindow, %s: refused still, the plant unseen: %v", name, err)
		}
	}
}

// THE PROGRAM IT WAS FOUND BY: a file's declarations asked, the file's exported ones kept, and the first of the list read. Go's FileExports writes the
// very table Decls answers, so ds[0] was another declaration.
func TestAFilesDeclarationsAreReadBeforeItIsFiltered(t *testing.T) {
	t.Parallel()
	text := func(between, after string) string {
		return `use go
use go/fmt
use go/go/ast
use go/go/ast/File
use go/go/parser
use go/go/token
export fn main() {
    (f, e) = parser.ParseFile(token.NewFileSet(), "a.go", "package p\nfunc a() {}\nfunc B() {}\n", 0)
    ignore(e)
    case f {
        'some(f) -> {
            ds = File.Decls(f)
            ` + between + `
            first = len(ds) > 0 && (case go.as(ast.Decl, ast.FuncDecl)(ds[0]) { 'some(d) -> { ignore(d); true }; 'none -> false })
            ` + after + `
            ignore(fmt.Println(first))
        }
        'none -> ()
    }
}
`
	}
	const change = "ignore(ast.FileExports(f))"
	if _, err := genTree(t, map[string]string{"p.oro": text("", change)}); err != nil {
		t.Errorf("read before the change: %v", err)
	}
	if _, err := genTree(t, map[string]string{"p.oro": text(change, "")}); err == nil || !strings.Contains(err.Error(), "is a window into the host's memory") {
		t.Errorf("read after the change: want the window's refusal, got %v", err)
	}
}
