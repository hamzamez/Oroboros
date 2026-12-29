package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE OF ROWS IS ONE TABLE TO THE BODY THAT IS GIVEN IT: it is held as a table for each part, and an index is proven against the first of them, so the body says the rest are as long. Every caller's are; a run of the body
// on tables of any length, which the second judge makes, met an index past the end (examples/json/fleet.oro, wholefill-2026-12-29 §8).
func TestABodysRowsAreOneTable(t *testing.T) {
	const src = `use os
use io
set T = Array(record { a ∈ Nat, b ∈ Nat })
fn at(t ∈ T, i ∈ Nat) (Nat) { if i < len(t) { loop k = 0, s = 0 { k >= 3 -> t[i].b + s; else -> again(k + 1, s + k) } } else { 0 } }
export fn main() () {
    n = len(os.Args()) mod 3
    t = alloc(array { record { a : k, b : k + 1 } : k ∈ 0..n })
    io.print_int(at(t, n))
    io.print_int(at(t, n + 1))
}
`
	path := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	on, from := ir.HostsOn, eval.CloseFrom
	ir.HostsOn, eval.CloseFrom = true, 1
	defer func() { ir.HostsOn, eval.CloseFrom = on, from }()
	for _, target := range []string{"go", "windows"} {
		if _, err := compile(target, path, "", "gen", false); err != nil {
			t.Errorf("%s: %v", target, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRowsLengthsUnsaid = true
	defer func() { eval.PlantRowsLengthsUnsaid = false }()
	if _, err := compile("go", path, "", "gen", false); err == nil || !strings.Contains(err.Error(), "of a table of") {
		t.Errorf("with each part its own length: %v", err)
	}
}
