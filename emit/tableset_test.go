package emit_test

import (
	"strings"
	"testing"

	"oroboros/emit"
	"oroboros/ir"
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
	// and a host's table result, its declared set (ADR 0022), as an integer
	// result's is assumed
	host := "use go\n\nexport fn run(s ∈ go.bytestring) (Int) {\n    u = go.bytes_of_string(s)\n" +
		"    var h := array { 0 : _ ∈ 0..255 }\n    loop i = 0 {\n        i >= len(u) -> h[3]\n" +
		"        else -> { h[u[i]] := 1; again(i + 1) }\n    }\n}\n"
	goods := []string{param("0..15"), lit("3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5"), host}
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

// A TABLE'S SET IS OWED AT A CALL (the book's finding 135): f with t ∈
// Array(0..9) applied to a owes ∀ k ∈ 0..len(a) − 1 : 0 <= a(k) <= 9, decided
// by the IR's element intervals, then the logic. A literal, an `alloc` of one,
// a rule and an `alloc` of a rule, each with an element past 9, were accepted:
// the type checker reads their elements as an unranged int. A table built by
// stores of masked values, which only the IR's facts bound, and a literal of
// digits are accepted. THE PLANTED FAULTS: the claim unowed, which accepts the
// four again, and the IR's route off, which refuses the built table, the
// logic alone knowing nothing of its stores.
func TestATablesSetIsOwedAtACall(t *testing.T) {
	const g = "fn g(t ∈ Array(0..9)) (Int) { len(t) }\n\n"
	bads := []string{
		g + "export fn run() (Int) { g(array { 3, 10 }) }\n",
		g + "export fn run() (Int) { g(alloc(array { 3, 10 })) }\n",
		g + "export fn run() (Int) { g(array { k + 10 : k ∈ 0..3 }) }\n",
		g + "export fn run(n ∈ 1..5) (Int) { g(alloc(array { k + 10 : k ∈ 0..n - 1 })) }\n",
	}
	built := g + "export fn run(n ∈ 1..100, s ∈ 0..1000) (Int) {\n" +
		"    t = {\n        var b := array { 0 : _ ∈ 0..n - 1 }\n" +
		"        loop i = 0 {\n            i < n -> { b[i] := (s + i) % 10; again(i + 1) }\n            else -> b\n        }\n    }\n" +
		"    g(t)\n}\n"
	goods := []string{g + "export fn run() (Int) { g(array { 3, 9, 0 }) }\n", built}
	const says = "g takes a table in Array(0..9)"
	for _, src := range bads {
		if _, err := compileGo(t, src); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("an element past 9 at the call: %v, want a refusal saying %q\n%s", err, says, src)
		}
	}
	for _, src := range goods {
		if _, err := compileGo(t, src); err != nil {
			t.Errorf("every element in 0..9: %v\n%s", err, src)
		}
	}
	emit.PlantElementClaimUnowed = true
	for _, src := range bads {
		if _, err := compileGo(t, src); err != nil {
			t.Errorf("with the element claim unowed the false program should compile, the fault seen: %v", err)
		}
	}
	emit.PlantElementClaimUnowed = false
	ir.PlantElementsByIROff = true
	if _, err := compileGo(t, built); err == nil || !strings.Contains(err.Error(), says) {
		t.Errorf("with the IR's route off the built table should be refused by the logic alone: %v", err)
	}
	ir.PlantElementsByIROff = false
	// A STORE OF A PAIR lowers only after FlattenProducts, so the claim is
	// decided on the flattened residual and handed back to its mark (freq's
	// command line on windows); with that off, the logic alone refuses it
	flat := strings.Replace(built, "    g(t)\n}\n", "    p = {\n        var q := array { (0, 0) : _ ∈ 0..n - 1 }\n"+
		"        loop i = 0 {\n            i < n -> { q[i] := (i, s); again(i + 1) }\n            else -> q\n        }\n    }\n"+
		"    (a, c) = p[0]\n    g(t) + a + c\n}\n", 1)
	if _, err := compileGo(t, flat); err != nil {
		t.Errorf("a built table beside a table of pairs: %v", err)
	}
	ir.PlantElementsUnflattened = true
	if _, err := compileGo(t, flat); err == nil || !strings.Contains(err.Error(), says) {
		t.Errorf("with the flattened route off the claim should be refused: %v", err)
	}
	ir.PlantElementsUnflattened = false
}
