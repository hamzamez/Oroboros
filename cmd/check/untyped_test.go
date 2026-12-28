package main

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A VALUE OF A TYPED HOST HAS A TYPE, asked by the `ir` step of every program it reads: one of `any` is named on Go and on the JVM, and is what it is in the browser.
func TestAValueLeftUntypedIsNamed(t *testing.T) {
	t.Parallel()
	p := &ir.Program{Funcs: []*ir.Func{{Name: "f", Types: []string{"int", "any"}}}}
	for backend, want := range map[string]string{"go": "f's %1", "java": "f's %1", "js": ""} {
		if got := leftUntyped(p, backend); got != want {
			t.Errorf("%s: %q, want %q", backend, got, want)
		}
	}
	if got := leftUntyped(&ir.Program{Funcs: []*ir.Func{{Name: "f", Types: []string{"int"}}}}, "go"); got != "" {
		t.Errorf("a program typed whole: %q", got)
	}
}
