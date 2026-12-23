package ir

import (
	"strings"
	"testing"
)

// `mod` IS THE LANGUAGE'S DEFINITION OVER `%` (ADR 0182): after the pipeline no
// `mod` is left on a target that states none, a dividend that may be negative
// gives the term (a remainder and a comparison with 0) and a non-negative one
// the remainder alone. THE PLANTED FAULT: `mod` the host's primitive, and the
// operation is still there for the printer's closure.
func TestModIsExpandedByItsDefinition(t *testing.T) {
	count := func(f *Func) (mods, rems, lts int) {
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				switch r.Stmts[i].Op {
				case OMod:
					mods++
				case ORem:
					rems++
				case OLt:
					lts++
				}
			}
		})
		return
	}
	for _, c := range []struct {
		src    string
		wantLt bool
		name   string
	}{
		{"export fn clock(h ∈ -1000..1000) (0..23) { h mod 24 }", true, "clock"},
		{"export fn digit(n ∈ 0..1000000) (0..9) { n mod 10 }", false, "digit"},
	} {
		for _, target := range []string{"go", "js", "java"} {
			f, err := entryOn(t, target, c.src)
			if err != nil {
				t.Fatalf("%s on %s: %v", c.name, target, err)
			}
			mods, rems, lts := count(f)
			if mods != 0 || rems != 1 || (lts > 0) != c.wantLt {
				t.Errorf("%s on %s: %d mod, %d rem, %d comparison with 0; want 0, 1 and the term's comparison %v",
					c.name, target, mods, rems, lts, c.wantLt)
			}
		}
	}
	// `mod` LEFT AS AN OPERATION: where the target is read by spelling its primitive prints it, and where the target states its
	// realizations (Go's, realizego-2026-12-11) none is there to, and the program is refused
	PlantModPrimitive = true
	f, err := entryOn(t, "java", "export fn clock(h ∈ -1000..1000) (0..23) { h mod 24 }")
	_, stated := entryOn(t, "go", "export fn clock(h ∈ -1000..1000) (0..23) { h mod 24 }")
	PlantModPrimitive = false
	if err != nil {
		t.Fatal(err)
	}
	if mods, _, _ := count(f); mods != 1 {
		t.Errorf("mod the host's primitive: the operation should stay for the printer, %d left", mods)
	}
	if stated == nil || !strings.Contains(stated.Error(), "no spelling for mod") {
		t.Errorf("go states no mod, so the operation left to its printer should be refused, got %v", stated)
	}
}

// A TERM'S CLOSED OPERATION IS NOT THE PROGRAM'S (ir/decide.go, Lemma C): Go's checked add is a term whose ⊕ and & take
// the wrapped sum and the operands; under -checked, a sum of two whole words handed to a host's `int` (strconv.Itoa, a word
// by its declaration, so not ℤ's, ADR 0150) is that term, and the program's count is its one addition. On the compiler that
// ships the term is substituted after the decision (ADR 0089), so its operations never reach the count: the pass order is
// the rule. The decision's own rule for a term's closed operation, the old route's, was reached by nothing (viagen-2026-12-06)
// and changed no compile of the corpus under -checked; deleted with its fault (owedsweep-2026-12-10).
func TestATermsClosedOperationIsNotTheProgramsTerm(t *testing.T) {
	t.Parallel()
	src := "use go/strconv\n\nexport fn f(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1) (String) {\n    strconv.Itoa(a + b)\n}\n"
	c, err := compiledWith(t, "go", src, "-checked")
	if err != nil {
		t.Fatal(err)
	}
	if n := c.Counts["f"].Ops; n != 1 {
		t.Errorf("the program's count: %d operations, want 1 (its addition)", n)
	}
	if n := c.Counts["f"].Proven; n != 0 {
		t.Errorf("the addition of two whole words is unproven, trapped: %d proven", n)
	}
}
