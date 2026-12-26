package core

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// THE LIBRARY SAYS A THING ONCE (hamza, 2026-12-26: "the composable algebraic library should use its own modules at least"): what a digit is was written in nine modules, each its own way. Two definitions of lib/ with one body,
// whatever their names and their parameters', are one that a module gives and another uses, or stand here with the reason.
var saidTwice = map[string]string{
	"eq.agrees = eq.agrees-bools = eq.agrees-smap = eq.agrees-smap-bools = eq.agrees-smap-strings = eq.agrees-strings": "what `==` is of two maps, one for each kind of key and value a map is held by, which the compiler names",
	"eq.of-bools = eq.of-strings = eq.of-table": "what `==` is of two tables, one for each kind of element a table is held by, which the compiler names",
	"int.abs = rt/i686.mag":                     "windows32's runtime, which uses no module",
	"next/heap.swap = next/random.swap":         "of a table of Nat and of one of Int: lent to be written, a table is of its own set, and a header takes no set as a parameter yet",
}

// bodiesOf is each definition of the library's sources by its body, the bound names left out, and where it stands.
func bodiesOf(t *testing.T, files map[string]string, root string) map[string][]string {
	out := map[string][]string{}
	for path, src := range files {
		decls, err := ReadProgram(src, strings.TrimSuffix(path, ".oro"), filepath.Join(root, "lib", filepath.Dir(path)), root)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		mod, own := strings.TrimSuffix(path, ".oro"), map[string]bool{}
		for _, d := range decls {
			if f, ok := d.(*DefDecl); ok {
				own[f.Name] = true
			}
		}
		for _, d := range decls {
			f, ok := d.(*DefDecl)
			if !ok {
				continue
			}
			if l, ok := f.Value.(*Lam); ok {
				if l.Proof { // what it says is its header, and its steps are its reader's
					continue
				}
				c := *l
				c.Claim = nil
				f = &DefDecl{Name: f.Name, Value: &c}
			}
			x := newDesugarer().term(f.Value)
			if sizeOf(x) < 9 {
				continue
			}
			key := nameless(x, func(n string) string { // a name of the module is that module's, and its own name in it a round of itself
				if n == f.Name {
					return "#itself"
				}
				if own[n] {
					return mod + "." + n
				}
				return n
			})
			out[key] = append(out[key], mod+"."+f.Name)
		}
	}
	return out
}

func sizeOf(t *Term) int {
	n := 1
	for _, k := range t.Kids {
		n += sizeOf(k)
	}
	return n
}

// nameless is a term's text with a binder's names their number.
func nameless(t *Term, name func(string) string) string {
	switch t.Kind {
	case KName:
		return name(t.Name)
	case KFn:
		return fmt.Sprintf("(fn %d %s)", len(t.Params), nameless(t.Kids[0], name))
	case KApp:
		ks := make([]string, len(t.Kids))
		for i, k := range t.Kids {
			ks[i] = nameless(k, name)
		}
		return "(" + strings.Join(ks, " ") + ")"
	}
	return t.String()
}

func TestTheLibrarySaysAThingOnce(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	filepath.Walk(filepath.Join(root, "lib"), func(p string, i os.FileInfo, err error) error {
		if err == nil && strings.HasSuffix(p, ".oro") {
			b, _ := os.ReadFile(p)
			rel, _ := filepath.Rel(filepath.Join(root, "lib"), p)
			if !strings.Contains("\n"+string(b), "\nprovides ") { // a host's part of a module, which is the host's
				files[filepath.ToSlash(rel)] = string(b)
			}
		}
		return nil
	})
	if len(files) < 60 {
		t.Fatalf("%d files of the library were found, so this test sees nothing", len(files))
	}
	twice := func(files map[string]string) (out []string) {
		for _, at := range bodiesOf(t, files, root) {
			if len(at) > 1 {
				sort.Strings(at)
				out = append(out, strings.Join(at, " = "))
			}
		}
		return out
	}
	seen := map[string]bool{}
	for _, k := range twice(files) {
		seen[k] = true
		if saidTwice[k] == "" {
			t.Errorf("%s: one body, written more than once: let one of them be the other's, by `use`, or say why not in saidTwice", k)
		}
	}
	for k := range saidTwice {
		if !seen[k] {
			t.Errorf("%s: no longer one body, so it leaves saidTwice", k)
		}
	}
	// what a digit is, said by another name in another module, is seen; and two functions that call their own modules' functions are two
	if got := twice(map[string]string{"a.oro": "pub fn digit(c) { 48 <= c && c <= 57 }\nfn f(x) { x + 1 }\npub fn g(x, y) { f(x) * f(y) + 3 }\n", "b.oro": "fn figure(d) { 48 <= d && d <= 57 }\nfn f(x) { x + 2 }\npub fn h(x, y) { f(x) * f(y) + 3 }\n"}); strings.Join(got, ";") != "a.digit = b.figure" {
		t.Errorf("of two modules that both say what a digit is, %v is seen", got)
	}
}
