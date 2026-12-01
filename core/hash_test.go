package core

import (
	"strings"
	"testing"
)

// A QUOTED NAME HAS NO `#` (finding 215): the compiler's own names have one, so a program that could write it could
// bind what D binds (`#k`, the tuple's continuation) and call what the loader keeps (`#null:HWND`, a window that
// is none). Planted: read as before, and the binder is taken.
func TestAQuotedNameHasNoHash(t *testing.T) {
	srcs := []string{
		"fn f(`#k` ∈ 0..9) (Int) { `#k` }",
		"fn f() (Int) { `#null:windows/windef:HWND`() }",
		"fn f(x) (Int) { x.`g#seg`(1) }",
		"fn f(x) (Int) { `f#own` = x; 1 }",
	}
	for _, s := range srcs {
		if _, err := Read(s); err == nil || !strings.Contains(err.Error(), "has a `#` in it") {
			t.Errorf("%s: want refused for its `#`, got %v", s, err)
		}
	}
	if _, err := Read("fn f(`else` ∈ 0..9) (Int) { `else` }"); err != nil {
		t.Errorf("a quoted word with no `#`: %v", err)
	}
	PlantHashQuotable = true
	defer func() { PlantHashQuotable = false }()
	if _, err := Read(srcs[0]); err != nil {
		t.Errorf("planted, a `#` read: %v; want it read", err)
	}
}
