package gen

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// TWO ELEMENTS OF A RULE ARE TWO, AND A CHOICE IN IT IS KNOWN (ir/content.go, dependsOn and chosenAt; rules-2026-12-13): a table made by a rule is the rule at each index, its choices too. What is
// named by its text, a choice or a loop, has no place of its own and was read as the same at every index.
func TestTwoElementsOfARuleAreTwo(t *testing.T) {
	planted.Beside(t)
	of := func(rule, claim string) string {
		return "export fn f(a ∈ Array(0..999), k ∈ 0..999) (Int) where len(a) >= 2 {\n    n = len(a)\n    h = alloc(array { " + rule + " : i ∈ 0..n - 1 })\n    assert " + claim + "\n    len(h)\n}"
	}
	const no = "does not follow at its point"
	const past = "if a[i] > 5 { 1 } else { 0 }"
	logicAsk(t, []logicCase{
		{"two elements of a choice", of(past, "h[0] == h[1]"), no},
		{"of a loop", of("(loop j = 0, s = 0 { j >= i || j >= 5 -> s; else -> again(j + 1, s + 1) })", "h[0] == h[1]"), no},
		{"of an or", of("a[i] | 8", "h[0] == h[1]"), no},
		{"of a choice in a sum", of("2 * (if a[i] > 5 { i } else { 1 }) + a[i]", "h[0] == h[1]"), no},
		{"of what the index is not in", of("if k > 5 { k } else { 7 }", "h[0] == h[1]"), ""},
		{"a choice", of(past, "∀ i ∈ 0..n - 1 : h[i] == 1 ⇔ a[i] > 5"), ""},
		{"and another", of(past, "∀ i ∈ 0..n - 1 : h[i] == 1 ⇔ a[i] > 4"), no},
		{"the larger of two", of("if a[i] > k { a[i] } else { k }", "∀ i ∈ 0..n - 1 : h[i] >= a[i] && h[i] >= k"), ""},
		{"a choice in a choice", of("if a[i] < 10 { 0 } else if a[i] < 100 { 1 } else { 2 }", "∀ i ∈ 0..n - 1 : h[i] == 1 ⇔ a[i] >= 10 && a[i] < 100"), ""},
		{"by the index", of("if i == 0 { 0 } else { a[i - 1] }", "∀ i ∈ 1..n - 1 : h[i] == a[i - 1]"), ""},
	})
	// what is known of a choice where the rule comes to it is not known of every index
	const inner = "if a[i] > 5 { (if k > 3 { a[i] } else { 7 }) } else { 0 }"
	logicAsk(t, []logicCase{
		{"a choice under another's condition", of(inner, "a[0] == 2 ⇒ h[0] == 1"), no},
		{"one that is never come to", of("if k > 2000 { (if k == 6 { i } else { 0 + i }) } else { 3 - n }", "h[0] < h[1]"), "is false"},
	})
	logicPlanted(t, &ir.PlantChoiceBoundsEverywhere, "with its range said of every index", of("if k > 2000 { (if k == 6 { i } else { 0 + i }) } else { 3 - n }", "h[0] < h[1]"), "")
	logicPlanted(t, &ir.PlantPlacelessIsConstant, "with what has no place the same at every index", of(past, "h[0] == h[1]"), "")
	logicPlanted(t, &ir.PlantInstanceOfNoChoice, "with no choice instantiated", of(past, "∀ i ∈ 0..n - 1 : h[i] == 1 ⇔ a[i] > 5"), no)
}

