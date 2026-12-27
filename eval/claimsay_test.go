package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// A CLAIM SAYS ITS KIND (ADR 0049, 0204): a claim not proven is open, and one whose negation is proven under the same
// hypotheses is false, each said as its kind is: a binding's `the claim k ∈ 0..n is false`, its set as written; a call's `g's
// `where` is false`; a result's `the body does not establish`. The evaluator said every one as `X requires φ, which is not
// proven`, and decided no claimed constant nothing read. Each fault brings one back:
//   - PlantClaimUnsaid: the claim said by its formula alone;
//   - ir.PlantRefutationUntried: a false claim said only not proven;
//   - PlantConstantClaimUnread: `half ∈ 0..cap = cap * 2`, unread, compiles.
func TestAClaimSaysItsKind(t *testing.T) {
	const false_ = "the claim k ∈ 0..n is false"
	if _, err := compileWith("go", "testdata/claims/end.oro", "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), false_) {
		t.Errorf("end.oro: %v; want %q", err, false_)
	}
	for name, plant := range map[string]*bool{"PlantClaimUnsaid": &eval.PlantClaimUnsaid, "ir.PlantRefutationUntried": &ir.PlantRefutationUntried} {
		*plant = true
		_, err := compileWith("go", "testdata/claims/end.oro", "", "gen", false, nil)
		*plant = false
		if err != nil && strings.Contains(err.Error(), false_) {
			t.Errorf("%s: end.oro %v, so this test cannot see it", name, err)
		}
	}
	const unread = "the claim half ∈ 0..100 is false"
	if _, err := compileWith("go", "testdata/claims/unread.oro", "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), unread) {
		t.Errorf("unread.oro: %v; want %q", err, unread)
	}
	eval.PlantConstantClaimUnread = true
	_, err := compileWith("go", "testdata/claims/unread.oro", "", "gen", false, nil)
	eval.PlantConstantClaimUnread = false
	if err != nil {
		t.Errorf("PlantConstantClaimUnread: unread.oro %v, so this test cannot see the claim decided where written", err)
	}
}

// A CLAIM INSIDE THE WORD IS KEPT BY THE RUNG (the book's finding 152): proven where it is written, every pass may read it. tail
// prints where each line begins through windows' print_int, whose renderer is ℤ's, so the rung runs; holding nothing exactly it
// erased every ascription, n ∈ 0..cap and rest ∈ 0..cap among them, and t + got was unproven after it. ir.PlantClaimErasedAtTheRung
// erases them again.
func TestAClaimInsideTheWordIsKeptByTheRung(t *testing.T) {
	// asked with factoring off (ADR 0214 keeps the definition first, and its program reaches this rule only inlined); the check
	// had run none of eval's own tests, and the witness was lost unseen (storagecall-2026-12-07's follow-up)
	was, from := eval.Factor, eval.CloseFrom
	eval.Factor, eval.CloseFrom = false, 0 // nor its bodies apart, for the same reason
	defer func() { eval.Factor, eval.CloseFrom = was, from }()
	const reason = "cannot be proven to stay inside the word"
	if _, err := compileWith("windows", "testdata/claims/tail.oro", "", "gen", false, nil); err != nil {
		t.Errorf("tail.oro: %v; want it compiled", err)
	}
	// the loop's guards, where its widening stops last, prove the program with its claims erased (notationname-2026-12-20), and so does what a claim gave the operation that made its value (ascribed-2026-12-26)
	ir.PlantClaimErasedAtTheRung, ir.PlantGuardsNotLast, ir.PlantClaimNotOfItsMaker = true, true, true
	_, err := compileWith("windows", "testdata/claims/tail.oro", "", "gen", false, nil)
	ir.PlantClaimErasedAtTheRung, ir.PlantGuardsNotLast, ir.PlantClaimNotOfItsMaker = false, false, false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("ir.PlantClaimErasedAtTheRung: tail.oro %v, so this test cannot see it", err)
	}
}

