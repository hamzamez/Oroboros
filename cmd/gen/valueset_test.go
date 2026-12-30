package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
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

	// ONE THAT TAKES A FUNCTION is in its set where that function keeps to its own: a fold of a sum that stays below ten is below ten, and of any sum it is not
	const fold = "fn fold(n ∈ Nat, op ∈ fn(a ∈ 0..9, b ∈ 0..9) (0..9) pure) (0..9) { if n <= 0 { 0 } else { op(fold(n - 1, op), 1) } }\n"
	least := fold + "fn L(n ∈ Nat) () ensure fold(n, fn(a, b) { if a + b > 9 { 9 } else { a + b } }) <= 9 { }\n" + g
	anySum := fold + "fn L(n ∈ Nat) () ensure fold(n, fn(a, b) { a + b }) <= 9 { }\n" + g
	// and one that takes a table is in it where the table's things are, which the table's type says: asked at each use, this proof by the parts of two tables was not found
	const parts = "fn before(t ∈ Array(0..255), k ∈ 0..len(t), op ∈ fn(a ∈ 0..255, b ∈ 0..255) (0..255) pure) (0..255) { if k <= 0 { 0 } else { op(before(t, k & (k - 1), op), t[k - 1]) } }\n" +
		"fn alike(a ∈ Array(0..255), b ∈ Array(0..255), n ∈ Nat, op ∈ fn(a ∈ 0..255, b ∈ 0..255) (0..255) pure) () where n <= len(a) && n <= len(b) && (∀ k ∈ 0..n - 1 : a[k] == b[k])\n" +
		"    ensure ∀ k ∈ 0..n : before(a, k, op) == before(b, k, op) { if n > 0 { assert alike(a, b, n - 1, op) } }\n" + g
	logicAsk(t, []logicCase{
		{"by an operation that stays in it", least, ""},
		{"by one that does not", anySum, "does not establish its `ensure`"},
		{"of a table's parts", parts, ""},
	})
	logicPlanted(t, &eval.PlantSetOfAnyFunction, "its set known of any function", anySum, "")
	logicPlanted(t, &ir.PlantElementsByFactUnread, "what the table's type says asked at each use", parts, "alike")
}

// A MEMBER TAKES A RECORD (core/family.go): a function of the logic over a set calls itself at the set it is of, and a record of functions among its arguments is one written and several read. The call was
// not known for its own, so nothing was asked of its descent, and nothing known of its set.
func TestAMemberTakesARecord(t *testing.T) {
	planted.Beside(t)
	const way = "use next/algebra\n"
	const good = way + "fn f(S, t ∈ Array(S), n ∈ 0..len(t), m ∈ algebra.Way(S)) (S) { if n <= 0 { m.unit } else { m.op(f(S, t, n - 1, m), t[n - 1]) } }\n" +
		"fn L(S, t ∈ Array(S), n ∈ 0..len(t), m ∈ algebra.Way(S)) () ensure f(S, t, n, m) == f(S, t, n, m) && f(0..9, t, n, m) <= 9 { }\n" +
		"fn M(t ∈ Array(0..9), m ∈ algebra.Way(0..9)) () ensure 0 == 0 { assert L(0..9, t, len(t), m) }\n" + "export fn g(n ∈ 0..9) (Int) { n }"
	const bad = way + "fn f(S, x ∈ S, n ∈ Nat, m ∈ algebra.Way(S)) (Int) { f(S, x, n, m) + 1 }\n" +
		"fn M(x ∈ 0..9, m ∈ algebra.Way(0..9)) () ensure f(0..9, x, 1, m) == x { }\n" + "export fn g(n ∈ 0..9) (Int) { n }"
	logicAsk(t, []logicCase{
		{"it falls", good, ""},
		{"it does not", bad, "no parameter of it falls at every mention"},
	})
	logicPlantedTwo(t, &core.PlantMembersRecordForgotten, &eval.PlantUnseenUseAllowed, "and nothing asked of it", bad, "")
	logicPlanted(t, &core.PlantMembersRecordForgotten, "its own call not seen, and its equation speaking of itself", good, "no parameter of it falls at every mention")
}
