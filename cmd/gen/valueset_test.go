package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION OF THE LOGIC SAYS THE SET OF ITS VALUES as any function does: it is proven once, by the induction its descent gives, and is known wherever its equation is. It had to be in `(Int)`, and a theorem to say the rest, used by name at each place.
func TestAFunctionOfTheLogicSaysTheSetOfItsValues(t *testing.T) {
	planted.Beside(t)
	const g = "export fn g(n ∈ 0..100) (Int) { n }"
	const turns = "fn turns(k ∈ Nat, n ∈ Nat) (0..k) { if n <= 0 { 0 } else { if turns(k, n - 1) < k { turns(k, n - 1) + 1 } else { 0 } } }\n"
	const up = "fn up(n ∈ Nat) (0..9) { if n <= 0 { 0 } else { up(n - 1) + 1 } }\n"
	// its value is 10 at each: that back(20 - n) is in the set may not be known at an n under 11, where it is of a larger one
	const back = "fn back(n ∈ 0..20) (0..9) { if n > 10 { back(20 - n) } else { 10 } }\n"
	logicAsk(t, []logicCase{
		{"of a parameter", turns + "fn L(k ∈ Nat, n ∈ Nat) () ensure 0 <= turns(k, n) && turns(k, n) <= k { }\n" + g, ""},
		{"which it does not say", turns + "fn L(k ∈ Nat, n ∈ Nat) () ensure turns(k, n) < k { }\n" + g, "does not establish its `ensure`"},
		{"a count of a table's", "fn low(t ∈ Array(Int), n ∈ Nat) (Nat) { if n <= 0 { 0 } else { if t[n - 1] < 0 { low(t, n - 1) + 1 } else { low(t, n - 1) } } }\n" +
			"export fn g(t ∈ Array(Int)) (Int) { assert low(t, len(t)) >= 0; 1 }", ""},
		{"with a condition", "fn even(n ∈ Nat) (set { r ∈ Int : r % 2 == 0 }) { if n <= 0 { 0 } else { even(n - 1) + 2 } }\nfn L(n ∈ Nat) () ensure even(n) % 2 == 0 { }\n" + g, ""},
		{"not in it", up + g, "up says its values lie in 0..9, which does not follow from its equation"},
		{"not in it, of a parameter", "fn up(k ∈ Nat, n ∈ Nat) (0..k) { if n <= 0 { 0 } else { up(k, n - 1) + 1 } }\n" + g, "says of each of its values, result, that result <= k, which does not follow"},
		{"past where it falls", back + g, "back says its values lie in 0..9"},
		{"a promise besides", "fn f(n ∈ Nat) (r ∈ 0..9) ensure r != 3 { if n <= 0 { 0 } else { f(n - 1) } }\n" + g, "what is true of it past the set of its values is a theorem's to say"},
	})
	logicPlanted(t, &eval.PlantSetOfItself, "the values of back lie in 0..9 because they do", back+g, "")
	logicPlanted(t, &eval.PlantSetAtEveryUse, "back's value of a larger number is known", back+g, "")
}
