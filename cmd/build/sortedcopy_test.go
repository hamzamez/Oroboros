package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/planted"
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

// sortedCopyFault plants one fault and asks that the sorted copy be refused.
func sortedCopyFault(t *testing.T, name string, on *bool) {
	defer oldPath()() // the old compiler's faults (core's instances, emit's sorts and symbols): they go at step 5(e1)
	*on = true
	_, err := buildAndRunNoExec(t, sortedCopySrc, "go")
	*on = false
	if err == nil {
		t.Errorf("%s: the fault should refuse the sorted copy", name)
	}
}

// The sorted copy's faults, a test apart from it so the compiler step's
// schedule (cmd/check/groups.go) can place each: the instance re-decided and
// one sort here, the symbol's arguments impure (three minutes) below.
func TestASortedCopysFaults(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	sortedCopyFault(t, "the instance re-decided", &core.PlantInstanceRedecided)
	sortedCopyFault(t, "one sort", &emit.PlantOneSort)
}

func TestASortedCopyNeedsItsArgumentsPurified(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	sortedCopyFault(t, "the symbol's arguments impure", &emit.PlantSymbolArgsImpure)
}

// A DEFINITION OVER A PURE ARROW WITH NO `ensure` IS DECIDED AT IT (ADR 0177
// item 1): its instances carry its claims proven, so nothing else would decide
// them. A false invariant there is refused; decided per instance only, the
// fault, it is accepted.
func TestAPureArrowsDefinitionWithNoEnsureIsDecided(t *testing.T) {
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
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantArrowBodyPerInstance = true
	_, err := buildAndRunNoExec(t, weak, "go")
	emit.PlantArrowBodyPerInstance = false
	if err != nil {
		t.Errorf("the definition decided per instance: the fault should accept the false invariant: %v", err)
	}
}
