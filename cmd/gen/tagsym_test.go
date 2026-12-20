package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/core"
)

// NO BINDER TAKES A TAG (core/tagsym.go, ADR 0059; specj-2026-12-12): a tag is a quoted symbol and a binder binds a name, so neither a
// parameter, a block's name, a loop's nor a pattern's captures it, and a function and a tag may have one spelling. D erased the quote:
// `fn pick(blue ∈ C) (C) { 'blue }` gave back its argument, a wrong answer.
func TestNoBinderTakesATag(t *testing.T) {
	const c = "set C = 'red ∪ 'blue\n"
	const which = " { 'red -> 1; 'blue -> 2 } }\n"
	const two = "return 2"
	gen := func(src string) (string, error) { return surfaceGen(t, "go", map[string]string{"p.oro": src}) }
	for _, x := range []struct{ name, src, want string }{
		{"a parameter", c + "fn pick(blue ∈ C) (C) { 'blue }\nexport fn f(n ∈ 0..9) (Int) { case pick('red)" + which, two},
		{"a block's name", c + "export fn f(n ∈ 0..9) (Int) { blue = 'red; case 'blue" + which, two},
		{"a loop's variable", c + "export fn f(n ∈ 0..9) (Int) { case loop blue = 'red, i = 0 { i > 3 -> 'blue; else -> again(blue, i + 1) }" + which, two},
		{"the option's", "export fn f(some ∈ 0..9) (Option(Int)) { 'some(some) }\n", "return 0, v0"},
		{"a function beside it", "set C = 'red(Int) ∪ 'blue\nfn red(x) { x + 1 }\nexport fn f(n ∈ 0..9) (Int) { case 'red(n) { 'red(x) -> red(x); 'blue -> 0 } }\n",
			"return (v0 + 1)"},
	} {
		out, err := gen(x.src)
		if err != nil || !strings.Contains(out, x.want) {
			t.Errorf("%s: want %q, got %v\n%s", x.name, x.want, err, out)
		}
		core.PlantTagIsAName = true
		out, err = gen(x.src)
		core.PlantTagIsAName = false
		if err == nil && strings.Contains(out, x.want) {
			t.Errorf("%s: spelled as a name, the same answer", x.name)
		}
	}
	// a tag is quoted, at its uses too, and an unknown one is said as a tag
	for src, want := range map[string]string{
		"set C = 'red(Int) ∪ 'blue\nexport fn f(n ∈ 0..9) (Int) { case red(n) { 'red(x) -> x; 'blue -> 0 } }\n": "red is not bound",
		"export fn f(n ∈ 0..9) (Int) { 'x }\n": "'x is no constructor of a set in scope",
	} {
		if _, err := gen(src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}
