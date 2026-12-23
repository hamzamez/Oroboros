package emit_test

import (
	"testing"
)

// A RANGE MARK THE INTERVALS LEFT IS DECIDED BY THE FACTS (llvm-2026-11-02).
// A table of tuples keeps the interval route from lowering the program, so it
// hands the refinement layer every call's range obligation as it was. The
// fault that shipped: an in-word mark reaching the refinement layer was read
// as one above the word and refused, its bounds among the known facts.
func TestARangeMarkTheIntervalsLeftIsDecidedByTheFacts(t *testing.T) {
	head := "fn w(n ∈ 0..100) (Int) { n }\n" +
		"fn mk(x) {\n" +
		"    var t := array { (0, 0) : _ ∈ 0..3 }\n" +
		"    loop i = 0 { i >= 4 -> t; else -> { t[i] := (i + x, i); again(i + 1) } }\n" +
		"}\n"
	body := func(hi string) string {
		return head + "export fn g(x ∈ 0..9, k ∈ -1000..1000) (Int) {\n" +
			"    t = mk(x)\n" +
			"    s = t[1][0] - t[1][1]\n" +
			"    if k >= 0 && k <= " + hi + " { w(k) + s } else { s }\n" +
			"}"
	}
	accepts(t, "a guard that proves the range", body("100"))
	refuses(t, "a guard that does not", body("200"), "w's parameter n")

	// THE PLANTED FAULT, the old layer's (emit.PlantRangeMarkFault, an in-word mark reaching the refinement layer read as one
	// above the word), has no site on the compiler that ships: a parameter's set is one claim, decided by the same procedure
	// whatever its width, here by the guard's π facts three ways at once (the interval, the relation, the branch's truth).
	// It joins the census of unreached faults (emitstaged-2026-12-06).
}
