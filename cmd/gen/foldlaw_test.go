package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

const foldLaws = `set Monoid(S) = set { m ∈ record { unit ∈ S, op ∈ fn(a ∈ S, b ∈ S) (S) pure } :
    (∀ a ∈ S : m.op(m.unit, a) == a && m.op(a, m.unit) == a) &&
    (∀ a ∈ S : ∀ b ∈ S : ∀ c ∈ S : m.op(m.op(a, b), c) == m.op(a, m.op(b, c))) }
sums = record { unit : 0, op : fn(a, b) { a + b } }
fn total(m ∈ Monoid(Int), t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { m.unit } else { m.op(total(m, t, n - 1), t[n - 1]) } }
fn fold(m ∈ Monoid(Int), t ∈ Array(Int)) (r ∈ Int) ensure r == total(m, t, len(t)) {
    loop i = 0, a = m.unit invariant 0 <= i && i <= len(t) && a == total(m, t, i) { i == len(t) -> a; else -> again(i + 1, m.op(a, t[i])) }
}
`
const foldSplits = `fn from(m ∈ Monoid(Int), t ∈ Array(Int), k ∈ Nat, n ∈ Nat) (Int) { if n == 0 { m.unit } else { m.op(from(m, t, k, n - 1), t[k + n - 1]) } }
fn split(m ∈ Monoid(Int), t ∈ Array(Int), k ∈ Nat, n ∈ Nat) () ensure total(m, t, k + n) == m.op(total(m, t, k), from(m, t, k, n)) { if n > 0 { split(m, t, k, n - 1) } }
`

// A FUNCTION OF THE LOGIC TAKES A FUNCTION (ADR 0299): the fold of a table's first n by any monoid is a term of claims, one symbol for each function given, and its laws are theorems, once for every monoid.
func TestAFoldHasItsLaws(t *testing.T) {
	const g = "export fn g(n ∈ 0..9) (Int) { n }\n"
	const halves = `fn same(m ∈ Monoid(Int), t ∈ Array(Int), k ∈ Nat, n ∈ Nat) () where n <= k && k <= len(t) ensure total(m, t[0:k], n) == total(m, t, n) { if n > 0 { same(m, t, k, n - 1) } }
fn halves(m ∈ Monoid(Int), t ∈ Array(Int)) (r ∈ Int) ensure r == total(m, t, len(t)) {
    k = len(t) / 2
    a = fold(m, t[0:k])
    loop i = k, b = m.unit invariant k <= i && i <= len(t) && b == from(m, t, k, i - k) {
        i == len(t) -> { split(m, t, k, len(t) - k); same(m, t, k, k); m.op(a, b) }
        else -> again(i + 1, m.op(b, t[i]))
    }
}
export fn g(t ∈ Array(0..9)) (Int) where len(t) <= 99 { halves(sums, array { t[i] : i ∈ 0..len(t)-1 }) }
`
	const up = "fn up(t ∈ Array(Nat), n ∈ Nat) () where n <= len(t) ensure total(sums, t, n) >= 0 { if n > 0 { up(t, n - 1) } }\n"
	const product = "export fn g(t ∈ Array(0..9)) () where len(t) <= 99 { r = fold(sums, t); assert r == total(record { unit : 0, op : fn(a, b) { a * b } }, t, len(t)); () }\n"
	const lone = "fn sum(op ∈ fn(a ∈ Int, b ∈ Int) (Int) pure, t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { op(sum(op, t, n - 1), t[n - 1]) } }\n" +
		"fn all(op ∈ fn(a ∈ Int, b ∈ Int) (Int) pure, t ∈ Array(Int)) (r ∈ Int) ensure r == sum(op, t, len(t)) { loop i = 0, a = 0 invariant 0 <= i && i <= len(t) && a == sum(op, t, i) { i == len(t) -> a; else -> again(i + 1, op(a, t[i])) } }\n" + g
	logicAsk(t, []logicCase{
		{"a fold in two halves", foldLaws + foldSplits + halves, ""},
		{"a function alone", lone, ""},
		{"a law of one monoid", foldLaws + up + g, ""},
		{"a law of one that another has not", foldLaws + "fn up(m ∈ Monoid(Int), t ∈ Array(Nat), n ∈ Nat) () where n <= len(t) ensure total(m, t, n) >= 0 { if n > 0 { up(m, t, n - 1) } }\n" + g, "up, line 9: the body does not establish its `ensure`, total(m, t, n) >= 0"},
		{"the two parts exchanged", foldLaws + foldSplits + "fn swap(m ∈ Monoid(Int), t ∈ Array(Int), k ∈ Nat, n ∈ Nat) () ensure total(m, t, k + n) == m.op(from(m, t, k, n), total(m, t, k)) { if n > 0 { swap(m, t, k, n - 1) } }\n" + g, "total(m, t, k + n) == m.op(from(m, t, k, n), total(m, t, k))"},
		{"a sum for a product", foldLaws + product, "an `assert` does not follow at its point: r == total(record { op : fn(a, b) { a * b }, unit : 0 }, t, len(t))"},
		{"a function that holds what the run has", foldLaws + "export fn g(t ∈ Array(Int), k ∈ Int) () { assert total(record { unit : 0, op : fn(a, b) { a + b + k - k } }, t, 0) == 0; () }\n", "holds a value of the running program"},
		{"a new function at each use", "fn grow(f ∈ fn(a ∈ Int) (Int) pure, n ∈ Nat) (Int) { if n == 0 { f(0) } else { grow(fn(a) { f(a) + 1 }, n - 1) } }\nexport fn g(n ∈ Nat) (r ∈ Int) ensure r == grow(fn(a) { a }, n) { n }\n", "gives itself a new function at each use"},
		{"a condition of the programmer's", "fn sum(op ∈ fn(a ∈ Int, b ∈ Int) (Int) pure, n ∈ Nat) (Int) where n > 2 { if n == 3 { 0 } else { op(sum(op, n - 1), 1) } }\n" + g, "it takes no `where` or `ensure`"},
		{"one that does not fall", "fn sum(op ∈ fn(a ∈ Int, b ∈ Int) (Int) pure, n ∈ Nat) (Int) { if n == 0 { 0 } else { op(sum(op, n), 1) } }\n" + g, "no parameter of it falls"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &core.PlantLogicFirstOrder, "with no function given to one of the logic", lone, "recursive")
	logicPlanted(t, &eval.PlantOneSymbolForAll, "with one symbol for every function", foldLaws+product, "")
}
