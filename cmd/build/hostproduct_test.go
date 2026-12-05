package main

import (
	"strings"
	"testing"

	"oroboros/ir"
)

// A HOST'S PRODUCT IS SEVERAL VALUES (ADR 0090, golib-2026-11-28): a call into
// A × B, utf16.EncodeRune's pair, in a position that holds one value is refused
// as the program's own tuple is, and taken apart by a tuple pattern. THE
// PLANTED FAULT lowers the call as its first result: the program then builds
// and prints one unit of the pair, the wrong answer found writing the Go
// library's codecs.
func TestAHostsProductIsSeveralValues(t *testing.T) {
	const apart = "use go\nuse go/fmt\nuse go/unicode/utf16\n" +
		"export fn main() {\n    (a, b) = utf16.EncodeRune(128578)\n    fmt.Println(a, b)\n}\n"
	if out, err := runOn(t, apart, "go"); err != nil || strings.TrimSpace(out) != "55357 56898" {
		t.Fatalf("the pair taken apart: %q, %v", out, err)
	}
	const one = "use go\nuse go/fmt\nuse go/unicode/utf16\n" +
		"export fn main() {\n    fmt.Println(1, utf16.EncodeRune(128578))\n}\n"
	if _, err := runOn(t, one, "go"); err == nil || !strings.Contains(err.Error(), "is 2 values where one is wanted") {
		t.Errorf("the pair where one value is wanted: want it refused as 2 values, got %v", err)
	}
	defer oldPath()() // the old lowering's fault, which the evaluator's refusal comes before: it goes at step 5(e1)
	ir.PlantHostProductFirst = true
	defer func() { ir.PlantHostProductFirst = false }()
	if out, err := runOn(t, one, "go"); err != nil || strings.TrimSpace(out) != "1 55357" {
		t.Errorf("under the fault the pair should print its first unit alone: %q, %v", out, err)
	}
}
