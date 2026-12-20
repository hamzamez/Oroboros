package main

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir/golang"
)

// A VALUE READ ONCE IS WRITTEN AT ITS READ (the plan's item 4, gauntlet/results/readonce-2026-12-03.md): Go's inliner counts
// every binding, so the Go printer writes what it can as one expression, each by a law:
//   - a value read once, in its own region, crossing no store (plan.Inlinable): β for let;
//   - a closed value computed exactly by its meaning, one literal (2⁶⁴ − 1 for its Horner spine);
//   - an operation with its identity element, its other operand;
//   - a copy, the variable it copies;
//   - a chain of the rows' conversions, its last applied to its first source.
//
// double-word's overflows, a + b > 2^63 − 1 in the double word, is inlinable again (cost 61 of Go's 80, where it was 144). Each
// rule's switch makes the printed text longer, so each witness can fail.
func TestAValueReadOnceIsWrittenAtItsRead(t *testing.T) {
	src, err := os.ReadFile("../../gauntlet/differential/cases/double-word.oro")
	if err != nil {
		t.Fatal(err)
	}
	gen := func() string {
		code, err := surfaceGen(t, "go", map[string]string{"p.oro": string(src)})
		if err != nil {
			t.Fatal(err)
		}
		return code
	}
	code := gen()
	if strings.Contains(code, "uint64(18446)") || strings.Contains(code, "& uint64(18446744073709551615)") {
		t.Errorf("2⁶⁴ − 1 should be one literal, and a digit's mask by it the digit itself:\n%s", code)
	}
	for name, plant := range map[string]*bool{
		"PlantNoReadOnce":         &golang.PlantNoReadOnce,
		"PlantNoFold":             &golang.PlantNoFold,
		"PlantNoIdentity":         &golang.PlantNoIdentity,
		"PlantCopyBound":          &golang.PlantCopyBound,
		"PlantConversionsChained": &golang.PlantConversionsChained,
	} {
		*plant = true
		other := gen()
		*plant = false
		if len(other) <= len(code) {
			t.Errorf("%s: the text is no longer (%d against %d), so the rule does nothing here", name, len(other), len(code))
		}
	}
}
