package build

import (
	"strings"
	"testing"
)

const sortedCopySrc = "use io\n\nfn copy(x ∈ Array(Int), c ∈ fn(u ∈ Int, v ∈ Int) (Int) pure) (r ∈ Array(Int))\n" +
	"    where ∀ p ∈ 0..len(x) - 1 : ∀ q ∈ 0..len(x) - 1 : p <= q ⇒ c(x[p], x[q]) <= 0\n" +
	"    ensure len(r) == len(x) && (∀ p ∈ 0..len(r) - 1 : ∀ q ∈ 0..len(r) - 1 : p <= q ⇒ c(r[p], r[q]) <= 0)\n{\n" +
	"    var b := array { 0 : _ ∈ 0..len(x) - 1 }\n    loop i = 0\n" +
	"        invariant 0 <= i && i <= len(x) &&\n" +
	"            (∀ p ∈ 0..i - 1 : ∀ q ∈ 0..i - 1 : p <= q ⇒ c(b[p], b[q]) <= 0) &&\n" +
	"            (∀ p ∈ 0..i - 1 : ∀ s ∈ i..len(x) - 1 : c(b[p], x[s]) <= 0)\n    {\n" +
	"        i < len(x) -> { b[i] := x[i]; again(i + 1) }\n        else -> b\n    }\n}\n\n" +
	"export fn main() {\n    r = copy(array { 1, 4, 9 }, fn(u, v) { u - v })\n" +
	"    loop k = 0 {\n        k < len(r) -> { io.print_int(r[k]); again(k + 1) }\n        else -> ()\n    }\n}\n"

// A SORTED COPY IS PROVEN ONCE (ADR 0177 item 1; the merge's first half,
// sorted-research §6's order). copy writes a sorted run into a buffer, its
// invariant the merge's: the written prefix sorted under c, and below every
// element still to come. It is proven at the definition, c a pure arrow's
// symbol: the buffer's reads by McCarthy's case split, c's arguments purified
// (a zero-filled buffer's read is a conditional, c over it a constant with its
// equation), the run's sortedness instantiated over the index sort. Its
// instance in main owes the `where` alone, Hoare's procedure rule: the body's
// invariant is true of every c the `where` admits, so the instance carries it
// proven, where re-deciding it met the λ unreduced under the binder. An
// unsorted literal is refused at the call; an invariant without its dominance
// clause at the definition. THE PLANTED FAULTS: the instance re-decided, the
// symbol's arguments left impure and one sort, each refusing the copy; the
// definition decided only where it states an `ensure`, which accepts a false
// invariant in one that states none.
func TestASortedCopyIsProvenOnce(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"go"} {
		if out, err := runOn(t, sortedCopySrc, target); err != nil || out != "1 4 9" {
			t.Errorf("%s: the sorted copy: %q, %v; want 1 4 9", target, out, err)
		}
	}
	for _, c := range []struct{ name, src, says string }{
		{"an unsorted run at the call", strings.Replace(sortedCopySrc, "array { 1, 4, 9 }", "array { 4, 1, 9 }", 1), "copy requires"},
		{"without the dominance clause", strings.Replace(sortedCopySrc, " &&\n            (∀ p ∈ 0..i - 1 : ∀ s ∈ i..len(x) - 1 : c(b[p], x[s]) <= 0)", "", 1),
			"not kept by every `again`"},
	} {
		if _, err := buildAndRunNoExec(t, c.src, "go"); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.name, c.says, err)
		}
	}
}

// (the sorted copy's three faults, the instance re-decided, one sort and the symbol's arguments impure, were the old
// compiler's: the evaluator meets none of them, and they went with it at step 5(e1))

// A DEFINITION OVER A PURE ARROW WITH NO `ensure` IS DECIDED AT IT (ADR 0177
// item 1): its instances carry its claims proven, so nothing else would decide
// them. A false invariant there is refused; decided per instance only, the
// fault, it is accepted.
func TestAPureArrowsDefinitionWithNoEnsureIsDecided(t *testing.T) {
	t.Parallel()
	// WITH NO `ensure`, the body is still decided at the definition: its
	// instances carry its claims proven, so nothing else would decide them. A
	// false invariant there is refused; decided per instance only, the fault,
	// it is accepted
	weak := strings.Replace(strings.Replace(sortedCopySrc,
		"    ensure len(r) == len(x) && (∀ p ∈ 0..len(r) - 1 : ∀ q ∈ 0..len(r) - 1 : p <= q ⇒ c(r[p], r[q]) <= 0)\n", "", 1),
		" &&\n            (∀ p ∈ 0..i - 1 : ∀ s ∈ i..len(x) - 1 : c(b[p], x[s]) <= 0)", "", 1)
	if _, err := buildAndRunNoExec(t, weak, "go"); err == nil || !strings.Contains(err.Error(), "not kept by every `again`") {
		t.Errorf("a false invariant with no ensure should be refused at the definition: %v", err)
	}
}
