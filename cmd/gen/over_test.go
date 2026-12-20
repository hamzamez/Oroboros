package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A COUNT IS AT MOST B − 1 WHEN READ (callbacks-buffer-research step 5,
// Theorem 1 over the activations): forEach is declared `over a`, so it calls
// its λ at most B = len(t) times, and activation k reads a count after k − 1
// increments. JavaScript's word is 2⁵³ − 1 and a table's length at most that,
// so a count read is at most 2⁵³ − 2 and its + 1 stays in the word: `run`
// compiles with no guard, every export decided. THE PLANTED FAULT bounds the
// read by B: the count read reaches 2⁵³ − 1 and h[x] + 1 is refused, a bound
// one too loose seen as the refusal it causes.
func TestACountIsAtMostBMinusOneWhenRead(t *testing.T) {
	const src = "use io\nuse js/Array\n\n" +
		"fn histogram(t ∈ Array(Int)) where ∀ k ∈ 0..len(t) - 1 : 0 <= t[k] && t[k] <= 15 {\n" +
		"    var h := array { 0 : _ ∈ 0..15 }\n    Array.forEach(t, fn(x) { h[x] := h[x] + 1 })\n    h\n}\n\n" +
		"export fn run(t ∈ Array(Int)) (Int) where ∀ k ∈ 0..len(t) - 1 : 0 <= t[k] && t[k] <= 15 {\n" +
		"    h = histogram(t)\n    h[3]\n}\n"
	if out, err := surfaceGen(t, "js", map[string]string{"p.oro": src}); err != nil || !strings.Contains(out, ".forEach(") {
		t.Errorf("the histogram of a table of any length should compile through forEach: %v", err)
	}
	ir.PlantRegionTripsLoose = true
	_, err := surfaceGen(t, "js", map[string]string{"p.oro": src})
	ir.PlantRegionTripsLoose = false
	// the old compiler shows the operand #lp1[x], the evaluator the read it does not name; the interval is the fact
	if !says(err, "+ [1, 9007199254740992] in #lp1[x] + 1|+ [1, 9007199254740992] in") {
		t.Errorf("with the read bounded by B the count's + 1 should leave the word: %v", err)
	}
}
