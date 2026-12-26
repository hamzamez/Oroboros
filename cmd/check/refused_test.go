package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// TestANewProgramsRefusalIsSeen: an example refused where it has its names fails the step unless the list says why, a line of the list has to be of one that is, and a target that has not the names is not asked.
func TestANewProgramsRefusalIsSeen(t *testing.T) {
	no := func(why string) []string { return []string{"note: a", "oro: " + why} }
	outs := []outcome{
		{Source: "examples/a.oro", Target: "go", Emitted: true},
		{Source: "examples/a.oro", Target: "windows", Lines: no("main: a table's size is not proven")},
		{Source: "examples/a.oro", Target: "browser", Lines: no("in f: `os`.Args is not bound")},
		{Source: "lib/b.oro", Target: "go", Lines: no("b: whatever")},
	}
	const why = "examples/a.oro windows its table is of any size\n"
	if err := refusals(outs, "# a comment\n"+why); err != nil {
		t.Error(err)
	}
	for _, c := range [][2]string{
		{"", "examples/a.oro windows is refused, and has every name it asks for: main: a table's size is not proven"},
		{why + "examples/a.oro go no reason\n", "examples/a.oro go is listed"},
		{why + "examples/a.oro browser no reason\n", "examples/a.oro browser is listed"},
		{"examples/a.oro windows\n", "line 1"},
	} {
		if err := refusals(outs, c[0]); err == nil || !strings.Contains(err.Error(), c[1]) {
			t.Errorf("%q: got %v, want %q", c[0], err, c[1])
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantNewRefusalUnseen = true
	defer func() { PlantNewRefusalUnseen = false }()
	if err := refusals(outs, ""); err != nil {
		t.Errorf("with nothing compared it is still seen: %v", err)
	}
}
