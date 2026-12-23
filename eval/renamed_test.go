package eval

import (
	"errors"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A RENAMED REFUSAL SAYS THE PROGRAM'S NAME THROUGHOUT: a message naming the entry's wrapper in its head and again inside it,
// as the double word's theory's does, says main both times (programnames-2026-12-21). With its head alone renamed, as before,
// the second stayed oro-main.
func TestARenamedRefusalSaysTheProgramsNameThroughout(t *testing.T) {
	planted.Beside(t)
	in := errors.New("oro-main: the double word's theory is not proven where it is inlined: oro-main: 4 of 21 integer operation(s)")
	const want = "main: the double word's theory is not proven where it is inlined: main: 4 of 21 integer operation(s)"
	if got := renamed(in, "oro-main", "main").Error(); got != want {
		t.Errorf("%q, want %q", got, want)
	}
	if got := renamed(errors.New("other: x"), "oro-main", "main").Error(); got != "other: x" {
		t.Errorf("a message of another function renamed: %q", got)
	}
	if planted.Due(t) {
		PlantRenamedHeadOnly = true
		defer func() { PlantRenamedHeadOnly = false }()
		if got := renamed(in, "oro-main", "main").Error(); got == want {
			t.Errorf("with the head alone renamed, the whole is still: the test cannot fail")
		}
	}
}
