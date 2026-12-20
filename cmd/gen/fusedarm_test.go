package main

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
)

// A FUSED ARM READS ITS OWN PATH (p3bound-2026-12-11). Two choices on one test are one (choicecase-2026-12-08): the second is
// evaluated in the first's arms, each with its own store. The first's join marked gone what either arm wrote over, so the
// second's 'some arm, where t was never stored, was refused as reading t after the 'none arm's store: a correct program,
// found by TestRandomProgramsAnswer's seed 1006081244625. Each path answers here at n = 3; with PlantFusedArmStale it is
// refused again.
func TestAFusedArmReadsItsOwnPath(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	prog := func(threshold string) string {
		return "export fn f(n ∈ 0..9) (Int) {\n    var t := array { k : k ∈ 0..9 }\n" +
			"    h = if n > " + threshold + " { 'some(n) } else { 'none }\n" +
			"    case h { 'some(v) -> (); 'none -> { t[1] := 5 } }\n" +
			"    case h { 'some(v) -> t[2] + v * 10; 'none -> t[1] }\n}\n"
	}
	for threshold, want := range map[string]string{"2": "32", "4": "5"} {
		if got, err := onNode(t, prog(threshold)); err != nil || got != want {
			t.Errorf("n > %s at n = 3: %q, %v; want %s", threshold, got, err, want)
		}
	}
	eval.PlantFusedArmStale = true
	_, err := onNode(t, prog("2"))
	eval.PlantFusedArmStale = false
	if err == nil || !strings.Contains(err.Error(), "before a store on one path") {
		t.Errorf("with the fused arm's versions kept gone: want P3's refusal, got %v", err)
	}
}
