package core

import (
	"strings"
	"testing"
)

// A MODULE'S INTERFACE IS WHAT IT MARKS `pub`, AND ITS ENTRY POINTS WHAT IT MARKS
// `export` (ADR 0078): two relations, I and E ⊆ Σ, read by resolution and by
// the build.

// `private` is the default, and writing it is refused with the rule.
func TestPrivateIsTheDefault(t *testing.T) {
	_, err := Read("private fn f(x) { x }\n")
	if err == nil || !strings.Contains(err.Error(), "private to its module unless it is marked `pub`") {
		t.Errorf("want `private` refused naming the rule, got %v", err)
	}
}
