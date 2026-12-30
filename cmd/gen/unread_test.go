package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A QUANTIFIER WHOSE VARIABLE ITS BODY DOES NOT READ is none: ∀ x ∈ lo..hi : φ is lo ≤ hi ⇒ φ, and ∃ is lo ≤ hi ∧ φ. "There is an answer, if there was anything to look at" is such a
// sentence, and as a quantifier the quick decision could not read it: the greatest of a table was proven alone, and not beside the least and the sum.
func TestAQuantifierWhoseVariableIsUnread(t *testing.T) {
	planted.Beside(t)
	of := func(where, body string) string {
		return "export fn f(t ∈ Array(0..99), n ∈ 0..1000, some ∈ 0..1, y ∈ 0..99) (Int) where " + where + " {\n    " + body + "\n}\n"
	}
	const best = "best = if some == 0 { t[n] } else if t[n] > y { t[n] } else { y }\n    assert ∀ k ∈ 0..n : t[k] <= best\n    best"
	pass := lawCase{"two tables' greatest, one's least and its sum in one pass", onePass, ""}
	next := lawCase{"the greatest so far, and one more", of("n < len(t) && (∀ k ∈ 0..n - 1 : some == 1) && (∀ k ∈ 0..n - 1 : t[k] <= y)", best), ""}
	none := lawCase{"of nothing it says nothing", of("∀ k ∈ 0..n - 1 : some == 1", "assert some == 1\n    1"), "an `assert`"}
	for _, c := range []lawCase{
		pass, next, none,
		{"without it the greatest is not known", of("n < len(t) && (∀ k ∈ 0..n - 1 : t[k] <= y)", best), "an `assert`"},
		{"of something it is said", of("n > 0 && (∀ k ∈ 0..n - 1 : some == 1)", "assert some == 1\n    1"), ""},
		{"there is one, and it is so", of("∃ k ∈ 0..n - 1 : some == 1", "assert some == 1 && n > 0\n    1"), ""},
		{"it is so, and there may be none", of("some == 1", "assert ∃ k ∈ 0..n - 1 : some == 1\n    1"), "an `assert`"},
		{"an inner one of the outer's name", of("n > 0", "assert ∀ k ∈ 0..n : ∃ j ∈ 0..n : k <= n\n    1"), ""},
	} {
		if no := c.asked(t); no != "" {
			t.Error(no)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantIdleQuantifier = true
	if pass.asked(t) == "" {
		t.Error("left a quantifier, and the pass is proven all the same: the rule buys nothing here")
	}
	ir.PlantIdleQuantifier = false
	ir.PlantIdleOfNone = true
	if none.asked(t) == "" {
		t.Error("with an empty range forgotten, nothing false is proven")
	}
	ir.PlantIdleOfNone = false
}

const onePass = `use next/algebra
export fn f(t ∈ Array(0..99), u ∈ Array(0..99)) (Int) where len(t) < 1000 && len(u) == len(t) {
    (some, y, low, z, s) = loop i = 0, some = 0, y = 0, low = 0, z = 0, s = 0
        invariant 0 <= i && i <= len(t) && 0 <= some && some <= 1 && (∀ k ∈ 0..i - 1 : some == 1) && (∀ k ∈ 0..i - 1 : t[k] <= y) && (some == 0 || (∃ k ∈ 0..i - 1 : t[k] == y)) && (∀ k ∈ 0..i - 1 : low <= t[k]) && (∀ k ∈ 0..i - 1 : u[k] <= z) && (some == 0 || (∃ k ∈ 0..i - 1 : u[k] == z)) && (some == 0 || (∃ k ∈ 0..i - 1 : t[k] == low)) && s == algebra.folded(t, i, algebra.sum)
    {
        i >= len(t) -> (some, y, low, z, s)
        else -> { x = t[i]; w = u[i]; again(i + 1, 1, if some == 0 { x } else if x > y { x } else { y }, if some == 0 { x } else if x < low { x } else { low }, if some == 0 { w } else if w > z { w } else { z }, s + x) }
    }
    y + low + z + some + s
}
`
