package main

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A READ AND THE INSERT AFTER IT ARE ONE PROBE (ir/maps.go): G4's loop on windows, `m[w] := (case m[w] { … }) + 1`, hashes
// each word once where it hashed it twice, FNV-1a's offset basis one probe's mark in the module. THE PLANTED FAULT pairs
// nothing, and the module has a hash more.
func TestAReadAndItsInsertHashOnce(t *testing.T) {
	src, err := os.ReadFile("../../examples/native/wordcount-win.oro")
	if err != nil {
		t.Fatal(err)
	}
	ll, err := genWin(t, string(src))
	if err != nil {
		t.Fatal(err)
	}
	ir.PlantUpsertNone = true
	two, err := genWin(t, string(src))
	ir.PlantUpsertNone = false
	if err != nil {
		t.Fatal(err)
	}
	one, both := strings.Count(ll, "2166136261"), strings.Count(two, "2166136261")
	if one != both-1 {
		t.Errorf("the offset basis %d times fused, %d times unfused; want one fewer", one, both)
	}
}
