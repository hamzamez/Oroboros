package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A LOOP'S OBJECTS ARE THE FIXED POINT'S OWNERS (ir/bigreuse.go, ir/bigpool.go; ownership-research §4 step 4): who owns a host integer is the one fixed point
// of the modes (release.go), its resources Go's *big.Int, restricted by the pool to what goes round with the loop. The passes' own rules saw an object only
// where it was made by an operation they could rewrite, and not the factorial's, handed to the rendering's loop: its quotient was a new object each round.
func TestALoopsObjectsAreTheFixedPointsOwners(t *testing.T) {
	src, err := os.ReadFile("../../gauntlet/differential/cases/render.oro")
	if err != nil {
		t.Fatal(err)
	}
	gen := func() string {
		dir := t.TempDir()
		f := filepath.Join(dir, "p")
		if err := os.WriteFile(f+".oro", src, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", f+".oro", "go", f+".go", "", "../../lib", false, ""); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(f + ".go")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if n := strings.Count(gen(), "new(big.Int).Quo("); n != 0 {
		t.Errorf("the rendering's quotient made a new object %d time(s); it computes into one the loop carries", n)
	}
	ir.PlantOwnersOwn = true
	n := strings.Count(gen(), "new(big.Int).Quo(")
	ir.PlantOwnersOwn = false
	if n == 0 {
		t.Error("with the passes' own rules, want the quotient a new object each round")
	}
}