// AN OPTION OWES ITS PAYLOAD'S SET UNDER ITS TAG (ADR 0165, 0170, 0204): m ∈ Option(Array(0..9)) at a call is, where m is 'some(t),
// t ∈ Array(0..9), owed where it is written. The evaluator owed nothing past the tag, so a definition proven at its unknowns
// assumed what no call owed. PlantPayloadUnowed owes nothing again: the program is refused later, at the index, or not at all.
func TestAnOptionOwesItsPayloadsSet(t *testing.T) {
	const reason = "what `'some` carries in f's parameter m is in Array(0..9)" // the payload's claim, by its sentence
	if _, err := compileWith("go", "testdata/claims/payload.oro", "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("payload.oro: %v; want it refused at the call, %q", err, reason)
	}
	eval.PlantPayloadUnowed = true
	_, err := compileWith("go", "testdata/claims/payload.oro", "", "gen", false, nil)
	eval.PlantPayloadUnowed = false
	if err != nil && strings.Contains(err.Error(), reason) {
		t.Errorf("PlantPayloadUnowed: payload.oro %v, so this test cannot see it", err)
	}
}

// AN OPTION'S UNKNOWN IS A VARIANT (ADR 0042, 0072): a definition's claim is decided at unknowns of its sets, and an unknown of
// Option(T) is a tag of 'some or 'none and an unknown of T. A plain value there was applied to a `case`'s arms, so the claim
// fell back to each call's own argument, and f(m ∈ Option(0..9)) (1..9), answering 0 for 'none, was accepted at f('some(n)).
// PlantUnknownSumPlain makes the unknown plain again.
func TestAnOptionsUnknownIsAVariant(t *testing.T) {
	for file, reason := range map[string]string{"option.oro": "the body does not establish 1 <= result && result <= 9",
		"variant.oro": "the body does not establish 0 <= result && result <= 9"} {
		if _, err := compileWith("go", "testdata/claims/"+file, "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("%s: %v; want %q", file, err, reason)
		}
		eval.PlantUnknownSumPlain = true
		_, err := compileWith("go", "testdata/claims/"+file, "", "gen", false, nil)
		eval.PlantUnknownSumPlain = false
		if err != nil {
			t.Errorf("PlantUnknownSumPlain: %s %v, so this test cannot see it", file, err)
		}
	}
}

// A NAMED SET'S UNKNOWN IS ITS SET'S (ADR 0073, 0204): a target definition's header names its sets in its own module,
// `f(p ∈ P)` with P = record { x ∈ 0..20 }, and its claim is decided at unknowns of them. Unfolded nowhere but the program's
// modules, P's unknown was one opaque value, `.x` of it no term, so the claim fell back to each call and f claiming 0..9
// while answering x was accepted at f(record { x : 5 }); windows/dialog's `where` on `d.style` was dropped so. The target's
// layer is written beside the program, the source's directory being its nearest layer. PlantUnknownNameOpaque makes the
// unknown opaque again.
func TestANamedSetsUnknownIsItsSet(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go/tq.oro", `module tq {
    pub set P = record { x ∈ 0..20 }
    pub fn f(p ∈ P) (0..9) { p.x }
}
`)
	write("main.oro", `use tq
use go/fmt

export fn main() {
    fmt.Println(tq.f(record { x : 5 }))
}
`)
	src, reason := filepath.Join(dir, "main.oro"), "the body does not establish 0 <= result && result <= 9"
	if _, err := compileWith("go", src, "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("%v; want %q", err, reason)
	}
	eval.PlantUnknownNameOpaque = true
	_, err := compileWith("go", src, "", "gen", false, nil)
	eval.PlantUnknownNameOpaque = false
	if err != nil {
		t.Errorf("PlantUnknownNameOpaque: %v, so this test cannot see it", err)
	}
}
