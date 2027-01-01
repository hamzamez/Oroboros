package core

import (
	"strings"
	"testing"
)

// A MARK IS WRITTEN IN NO TERM IT IS GIVEN: a number and a bound name are resolved to the very node they were, and a target's are every compile's (whereline.go).
func TestAMarkLeavesTheTermItWasGiven(t *testing.T) {
	seven := &Term{Kind: KInt, Int: 7, Line: 3}
	was := &Term{Kind: KApp, Line: 2, Kids: []*Term{Name("f"), seven, Fn([]string{"x"}, seven)}}
	got := markModule(was, "a/b")
	if was.Line != 2 || seven.Line != 3 || was.Kids[1] != seven || was.Kids[2].Body() != seven {
		t.Errorf("the term given is written in: lines %d and %d", was.Line, seven.Line)
	}
	if in := Where(got.Kids[1].Line, "main"); in != "line 3 of module a/b" || Where(got.Line, "main") != "line 2 of module a/b" {
		t.Errorf("the 7 is said to be at %s", in)
	}
	if got.Kids[1] != got.Kids[2].Body() || got.Kids[1].Int != 7 || got.Kids[0] != was.Kids[0] {
		t.Error("one term in two places is two, or a name with no line is another")
	}
	if again := markModule(got, "c"); again != got {
		t.Error("a term marked already is made again")
	}
}

// TestARoundingsRefusalNamesItsLine: the braces that jump where a value is awaited are refused at their own line, and not where the reader stands after them (the book's finding 423).
func TestARoundingsRefusalNamesItsLine(t *testing.T) {
	t.Parallel()
	const src = "export fn halves(n ∈ 0..99) (F64) {\n    loop i = 0, s = 0.0 {\n        i >= n -> s\n        else -> 1 + round(F64) {\n            again(i + 1, s * 0.5 + 1)\n        }\n    }\n}\n"
	_, err := ReadEntry(src, "p.oro")
	if err == nil || !strings.Contains(err.Error(), "line 4: round(S) { … } is a value, so its body does not jump") {
		t.Errorf("got %v", err)
	}
}
