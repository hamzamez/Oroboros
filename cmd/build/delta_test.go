package main

import (
	"path/filepath"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/planted"
)

// AN UNFOLDING IS A FUNCTION OF ITS DEFINITION (core/delta.go): programs built as
// the driver builds them, each unfolding the table answers reduced afresh too, and
// no normal form differs, with every contract of the target and the program in
// force. And a definition first unfolded for a claim's copy of an argument, where a
// call marks no claim of its own (noClaims), still owes its claims where the
// program runs it. Planted: noClaims out of the key, and a false claim is accepted.
func TestAnUnfoldingIsAFunctionOfItsDefinition(t *testing.T) {
	build := func(path, target string) {
		t.Helper()
		exe := filepath.Join(t.TempDir(), "p.exe")
		if err := run("../../targets", path, target, exe, "../../lib", false, false, ""); err != nil {
			t.Fatalf("%s on %s: %v", path, target, err)
		}
	}
	core.DeltaStats()
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantDeltaChecked = true
	defer func() { core.PlantDeltaChecked = false }()
	for _, c := range [][2]string{{"examples/io/freq.oro", "go"}, {"examples/pe/pe.oro", "go"}, {"examples/io/wc.oro", "windows"},
		{"examples/io/cmp.oro", "go"}} {
		build("../../"+c[0], c[1])
	}
	hits, differ := core.DeltaStats()
	if hits == 0 {
		t.Fatal("no unfolding was answered by the table, so the comparison cannot see it")
	}
	if differ != 0 {
		t.Errorf("%d of %d unfoldings differ from their definition reduced afresh", differ, hits)
	}
	t.Logf("%d unfoldings answered by the table, each its definition reduced afresh", hits)

	// twice is first unfolded for a claim's copy (drop does not take b, so nothing
	// reads it before its claim does), and then for the program, where its call of
	// size owes a claim that is false
	src := `fn size(s ∈ String) (Int) { 2 }
fn twice(n ∈ Int) (Int) { size(n) }
fn drop(c, b ∈ Bool) (Int) { if c { if b { 1 } else { 2 } } else { 0 } }
export fn f(n ∈ 0..5) (Int) { drop(false, twice(n) < 1) + twice(n) }
export fn main() { f(3) }
`
	if _, err := buildOnly(t, src, "go"); err == nil || !strings.Contains(err.Error(), "String is required") {
		t.Fatalf("size takes a String and is given an integer, and the build says %v", err)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantDeltaChecked = false
	core.PlantDeltaNoClaims = true
	defer func() { core.PlantDeltaNoClaims = false }()
	if _, err := buildOnly(t, src, "go"); err != nil {
		t.Errorf("with noClaims out of the key the false claim should be lost, and the build says %v", err)
	}
}
