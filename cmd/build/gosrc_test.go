package build

import (
	"bytes"
	"go/ast"
	"go/build"
	"go/build/constraint"
	"go/constant"
	"go/doc"
	"go/format"
	"go/parser"
	"go/scanner"
	"go/token"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"fmt"

	"github.com/hamzamez/oroboros/planted"
)

// gosrc is a program of examples/gosrc built, and a function that runs it: its output, its errors' and its status.
func gosrc(t *testing.T, name string) func(in string, args ...string) (string, string, int) {
	t.Helper()
	exe := filepath.Join(t.TempDir(), name+".exe")
	if err := run("../../targets", "../../examples/gosrc/"+name+".oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	return func(in string, args ...string) (string, string, int) {
		c := program(exe, args...)
		var out, errs bytes.Buffer
		c.Stdin, c.Stdout, c.Stderr = strings.NewReader(in), &out, &errs
		if err := c.Run(); c.ProcessState == nil {
			t.Fatal(err)
		}
		return out.String(), errs.String(), c.ProcessState.ExitCode()
	}
}

// goFiles is a folder of the toolchain's, its .go files, which every machine with this Go has.
func goFiles(t *testing.T, dir string) (out []string) {
	t.Helper()
	fs, err := filepath.Glob(filepath.Join(runtime.GOROOT(), "src", filepath.FromSlash(dir), "*.go"))
	if err != nil || len(fs) == 0 {
		t.Fatalf("no Go files in %s: %v", dir, err)
	}
	return fs
}

func same(t *testing.T, what, got, want string) {
	t.Helper()
	if got == want {
		return
	}
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := 0; i < len(g) && i < len(w); i++ {
		if g[i] != w[i] {
			t.Errorf("%s: line %d is\n%q\nand Go's\n%q", what, i+1, g[i], w[i])
			return
		}
	}
	t.Errorf("%s: %d lines, and Go's %d", what, len(g), len(w))
}

// undoc says each exported function, method of an exported type, and type with no comment, against the same filter in Go.
func TestUndocSaysWhatHasNoComment(t *testing.T) {
	t.Parallel()
	run := gosrc(t, "undoc")
	files := append(goFiles(t, "sort"), goFiles(t, "go/types")...)
	var want strings.Builder
	for _, f := range files {
		fset := token.NewFileSet()
		tree, err := parser.ParseFile(fset, f, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		say := func(id *ast.Ident, what string) {
			p := fset.Position(id.Pos())
			fmt.Fprintf(&want, "%s:%d: %s %s\n", p.Filename, p.Line, what, id.Name)
		}
		for _, d := range tree.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() || d.Doc != nil {
					continue
				}
				if d.Recv != nil {
					x := d.Recv.List[0].Type
					for {
						switch y := x.(type) {
						case *ast.StarExpr:
							x = y.X
							continue
						case *ast.IndexExpr:
							x = y.X
							continue
						case *ast.IndexListExpr:
							x = y.X
							continue
						case *ast.ParenExpr:
							x = y.X
							continue
						}
						break
					}
					if id, ok := x.(*ast.Ident); !ok || !id.IsExported() {
						continue
					}
				}
				say(d.Name, "function")
			case *ast.GenDecl:
				for _, s := range d.Specs {
					if s, ok := s.(*ast.TypeSpec); ok && s.Name.IsExported() && s.Doc == nil && d.Doc == nil {
						say(s.Name, "type")
					}
				}
			}
		}
	}
	out, errs, code := run("", files...)
	same(t, "undoc", out, want.String())
	if code != 1 || errs != "" || want.Len() == 0 {
		t.Errorf("undoc: status %d, errors %q, %d bytes wanted", code, errs, want.Len())
	}
	// a file with every comment is 0 and says nothing, and one that is no Go is 1 and its errors
	dir := t.TempDir()
	good, bad := filepath.Join(dir, "good.go"), filepath.Join(dir, "bad.go")
	os.WriteFile(good, []byte("package p\n\n// F does.\nfunc F() {}\n\ntype t int\n\nfunc (t) M() {}\n"), 0o644)
	os.WriteFile(bad, []byte("package p\nfunc (\n"), 0o644)
	if out, errs, code := run("", good); out+errs != "" || code != 0 {
		t.Errorf("a file with its comments: %q %q %d", out, errs, code)
	}
	_, err := parser.ParseFile(token.NewFileSet(), bad, nil, 0)
	var w bytes.Buffer
	scanner.PrintError(&w, err)
	if out, errs, code := run("", bad); out != "" || errs != w.String() || code != 1 {
		t.Errorf("a file that is no Go: %q %q %d, want %q", out, errs, code, w.String())
	}
}

