package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir/judge"
)

// A FLOW NO RUN TAKES IS NO DENIAL (ir/judge, tally): a range apart from what the text says is wrong only where the relations known there leave the flow a
// value. Random seed 880532552722's program has `if i <= 0 { 4 } else { 1 }` said 1..1 in an arm whose test, i > 1, the ranges did not carry and the relations
// did, and the text was judged to deny itself where the decision was right. With the fault, the range apart is judged before the relations are asked.
func TestAFlowNoRunTakesIsNoDenial(t *testing.T) {
	src, _ := randomProgram(880532552722)
	judged := func() string {
		dir := t.TempDir()
		f := filepath.Join(dir, "p")
		if err := os.WriteFile(f+".oro", []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		irOut = f + ".ir"
		err := run("../../targets", f+".oro", "browser", f+".mjs", "a", "../../lib", false, "")
		irOut = ""
		if err != nil {
			t.Fatalf("refused: %v", err)
		}
		return deniedIn(t, f+".ir")
	}
	if w := judged(); w != "" {
		t.Errorf("seed 880532552722: %s", w)
	}
	judge.PlantApartBeforeRelated = true
	w := judged()
	judge.PlantApartBeforeRelated = false
	if !strings.Contains(w, "a choice's result, says 1..1 and has 4..4") {
		t.Errorf("with the range judged first, want the choice denied, got %q", w)
	}
}
