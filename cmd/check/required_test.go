package main

import "testing"

// A STEP THE RUN REQUIRES IS NEVER A VERDICT REUSED (requiredStep): -timing and -accept each need the emission sweep of this
// run, on either triple. Planted: PlantAcceptReusesEmission, and an accept reuses it again.
func TestAnAcceptRunsTheEmissionStep(t *testing.T) {
	for _, c := range []struct {
		name           string
		timing, accept bool
		want           bool
	}{
		{"emission", false, true, true},
		{"emission-windows32", false, true, true},
		{"emission", true, false, true},
		{"emission", false, false, false},
		{"compiler", true, true, false},
	} {
		if got := requiredStep(c.name, c.timing, c.accept); got != c.want {
			t.Errorf("requiredStep(%s, timing %v, accept %v) = %v, want %v", c.name, c.timing, c.accept, got, c.want)
		}
	}
	PlantAcceptReusesEmission = true
	got := requiredStep("emission", false, true)
	PlantAcceptReusesEmission = false
	if got {
		t.Error("PlantAcceptReusesEmission: an accept still requires the emission step, so this test cannot see the rule")
	}
}
