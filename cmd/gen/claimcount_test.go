package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
	"github.com/hamzamez/Oroboros/ir"
)

// A CLAIM LOST IS HEARD (ir/prove.go, claimsOwed; ADR 0239 item 4): a function is made with a number of claims, and the decision finds as many or stops. A false claim, lost on the way, was an accepted program.
func TestALostClaimIsHeard(t *testing.T) {
	const src = "export fn f(n ∈ 0..9) (Int) { assert n < 5; n }"
	if _, err := genGo(t, src); err == nil || !strings.Contains(err.Error(), "does not follow") {
		t.Fatalf("a claim that does not hold: %v", err)
	}
	ir.PlantClaimLost = true
	_, heard := genGo(t, src)
	ir.PlantClaimsUncounted = true
	_, unheard := genGo(t, src)
	ir.PlantClaimLost, ir.PlantClaimsUncounted = false, false
	if heard == nil || !strings.Contains(heard.Error(), "one was lost") {
		t.Errorf("a claim lost is to be heard, got %v", heard)
	}
	if unheard != nil {
		t.Errorf("uncounted, the false program is to be accepted, got %v", unheard)
	}
}

// A SET WITH NO LINE IS HEARD (eval/logic.go, unsaid): what makes a claim of a value and a set says the set's claim, or the program is refused. It said nothing of what it had no line for. The line of a variant's payload taken out, its call was accepted.
func TestASetWithNoLineIsHeard(t *testing.T) {
	const src = "fn g(n ∈ 0..99) (Option(0..5)) { if n > 3 { 'some(n) } else { 'none } }\nexport fn f(n ∈ 0..99) (Int) { case g(n) { 'some(v) -> v; 'none -> 0 } }"
	if _, err := genGo(t, src); err == nil {
		t.Fatal("a payload outside its set is accepted")
	}
	eval.PlantVariantHasNoLine = true
	_, heard := genGo(t, src)
	eval.PlantUnsaidIsTrue = true
	_, unheard := genGo(t, src)
	eval.PlantVariantHasNoLine, eval.PlantUnsaidIsTrue = false, false
	if heard == nil || !strings.Contains(heard.Error(), "what Option(0..5) says") {
		t.Errorf("with no line for a variant the program is to be refused for it, got %v", heard)
	}
	if unheard != nil {
		t.Errorf("with no line, and nothing said, the false program is to be accepted, got %v", unheard)
	}
}
