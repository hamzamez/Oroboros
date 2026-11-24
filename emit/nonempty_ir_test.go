package emit_test

import (
	"strings"
	"testing"

	"oroboros/emit"
)

// λ IS DECIDED AS ν IS (ADR 0163). `nonempty(s)` is λ(s), λ : Σ* → (𝔹, ∨,
// false) the homomorphism true on every generator, decided on the argument's
// term: a literal by its length, `a ++ b` by either side, `string_of(c)`
// always, `if` by both arms, a literal table's read by each entry, and
// anything else only by a guard `if nonempty(s)` on its arm.
func TestANonEmptyStringIsDecidedByItsHomomorphism(t *testing.T) {
	const g = "fn g(s ∈ String) (Int) where nonempty(s) { 1 }\n"
	accepted := map[string]string{
		"a literal":        `export fn h(n ∈ 0..9) (Int) { g("a") + n }`,
		"one side of a ++": `export fn h(s ∈ String) (Int) { g(s ++ "a") }`,
		"a scalar":         `export fn h(n ∈ 0..9) (Int) { g(string_of(n)) }`,
		"both arms":        `export fn h(n ∈ 0..9) (Int) { g(if n > 4 { "a" } else { "bc" }) }`,
		"a literal table":  `export fn h(i ∈ 0..1) (Int) { t = array { "a", "bc" }; x = t[i]; g(x) }`,
		"a guard":          `export fn h(s ∈ String) (Int) { if nonempty(s) { g(s) } else { 0 } }`,
	}
	for what, src := range accepted {
		if err := legalGo(t, g+src); err != nil {
			t.Errorf("%s: want it accepted, got %v", what, err)
		}
	}
	refused := map[string]string{
		"the empty literal":     `export fn h(n ∈ 0..9) (Int) { g("") + n }`,
		"empty on both sides":   `export fn h(n ∈ 0..9) (Int) { g("" ++ "") + n }`,
		"an unknown string":     `export fn h(s ∈ String) (Int) { g(s) }`,
		"one arm empty":         `export fn h(n ∈ 0..9) (Int) { g(if n > 4 { "a" } else { "" }) }`,
		"a table holding empty": `export fn h(i ∈ 0..1) (Int) { t = array { "a", "" }; x = t[i]; g(x) }`,
		"the guard's other arm": `export fn h(s ∈ String) (Int) { if nonempty(s) { 0 } else { g(s) } }`,
	}
	for what, src := range refused {
		err := legalGo(t, g+src)
		if err == nil || !strings.Contains(err.Error(), "nonempty") {
			t.Errorf("%s: want it refused naming nonempty, got %v", what, err)
		}
	}
	// THE PLANTED FAULT: a name's finitely many values forgotten, so the
	// literal table's read is unknown
	emit.PlantChoicesUnread = true
	defer func() { emit.PlantChoicesUnread = false }()
	if err := legalGo(t, g+accepted["a literal table"]); err == nil {
		t.Errorf("with the table's entries unread its read is still proven non-empty: the case cannot fail")
	}
}
