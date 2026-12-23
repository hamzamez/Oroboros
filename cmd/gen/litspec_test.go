package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A CLAIM OF A LITERAL TABLE (the book's finding 325; litspec-2026-12-19): a table written out is one table wherever a claim names it, its elements are its integers, and a `spec` at a constant count is followed
// to its end. Each false claim beside a true one is refused.
func TestAClaimOfALiteralTable(t *testing.T) {
	planted.Beside(t)
	const count = "fn count(t ∈ Array(Int), n ∈ Nat, x ∈ Int) (Int) { if n == 0 { 0 } else { count(t, n - 1, x) + (if t[n - 1] == x { 1 } else { 0 }) } }\n"
	const same = "fn same(t ∈ Array(Int)) (r ∈ Array(Int)) where len(t) > 0 ensure len(r) == len(t) && (∀ p ∈ 0..len(r) - 1 : r[p] ∈ elems(t)) {\n    var a := array { t[k] : k ∈ 0..len(t) - 1 }\n    a\n}\n"
	main := func(table, claim string) string {
		if !strings.Contains(claim, "sort.") { // the library's sort is seconds, and not asked of
			return count + same + "export fn main() (Int) {\n    t = " + table + "\n    s = same(t)\n    assert " + claim + "\n    s[0]\n}\n"
		}
		return "use sort\n" + "export fn main() (Int) {\n    t = " + table + "\n    r = sort.by(t, fn(u, v) { u - v })\n    assert " + claim + "\n    r[0]\n}\n"
	}
	const two, five = "array { 503, 87 }", "array { 503, 87, 512, 61, 908 }"
	const moved = "∀ x ∈ Int : sort.count(r, len(r), x) == sort.count(t, len(t), x)"
	const no = "does not follow"
	// a count by a name, which no chain computes: the two tables are one or they are not. Of a parameter that is a table, so that no run of it at the values found answers for the proof
	named := func(u string) string {
		return count + "export fn f(p ∈ Array(0..9), n ∈ 0..2, x ∈ 0..999) (Int) where len(p) > 0 {\n    t = " + two + "\n    u = " + u + "\n    assert count(t, n, x) == count(u, n, x)\n    t[0] + u[0] + p[0]\n}\n"
	}
	// a table no rule makes, its elements known by its promise alone: a copy's are known by its rule (fillrule-2026-12-22)
	walked := func(n string) string {
		return "fn walk(t ∈ Array(Int), q ∈ Nat) (r ∈ Array(Int)) where len(t) > 0 && q < len(t) ensure len(r) == len(t) && (∀ p ∈ 0..len(r) - 1 : r[p] ∈ elems(t)) {\n" +
			"    var a := array { t[k] : k ∈ 0..len(t) - 1 }\n" +
			"    loop k = 0, i = q invariant 0 <= i && i < len(t) && (∀ p ∈ 0..len(a) - 1 : a[p] ∈ elems(t)) { k < len(a) -> { a[k] := t[i]; again(k + 1, (i * 3 + 1) % len(t)) }; else -> () }\n" +
			"    a\n}\nexport fn f(q ∈ 0..1) (Int) {\n    t = " + two + "\n    s = walk(t, q)\n    assert s[0] == 87 || s[0] == " + n + "\n    s[0]\n}\n"
	}
	logicAsk(t, []logicCase{
		{"an element by a promise", walked("503"), ""},
		{"an element by a promise, wrong", walked("504"), no},
		{"a sort's count", main(five, moved), ""},
		{"another table's count", main(five, "∀ x ∈ Int : sort.count(r, len(r), x) == sort.count(array { 503, 87, 512, 61, 909 }, 5, x)"), no},
		{"one value's count", main(two, "sort.count(r, len(r), 87) == 1"), ""},
		{"one value's count, wrong", main(two, "sort.count(r, len(r), 87) == 2"), "is false"},
		{"a closed count", main(two, "count(t, 2, 87) == 1"), ""},
		{"a closed count, wrong", main(two, "count(t, 2, 87) == 0"), "is false"},
		{"a closed count of five", main(five, "count(t, 5, 908) == 1 && count(t, 4, 908) == 0"), ""},
		{"one table written twice", named(two), ""},
		{"two of one length", named("array { 503, 88 }"), no},
		{"an element of it", main(two, "s[0] == 87 || s[0] == 503"), ""},
		{"an element of a sort of it", main(two, "(r[0] == 87 || r[0] == 503) && sort.count(r, 2, 87) == 1"), ""},
		{"an element its sort has not", main(two, "(r[0] == 87 || r[0] == 504) && sort.count(r, 2, 87) == 1"), no},
		{"an element it has not", main(two, "s[0] == 87 || s[0] == 504"), "is false"}, // the copy is its rule (fillrule-2026-12-22), so this is computed
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantLiteralTwice, "with each literal a table of its own, two of the same integers are two", named(two), no)
	logicPlanted(t, &ir.PlantLiteralByLength, "with a literal its length, any two of one length are one", named("array { 503, 88 }"), "")
	logicPlanted(t, &ir.PlantSpecFuelOfConstants, "with a constant's chain cut, a closed count is open", main(two, "count(t, 2, 87) == 1"), no)
	const ofSort = "(r[0] == 87 || r[0] == 503) && sort.count(r, 2, 87) == 1"
	logicPlanted(t, &eval.PlantLiteralElemsLost, "with a literal's elements lost, a promise of them is", walked("503"), no)
	logicPlanted(t, &eval.PlantMadeElementsUnsaid, "with a literal's table said nothing of, an element of its sort is any integer", main(two, ofSort), no)
	logicPlanted(t, &ir.PlantElemsUnmatched, "with a ∀ over elements matched by the table, it is asked at none", main(two, ofSort), no)
}
