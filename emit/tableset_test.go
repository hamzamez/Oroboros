package emit_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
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
	// the histogram's loop in the export itself, so no call's claim is a
	// second route to its store's index: the parameter's set, or the let's
	// literal, alone
	const loop = "    var h := array { 0 : _ ∈ 0..15 }\n" +
		"    loop i = 0 {\n" +
		"        i >= len(t) -> h[3]\n" +
		"        else -> { h[t[i]] := h[t[i]] + 1; again(i + 1) }\n" +
		"    }\n}\n"
	param := func(s string) string {
		return "export fn run(t ∈ Array(" + s + ")) (Int) {\n" + loop
	}
	lit := func(es string) string {
		return "export fn run() (Int) {\n    t = array { " + es + " }\n" + loop
	}
	// and a host's table result, its declared set (ADR 0022), as an integer
	// result's is assumed
	host := "use go\n\nexport fn run(s ∈ go.bytestring) (Int) {\n    u = go.bytes_of_string(s)\n" +
		"    var h := array { 0 : _ ∈ 0..255 }\n    loop i = 0 {\n        i >= len(u) -> h[3]\n" +
		"        else -> { h[u[i]] := 1; again(i + 1) }\n    }\n}\n"
	goods := []string{param("0..15"), lit("3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5"), host}
	bads := []string{param("0..16"), lit("3, 16, 4")}
	// the read h[t[i]] comes before the store, and is refused first: by the old compiler's words or the evaluator's
	const store = "is a store, defined only on its table's domain"
	refusedPast := func(err error) bool {
		return err != nil && (strings.Contains(err.Error(), store) || strings.Contains(err.Error(), "h[") &&
			strings.Contains(err.Error(), "is an indexing, and") && (strings.Contains(err.Error(), "does not follow") || strings.Contains(err.Error(), "is false here")))
	}
	for _, src := range goods {
		if _, err := compileGo(t, src); err != nil {
			t.Errorf("the histogram, its elements in 0..15: %v", err)
		}
	}
	for _, src := range bads {
		if _, err := compileGo(t, src); !refusedPast(err) {
			t.Errorf("an element 16 into 16 elements: %v, want the store's refusal", err)
		}
	}
	// THE FAULTS are on the IR's declared facts (ir/interval.go's declared), where a parameter's set is read; the literal's hull
	// and the host's result have their own rules, so the faults are asked of the parameter's programs
	goods, bads = goods[:1], bads[:1]
	ir.PlantTableSetUnassumed = true
	for _, src := range goods {
		if _, err := compileGo(t, src); !refusedPast(err) {
			t.Errorf("with the set unassumed the histogram should be refused again: %v", err)
		}
	}
	ir.PlantTableSetUnassumed = false
	ir.PlantTableSetNarrowed = true
	for _, src := range bads {
		if _, err := compileGo(t, src); err != nil {
			t.Errorf("with the set narrowed the store past the end should be accepted, the fault seen: %v", err)
		}
	}
	ir.PlantTableSetNarrowed = false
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
	const says = "g's parameter t is in Array(0..9)"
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
	eval.PlantElementClaimUnowed = true
	for _, src := range bads {
		if _, err := compileGo(t, src); err != nil {
			t.Errorf("with the element claim unowed the false program should compile, the fault seen: %v", err)
		}
	}
	eval.PlantElementClaimUnowed = false
	// the old compiler's two routes for the built table (the IR's elements, the flattened residual: ir.PlantElementsByIROff,
	// ir.PlantElementsUnflattened) are one on the compiler that ships, the claim a statement of IR_A decided with the rest; the
	// two faults' sites are reached by nothing on its path, and join the census (emitstaged-2026-12-06). A built table beside a
	// table of pairs is accepted still.
	flat := strings.Replace(built, "    g(t)\n}\n", "    p = {\n        var q := array { (0, 0) : _ ∈ 0..n - 1 }\n"+
		"        loop i = 0 {\n            i < n -> { q[i] := (i, s); again(i + 1) }\n            else -> q\n        }\n    }\n"+
		"    (a, c) = p[0]\n    g(t) + a + c\n}\n", 1)
	if _, err := compileGo(t, flat); err != nil {
		t.Errorf("a built table beside a table of pairs: %v", err)
	}
}
