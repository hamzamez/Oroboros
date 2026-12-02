package main

import (
	"os"
	"path/filepath"
	"testing"

	"oroboros/ir"
	"oroboros/planted"
)

// THE DOUBLE WORD IS ITS THEORY ON GO (iota-research §3.1): a value of E its two digits of U, each operation the theory's inlined
// (ir.ExpandDouble). A difference past every word, compared with 0, answers ℤ's order; with a word entering E with its digits
// swapped (the fault), it does not.
func TestTheDoubleWordIsItsTheoryOnGo(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "double-theory.oro"))
	if err != nil {
		t.Fatal(err)
	}
	const want = "-1 1 0 1099511627776 -1 1 0 1099511627774 -1 1 0 1099511627772"
	if out, err := runOn(t, string(src), "go"); err != nil || out != want {
		t.Errorf("%q, %v; want %q", out, err, want)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantDoubleDigitsSwapped = true
	defer func() { ir.PlantDoubleDigitsSwapped = false }()
	if out, err := runOn(t, string(src), "go"); err == nil && out == want {
		t.Error("PlantDoubleDigitsSwapped: the answers stand, so this program cannot see the fault")
	}
}
