package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
)

const squaresInv = "use io\n\nfn squares(n ∈ 1..1000) (Array(Int)) {\n" +
	"    var b := array { 0 : _ ∈ 0..n - 1 }\n" +
	"    loop i = 0 invariant ∀ j ∈ 0..i - 1 : b[j] == j * j {\n" +
	"        i < n -> { b[i] := i * i; again(i + 1) }\n        else -> b\n    }\n}\n\n" +
	"export fn main() {\n    b = squares(5)\n    io.print_int(1)\n}\n"

const pmaxInv = "use io\n\nfn pmax(t ∈ Array(Int)) (r ∈ Array(Int))\n    where len(t) >= 1\n" +
	"    ensure len(r) == len(t) && (∀ j ∈ 0..len(r) - 1 : r[j] >= t[j])\n{\n" +
	"    var m := array { 0 : _ ∈ 0..len(t) - 1 }\n    m[0] := t[0]\n" +
	"    loop i = 1 invariant ∀ j ∈ 0..i - 1 : m[j] >= t[j] {\n" +
	"        i < len(t) -> {\n            c = m[i - 1]\n            m[i] := if t[i] > c { t[i] } else { c }\n" +
	"            again(i + 1)\n        }\n        else -> m\n    }\n}\n\n" +
	"export fn main() {\n    m = pmax(array { 3, 1, 4, 1, 5 })\n" +
	"    loop i = 0 {\n        i < len(m) -> { io.print_int(m[i]); again(i + 1) }\n        else -> ()\n    }\n}\n"

// A BUFFER'S INVARIANT IS ITS VERSION AT THE HEAD (sorted-research decision 3):
// after the state translation a buffer the loop writes is one of the loop's
// variables, so an invariant over it is Hoare's rule over a loop variable, the
// λ taking the buffer's threaded name first; at each `again` the buffer's next
// version is a store, read by McCarthy's axiom, set(b, k, v)(e) = (e = k ? v :
// b(e)); and where j = i the squares owe i·i = j·j, a product of variables the
// procedures do not interpret, equal by congruence. A claim on the table a
// loop fills is decided at the loop's exits through the buffer's scope, whose
// value is its body's. So the squares' invariant is proven, false ones refused,
// and the prefix maximum's `ensure` proven from its invariant: 3 3 4 4 5 on
// every target. THE PLANTED FAULTS: the buffer kept out of the invariant (the
// old refusal), a store's read an unknown, products not congruent, and the
// buffer's scope opaque to the claim; each refuses what it proved.
func TestABuffersInvariantIsItsVersionAtTheHead(t *testing.T) {
	if _, err := buildAndRunNoExec(t, squaresInv, "go"); err != nil {
		t.Errorf("the squares' invariant should be proven: %v", err)
	}
	for _, bad := range []string{"b[j] == j * j + 1", "b[j] == 0"} {
		src := strings.Replace(squaresInv, "b[j] == j * j", bad, 1)
		if _, err := buildAndRunNoExec(t, src, "go"); err == nil || !strings.Contains(err.Error(), "invariant") {
			t.Errorf("the false invariant %s should be refused: %v", bad, err)
		}
	}
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, pmaxInv, target); err != nil || out != "3 3 4 4 5" {
			t.Errorf("%s: the prefix maximum: %q, %v; want 3 3 4 4 5", target, out, err)
		}
	}
	if _, err := buildAndRunNoExec(t, strings.Replace(pmaxInv, "r[j] >= t[j])", "r[j] > t[j])", 1), "go"); err == nil ||
		!strings.Contains(err.Error(), "does not establish") {
		t.Errorf("a false ensure over the filled table should be refused: %v", err)
	}
	defer oldPath()() // the old compiler's faults; the evaluator's product congruence is TestAProductOfUnknownsIsAFunction's
	for _, f := range []struct {
		name string
		on   *bool
		src  string
		says string
	}{
		{"the buffer kept out of its invariant", &core.PlantBufferInvariantRefused, squaresInv, "other than through its length"},
		{"a store's read an unknown", &emit.PlantStoreReadOpaque, squaresInv, "not kept by every `again`"},
		{"products not congruent", &emit.PlantProductsNotCongruent, squaresInv, "not kept by every `again`"},
		{"the buffer's scope opaque to the claim", &emit.PlantBuildTailsOpaque, pmaxInv, "does not establish"},
	} {
		*f.on = true
		_, err := buildAndRunNoExec(t, f.src, "go")
		*f.on = false
		if err == nil || !strings.Contains(err.Error(), f.says) {
			t.Errorf("%s: want a refusal saying %q, got %v", f.name, f.says, err)
		}
	}
}
