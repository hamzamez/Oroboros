package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/core"
)

// A STRING LITERAL IS A PATTERN, a point of Σ*, and coverage is decided on strings as on integers (ADR 0162 item 9): an arm repeated is
// dead, two literals cover nothing, and "" and a NUL are two strings. gauntlet/differential/cases/strpat.oro runs it.
func TestAStringLiteralIsAPattern(t *testing.T) {
	prog := func(arms string) (string, error) {
		return surfaceGen(t, "go", map[string]string{"p.oro": "export fn f(s ∈ String) (Int) { case s { " + arms + " } }\n"})
	}
	const nul = `"" -> 1; "\u{0}" -> 2; _ -> 0`
	if out, err := prog(`"get" -> 1; "put" -> 2; _ -> 0`); err != nil || !strings.Contains(out, `v0 == "put"`) {
		t.Errorf("a case on a string: %v\n%s", err, out)
	}
	if _, err := prog(nul); err != nil {
		t.Errorf("the empty string and a NUL are two: %v", err)
	}
	for _, c := range []struct{ arms, says string }{
		{`"a" -> 1; "a" -> 2; _ -> 0`, "can never be chosen"},
		{`"a" -> 1; "b" -> 2`, "a case is not proven exhaustive"},
		{`"a" -> 1; 3 -> 2; _ -> 0`, "which no value is both of"},
	} {
		if _, err := prog(c.arms); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: want it refused saying %q, got %v", c.arms, c.says, err)
		}
	}
	for _, c := range []struct {
		plant      *bool
		arms, says string
	}{
		{&core.PlantNoStringPattern, nul, "is no literal pattern"},
		{&core.PlantStringPointNoLead, nul, "can never be chosen"},
	} {
		*c.plant = true
		_, err := prog(c.arms)
		*c.plant = false
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("under its fault %s should be refused saying %q, got %v", c.arms, c.says, err)
		}
	}
}
