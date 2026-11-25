package emit_test

import (
	"strings"
	"testing"

	"oroboros/emit"
)

// A TABLE'S SET IS A FORMULA (callbacks-buffer-research §2): t ∈ Array(lo..hi)
// is ∀ k ∈ 0..len(t) − 1 : lo <= t(k) <= hi, assumed by the refinement layer
// where a `where` is, and a let-bound literal's set is its entries' hull. A
// store indexed by an element, the histogram's h[t[i]] := h[t[i]] + 1, was
// refused on every target while the IR's intervals proved s + t[i]. Each route
// is asked of a program that holds and of one whose element is 16, past h's 16
// elements. THE PLANTED FAULTS: the set unassumed, which refuses the histogram
// again, and the set narrowed by one, which accepts the store past h's end.
func TestATablesSetIsAFormula(t *testing.T) {
	const hist = "fn histogram(t ∈ Array(%s)) {\n" +
		"    var h := array { 0 : _ ∈ 0..15 }\n" +
		"    loop i = 0 {\n" +
		"        i >= len(t) -> h\n" +
		"        else -> { h[t[i]] := h[t[i]] + 1; again(i + 1) }\n" +
		"    }\n}\n\n"
	param := func(s string) string {
		return strings.Replace(hist, "%s", s, 1) + "export fn run(t ∈ Array(" + s + ")) (Int) {\n    h = histogram(t)\n    h[3] + h[5]\n}\n"
	}
	lit := func(es string) string {
		return strings.Replace(hist, "%s", "0..16", 1) + "export fn run() (Int) {\n    h = histogram(array { " + es + " })\n    h[1] + h[5]\n}\n"
	}
	goods := []string{param("0..15"), lit("3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5")}
	bads := []string{param("0..16"), lit("3, 16, 4")}
	const store = "is a store, defined only on its table's domain"
	for _, src := range goods {
		if _, err := compileGo(t, src); err != nil {
			t.Errorf("the histogram, its elements in 0..15: %v", err)
		}
	}
	for _, src := range bads {
		if _, err := compileGo(t, src); err == nil || !strings.Contains(err.Error(), store) {
			t.Errorf("an element 16 into 16 elements: %v, want the store's refusal", err)
		}
	}
	emit.PlantTableSetUnassumed = true
	for _, src := range goods {
		if _, err := compileGo(t, src); err == nil || !strings.Contains(err.Error(), store) {
			t.Errorf("with the set unassumed the histogram should be refused again: %v", err)
		}
	}
	emit.PlantTableSetUnassumed = false
	emit.PlantTableSetNarrowed = true
	for _, src := range bads {
		if _, err := compileGo(t, src); err != nil {
			t.Errorf("with the set narrowed the store past the end should be accepted, the fault seen: %v", err)
		}
	}
	emit.PlantTableSetNarrowed = false
}
