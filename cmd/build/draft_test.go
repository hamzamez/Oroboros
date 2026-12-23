package build

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/build"
	"go/doc/comment"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// DRAFT READS A PACKAGE OF FILES THAT ARE NOT WRITTEN (examples/gosrc/draft.oro): a folder as it is, with one file read from elsewhere, with one gone, and with every one gone, against
// go/build in Go given the same two functions.
func TestDraftReadsAPackageNotWritten(t *testing.T) {
	t.Parallel()
	run := gosrc(t, "draft")
	dir, other := t.TempDir(), t.TempDir()
	write := func(dir, name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write(dir, "a.go", "package a\nimport \"fmt\"\nvar _ = fmt.Sprint\n")
	write(dir, "b.go", "package a\nimport \"os\"\nvar _ = os.Args\n")
	write(dir, "b_test.go", "package a\n")
	typed := write(other, "typed", "//go:build go1.1\n\npackage a\nimport (\"strings\"; \"net/url\")\nvar _ = strings.Cut\nvar _ url.URL\n")
	wrong := write(other, "wrong", "package c\n")
	for _, c := range []struct {
		args []string
		read map[string]string
		gone []string
	}{
		{},
		{args: []string{"b.go=" + typed}, read: map[string]string{"b.go": typed}},
		{args: []string{"-b_test.go", "a.go=" + typed, "-b.go"}, read: map[string]string{"a.go": typed}, gone: []string{"b.go", "b_test.go"}},
		{args: []string{"a.go=" + wrong}, read: map[string]string{"a.go": wrong}},
		{args: []string{"a.go=" + filepath.Join(other, "none")}, read: map[string]string{"a.go": filepath.Join(other, "none")}},
		{args: []string{"-a.go", "-b.go", "-b_test.go"}, gone: []string{"a.go", "b.go", "b_test.go"}},
	} {
		ctx := build.Default
		ctx.ReadDir = func(d string) ([]fs.FileInfo, error) {
			all, err := ioutil.ReadDir(d)
			return slices.DeleteFunc(all, func(f fs.FileInfo) bool { return slices.Contains(c.gone, f.Name()) }), err
		}
		ctx.OpenFile = func(p string) (io.ReadCloser, error) {
			if f, ok := c.read[filepath.Base(p)]; ok {
				p = f
			}
			return os.Open(p)
		}
		p, err := ctx.ImportDir(dir, 0)
		var want strings.Builder
		fmt.Fprintln(&want, "package", p.Name)
		for _, l := range []struct {
			what string
			xs   []string
		}{{"file", p.GoFiles}, {"test", p.TestGoFiles}, {"import", p.Imports}} {
			for _, x := range l.xs {
				fmt.Fprintln(&want, l.what, x)
			}
		}
		out, errs, code := run("", append([]string{dir}, c.args...)...)
		same(t, fmt.Sprint("draft ", c.args), out, want.String())
		if (err != nil) != (code == 1) || err != nil && errs != err.Error()+"\n" {
			t.Errorf("draft %v: %q, status %d; Go's %v", c.args, errs, code, err)
		}
	}
}

// THE FUNCTIONS GO'S TOOLS KEEP AND THAT ANSWER TWO VALUES, and Go's own decoders given to FileSet.Read, answer what the same functions do in Go: a comment's packages, an importer's
// export data and what it says of a package it has none of, a folder's place under GOPATH, and a set of files written and read.
func TestWhatGosToolsKeep(t *testing.T) {
	t.Parallel()
	list, err := exec.Command("go", "list", "-export", "-f", "{{.Export}}", "errors").Output()
	if err != nil {
		t.Fatal(err)
	}
	export := strings.TrimSpace(string(list))
	root := t.TempDir()
	y := filepath.Join(root, "src", "x", "y")
	if err := os.MkdirAll(y, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(y, "y.go"), []byte("package why\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	kept := golibEncoding(t, "testdata/golib-tools/kept.oro")
	got := kept("", export, root)

	var o strings.Builder
	p := comment.Parser{LookupPackage: func(name string) (string, bool) {
		if name == "oro" {
			return "example.org/oro", true
		}
		return "", false
	}}
	o.Write(new(comment.Printer).HTML(p.Parse("See [oro.Run] and [rand.Intn].")))
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", "package p\nimport \"errors\"\nvar E = errors.New(\"x\")\ntype T struct{ X *T }\nvar V T\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	c := types.Config{Importer: importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) { return os.Open(export) })}
	pkg, err := c.Check("p", fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	of := func(name string, p *types.Package) {
		fmt.Fprintln(&o, name, types.TypeString(pkg.Scope().Lookup(name).Type(), types.RelativeTo(p)))
	}
	of("E", pkg)
	of("V", pkg)
	of("V", pkg.Imports()[0])
	s, u := token.NewFileSet(), token.NewFileSet()
	s.AddFile("a.go", -1, 20).AddLine(5)
	var b bytes.Buffer
	if err := s.Write(gob.NewEncoder(&b).Encode); err != nil {
		t.Fatal(err)
	}
	d := gob.NewDecoder(&b).Decode
	if err := u.Read(d); err != nil {
		t.Fatal(err)
	}
	fmt.Fprintln(&o, s.Position(9), u.Position(9))
	fmt.Fprintln(&o, token.NewFileSet().Read(d))
	b.Reset()
	u = token.NewFileSet()
	if err := s.Write(json.NewEncoder(&b).Encode); err != nil {
		t.Fatal(err)
	}
	if err := u.Read(json.NewDecoder(&b).Decode); err != nil {
		t.Fatal(err)
	}
	fmt.Fprintln(&o, u.Position(9))
	fmt.Fprintln(&o, "why x/y")
	sameLines(t, got, o.String())

	// an importer asks no other way for a package its function has none of
	wrong := kept("", filepath.Join(root, "none"), root)
	if !strings.Contains(wrong, "could not import errors") {
		t.Errorf("export data that is not there: %s", wrong)
	}
}