// nodes counts a walk's nodes by kind, against ast.Inspect in Go.
func TestNodesCountsAWalk(t *testing.T) {
	t.Parallel()
	run := gosrc(t, "nodes")
	files := goFiles(t, "go/printer")
	var n [7]int
	for _, f := range files {
		tree, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(tree, func(x ast.Node) bool {
			if x == nil {
				return true
			}
			n[6]++
			if _, ok := x.(ast.Stmt); ok {
				n[5]++
			}
			switch x := x.(type) {
			case *ast.FuncDecl:
				if x.Recv == nil {
					n[0]++
				} else {
					n[1]++
				}
			case *ast.FuncLit:
				n[2]++
			case *ast.TypeSpec:
				n[3]++
			case *ast.CallExpr:
				n[4]++
			}
			return true
		})
	}
	out, errs, code := run("", files...)
	same(t, "nodes", out, fmt.Sprintln("functions", n[0], "methods", n[1], "literals", n[2], "types", n[3], "calls", n[4], "statements", n[5], "nodes", n[6]))
	if errs != "" || code != 0 || n[6] < 1000 {
		t.Errorf("nodes: %q, status %d, %d nodes", errs, code, n[6])
	}
}

// tokens counts a file's tokens by kind, against go/scanner in Go, on real files and on random bytes.
func TestTokensCountsTokens(t *testing.T) {
	t.Parallel()
	run := gosrc(t, "tokens")
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	dir := t.TempDir()
	noise := []string{"a", "\n", "/*\n*/", "0x", "'", "\"", "`", " ", "func", ";", "é", "\x00", "\xff", "//", "...", "&^=", "1.5e", "}"}
	for round := 0; round < 12; round++ {
		files := []string{goFiles(t, "go/scanner")[0]}
		var b strings.Builder
		for i := r.Intn(60); i > 0; i-- {
			b.WriteString(noise[r.Intn(len(noise))])
		}
		f := filepath.Join(dir, fmt.Sprint(round, ".go"))
		os.WriteFile(f, []byte(b.String()), 0o644)
		files = append(files, f)
		n, bad := map[token.Token]int{}, 0
		for _, f := range files {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			fset := token.NewFileSet()
			var s scanner.Scanner
			s.Init(fset.AddFile(f, -1, len(src)), src, nil, scanner.ScanComments)
			for {
				_, tok, _ := s.Scan()
				n[tok]++
				if tok == token.EOF {
					break
				}
			}
			if s.ErrorCount > 0 {
				bad = 1
			}
		}
		var want strings.Builder
		for k := token.ILLEGAL; k <= token.TILDE; k++ {
			if n[k] > 0 {
				fmt.Fprintf(&want, "%8d %s\n", n[k], k)
			}
		}
		out, _, code := run("", files...)
		same(t, fmt.Sprintf("tokens, seed %d, %q", seed, b.String()), out, want.String())
		if code != bad {
			t.Errorf("tokens, seed %d, %q: status %d, want %d", seed, b.String(), code, bad)
		}
	}
}

// fmtcheck names the files gofmt would change, and formats its input, against format.Source in Go.
func TestFmtcheckNamesWhatIsNotFormatted(t *testing.T) {
	t.Parallel()
	run := gosrc(t, "fmtcheck")
	dir := t.TempDir()
	texts := []string{"package p\n", "package p\nvar  x=1\n", "package p\n\nimport (\n\t\"os\"\n\t\"fmt\"\n)\n", "package p\n\nfunc f() {\n\tx := 1\n\t_ = x\n}\n", ""}
	var files []string
	var want strings.Builder
	status := 0
	for i, s := range texts {
		f := filepath.Join(dir, fmt.Sprint(i, ".go"))
		os.WriteFile(f, []byte(s), 0o644)
		files = append(files, f)
		r, err := format.Source([]byte(s))
		if err != nil {
			status = 2
		} else if string(r) != s {
			fmt.Fprintln(&want, f)
			status = max(status, 1)
		}
		out, errs, code := run(s, "-")
		if err != nil {
			if code != 2 || errs != err.Error()+"\n" {
				t.Errorf("%q: %q, status %d; Go's %v", s, errs, code, err)
			}
			continue
		}
		if out != string(r) || code != 0 {
			t.Errorf("%q formatted is %q, status %d, and Go's %q", s, out, code, r)
		}
	}
	out, _, code := run("", files...)
	same(t, "fmtcheck", out, want.String())
	if code != status {
		t.Errorf("status %d, want %d", code, status)
	}
}

