package main

import (
	"testing"

	"oroboros/emit"
	"oroboros/eval"
	"oroboros/planted"
)

// AN ARGUMENT'S ERROR IS REPORTED AT ITS CALL (ADR 0195): f(a) owes a ∈ S at the call, so
// what is wrong inside a is that argument's, whoever binds it and wherever f is inlined, of
// the innermost call it is an argument of. One message on every target, where a host's own
// statement had named the call and a definition had not.
func TestAnArgumentsErrorIsItsCalls(t *testing.T) {
	const concat = "in argument 2 of concat: an integer literal is Int, but String is required here"
	for _, c := range []struct{ src, why string }{
		// f reads its argument once, or not at all
		{"fn f(s ∈ String) (Int) { 1 }\nexport fn main() { io.print_int(f(\"a\" ++ 3)) }", "main: in argument 1 of f: " + concat},
		// twice, so it is bound above the call
		{"fn f(a ∈ String, b ∈ String) (Int) { io.print_line(a ++ a)\n io.print_line(b ++ b)\n 1 }\n" +
			"export fn main() { io.print_int(f(\"x\" ++ \"y\", \"a\" ++ 3)) }", "main: in argument 2 of f: " + concat},
		// a library's, over a declared host call
		{"export fn main() { io.print_line(\"a\" ++ 3) }", "main: in argument 1 of io.print_line: " + concat},
		{"export fn main() { io.print_int(1 + \"x\") }",
			"main: in argument 1 of io.print_int: in argument 2 of `+`: a string literal is String, but Int is required here"},
		// a call in a call: the innermost
		{"fn g(n ∈ Int) (Int) { n * n }\nexport fn main() { io.print_int(g(2 + \"x\")) }",
			"main: in argument 1 of g: in argument 2 of `+`: a string literal is String, but Int is required here"},
	} {
		for _, target := range []string{"go", "node", "java", "windows"} {
			if !refusedFor(t, "use io\n"+c.src+"\n", target, c.why) {
				_, err := runOnMayFail(t, "use io\n"+c.src+"\n", target)
				t.Errorf("%s: %s\n  got  %v\n  want %s", target, c.src, err, c.why)
			}
		}
		if planted.Due(t) {
			// each compiler's fault, while both exist (the evaluator places the error at the call it evaluates)
			emit.PlantArgumentErrorBare, eval.PlantArgumentUnplaced = true, true
			at := refusedFor(t, "use io\n"+c.src+"\n", "windows", c.why)
			emit.PlantArgumentErrorBare, eval.PlantArgumentUnplaced = false, false
			if at {
				t.Errorf("windows, bare: the call should not be named: %s", c.src)
			}
		}
	}
}
