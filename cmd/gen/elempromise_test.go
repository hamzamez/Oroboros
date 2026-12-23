package gen

import (
	"github.com/hamzamez/oroboros/planted"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// AN ELEMENT HAS ITS CALL'S PROMISE (ir/content.go, madeBy and promisesAt; csvcut-2026-12-19). A table by a rule that calls a function with a loop was one of which
// nothing was known but its elements' hull, where the function promises of each result what its caller needs: an index of a row, where the row's length is
// no constant. The rule's body is run at each index of the table, so what is promised in it is so at each, of that index's values; and at no other.
func TestAnElementHasItsCallsPromise(t *testing.T) {
	planted.Beside(t)
	const pick = "fn pick(x ∈ Array(0..99), s ∈ Int) (r ∈ Int) ensure -1 <= r && r < len(x) { loop i = 0 { i >= len(x) -> -1; x[i] == s -> i; else -> again(i + 1) } }\n"
	of := func(made, body string) string {
		return pick + "export fn f(x ∈ Array(0..99), y ∈ Array(0..99), k ∈ 1..50) (Int) where len(y) >= k && len(x) >= 1 {\n    at = alloc(array { " + made +
			" : i ∈ 0..k - 1 })\n    " + body + "\n}\n"
	}
	// low's promise is false of every r below 0, so at −1 it would give anything
	const low = "fn low(n ∈ 0..50, x ∈ Array(0..99)) (r ∈ Int) ensure 0 <= r && r <= n { loop i = 0 { i >= n -> i; i >= len(x) -> i; else -> again(i + 1) } }\n"
	past := func(claim string) string {
		return low + "export fn f(x ∈ Array(0..99), k ∈ 1..50) (Int) { t = alloc(array { low(i, x) : i ∈ 0..k - 1 }); assert " + claim + "; t[0] }\n"
	}
	logicAsk(t, []logicCase{
		{"the bound that is no constant", of("pick(x, y[i])", "assert ∀ i ∈ 0..k - 1 : at[i] < len(x); 1"), ""},
		{"read as an index", of("pick(x, y[i])", "loop i = 0, s = 0 { i >= k -> s; at[i] < 0 -> s; else -> again(i + 1, x[at[i]]) }"), ""},
		{"of what is made of it", of("pick(x, y[i]) * 2 + 1", "assert at[0] <= 2 * len(x) - 1; 1"), ""},
		{"not more than it promises", of("pick(x, y[i])", "assert at[0] < len(x) - 1; 1"), "`assert`"},
		{"not from below", of("pick(x, y[i])", "assert at[0] >= 0; 1"), "`assert`"},
		{"not one value at two indices", of("pick(x, y[i])", "assert k < 2 || at[0] == at[1]; 1"), "`assert`"},
		{"a promise of the index", past("∀ i ∈ 0..k - 1 : t[i] <= i"), ""},
		{"and no more of it", past("∀ i ∈ 0..k - 1 : t[i] == i"), "`assert`"},
	})
	logicPlanted(t, &ir.PlantPromiseOfAnElementUnread, "with the call's promise unread", of("pick(x, y[i])", "assert at[0] < len(x); 1"), "`assert`")
	// past the table: t[-1] is nothing, and 0 <= t[-1] <= -1 is false
	const nothing = "∃ i ∈ 0..k : t[i - 1] > 1000"
	logicAsk(t, []logicCase{{"nothing past the table", past(nothing), "`assert`"}})
	logicPlanted(t, &ir.PlantPromisePastTheTable, "with a promise past the table", past(nothing), "")
}