// A RULE IN A CLAIM IS THE TABLE IT IS (eval/logic.go, ruled): a spec is applied to it, and nothing of it is emitted.
func TestASpecIsOfARule(t *testing.T) {
	t.Parallel()
	const most = sumSpec + "fn most(t ∈ Array(Int), n ∈ Nat, c ∈ Int) () where n <= len(t) && (∀ i ∈ 0..n - 1 : t[i] <= c) ensure sum(t, n) <= c * n { if n > 0 { assert most(t, n - 1, c) } }\n"
	digits := func(step, most_ string) string {
		return most + "export fn f(a ∈ Array(0..999)) (r ∈ Int) where len(a) <= 100 ensure r <= 900 {\n    n = len(a)\n    h = array { a[i] % 10 : i ∈ 0..n - 1 }\n" +
			"    loop i = 0, s = 0 invariant i <= n && s == sum(h, i) { i >= n -> { assert most(h, n, " + most_ + "); s } else -> again(i + 1, s + " + step + ") }\n}"
	}
	inEnsure := func(step string) string {
		return sumSpec + "fn total(t ∈ Array(0..999)) (r ∈ Int) where len(t) <= 100 ensure r == sum(array { t[i] % 10 : i ∈ 0..len(t) - 1 }, len(t)) {\n    h = array { t[i] % 10 : i ∈ 0..len(t) - 1 }\n" +
			"    loop i = 0, s = 0 invariant i <= len(t) && s == sum(h, i) { i >= len(t) -> s else -> again(i + 1, s + " + step + ") }\n}\nexport fn f(t ∈ Array(0..999)) (Int) where len(t) <= 100 { total(t) }"
	}
	logicAsk(t, []logicCase{
		{"a loop's invariant of a rule's sum", digits("h[i]", "9"), ""},
		{"a step of another rule", digits("a[i] % 9", "9"), "not kept by every `again`"},
		{"a bound too small", digits("h[i]", "8"), "most requires"},
		{"its ends in an `ensure`", inEnsure("h[i]"), ""},
		{"and another step", inEnsure("h[i] + 1"), "not kept by every `again`"},
		{"a segment", sumSpec + "export fn f(a ∈ Array(0..9)) (Int) where len(a) >= 3 { assert sum(a[1:len(a)], 1) == a[1]; 1 }", ""},
		{"over a name the claim quantifies", sumSpec + "export fn f(a ∈ Array(0..9)) (Int) { assert ∀ x ∈ 0..3 : sum(array { x : _ ∈ 0..1 }, 1) == x; 1 }", "another at each of its values"},
	})
	out, err := genGo(t, digits("h[i]", "9"))
	if err != nil || strings.Contains(out, "make(") || strings.Count(out, "for ") != 1 {
		t.Errorf("want one loop and no table, got %v\n%s", err, out)
	}
}

// A LOOP'S INVARIANT IS OF WHAT IS MADE BEFORE IT (ir/invariant.go, headed; rules-2026-12-13), and so is what it is computed from: t0's elements were said to be at most x mod 4, x a later loop's
// result over t0, and from that a 5 and a 7 were equal. Found by the search for false claims.
func TestAnInvariantIsOfWhatIsMadeBefore(t *testing.T) {
	src := func(claim string) string {
		return "export fn f(a ∈ Array(0..9), k ∈ 0..9) (Int) where len(a) >= 2 && len(a) <= 50 {\n    n = len(a)\n    t0 = { var w := array { 7 : i ∈ 0..n - 1 }; w }\n" +
			"    x = loop i = 0, s = 0 { i >= n -> s; else -> again(i + 1, t0[i] mod 3) }\n    t2 = { var w := array { (x mod 4) : i ∈ 0..n - 1 }; w[1] := 5; w }\n    assert " + claim + "\n    n\n}"
	}
	logicAsk(t, []logicCase{{"a 5 and a 7", src("t2[1] == t0[1]"), "t2(1) == t0(1)"}, {"each", src("t0[1] == 7 && t2[1] == 5"), ""}})
	logicPlanted(t, &ir.PlantHeadedOfLater, "with an invariant of what is made after its loop, whose making is still not known there", src("t2[1] == t0[1]"), "is false")
	ir.PlantLaterKnown = true
	defer func() { ir.PlantLaterKnown = false }()
	logicPlanted(t, &ir.PlantHeadedOfLater, "and where it is", src("t2[1] == t0[1]"), "")
}
