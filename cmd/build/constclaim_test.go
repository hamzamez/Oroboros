package main

import (
	"strings"
	"testing"

	"oroboros/core"
)

// A CONSTANT IN A CLAIM'S COPY IS ITS VALUE (the book's 145). A definition's
// body claims its own calls' arguments, and the copy a claim holds takes the
// argument β substitutes as it was written: `few` in `show(k == few)` stayed a
// name there and the program was refused, "not in normal form: few". A
// condition with a definition's name left in it is reduced again. The controls
// are false, a constant of another sort and a `where` the constant breaks, each
// refused for that; THE FAULT is the program as it shipped.
func TestAConstantInAClaimsCopyIsItsValue(t *testing.T) {
	prog := func(defs, call string) string {
		return "use io\nfew = 3\nword = \"ab\"\n" + defs + "\nexport fn main() {\n    loop k = 0 {\n        k < 5 -> { " +
			call + "; again(k + 1) }\n        else -> ()\n    }\n}\n"
	}
	const show = "fn show(b ∈ Bool) { io.print_int(if b { 1 } else { 0 }) }"
	cases := []struct{ name, src, want string }{
		{"an equality", prog(show, "show(k == few)"), "0 0 0 1 0"},
		{"a comparison", prog(show, "show(few < k)"), "0 0 0 0 1"},
		{"a sum", prog("fn inc(n ∈ Int) { io.print_int(n + 1) }", "inc(k + few)"), "4 5 6 7 8"},
		{"no claim of its own", prog("fn show(b) { io.print_int(if b { 1 } else { 0 }) }", "show(k == few)"), "0 0 0 1 0"},
		{"a string", prog("fn say(s ∈ String) { io.print_line(s ++ \".\") }", "say(string_of(48 + k) ++ word)"), "0ab. 1ab. 2ab. 3ab. 4ab."},
		{"two levels", prog(show+"\nfn both(a, b) { show(a && b) }", "both(k > 0, k < few)"), "0 1 1 0 0"},
	}
	for _, c := range cases {
		for _, target := range []string{"go", "js", "java"} {
			out, err := runOn(t, c.src, target)
			if err != nil || out != c.want {
				t.Errorf("%s: %s: %q, %v; want %s", target, c.name, out, err, c.want)
			}
		}
	}
	win := strings.NewReplacer("use io", "use win/print", "io.", "print.").Replace(cases[0].src)
	for _, target := range []string{"windows", "windows32"} {
		if out, err := runOn(t, win, target); err != nil || out != "0 0 0 1 0" {
			t.Errorf("%s: %q, %v; want 0 0 0 1 0", target, out, err)
		}
	}
	for _, c := range []struct{ name, src, says string }{
		{"a constant of another sort", prog(show, "show(k == word)"), "an integer and a String"},
		{"a where the constant breaks", prog("fn g(n ∈ Int) where n <= 2 { io.print_int(n) }\nfn h(m) { g(m) }", "h(k * 0 + few)"), "g requires m <= 2|g's `where` is false at a call: g requires n <= 2, which does not hold, with n = 3|g requires n <= 2, which is false, with n = 3"},
	} {
		if _, err := buildAndRunNoExec(t, c.src, "go"); !says(err, c.says) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.name, c.says, err)
		}
	}
	defer oldPath()() // the old reducer's fault
	core.PlantClaimConstantStuck = true
	for _, c := range cases[:4] {
		if _, err := buildAndRunNoExec(t, c.src, "go"); err == nil || !strings.Contains(err.Error(), "not in normal form") {
			t.Errorf("%s: with the constant stuck the refusal it shipped with should be seen, got %v", c.name, err)
		}
	}
	core.PlantClaimConstantStuck = false
}
