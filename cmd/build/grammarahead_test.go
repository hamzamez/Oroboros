package build

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A GRAMMAR READS EVERY TEXT ALIKE WHETHER OR NOT A CHOICE LOOKS AT THE BYTE BEFORE IT TRIES ITS FIRST WAY (lib/grammar.oro, WHAT A WAY MAY BEGIN WITH): six grammars of what makes that hard, a way that may match nothing, a predicate, a call
// that may, a rule known by another of another, operators and spaces, each on the 19,531 texts of five letters up to six long, its answer and its events. Three of them write no class of bytes, and were refused for it before. Each part of the rule is
// planted out of a copy of the library.
func TestAChoiceLooksAhead(t *testing.T) {
	planted.Beside(t)
	otherwise := func(lib string) (of, other int) {
		t.Helper()
		exe := filepath.Join(t.TempDir(), "a.exe")
		if err := run("../../targets", "testdata/grammar_ahead.oro", "go", exe, lib, false, false, ""); err != nil {
			t.Fatal(err)
		}
		out, err := program(exe).Output()
		words := strings.Fields(string(out))
		if err != nil || len(words) != 18 {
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
	if of, other := otherwise("../../lib"); of != 6 || other != 0 {
		t.Errorf("%d of 6 grammars read a text, and %d read one otherwise", of, other)
	}
	if !planted.Due(t) {
		return
	}
	for what, change := range map[string][2]string{
		"a way that may match nothing is passed":         {"if e == 1 { again(pc + 1, n) } else {", "if e == 2 { again(pc + 1, n) } else {"},
		"the rules asked once":                           {"if more == 1 { again(0, 0) }", "if more == 2 { again(0, 0) }"},
		"nothing begins after a call that matches none":  {"if N[r] == 1 { todo", "if N[r] == 2 { todo"},
		"nothing begins after a class that repeats":      {"'span(c) -> { todo[n - 1] := pc + 1; again(n, b | rows[c], e) }", "'span(c) -> again(n - 1, b | rows[c], e)"},
		"what follows a choice's first way is not begun": {"todo[n] := pc + d; again(n + 1, b, e)", "todo[n] := pc + d; again(n, b, e)"},
	} {
		if _, other := otherwise(libraryWith(t, change[0], change[1])); other == 0 {
			t.Errorf("planted: %s, and no text says so", what)
		}
	}
}
