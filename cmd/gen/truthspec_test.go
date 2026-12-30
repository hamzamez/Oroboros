package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION OF THE LOGIC THAT IS TRUE OR FALSE is its characteristic function χ (eval/lemma.go): even(n) is χ(n) = 1, and χ's equation is of 1 and 0. What it asks of itself in a condition is asked where the condition is read,
// from the left, and under a quantifier at each value: one that does not fall defines nothing, and would prove anything.
func TestAFunctionOfTheLogicIsATruth(t *testing.T) {
	planted.Beside(t)
	const even = "fn even(n ∈ Nat) (Bool) { if n == 0 { true } else { !even(n - 1) } }\n"
	const sorted = "fn sorted(t ∈ Array(Int), n ∈ Nat) (Bool) { n < 2 || n <= len(t) && t[n - 2] <= t[n - 1] && sorted(t, n - 1) }\n"
	const g = "export fn g(n ∈ 0..100) (Int) { n }"
	of := func(steps string) string { return "export fn g(n ∈ 0..100) (Int) { " + steps + "; 1 }" }
	inOrder := func(gives string) string {
		return sorted + "export fn up(t ∈ Array(0..99)) (r ∈ Bool) ensure r ⇒ sorted(t, len(t)) {\n    loop i = 1 invariant 1 <= i && (i <= len(t) || i == 1) && (i <= len(t) ⇒ sorted(t, i)) { i >= len(t) -> true; t[i - 1] > t[i] -> " + gives + "; else -> again(i + 1) }\n}\n"
	}
	logicAsk(t, []logicCase{
		{"at constants", even + of("assert even(4); assert !even(3)"), ""},
		{"false at one", even + of("assert even(3)"), "is false: even(3)"},
		{"at an unknown", even + of("assert even(n) ⇒ even(n + 2); assert even(n) == (!even(n + 1))"), ""},
		{"not of every number", even + of("assert even(n)"), "does not follow at its point: even(n)"},
		{"a theorem of one", even + "fn twice(n ∈ Nat) () ensure even(2 * n) { if n > 0 { assert twice(n - 1) } }\n" + of("assert twice(n); assert even(2 * n)"), ""},
		{"a loop that decides one", inOrder("false"), ""},
		{"a loop that says so where it is not", inOrder("true"), "does not establish its `ensure`"},
		{"in a quantifier, each smaller", "fn none(n ∈ Nat) (Bool) { ∀ k ∈ 0..n - 1 : !none(k) }\n" + of("assert none(0)"), ""},
		{"in a quantifier, itself among them", "fn bad(n ∈ Nat) (Bool) { ∀ k ∈ 0..n : !bad(k) }\n" + g, "x1 < n is false, so its equation defines nothing"},
		{"below its set, before it is asked whether", "fn bad(n ∈ Nat) (Bool) { bad(n - 1) && n > 0 }\n" + g, "does not follow, so its equation may define nothing"},
		{"below its set, after", "fn good(n ∈ Nat) (Bool) { n > 0 && good(n - 1) }\n" + g, ""},
		{"of itself", "fn bad(n ∈ Nat) (Bool) { !bad(n) }\n" + g, "no parameter of it falls at every mention"},
		{"a number for a truth", "fn even(n ∈ Nat) (Bool) { if n == 0 { 1 } else { even(n - 1) } }\n" + of("assert even(n)"), "a formula is an integer literal"},
		{"a truth added to", even + of("assert even(3) + 1 == 1"), "`+` takes numbers, and is given a truth"},
		{"a comparison added to", of("assert (n < 101) + 1 == 2"), "`+` takes numbers, and is given a truth"},
		{"a truth compared", of("assert (n < 101) < 2"), "`<` takes numbers, and is given a truth"},
		{"of another sort still", "fn s(n ∈ Nat) (Array(Int)) { if n == 0 { array { 1 } } else { s(n - 1) } }\n" + g, "one of another sort is not built"},
	})
	logicPlanted(t, &ir.PlantTruthHasNoEquation, "a truth's equation is known", even+of("assert even(4)"), "does not follow at its point: even(4)")
	logicPlanted(t, &ir.PlantConditionUnread, "a use after the condition that guards it", "fn good(n ∈ Nat) (Bool) { n > 0 && good(n - 1) }\n"+g, "does not follow, so its equation may define nothing")
	logicPlanted(t, &eval.PlantTruthIsANumber, "a truth is a number", of("assert (n < 101) + 1 == 2"), "")
}
