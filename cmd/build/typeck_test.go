package build

import (
	"errors"
	"fmt"
	"go/ast"
	"go/doc/comment"
	"go/importer"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// examples/gosrc/typeck.oro IS GO'S SCANNER AND CHECKER WITH A LISTENER (targets/go/go/scanner.oro and types.oro, golib-hosted-2026-12-23): each error is the program's to say, in
// the order the two find them, and Go's own over the same files with the same listener says what is to be.
func TestTypeckSaysEveryMistake(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "gosrc/typeck.oro")
	dir := t.TempDir()
	file := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	a := file("a.go", "package t\n\nimport \"cmp\"\nimport \"unsafe\"\n\nfunc f() int {\n\tvar x int\n\treturn \"a\"\n}\n\ntype A struct { b B }\ntype B struct { a A }\n")
	b := file("b.go", "package t\n\nfunc g() { f(1); fmt.Println() }\n")
	lex := file("c.go", "package t\n\nvar s = \"abc\nvar q = 1 # 2\n")
	good := file("d.go", "package t\n\nimport \"cmp\"\n\nfunc less(a, b int) bool { return cmp.Less(a, b) }\n")
	syntax := file("e.go", "package t\n\nfunc {\n")

	check := func(files ...string) (string, int) {
		var out strings.Builder
		wrong, soft, fset := 0, 0, token.NewFileSet()
		var trees []*ast.File
		for _, f := range files {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			var s scanner.Scanner
			s.Init(token.NewFileSet().AddFile(f, -1, len(src)), src, func(p token.Position, msg string) { fmt.Fprintf(&out, "%s: %s\n", p, msg) }, 0)
			for {
				if _, tok, _ := s.Scan(); tok == token.EOF {
					break
				}
			}
		}
		if out.Len() > 0 {
			return out.String(), 1
		}
		for _, f := range files {
			tree, err := parser.ParseFile(fset, f, nil, parser.SkipObjectResolution)
			if err != nil {
				return fmt.Sprintln(err), 1
			}
			trees = append(trees, tree)
		}
		c := types.Config{Importer: importer.ForCompiler(fset, "source", nil), Error: func(err error) {
			var e types.Error
			if !errors.As(err, &e) {
				t.Fatal(err)
			}
			fmt.Fprintf(&out, "%s: %s\n", e.Fset.Position(e.Pos), e.Msg)
			if !strings.HasPrefix(e.Msg, "\t") {
				wrong++
				if e.Soft {
					soft++
				}
			}
		}}
		c.Check("main", fset, trees, nil)
		if wrong == 0 {
			return "", 0
		}
		fmt.Fprintf(&out, "%d wrong, %d of them soft\n", wrong, soft)
		return out.String(), 1
	}
	for _, files := range [][]string{{a, b}, {good}, {good, b}, {lex, a}, {syntax}} {
		want, status := check(files...)
		if out, errs, got := ranFor(t, exe, "", files...); out != want || errs != "" || got != status {
			t.Errorf("%v: status %d, %q\n%s\nwant %d\n%s", files, got, errs, out, status, want)
		}
	}
	if want, _ := check(a, b); !strings.HasSuffix(want, "7 wrong, 3 of them soft\n") || !strings.Contains(want, "\tA refers to B") {
		t.Errorf("the mistakes planted are not those Go finds:\n%s", want)
	}
	if out, _, status := ranFor(t, exe, "", filepath.Join(dir, "none.go")); !strings.HasPrefix(out, "open ") || status != 1 {
		t.Errorf("no such file: status %d, %q", status, out)
	}
}

// examples/gosrc/notes.oro IS GO'S COMMENT PRINTER WITH THE GLOSSARY'S FUNCTIONS (targets/go/go/doc/comment.oro): which names are links, where each goes and what a heading is called.
func TestNotesLinksItsTerms(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "gosrc/notes.oro")
	note := "The [Job] waits. See [Queue.Push], [Other] and [math].\n\n# The first queue\n\nA list:\n  - one [*Job]\n  - two\n\n\tcode [Job]\n\n# é\n\nLast <b>.\n"
	terms := map[string]string{"Job": "https://example.test/job", "Queue.Push": "/q#push"}
	of := func(recv, name string) string {
		if recv != "" {
			name = recv + "." + name
		}
		return terms[name]
	}
	p := comment.Parser{LookupSym: func(recv, name string) bool { return of(recv, name) != "" }}
	pr := comment.Printer{
		HeadingID: func(h *comment.Heading) string {
			return strings.ToLower(strings.Trim(strings.ReplaceAll(strings.TrimPrefix(h.DefaultID(), "hdr-"), "_", "-"), "-"))
		},
		DocLinkURL: func(l *comment.DocLink) string {
			if l.ImportPath != "" {
				return l.DefaultURL("https://pkg.go.dev")
			}
			return of(l.Recv, l.Name)
		},
	}
	want := string(pr.HTML(p.Parse(note)))
	out, errs, status := ranFor(t, exe, "", fileOf(t, "note.txt", note), fileOf(t, "terms.txt", "Job https://example.test/job\r\nnothing\nQueue.Push   /q#push\nJob /second\n"))
	if out != want || errs != "" || status != 0 || !strings.Contains(want, `<h3 id="the-first-queue">`) || !strings.Contains(want, `<a href="/q#push">Queue.Push</a>`) {
		t.Errorf("status %d, %q\n%s\nwant\n%s", status, errs, out, want)
	}
	if out, errs, status := ranFor(t, exe, "", fileOf(t, "note2.txt", note), "no-such-file"); out != "" || !strings.HasPrefix(errs, "notes: open ") || status != 1 {
		t.Errorf("no glossary: status %d, %q and %q", status, out, errs)
	}
}
