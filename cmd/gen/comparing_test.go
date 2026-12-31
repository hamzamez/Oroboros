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
	every := first + "export fn f() (Int) { assert (∀ a ∈ 0..9 : first(array { a, 0, 3 }) == (if a != 0 { a } else { 3 })); 1 }"
	const unmet = "does not establish its `ensure`"
	const all = "fn count(k ∈ Nat) (Int) { loop i = 0 { i >= k -> i; else -> again(i + 1) } }\nexport fn f(a ∈ 0..9) (r ∈ Int) ensure r == count(a) { a + 1 }"
	logicAsk(t, []logicCase{
		{"the first of two that is not 0", either, ""},
		{"the same of every one", every, ""},
		{"not of every one", strings.Replace(every, "{ 3 }))", "{ 2 }))", 1), "`assert`"},
		{"the second is not the first", of("b"), unmet},
		{"nor is it 1 where the first is 0", of("if a != 0 { a } else { 1 }"), unmet},
		{"nor is it 0 where the first is", of("a"), unmet},
		{"one round too many of a number not known", all, unmet},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &eval.PlantLoopNotOpened, "a claim over any loop is undecided", either, unmet)
	logicPlanted(t, &eval.PlantOpenedRoundLost, "a round that goes on is lost", every, "`assert`")
}

// A GUARD'S LOOP IS THE CLAIM'S: of the program's own values a claim's loop is not opened, for what a guard asked before the call is the loop (the merge check of 2026-12-30: next/split's join after its fits was refused where the table's length was known). And no
// loop with an effect is opened, whatever it speaks of.
func TestAGuardsLoopIsTheClaims(t *testing.T) {
	planted.Beside(t)
	const guarded = "fn all(t ∈ Array(0..9)) (Bool) { loop i = 0 { i >= len(t) -> true; t[i] > 5 -> again(i + 1); else -> false } }\n" +
		"fn sum(t ∈ Array(0..9)) (Int) where all(t) { len(t) }\nexport fn f(n ∈ 0..3) (Int) { t = array { n + 5, n + 6 }; if all(t) { sum(t) } else { 0 } }"
	const says = "use io\nfn say(n ∈ 0..9) (r ∈ Int) { loop i = 0 { i >= 2 -> n; else -> { io.print_int(i); again(i + 1) } } }\nexport fn main() { assert (∀ k ∈ 0..5 : say(k) == k); io.print_int(7) }"
	// a loop of known rounds in an arm, as the address of a page has: is it http, or https (goodask-2026-12-31)
	const inArm = "fn begins(t ∈ Array(0..9), w ∈ Array(0..9)) (Bool) { loop i = 0 { i >= len(w) -> true; i >= len(t) -> false; t[i] != w[i] -> false; else -> again(i + 1) } }\n" +
		"fn good(t ∈ Array(0..9)) (Bool) { a = if begins(t, array { 1, 2 }) { 2 } else if begins(t, array { 3 }) { 1 } else { 0 }; a > 0 }\n" +
		"fn ask(t ∈ Array(0..9)) (Int) where good(t) { len(t) }\nexport fn f(t ∈ Array(0..9), n ∈ 0..9) (Int) { if n > 0 && good(t) { ask(t) } else { 0 } }"
	const needs = "fn first(t ∈ Array(0..9), b ∈ Bool) (Int) where len(t) >= 2 { if b { loop i = 0 { i >= 2 -> 0; t[i] != 0 -> t[i]; else -> again(i + 1) } } else { 5 } }\n" +
		"fn five(t ∈ Array(0..9), b ∈ Bool) (Int) where len(t) >= 2 && first(t, b) == 5 { 1 }\n" +
		"export fn f(k ∈ 0..9, n ∈ 0..9) (Int) { t = array { k, n }; if k == 5 { five(t, n > 3) } else { 0 } }"
	logicAsk(t, []logicCase{
		{"asked before the call, its loop in an arm", inArm, ""},
		{"that one not asked", strings.Replace(inArm, "n > 0 && good(t)", "n > 0", 1), "good(t)"},
		{"proven by what a loop in an arm opens to", needs, ""},
		{"and not of another", strings.Replace(needs, "if k == 5", "if k == 6", 1), "first("},
		{"asked before the call", guarded, ""},
		{"not asked", strings.Replace(guarded, "if all(t) { sum(t) } else { 0 }", "sum(t)", 1), "all(t)"},
		{"a claim that prints", says, "is not decided"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &eval.PlantLoopOfTheProgramsOpened, "the claim's loop is opened and the guard's is not", guarded, "all(t)")
	logicPlantedTwo(t, &eval.PlantOpenedInAnArm, &ir.PlantArmsChoiceUnread, "what a loop opens to is said in its arm, and an arm is read as itself alone", inArm, "good(t)")
	logicPlanted(t, &eval.PlantEffectOpened, "a loop that prints is opened", says, "")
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

// A LOOP THAT DOES NOT END IS OPENED ONCE in the opening it stands in (the merge check of 2026-12-30: next/format's columns, three loops over texts of no known length, took 4 GB and did not end). The rounds are counted, for the answer is the same:
// the claim is proven by the loops' promises either way.
func TestALoopThatDoesNotEndIsOpenedOnce(t *testing.T) {
	planted.Beside(t)
	const src = "fn past(t ∈ Array(0..9), n ∈ Nat) (r ∈ Nat) { loop j = 0 { j >= len(t) -> 0; t[j] > n -> 1; else -> again(j + 1) } }\nfn deep(t ∈ Array(0..9)) (r ∈ Nat) { loop i = 0 { i >= len(t) -> i; past(t, i) == 1 -> i; else -> again(i + 1) } }\n" +
		"fn big(n ∈ Nat) (Int) where n >= 0 { n }\nexport fn f(t ∈ Array(0..9)) (Int) { assert big(deep(t)) >= 0; 1 }"
	rounds := func() int64 {
		was := eval.RoundsOpened.Get()
		if err := logicGen(t, src); err != nil {
			t.Errorf("a loop in a loop: %v", err)
		}
		return int64(eval.RoundsOpened.Get() - was)
	}
	n := rounds()
	if n < 130 || n > 650 { // 65 of the outer and 65 of the inner, each tried until it is seen not to end, for each claim that asks
		t.Errorf("%d rounds are opened, and two loops that do not end are 130 a claim", n)
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&eval.PlantEndlessLoopOpenedAgain}, func() {
		if m := rounds(); m < 5*n {
			t.Errorf("with a loop opened again in each round of the one around it, %d rounds are opened, and without %d", m, n)
		}
	})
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
	logicPlanted(t, &eval.PlantPointNoText, "a number with a point is no text", doubles, "a term is a record")
	logicPlanted(t, &ir.PlantDecimalOfADoubleUnasked, "no double is known to be a decimal", prices("3.25", "1.5"), unproven)
	logicPlanted(t, &ir.PlantDecimalByItsEnds, "any double between two is a decimal", prices("3.125", "1.5"), "")
	logicPlanted(t, &ir.PlantDecimalByDefaultADouble, "a decimal nothing holds is a double", kept, "12.3 is not a double")
	logicPlanted(t, &ir.PlantTruthsEqualOpaque, "an equality of truth values says nothing", truths, "does not follow")
}