// imports says a folder's package on a system, against go/build in Go.
func TestImportsReadsAFolderOnASystem(t *testing.T) {
	t.Parallel()
	run := gosrc(t, "imports")
	for _, c := range [][3]string{{"os/user", "linux", "amd64"}, {"os/user", "windows", "arm64"}, {"net", "darwin", "arm64"}, {"go/testdata", "linux", "386"}} {
		dir := filepath.Join(runtime.GOROOT(), "src", filepath.FromSlash(c[0]))
		ctx := build.Default
		ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = c[1], c[2], false
		p, err := ctx.ImportDir(dir, 0)
		var want strings.Builder
		fmt.Fprintln(&want, "package", p.Name)
		for _, f := range p.GoFiles {
			fmt.Fprintln(&want, "file", f)
		}
		for _, f := range p.IgnoredGoFiles {
			fmt.Fprintln(&want, "not here", f)
		}
		for _, i := range p.Imports {
			at := p.ImportPos[i][0]
			fmt.Fprintf(&want, "import %s %s:%d\n", i, filepath.Base(at.Filename), at.Line)
		}
		out, errs, code := run("", dir, c[1], c[2])
		same(t, fmt.Sprint("imports ", c), out, want.String())
		if (err != nil) != (code == 1) || err != nil && errs != err.Error()+"\n" {
			t.Errorf("imports %v: %q, status %d; Go's %v", c, errs, code, err)
		}
	}
}

// tags reads build constraints under random valuations, against go/build/constraint in Go.
func TestTagsReadsConstraints(t *testing.T) {
	t.Parallel()
	run := gosrc(t, "tags")
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	names := []string{"linux", "cgo", "go1.21", "go1.18", "windows", "a"}
	var term func(d int) string
	term = func(d int) string {
		if d == 0 || r.Intn(3) == 0 {
			return names[r.Intn(len(names))]
		}
		switch r.Intn(3) {
		case 0:
			return "!(" + term(d-1) + ")"
		case 1:
			return "(" + term(d-1) + " && " + term(d-1) + ")"
		}
		return "(" + term(d-1) + " || " + term(d-1) + ")"
	}
	var in strings.Builder
	in.WriteString("// +build a,!cgo linux\n//go:build (\nno constraint\n")
	for i := 0; i < 60; i++ {
		in.WriteString("//go:build " + term(4) + "\n")
	}
	set := map[string]bool{}
	var args []string
	for _, n := range names {
		if r.Intn(2) == 0 {
			set[n] = true
			args = append(args, n)
		}
	}
	var want strings.Builder
	for _, l := range strings.Split(strings.TrimSuffix(in.String(), "\n"), "\n") {
		x, err := constraint.Parse(l)
		if err != nil {
			fmt.Fprintln(&want, "error:", err)
			continue
		}
		fmt.Fprintf(&want, "%t %s\n", x.Eval(func(t string) bool { return set[t] }), x)
		if ls, err := constraint.PlusBuildLines(x); err != nil {
			fmt.Fprintln(&want, "  no older form:", err)
		} else {
			for _, l := range ls {
				fmt.Fprintln(&want, " ", l)
			}
		}
		if v := constraint.GoVersion(x); v != "" {
			fmt.Fprintln(&want, "  needs", v)
		}
	}
	out, errs, _ := run(in.String(), args...)
	same(t, fmt.Sprintf("tags %v, seed %d", args, seed), out, want.String())
	if errs != "" {
		t.Error(errs)
	}
}

