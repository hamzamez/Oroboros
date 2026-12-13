package main

import (
	"strings"
	"testing"
)

// What makes CLAUDE.md a history is seen (claudemd.go; the endings step asks the file itself).
func TestAHistoryInClaudeMdIsSeen(t *testing.T) {
	const state = "# CLAUDE.md\n\n### The plan in force, set 2026-12-13\n\n1. a thing\n"
	if got := claudeMdFaults(state); len(got) != 0 {
		t.Errorf("a state: %v", got)
	}
	for what, with := range map[string]string{
		"a finished item": state + "~~done~~\n", "a second plan": state + "### The plan in force, set later\n", "no plan": "# CLAUDE.md\n",
		"an old assessment": state + "**The one before, assessment-x**\n", "9,000 words": state + strings.Repeat("word ", 9000),
	} {
		if len(claudeMdFaults(with)) == 0 {
			t.Errorf("%s is not seen", what)
		}
	}
	if got := namesNoFile(t.TempDir(), "[a](docs/none.md) and [b](https://example.com)"); len(got) != 1 {
		t.Errorf("want the one document that is not there, got %v", got)
	}
}
