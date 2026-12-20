package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A NOTATION'S NAME IS ITS MODULE'S (ADR 0258): `m.k { … }` wherever m is used, so two modules' notations of one name are two names and a library's reserves no word of a program; bare only where the file's
// `use` line asks for it or the file declares it.
func TestANotationsNameIsItsModules(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("one.oro", "pub notation k(w ∈ String) (Int) { 1 }\npub notation at(n ∈ Int, w ∈ String) (Int) { n }\npub fn f() (Int) { 3 }\n")
	write("two.oro", "pub notation k(w ∈ String) (Int) { 2 }\n")
	main := func(body string) string { return "export fn main() (Int) { " + body + " }\n" }
	for _, c := range []struct{ src, why string }{
		{"use one\nuse two\n" + main("one.k { a } + two.k #{ } }#"), ""},
		{"use one\nuse two\n" + main("one.f()"), ""}, // the modules alone clash in nothing
		{"use one as a\nuse two as b (k)\n" + main("a.k { a } + k { b } + b.k { c }"), ""},
		{"use one (k, at) // both\n" + main("at(3) { a } + k { b }"), ""},
		{"use one\n" + main("one.at(3) { a }"), ""},
		{"use one\nfn g(k ∈ Int) (Int) { k + 1 }\n" + main("k = one.k { a }; g(k)"), ""}, // k is the program's to bind
		{"use one\n" + main("if 0 < one.k { a } { 1 } else { 2 }"), ""},
		{"notation own(w ∈ String) (Int) { 5 }\n" + main("own { a }"), ""}, // the file's own
		{"use one\n" + main("k { a }"), "k is a notation, written with its module, `one.k { … }`, or bare where the file asks for it, `use one (k)`"},
		{"use one as a\nuse two\n" + main("1 + k { a }"), "`a.k { … }` or `two.k { … }`, or bare where the file asks for it, `use one as a (k)`"},
		{"use one (k)\nuse two (k)\n" + main("1"), "line 2: k is written bare already, one.k: write this one with its module, `two.k { … }`"},
		{"use two (k)\nnotation k(w ∈ String) (Int) { 5 }\n" + main("1"), "line 1: k is written bare already"},
		{"use one (f)\n" + main("1"), `line 1: "f" is no notation of one, it gives k, at`},
		{"use one (k,\n  at)\n" + main("1"), "line 1: the notations a file writes bare are named on its `use` line"},
		{"fn g() (Int) { 1 }\nuse one (k)\n" + main("1"), "asked for after the file's first declaration"},
		{"use one (k)\n" + main("k + 1"), "k is a notation, followed by its block, `k { … }`, and here by \"+\""},
		{"use one\n" + main("one.k(g(0)[0])"), "one.k is a notation, followed by its block, `one.k { … }`, and here by \"}\""},
		{"use one\n" + main("f(one.k(0))"), "and here by \")\""}, // what follows it, and not the end of the file (finding 330)
		{"use one (k)\nfn g(k ∈ Int) (Int) { k }\n" + main("1"), "k is a notation, followed by its block"},
	} {
		_, err := ReadProgram(c.src, "", dir, dir)
		switch {
		case c.why == "" && err != nil:
			t.Errorf("%s: %v", c.src, err)
		case c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)):
			t.Errorf("%s: want a refusal saying %q, got %v", c.src, c.why, err)
		}
	}
}