// rpn computes with Go's untyped constants, against go/constant in Go, on random words; and what is outside an operation's domain is said.
func TestRpnComputesExactly(t *testing.T) {
	t.Parallel()
	run := gosrc(t, "rpn")
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	ops := map[string]token.Token{"+": token.ADD, "-": token.SUB, "x": token.MUL, "/": token.QUO, "%": token.REM, "q": token.QUO_ASSIGN}
	lits := []string{"0", "1", "7", "0x10", "1.5", "1e40", "2i", "340282366920938463463374607431768211456", "0.1"}
	names := []string{"+", "-", "x", "/", "%", "q"}
	ran, refused := 0, 0
	for i := 0; i < 40; i++ {
		var st []constant.Value
		var word []string
		wrong := false
		for k := 0; k < 9 && !wrong; k++ {
			if len(st) < 2 || r.Intn(2) == 0 && k < 6 {
				s := lits[r.Intn(len(lits))]
				kind := token.INT
				if strings.HasSuffix(s, "i") {
					kind = token.IMAG
				} else if strings.ContainsAny(s, ".e") {
					kind = token.FLOAT
				}
				word, st = append(word, s), append(st, constant.MakeFromLiteral(s, kind, 0))
				continue
			}
			op := names[r.Intn(len(names))]
			a, b := st[len(st)-2], st[len(st)-1]
			word = append(word, op)
			ints := a.Kind() == constant.Int && b.Kind() == constant.Int
			if op != "+" && op != "-" && op != "x" && (constant.Sign(b) == 0 || (op == "%" || op == "q") && !ints) {
				wrong = true
				break
			}
			st = append(st[:len(st)-2], constant.BinaryOp(a, ops[op], b))
		}
		for !wrong && len(st) > 1 {
			word, st = append(word, "+"), append(st[:len(st)-2], constant.BinaryOp(st[len(st)-2], token.ADD, st[len(st)-1]))
		}
		out, errs, code := run("", word...)
		if wrong {
			refused++
			if code != 1 || out != "" || errs == "" {
				t.Errorf("seed %d, %q: %q %q, status %d, and it is not defined", seed, word, out, errs, code)
			}
			continue
		}
		ran++
		if want := st[0].ExactString() + "\n"; out != want || code != 0 {
			t.Errorf("seed %d, %q is %q (%q, status %d), and Go's %q", seed, word, out, errs, code, want)
		}
	}
	if ran < 5 || refused < 1 {
		t.Logf("seed %d: %d words computed and %d refused", seed, ran, refused)
	}
	for _, c := range [][]string{{"1", "+"}, {"x1"}, {}, {"1", "2"}} {
		if out, _, code := run("", c...); out != "" || code != 1 {
			t.Errorf("%q: %q, status %d", c, out, code)
		}
	}
}

// godoc reads a folder's documentation, against go/build, go/parser and go/doc in Go.
func TestGodocReadsAPackage(t *testing.T) {
	t.Parallel()
	run := gosrc(t, "godoc")
	for _, d := range []string{"go/ast", "container/list", "errors"} {
		dir := filepath.Join(runtime.GOROOT(), "src", filepath.FromSlash(d))
		b, err := build.ImportDir(dir, 0)
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		var files []*ast.File
		for _, f := range b.GoFiles {
			tree, err := parser.ParseFile(fset, filepath.Join(dir, f), nil, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, tree)
		}
		p, err := doc.NewFromFiles(fset, files, b.ImportPath)
		if err != nil {
			t.Fatal(err)
		}
		var want strings.Builder
		fmt.Fprintf(&want, "package %s: %s\n\n%s\n", p.Name, p.Synopsis(p.Doc), p.Text(p.Doc))
		say := func(kind, name, text string) { fmt.Fprintf(&want, "%s %s: %s\n", kind, name, p.Synopsis(text)) }
		values := func(kind string, vs []*doc.Value) {
			for _, v := range vs {
				for _, n := range v.Names {
					if ast.IsExported(n) {
						say(kind, n, v.Doc)
					}
				}
			}
		}
		funcs := func(kind string, fs []*doc.Func) {
			for _, f := range fs {
				say(kind, f.Name, f.Doc)
			}
		}
		values("const", p.Consts)
		values("var", p.Vars)
		funcs("func", p.Funcs)
		for _, ty := range p.Types {
			say("type", ty.Name, ty.Doc)
			values("const", ty.Consts)
			values("var", ty.Vars)
			funcs("func", ty.Funcs)
			funcs("method", ty.Methods)
		}
		out, errs, code := run("", dir)
		same(t, "godoc "+d, out, want.String())
		if errs != "" || code != 0 {
			t.Errorf("godoc %s: %q, status %d", d, errs, code)
		}
	}
	if out, errs, code := run("", t.TempDir()); out != "" || errs == "" || code != 1 {
		t.Errorf("a folder with no Go: %q %q, status %d", out, errs, code)
	}
}
