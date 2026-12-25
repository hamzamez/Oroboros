package main

import (
	"slices"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A run that continues a failed one asks the case that failed: its searches draw from what they drew from there, and not from the key of the code as it was mended. A run that continues nothing draws from its own code.
func TestAContinuedRunDrawsWhatTheFailedOneDrew(t *testing.T) {
	first := &checker{}
	if got := first.drawOf("p", "K1"); got != "K1" {
		t.Errorf("a first run draws from %q, want its code's key", got)
	}
	failed := runRecord{Draws: first.drawn()}

	continued := &checker{resuming: true, prior: failed}
	if got := continued.drawOf("p", "K2"); got != "K1" {
		t.Errorf("a continued run draws from %q, want what the failed one drew from", got)
	}
	if got := continued.drawOf("q", "K3"); got != "K3" { // which the failed run did not reach
		t.Errorf("what the failed run did not draw is drawn from %q, want its code's key", got)
	}
	if d := (&checker{resuming: true, prior: failed}).drawn(); d["p"] != "K1" {
		t.Errorf("a second continuation does not know what was drawn: %v", d)
	}
	anew := &checker{prior: failed}
	if got := anew.drawOf("p", "K2"); got != "K2" || len(anew.drawn()) != 1 {
		t.Errorf("a run from scratch draws from %q, want its own code's key", got)
	}
	if env := first.surveyEnv("tooling"); !slices.ContainsFunc(env, func(s string) bool { return len(s) > 9 && s[:9] == "ORO_DRAW=" }) {
		t.Error("a survey's searches are given nothing to draw from, and draw from the clock")
	}

	if !planted.Due(t) {
		return
	}
	PlantDrawAgain = true
	defer func() { PlantDrawAgain = false }()
	if got := (&checker{resuming: true, prior: failed}).drawOf("p", "K2"); got == "K1" {
		t.Error("PlantDrawAgain: a continued run draws what the failed one drew still, so this test cannot see it")
	}
}
