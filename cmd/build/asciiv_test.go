package main

import (
	"strings"
	"testing"

	"oroboros/emit"
)

// A TABLE OF ASCII IS VALID UTF-8 (the words audit's item 2): every byte below
// 128 takes UTF-8's automaton from its start state to itself, so φ is the
// identity on (B₇)*, and a table whose elements are proven in 0..127 is in V
// whatever else is known of it. So `utf8_decode` takes a segment of an ASCII
// literal, and a table made by a rule of ASCII bytes, which were atoms of
// utf8_valid before: "Hi!" and "ABC" on every target. A table of bytes known
// only in 0..255 is still refused. THE PLANTED FAULT leaves a table of ASCII to
// the atom, and the segment is refused again.
func TestATableOfASCIIIsValidUTF8(t *testing.T) {
	const src = "use io\n\nexport fn main() {\n    b = array { 72, 105, 33, 10 }\n" +
		"    io.print_line(utf8_decode(b[0:3]))\n    io.print_line(utf8_decode(array { 65 + k : k ∈ 0..2 }))\n}\n"
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, src, target); err != nil || out != "Hi! ABC" {
			t.Errorf("%s: utf8_decode of ASCII: %q, %v; want Hi! ABC", target, out, err)
		}
	}
	const bytes = "use io\n\nexport fn text(b ∈ Array(0..255)) (String) { utf8_decode(b) }\n\n" +
		"export fn main() { io.print_line(text(array { 200, 1 })) }\n"
	if _, err := buildAndRunNoExec(t, bytes, "go"); err == nil || !strings.Contains(err.Error(), "utf8_valid") {
		t.Errorf("a table of bytes known only in 0..255 should still be refused at utf8_decode: %v", err)
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantASCIINotInV = true
	_, err := buildAndRunNoExec(t, src, "go")
	emit.PlantASCIINotInV = false
	if err == nil || !strings.Contains(err.Error(), "utf8_valid") {
		t.Errorf("with a table of ASCII left to the atom the segment should be refused: %v", err)
	}
}
