package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A LOOP WHOSE EVERY ROUND IS KNOWN IS ITS ROUNDS, in a claim as in the program (ADR 0217; comparing-2026-12-30): over a table of two, `first` is `if t[0] != 0 { t[0] } else if t[1] != 0 { t[1] } else { 0 }`, whatever the two are.
func TestAClaimReadsALoopOfKnownRounds(t *testing.T) {
	planted.Beside(t)
	const first = "fn first(t ∈ Array(Int)) (Int) { loop i = 0 { i >= len(t) -> 0; t[i] != 0 -> t[i]; else -> again(i + 1) } }\n"
	of := func(body string) string {
		return first + "export fn f(a ∈ 0..9, b ∈ 0..9) (r ∈ Int) ensure r == first(array { a, b }) { " + body + " }"
	}
	either := of("if a != 0 { a } else { b }")
	const unmet = "does not establish its `ensure`"
	const all = "fn count(k ∈ Nat) (Int) { loop i = 0 { i >= k -> i; else -> again(i + 1) } }\nexport fn f(a ∈ 0..9) (r ∈ Int) ensure r == count(a) { a + 1 }"
	logicAsk(t, []logicCase{
		{"the first of two that is not 0", either, ""},
		{"the second is not the first", of("b"), unmet},
		{"nor is it 0 where the first is", of("a"), unmet},
		{"one round too many of a number not known", all, unmet},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &eval.PlantLoopNotOpened, "a claim over any loop is undecided", either, unmet)
	logicPlanted(t, &eval.PlantOpenedRoundLost, "a round that goes on is lost", either, unmet)
}

// A NUMBER USED THREE TIMES IN THE NEXT, sixty-four times over, is 3^64 parts written out and sixty-four sums as code, by which the claim is proven (eval/termsize_test.go has that rule); and what each sum is called, in a refusal that never comes, is of a
// length too. A refusal of seven of them says `…` where it said all of it.
func TestAClaimOfDoublingTermsEnds(t *testing.T) {
	planted.Beside(t)
	const d = "fn d(x ∈ Int) (Int) { x + x - x }\n"
	nest := func(k int) string { return strings.Repeat("d(", k) + "a" + strings.Repeat(")", k) }
	of := func(body string) string {
		return d + "export fn f(a ∈ 0..9) (r ∈ Int) ensure r == " + nest(64) + " { " + body + " }"
	}
	logicAsk(t, []logicCase{{"what it is", of("a"), ""}, {"and one more", of("a + 1"), "does not establish its `ensure`"}})
	divided := d + "export fn f(a ∈ 0..9) (Int) { 100 / " + nest(7) + " }"
	logicAsk(t, []logicCase{{"what is long is not written out", divided, "`…` - "}})
	if !planted.Due(t) {
		return
	}
	eval.PlantSaidOfAnySize = true
	defer func() { eval.PlantSaidOfAnySize = false }()
	if err := logicGen(t, divided); err == nil || strings.Contains(err.Error(), "…") {
		t.Errorf("planted, all of it is to be written: %.300v", err)
	}
}

// A TABLE OF ANY PARTS IS SORTED (comparing-2026-12-30): what a sort's body does is proven at texts and holds of what goes one to one into them, a number with a point too; a row written out is seen to be in its set; and what a comparator says of two texts and
// two truth values is known of the values.
func TestATableOfPricesIsSorted(t *testing.T) {
	planted.Beside(t)
	const less = "if u.a < v.a { -1 } else if u.a > v.a { 1 } else { 0 }"
	sorted := func(set, one, two, by string) string {
		return "use sort\nset P = " + set + "\nexport fn f() (Int) { t = array { " + one + ", " + two + " }; s = sort.by(P, t, fn(u, v) { " + by + " }); len(s) }"
	}
	prices := func(a, b string) string {
		return sorted("record { a ∈ D(2, 0..100), b ∈ Bool }", "record { a : "+a+", b : true }", "record { a : "+b+", b : false }", less)
	}
	doubles := sorted("record { a ∈ F64, b ∈ Bool }", "record { a : round(F64, 0.1), b : true }", "record { a : round(F64, 0.2), b : false }", less)
	const kept = "fn f(t ∈ Array(D(2, 0..100))) (r ∈ Array(D(2, 0..100))) ensure len(r) == len(t) { alloc(t) }\nexport fn g() (Int) { len(f(array { 12.30, 1.25 })) }"
	const both = "if u.b == v.b { order.compare_strings(u.a, v.a) } else if u.b { 1 } else { -1 }"
	truths := "use order\n" + sorted("record { a ∈ String, b ∈ Bool }", `record { a : "x", b : true }`, `record { a : "y", b : false }`, both)
	unturned := "use order\n" + sorted("record { a ∈ String, b ∈ Bool }", `record { a : "x", b : true }`, `record { a : "y", b : false }`, "if u.b == v.b { order.compare_strings(u.a, v.a) } else { 1 }")
	const outside, unproven = "is given a value outside it", "which is not proven here"
	logicAsk(t, []logicCase{
		{"doubles beside a truth value", doubles, ""},
		{"decimals that are doubles", prices("3.25", "1.5"), ""},
		{"decimals that are none", prices("12.30", "0.10"), ""},
		{"one with three places", prices("3.125", "1.5"), unproven},
		{"one above the set", prices("103.25", "1.5"), unproven},
		{"one that is no double, above it", prices("103.30", "1.5"), outside},
		{"decimals that a proof alone reads", kept, ""},
		{"a text and a truth value", truths, ""},
		{"an order that does not turn round", unturned, "does not follow"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &eval.PlantPointNoText, "a number with a point is no text", doubles, "a term is a table")
	logicPlanted(t, &ir.PlantDecimalOfADoubleUnasked, "no double is known to be a decimal", prices("3.25", "1.5"), unproven)
	logicPlanted(t, &ir.PlantDecimalByItsEnds, "any double between two is a decimal", prices("3.125", "1.5"), "")
	logicPlanted(t, &ir.PlantDecimalByDefaultADouble, "a decimal nothing holds is a double", kept, "12.3 is not a double")
	logicPlanted(t, &ir.PlantTruthsEqualOpaque, "an equality of truth values says nothing", truths, "does not follow")
}
