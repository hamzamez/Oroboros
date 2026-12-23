package build

import (
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// notesOf is the notes of a Go source by Go's own scanner, go/scanner, and not text/scanner, which the program calls.
func notesOf(name string, src []byte) (out string) {
	begins := regexp.MustCompile(`^(TODO|FIXME|BUG|XXX)(?:[^\pL_](?s:.*)|)$`)
	fset := token.NewFileSet()
	var s scanner.Scanner
	s.Init(fset.AddFile(name, -1, len(src)), src, nil, scanner.ScanComments)
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			return
		}
		if tok != token.COMMENT {
			continue
		}
		for i, l := range strings.Split(lit, "\n") {
			l = strings.TrimSuffix(strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "/* \t")), "*/")
			if m := begins.FindStringSubmatch(l); m != nil {
				out += fmt.Sprintf("%s:%d\t%s\t%s\n", name, fset.PositionFor(pos, false).Line+i, m[1], strings.TrimSpace(strings.TrimLeft(l[len(m[1]):], ": ")))
			}
		}
	}
}

// examples/text/todo.oro FINDS THE NOTES IN A SOURCE'S COMMENTS (golib-text-2026-12-22), and none in its strings: the same notes as Go's own scanner of Go gives, on a source made
// for it and on this repository's.
func TestTodoFindsTheNotesInComments(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "text/todo.oro")
	made := "package a // TODO: one\r\nvar s = \"// TODO no\" // TODOS no\n/* FIXME two\n * BUG(x): three */ func f() { x := '/' ; XXX() } // XXX\n//TODO\nvar r = `\n// TODO in raw` /**/\n// TODO_X BUGé\n//TODOé\n"
	paths := []string{fileOf(t, "made.go", made)}
	for _, g := range []string{"../../core/*.go", "../../ir/*.go"} {
		m, err := filepath.Glob(g)
		if err != nil || len(m) == 0 {
			t.Fatal(err)
		}
		paths = append(paths, m...)
	}
	want := ""
	for _, p := range paths {
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		want += notesOf(p, src)
	}
	if n := strings.Count(notesOf("made.go", []byte(made)), "\n"); n != 5 {
		t.Fatalf("the source made for it has %d notes, want 5", n)
	}
	out, says, code := ranOver(t, exe, "", paths...)
	if out != want || code != 0 || says != "" {
		t.Errorf("status %d, %.300q\n%s\nwant\n%s", code, says, out, want)
	}
	bad := fileOf(t, "bad.go", "x = \"abc\n// TODO after\n/* open")
	out, says, code = ranOver(t, exe, "", bad, bad+".none", paths[0])
	if code != 1 || !strings.HasPrefix(out, bad+":2\tTODO\tafter\n") || !strings.Contains(says, "literal not terminated") || !strings.Contains(says, "comment not terminated") || !strings.Contains(says, "todo:") {
		t.Errorf("tokens that do not end and a file that is not there: status %d, %q, %q", code, says, out)
	}
}
