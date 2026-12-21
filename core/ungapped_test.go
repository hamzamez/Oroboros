package core

import (
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A COMMENT LEAVES THE IMAGE (ungapped.go): an edit of a comment, at a line's end or on a line of its own, leaves a
// source's image, and so does trailing space; a token's edit moves it, and so does a line inserted above a token, whose
// message names its line. Planted: a token placed by its offset in the file, which a comment's edit moves.
func TestACommentLeavesTheImage(t *testing.T) {
	src := "// a program\nexport fn main() { // the entry\n    print(1)\n}\n"
	img := func(s string) string {
		u, err := Ungapped(s)
		if err != nil {
			t.Fatalf("%q: %v", s, err)
		}
		return u
	}
	same := map[string]string{
		"the first line's comment":    "// a program, edited at length\nexport fn main() { // the entry\n    print(1)\n}\n",
		"a line's last comment":       "// a program\nexport fn main() { // an entry point\n    print(1)\n}\n",
		"a comment taken off its end": "// a program\nexport fn main() {\n    print(1)\n}\n",
		"a line's trailing space":     "// a program\nexport fn main() { // the entry\n    print(1)   \n}\n",
	}
	moved := map[string]string{
		"a token":                "// a program\nexport fn main() { // the entry\n    print(2)\n}\n",
		"a line above":           "// a program\n// and another line\nexport fn main() { // the entry\n    print(1)\n}\n",
		"a token's column":       "// a program\nexport fn main() { // the entry\n      print(1)\n}\n",
		"a comment made a token": "// a program\nexport fn main() { 0 // the entry\n    print(1)\n}\n",
	}
	for what, s := range same {
		if img(s) != img(src) {
			t.Errorf("%s moved the image", what)
		}
	}
	for what, s := range moved {
		if img(s) == img(src) {
			t.Errorf("%s left the image", what)
		}
	}
	if _, err := Ungapped("export fn main() { \"open\n"); err == nil {
		t.Error("a source the lexer refuses should have no image")
	}
	if !planted.Due(t) {
		return
	}
	PlantUngappedByOffset = true
	defer func() { PlantUngappedByOffset = false }()
	if img(same["the first line's comment"]) == img(src) {
		t.Error("with a token placed by its offset, a comment's edit should move the image, so the witness can fail")
	}
}
