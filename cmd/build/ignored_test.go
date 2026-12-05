package main

import (
	"strings"
	"testing"

	"oroboros/core"
)

// A DISCARD IS A USE, whatever reduces it first (the book's finding 181). The scope's continuation is reduced
// with r abstract, where `ignore(r)` is already the unit, so the λ that meets r's value uses it nowhere; usage
// is read off the program's text before reduction, which no reduction changes.
func TestADiscardIsAUse(t *testing.T) {
	src := func(use string) string {
		return `use os
use io
export fn main() {
    var b := array { 0, 0, 0, 0 }
    (n, r) = os.ReadAt("no-such-file", 0, b)
    ` + use + `
    io.print_int(n)
}
`
	}
	for _, target := range []string{"go", "windows"} {
		if got, err := runOn(t, src("ignore(r)"), target); err != nil || got != "0" {
			t.Errorf("%s: %q, %v; want 0", target, got, err)
		}
	}
	const reason = "not used on every path"
	for _, use := range []string{"", "if n > 3 { ignore(r) } else { () }"} {
		if _, err := buildAndRunNoExec(t, src(use), "go"); err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("%q: want it refused as %s, got %v", use, reason, err)
		}
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantIgnoredUnmarked = true
	defer func() { core.PlantIgnoredUnmarked = false }()
	if _, err := buildAndRunNoExec(t, src("ignore(r)"), "go"); err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("with the discard unmarked, want it refused as %s, got %v: the case cannot fail", reason, err)
	}
}
