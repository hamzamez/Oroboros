package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A HEADER THAT STATES NO RESULT FIXES NOTHING (unstated-2026-11-29): its result's
// type is inferred, no claim (ADR 0062 item 8), so a class a declaration fixes
// keeps that representation and the result has it. A program ending in a host
// statement on bytes, whose value is the table it was given, answers; two yields
// of one result are one class. Planted: the inferred type fixed as a declared one
// is, and the first is refused for two fixed representations.
func TestAnUnstatedResultFixesNothing(t *testing.T) {
	const ends = `use go
use go/bytes
use go/fmt
export fn main() {
    t = array { 97, 10, 98 }
    bytes.Lines(t, fn(v) { fmt.Println(len(v), go.string_of_bytes(v)); true })
}
`
	const want = "2 a 1 b"
	if got, err := runOn(t, ends, "go"); err != nil || strings.Join(strings.Fields(got), " ") != want {
		t.Errorf("a program ending in bytes.Lines: %q, %v; want %q", got, err, want)
	}
	const pick = `use go/bytes
fn pick(c ∈ Bool, t ∈ Array(0..255)) {
    if c { bytes.Lines(t, fn(v) { true }) } else { alloc(array { 1, 2 }) }
}
export fn main() { pick(len(array { 1, 2 }) == 2, alloc(array { 7, 8, 9 })) }
`
	if _, err := runOn(t, pick, "go"); err != nil {
		t.Errorf("a result of two yields, one a declared class: %v", err)
	}
	ir.PlantUnstatedResultFixes = true
	defer func() { ir.PlantUnstatedResultFixes = false }()
	if _, err := runOn(t, ends, "go"); err == nil || !strings.Contains(err.Error(), "one table is held in two ways") {
		t.Errorf("the inferred type fixing its class should be refused for two fixed representations: %v", err)
	}
}
