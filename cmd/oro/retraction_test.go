package main

import (
	"strings"
	"testing"

	"oroboros/core"
)

// A RETRACTION IS ONE VALUE (ADR 0164, optfield's sweep). r(h) for a handle
// field read back is ⟨if NULL?(h) then none's tag else some's tag, h⟩, a
// variant with a computed tag (ADR 0042), so nothing above it is duplicated.
// Written as `if NULL?(h) then none else some(h)`, a conditional of two sums,
// case-of-case pushed each elimination of the record into both branches, and
// MENUITEMINFOA's four handle fields took §19.5's menu program, every
// definition inlined, from 102 thousand reduction steps to 1.31 million. The
// program must reduce within 300 thousand; the fault must not.
func TestARetractionIsOneValue(t *testing.T) {
	const src = "../../docs/book/code/c/menutext.oro"
	reduce := func() error {
		return run("../../targets", src, "windows", 300_000, false, "../../lib", false)
	}
	if err := reduce(); err != nil {
		t.Fatalf("§19.5's menu program within 300,000 steps: %v", err)
	}
	core.PlantOptionRetractionBranches = true
	defer func() { core.PlantOptionRetractionBranches = false }()
	err := reduce()
	core.PlantOptionRetractionBranches = false
	if err == nil || !strings.Contains(err.Error(), "step limit") {
		t.Errorf("with the retraction a conditional of two sums the program still reduces within 300,000 steps (%v): "+
			"the case cannot fail", err)
	}
}
