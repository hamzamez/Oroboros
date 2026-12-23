package gen

import (
	"github.com/hamzamez/oroboros/planted"
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

const leftSpec = "fn left(n ∈ Nat, k ∈ 1..) (Int) { if n < k { n } else { left(n - k, k) } }\n"
const manySpec = "fn many(n ∈ Nat, k ∈ 1..) (Int) { if n < k { 0 } else { many(n - k, k) + 1 } }\n"
const unasked = "export fn g(n ∈ 0..9) (Int) { n }"

// A SPEC'S EQUATION IS OF ITS SETS (ir/spec.go, Spec.In; sieve-2026-12-13): the descent that makes it define a function is proven in them alone, and past them it may be a
// contradiction. `many(n, 0) == many(n, 0) + 1` proved anything, a division by zero among it.
func TestASpecsEquationIsOfItsSets(t *testing.T) {
	planted.Beside(t)
	const zero = manySpec + "fn four(n ∈ Nat, k ∈ Nat) () ensure k > 0 || many(n, k) == 4 { }\n" +
		"fn three(n ∈ Nat, k ∈ Nat) () ensure k > 0 || many(n, k) == 3 { }\n" +
		"export fn f(n ∈ 0..9, k ∈ 0..9) (Int) { assert four(n, k); assert three(n, k); assert k > 0; 10 / k }"
	const tabled = "fn walk(t ∈ Array(1..), n ∈ Nat) (Int) { if n == 0 { 0 } else { walk(t, n - t[0]) + 1 } }\n"
	logicAsk(t, []logicCase{
		{"past a set, anything", zero, "the body does not establish its `ensure`"},
		{"at a constant past it", manySpec + "export fn f(n ∈ 0..9) (Int) { assert many(n, 0) == 7; n }", "does not follow"},
		{"where it may be past it", manySpec + "export fn f(n ∈ 0..9, k ∈ 0..9) (Int) { assert many(n, k) >= 0 || k > 0; n }", "does not follow"},
		{"below ℕ", "fn down(n ∈ Nat) (Int) { if n == 0 { 0 } else { down(n - 1) + 1 } }\nexport fn f(n ∈ 0..9) (Int) { assert down(0 - 1) == down(0 - 2) + 1; n }", "does not follow"},
		{"in its set by a test", manySpec + "export fn f(n ∈ 0..9, k ∈ 0..9) (Int) { if k > n { assert many(n, k) == 0; n } else { 0 } }", ""},
		{"in its set by a premise", manySpec + "fn a(n ∈ Nat, k ∈ Int) () where k > n ensure many(n, k) == 0 { }\n" + unasked, ""},
		{"a table out of its set", tabled + "export fn f(n ∈ 1..9) (Int) { t = alloc(array { 0, 0 }); assert walk(t, n) == 5; n }", "does not follow"},
	})
	logicPlanted(t, &ir.PlantSpecPastItsSets, "with the equation everywhere, a division by zero is proven away", zero, "")
}

// A PROOF MAY BE BY CASES OF WHAT NO MACHINE DECIDES, and a lemma used at a spec's value (eval/lemma.go, cases and terms): a lemma is never run.
func TestALemmaIsProvenByCases(t *testing.T) {
	planted.Beside(t)
	const at = "fn whole(n ∈ Nat, k ∈ 1..) () ensure n == many(n, k) * k + left(n, k) && many(n, k) >= 0 { if n >= k { assert whole(n - k, k) } }\n" +
		"fn times(q ∈ Nat, k ∈ 1..) () ensure left(q * k, k) == 0 { if q > 0 { assert times(q - 1, k); assert less(q * k, k) } }\n" +
		"fn less(n ∈ Nat, k ∈ 1..) () where n >= k ensure left(n, k) == left(n - k, k) { }\n"
	other := func(arg string) string {
		return leftSpec + manySpec + at + "fn other(n ∈ 1.., k ∈ 1..) () where left(n, k) == 0 ensure left(n, many(n, k)) == 0 { assert whole(n, k); assert many(n, k) >= 1; assert times(k, " + arg + ") }\n" + unasked
	}
	either := func(c string) string {
		return leftSpec + "fn a(t ∈ Array(Int), n ∈ Nat, k ∈ 1..) () where n <= len(t) ensure " + c + "\n" + unasked
	}
	round := leftSpec + "fn steps(n ∈ 1..9) (Int) { loop i = 0 { i >= n -> i; else -> { y = if left(i, 2) == 0 { 1 } else { 2 }; again(i + y) } } }\n" +
		"fn a(n ∈ 1..9) () ensure n > 0 { x = steps(n); assert x >= 0 }\n" + unasked
	logicAsk(t, []logicCase{
		{"a case of a spec", either("left(n, k) == 0 || left(n, k) != 0 { if left(n, k) == 0 { } else { } }"), ""},
		{"a case of every element", either("(∀ i ∈ 0..n - 1 : t[i] > 0) || (∃ i ∈ 0..n - 1 : t[i] <= 0) { if ∀ i ∈ 0..n - 1 : t[i] > 0 { } else { } }"), ""},
		{"one case is not both", either("left(n, k) == 0 { if left(n, k) == 0 { } else { } }"), "does not establish"},
		{"nor of every element", either("∀ i ∈ 0..n - 1 : t[i] > 0 { if ∀ i ∈ 0..n - 1 : t[i] > 0 { } else { } }"), "does not establish"},
		{"in a loop's round", round, "the claim is another at each round"},
		{"a program has no such choice", leftSpec + "export fn f(n ∈ 0..9) (Int) { if left(n, 2) == 0 { 1 } else { 2 } }", "it is never run"},
		{"a lemma at a spec's value", other("many(n, k)"), ""},
		{"at another", other("many(n, k) + 1"), "does not establish"},
	})
	logicPlanted(t, &eval.PlantCaseWithoutItsNegation, "with the second case unsaid", either("left(n, k) == 0 || left(n, k) != 0 && left(n, k) != 0 { if left(n, k) == 0 { } else { assert left(n, k) != 0 } }"), "does not follow")
	logicPlanted(t, &eval.PlantCaseInALoop, "with a loop's case taken", round, "")
}

// WHAT IS SAID OF A SPEC BEARS ON EVERY APPLICATION OF IT (ir/prove.go, touches): a premise of left(b, q) and a goal of left(b - q, q).
func TestAPremiseOfASpecIsOpened(t *testing.T) {
	planted.Beside(t)
	const src = leftSpec + "fn sum(a ∈ Nat, b ∈ Nat, q ∈ 1..) () where left(a, q) == 0 && left(b, q) == 0 ensure left(a + b, q) == 0\n" +
		"{ if b >= q { assert sum(a, b - q, q) } }\n" + unasked
	logicAsk(t, []logicCase{{"a premise of one application", src, ""}})
	logicPlanted(t, &ir.PlantSpecPremiseByValue, "with a premise taken by its value alone", src, "sum requires left(b, q) == 0")
}

// AN ARM OWES ITS OWN CLAIM (eval/join.go, sameArms): two arms that leave one value and owe different things were one, and the second's claim was owed by nobody.
func TestAnArmOwesItsOwnClaim(t *testing.T) {
	const asserts = "export fn f(x ∈ 0..9, c ∈ Bool) (Int) { if c { assert x >= 0; x } else { assert x > 5; x } }"
	const premises = "fn g(x ∈ 0..9) (Int) where x >= 0 { x }\nfn h(x ∈ 0..9) (Int) where x %s { x }\nexport fn f(x ∈ 0..9, c ∈ Bool) (Int) { if c { g(x) } else { h(x) } }"
	logicAsk(t, []logicCase{
		{"an assertion", asserts, "does not follow at its point: x > 5"},
		{"a call's premise", strings.Replace(premises, "%s", "> 5", 1), "h requires x > 5"},
		{"both true", strings.Replace(premises, "%s", "< 10", 1), ""},
	})
	logicPlanted(t, &eval.PlantArmsClaimsLost, "with an arm's claim lost, a false assertion is accepted", asserts, "")
	// and where both are proven, what they owed chooses nothing: the claims gone, the choice of one arm twice is that arm
	tests := func() int {
		out, err := genGo(t, strings.Replace(premises, "%s", "< 10", 1))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(out, "if ")
	}
	is := tests()
	ir.PlantAlikeArmsKept = true
	kept := tests()
	ir.PlantAlikeArmsKept = false
	if is != 0 || kept != 1 {
		t.Errorf("want no test left and one with the choice kept, got %d and %d", is, kept)
	}
}

// ERATOSTHENES' SIEVE, struck from p·p and stopped at √n, is proven: what it leaves is prime, and no prime is gone; and its classic mistakes are refused.
func TestTheSieveIsProven(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../../examples/logic/eratosthenes.oro")
	if err != nil {
		t.Fatal(err)
	}
	with := func(old, new string) string {
		if strings.Count(string(b), old) != 1 {
			t.Fatalf("%q is in the program %d times", old, strings.Count(string(b), old))
		}
		return strings.Replace(string(b), old, new, 1)
	}
	logicAsk(t, []logicCase{
		{"the sieve", string(b), ""},
		// of 101, where the square of 10 is left: of 100 it is no mistake, since p * p >= 99 only where p is 10
		{"stopping one early, which leaves a square", strings.Replace(with("p * p >= n ->", "p * p >= n - 1 ->"), "sieve(100)", "sieve(101)", 1), "after requires"},
		{"starting past the square", with("loop m = p * p\n", "loop m = p * p + p\n"), "does not hold on entry"},
		{"a multiple in two", with("again(m + p)", "again(m + p + p)"), "not kept by every `again`"},
		{"the bound itself", with("where i < p * p && p - 1 <= k && k < i", "where i <= p * p && p - 1 <= k && k < i"), "small requires"},
	})
}
