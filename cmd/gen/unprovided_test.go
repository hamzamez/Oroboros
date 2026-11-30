package main

import (
	"os"
	"strings"
	"testing"

	"oroboros/core"
)

// A HOST THE TARGET HAS NOT (the book's finding 163): the browser's counter on Go is refused for what Go has not, and
// not for its cell. And a named claim at a definition's parameter (162) is refused with the arrow to write.
func TestAHostTheTargetHasNot(t *testing.T) {
	text, err := os.ReadFile("../../examples/browser/counter.oro")
	if err != nil {
		t.Fatal(err)
	}
	counter := string(text)
	const reason = "this target provides no module browser/document"
	for _, target := range []string{"go", "windows"} {
		if _, err := surfaceGen(t, target, map[string]string{"p.oro": counter}); err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("%s: want it refused as %q, got %v", target, reason, err)
		}
	}
	if _, err := surfaceGen(t, "browser", map[string]string{"p.oro": counter}); err != nil {
		t.Errorf("browser: %v", err)
	}
	core.PlantUnprovidedLast = true
	_, err = surfaceGen(t, "go", map[string]string{"p.oro": counter})
	core.PlantUnprovidedLast = false
	if err == nil || strings.Contains(err.Error(), reason) {
		t.Errorf("with the translation's refusal first, want it about the cell, got %v: the case cannot fail", err)
	}
	named := strings.Replace(counter, "f ∈ fn(e ∈ browser.Event) ()", "f ∈ browser.EventListener", 1)
	if _, err := surfaceGen(t, "browser", map[string]string{"p.oro": named}); err == nil || !strings.Contains(err.Error(), "takes the arrow it is, fn(event ∈ ") {
		t.Errorf("a named claim: want it refused with its arrow, got %v", err)
	}
}
