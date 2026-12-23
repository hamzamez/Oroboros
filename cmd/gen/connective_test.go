package gen

import (
	"strings"
	"testing"
)

// THE CONNECTIVES ARE NO NAMES OF THE LANGUAGE'S (ADR 0160). Σ_L is the names
// the language gives a meaning: J writes `a && b`, `a || b` and `!a`, which D
// makes `if` directly, and no reader or expansion emits `and`, `or`, `not` or
// `cond` (written bare, each was unbound). So a program defines them as fresh
// names, as the book's Church booleans do, and the connectives keep their
// meaning beside a definition of `and`: the reader never passes through it.
func TestTheConnectivesAreNoLanguageNames(t *testing.T) {
	t.Parallel()
	const church = "fn yes(t, e) { t }\n\nfn no(t, e) { e }\n\n" +
		"fn not(b) { b(no, yes) }\n\nfn and(p, q) { p(q, no) }\n\nfn or(p, q) { p(yes, q) }\n\n" +
		"fn cond(c, a, b) { c(a, b) }\n\n" +
		"export fn run(a ∈ 0..9, b ∈ 0..9) (Int) { cond(or(and(yes, no), not(no)), a, b) }\n"
	code, err := surfaceGen(t, "go", map[string]string{"p.oro": church})
	if err != nil || !strings.Contains(code, "return v0") {
		t.Errorf("Church's not, and, or and cond should be definable and choose a: %v\n%s", err, code)
	}
	// `&&` beside a program's own `and`: still the language's conjunction
	const beside = "fn and(p, q) { 7 }\n\n" +
		"export fn both(a ∈ Bool, b ∈ Bool) (Bool) { a && b }\n"
	code, err = surfaceGen(t, "go", map[string]string{"p.oro": beside})
	if err != nil || !strings.Contains(code, "(v0 && v1)") {
		t.Errorf("a && b beside a definition of and should be the conjunction: %v\n%s", err, code)
	}
	// `if` is still the language's own
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": "fn if(c, a, b) { a }\n\nexport fn run() (Int) { 1 }\n"}); err == nil || !strings.Contains(err.Error(), "the language's own") {
		t.Errorf("a definition of if should still be refused: %v", err)
	}
}
