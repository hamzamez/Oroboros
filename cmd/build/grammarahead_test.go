package build

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A GRAMMAR READS EVERY TEXT ALIKE WHETHER OR NOT A CHOICE LOOKS AT THE BYTE BEFORE IT TRIES ITS FIRST WAY (lib/grammar.oro, WHAT A WAY MAY BEGIN WITH): six grammars of what makes that hard, a way that may match nothing, a predicate, a call
// that may, a rule known by another of another, operators and spaces, each on the 19,531 texts of five letters up to six long, its answer and its events. Three of them write no class of bytes, and were refused for it before. Each part of the rule is
// planted out of a copy of the library.
func TestAChoiceLooksAhead(t *testing.T) {
	planted.Beside(t)
	// of the grammars named, how many read a text and how many read one otherwise
	otherwise := func(lib string, names ...string) (of, other int) {
		t.Helper()
		b, err := os.ReadFile("testdata/grammar_ahead.oro")
		if err != nil {
			t.Fatal(err)
		}
		var kept []string
		for l := range strings.Lines(string(b)) {
			if name, is := strings.CutPrefix(l, "    said(\""); is && !slices.Contains(names, name[:strings.Index(name, "\"")]) {
				continue
			}
			kept = append(kept, l)
		}
		dir := t.TempDir()
		exe, src := filepath.Join(dir, "a.exe"), filepath.Join(dir, "ahead.oro")
		if err := os.WriteFile(src, []byte(strings.Join(kept, "")), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", src, "go", exe, lib, false, false, ""); err != nil {
			t.Fatal(err)
		}
		out, err := program(exe).Output()
		words := strings.Fields(string(out))
		if err != nil || len(words) != 3*len(names) {
			t.Fatalf("%q, %v", out, err)
		}
		for i := 0; i < len(words); i += 3 {
			if words[i+1] != "0" {
				of++
			}
			if words[i+2] != "0" {
				other++
			}
		}
		return of, other
	}
	if of, other := otherwise("../../lib", "nothing", "ahead", "empties", "far", "levels", "spaced"); of != 6 || other != 0 {
		t.Errorf("%d of 6 grammars read a text, and %d read one otherwise", of, other)
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range [][4]string{
		{"nothing", "a way that may match nothing is passed", "if e == 1 { again(pc + 1, n) } else {", "if e == 2 { again(pc + 1, n) } else {"},
		{"far", "the rules asked once", "if more == 1 { again(0, 0) }", "if more == 2 { again(0, 0) }"},
		{"empties", "nothing begins after a call that matches none", "if N[r] == 1 { todo", "if N[r] == 2 { todo"},
		{"spaced", "nothing begins after a class that repeats", "'span(c) -> { todo[n - 1] := pc + 1; again(n, b | rows[c], e) }", "'span(c) -> again(n - 1, b | rows[c], e)"},
		{"ahead", "a choice's second way begins nothing", "todo[n] := pc + d; again(n + 1, b, e)", "todo[n] := pc + d; again(n, b, e)"},
	} {
		if _, other := otherwise(libraryWith(t, p[2], p[3]), p[0]); other == 0 {
			t.Errorf("planted: %s, and no text says so", p[1])
		}
	}
}
