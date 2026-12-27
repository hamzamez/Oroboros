package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A TRIMMED LENGTH NEEDS ITS LOOP'S OWN THRESHOLDS (loopthresh-2026-11-16).
// The length of a table without its trailing zeros is last + 1, `last` the
// index of the last nonzero element: `if a[i] != 0 { i } else { last }`. The
// arm that passes `last` through makes the loop's transfer the identity on it,
// so cur ⊓ F(cur) = cur and the descending iterations cannot recover an end
// the ascending ones lost; and its step is no constant, so no trip bound
// (Theorem 2) applies. Its upper end is the widening's: it stops at a
// threshold, here len(a)'s end's neighbour, or at the word's top, where
// last + 1 leaves the signed word. So the proof is the threshold's alone.
//
// THE PLANTED FAULTS: PlantLoopThresholdFault, every loop widened up to the
// function's thresholds (its integer constants: 0, ±1 and the word), loses it
// for both forms; PlantTableEndsUnread, E_L read as scalars only, as
// shipped, loses it where len(a) is computed in the loop's body, and keeps
// it where the length is bound before the loop, a scalar read from outside.
func TestATrimmedLengthNeedsItsLoopsThresholds(t *testing.T) {
	const inside = "export fn trimmed(a ∈ Array(-2^63..2^63-1)) (Int) {\n" +
		"    loop i = 0, last = -1 {\n" +
		"        i >= len(a) -> last + 1\n" +
		"        else -> again(i + 1, if a[i] != 0 { i } else { last })\n" +
		"    }\n}\n"
	const outside = "export fn trimmed(a ∈ Array(-2^63..2^63-1)) (Int) {\n" +
		"    n = len(a)\n" +
		"    loop i = 0, last = -1 {\n" +
		"        i >= n -> last + 1\n" +
		"        else -> again(i + 1, if a[i] != 0 { i } else { last })\n" +
		"    }\n}\n"
	for _, src := range []string{inside, outside} {
		for _, tg := range []string{"go", "browser", "java", "windows"} {
			if _, err := surfaceGen(t, tg, map[string]string{"p.oro": src}); err != nil {
				t.Fatalf("on %s: %v\n%s", tg, err, src)
			}
		}
	}
	// THE PREMISE, computed: with the plant, `last`'s fact is the word's top, so the
	// result is [0, 2⁶³], one past the signed word, and since ADR 0150 no refusal: it is
	// held past the word, and the export answers another type.
	word := func(flag *bool, src string) bool {
		t.Helper()
		if flag != nil {
			*flag = true
			defer func() { *flag = false }()
		}
		out, err := onGo(t, src)
		return err == nil && strings.Contains(out, ") int {")
	}
	for name, src := range map[string]string{"inside": inside, "outside": outside} {
		if !word(nil, src) {
			t.Errorf("%s: the trimmed length is a word", name)
		}
		if word(&ir.PlantLoopThresholdFault, src) {
			t.Errorf("%s, with the function's thresholds: the length should not be proven a word", name)
		}
	}
	if word(&ir.PlantTableEndsUnread, inside) {
		t.Error("len(a) in the body, with no length read: the length should not be proven a word")
	}
	if !word(&ir.PlantTableEndsUnread, outside) {
		t.Error("the length bound before the loop is a scalar, which the plant keeps")
	}
}

// A LOOP'S THRESHOLDS ARE ITS OWN CONSTANTS (loopthresh-2026-11-16): the
// rounds the function's constants cost. `top`, the last position k < n below
// 1000, descending as 1000 − k, passes itself through on one arm, as render's
// `top` did. Its loop's thresholds are 0, ±1, 999..1001 and the word's ends,
// and it converges well inside the threshold rounds. The 23 coefficients of `s` are no constant
// of the loop; with them as its thresholds k climbs one threshold a round
// through about 69 of them, the 16 rounds of thresholdRounds end before 1000,
// and the plain widening sends top's low end to −∞, which the passed-through
// arm keeps there. t · 4503599627370 then leaves the word.
func TestALoopsThresholdsAreItsOwnConstants(t *testing.T) {
	const src = "export fn run(n ∈ 0..1000) (Int) {\n" +
		"    s = n * 3 + n * 7 + n * 11 + n * 13 + n * 17 + n * 19 + n * 23 + n * 29 + n * 31 + n * 37 + n * 41 + n * 43 + n * 47 + n * 53 + n * 59 + n * 61 + n * 67 + n * 71 + n * 73 + n * 79 + n * 83 + n * 89 + n * 97\n" +
		"    t = loop k = 0, top = 1000 {\n" +
		"        k >= 1000 -> top\n" +
		"        else -> again(k + 1, if k < n { 1000 - k } else { top })\n" +
		"    }\n" +
		"    s + t * 4503599627370\n}\n"
	for _, tg := range []string{"go", "browser", "java", "windows"} {
		if _, err := surfaceGen(t, tg, map[string]string{"p.oro": src}); err != nil {
			t.Fatalf("on %s: %v", tg, err)
		}
	}
	if out, err := onGo(t, src); err != nil || !strings.Contains(out, ") int {") {
		t.Errorf("a word: %v", err)
	}
	// and with no last stop at the guards, nor rounds of top's own (walls-2026-12-25), nor a claim carried back over the loop (joinGoals), each of which would bound it too
	ir.PlantLoopThresholdFault, ir.PlantGuardsNotLast, ir.PlantRoundsOfTheLoop, ir.PlantResultGoalKept = true, true, true, true
	defer func() {
		ir.PlantLoopThresholdFault, ir.PlantGuardsNotLast, ir.PlantRoundsOfTheLoop, ir.PlantResultGoalKept = false, false, false, false
	}()
	if out, err := onGo(t, src); err == nil && strings.Contains(out, ") int {") {
		t.Error("with the function's thresholds t's product should not be proven a word")
	}
}
