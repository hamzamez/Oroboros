package gen

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

const countSpec = "fn count(t ∈ Array(Int), n ∈ Nat, x ∈ Int) (Int) { if n == 0 { 0 } else { count(t, n - 1, x) + (if t[n - 1] == x { 1 } else { 0 }) } }\n"

// merged is one merge of a's two halves, whose result holds each x as often as a does: at each step one element goes over, and a count of b's first k is two of a's less a third.
const merged = countSpec + `fn merge(a ∈ Array(Int), mid ∈ Nat) (r ∈ Array(Int)) where mid <= len(a)
    ensure len(r) == len(a) && (∀ x ∈ Int : count(r, len(r), x) == count(a, len(a), x))
{
    n = len(a)
    var b := array { 0 : _ ∈ 0..n - 1 }
    loop i = 0, j = mid
        invariant 0 <= i && i <= mid && mid <= j && j <= n && len(b) == n &&
            (∀ x ∈ Int : count(b, i + (j - mid), x) == count(a, i, x) + count(a, j, x) - count(a, mid, x))
    {
        i < mid && j < n && a[j] < a[i] -> { b[i + (j - mid)] := a[j]; again(i, j + 1) }
        i < mid -> { b[i + (j - mid)] := a[i]; again(i + 1, j) }
        j < n -> { b[j] := a[j]; again(i, j + 1) }
        else -> b
    }
}
export fn f(t ∈ Array(0..9)) (Int) { len(merge(t, len(t) / 2)) }` // a middle neither half of which is empty: each arm is reached

// A SPEC READS BELOW ITS COUNT (ADR 0233; ir/spec.go): count(t, n, x) is of t's first n, read off its equation, so a store at n or past it changes no such count; and a ∀ over x is
// asked at each x a count is taken of. With both a merge is proven to lose nothing and make nothing. Each false merge is refused; and a count that reads at n has no such frame.
func TestASpecReadsBelowItsCount(t *testing.T) {
	planted.Beside(t)
	sub := func(a, b string) string {
		if strings.Count(merged, a) != 1 {
			t.Fatalf("%q is there %d times", a, strings.Count(merged, a))
		}
		return strings.Replace(merged, a, b, 1)
	}
	const no, kept = "merge, line 7: ", "a loop's invariant does not hold at every iteration"
	logicAsk(t, []logicCase{
		{"the merge", merged, ""},
		{"one element twice", sub("b[i + (j - mid)] := a[j]; again", "b[i + (j - mid)] := a[i]; again"), kept},
		{"one element lost", sub("b[j] := a[j]; again(i, j + 1)", "b[j] := 0; again(i, j + 1)"), kept},
		{"a count too many", sub("count(r, len(r), x) == count(a, len(a), x)", "count(r, len(r), x) == count(a, len(a), x) + 1"), no},
		{"a store below the count", countSpec + "export fn f(y ∈ 1..9) (Int) { var b := array { 0 : _ ∈ 0..3 }; b[0] := y; assert count(b, 4, 0) == 4; 1 }", "is false"},
	})
	logicPlanted(t, &ir.PlantSpecFrameless, "with no frame", merged, "does not")
	logicPlanted(t, &ir.PlantSpecUnmatched, "with no ∀ asked at a count's element", merged, "does not")
	seen := countSpec + `fn wrong(a ∈ Array(Int), b ∈ Array(Int), n ∈ Nat) () where n < len(a) && n < len(b) && (∀ k ∈ 0..n - 1 : a[k] == b[k]) ensure ∀ x ∈ Int : count(a, n + 1, x) == count(b, n + 1, x) {
    if n > 0 { assert wrong(a, b, n - 1) }
}
export fn f() (Int) { 1 }`
	logicAsk(t, []logicCase{{"alike below n, counted past it", seen, "wrong, line 3: "}})
	past := strings.Replace(countSpec, "if t[n - 1] == x", "if t[n] == x", 1) + `fn g(b ∈ Array(Int), k ∈ Nat) (r ∈ Array(Int)) where k < len(b) ensure len(r) == len(b) && (∀ x ∈ Int : count(r, k, x) == count(b, k, x)) {
    var c := b
    c[k] := 7
    c
}
export fn f(t ∈ Array(0..9)) (Int) where len(t) > 0 { len(g(t, 0)) }`
	logicAsk(t, []logicCase{{"a count that reads at n", past, "g, line 5: "}})
}

// EVERY STORE FOR ONE PAST THE COUNT IS A FALSE FRAME: b[0] := 1 in a table of zeros leaves one 0 of two, and the fault believes two.
func TestAStoreBelowTheCountIsSeen(t *testing.T) {
	planted.Beside(t)
	const src = countSpec + `export fn f(k ∈ 0..0) (Int) {
    var b := array { 0 : _ ∈ 0..1 }
    loop i = 0 invariant 0 <= i && i <= 1 && len(b) == 2 && count(b, 1, 0) == 1 - i { i >= 1 -> (); else -> { b[0] := 1; again(i + 1) } }
    1
}`
	const wrong = countSpec + `export fn f(k ∈ 0..0) (Int) {
    var b := array { 0 : _ ∈ 0..1 }
    loop i = 0 invariant 0 <= i && i <= 1 && len(b) == 2 && count(b, 1, 0) == 1 { i >= 1 -> (); else -> { b[0] := 1; again(i + 1) } }
    1
}`
	logicAsk(t, []logicCase{{"the count falls", src, ""}, {"the count stays", wrong, "invariant"}})
	logicPlanted(t, &ir.PlantSpecFrameWide, "with every store past the count", wrong, "")
}

// WHAT AN ARM SHOWED IS KNOWN WHERE ITS ANSWER IS (ir/prove.go's truth): the strongest postcondition of a choice, of one that answers a truth value too.
func TestWhatAnArmShowedIsKnown(t *testing.T) {
	src := func(last string) string {
		return countSpec + `fn alike(a ∈ Array(Int), b ∈ Array(Int), n ∈ Nat) () where n <= len(a) && n <= len(b) && (∀ k ∈ 0..n - 1 : a[k] == b[k]) ensure ∀ x ∈ Int : count(a, n, x) == count(b, n, x) {
    if n > 0 { assert alike(a, b, n - 1) }
}
fn same(a ∈ Array(Int), b ∈ Array(Int)) (r ∈ Bool) ensure r ⇒ (∀ x ∈ Int : count(a, len(a), x) == count(b, len(b), x)) {
    if len(a) != len(b) { false } else {
        k = loop k = 0 invariant 0 <= k && k <= len(a) && (∀ i ∈ 0..k - 1 : a[i] == b[i]) { k < len(a) && a[k] == b[k] -> again(k + 1); else -> k }
        assert alike(a, b, k)
        ` + last + `
    }
}
export fn f(a ∈ Array(0..9), b ∈ Array(0..9)) (Bool) { same(a, b) }`
	}
	logicAsk(t, []logicCase{{"alike to the end", src("k == len(a)"), ""}, {"alike but for the last", src("k + 1 >= len(a)"), "same, line 6: "}})
	ir.PlantExitsUnasked = true // asked at each exit, the claim is of the arm itself
	logicPlanted(t, &ir.PlantTruthArmsForgotten, "with a truth value's arms forgotten", src("k == len(a)"), "same, line 6: ")
	ir.PlantExitsUnasked = false
}

// A CLAIM'S TABLE IS NOT THE PROGRAM'S (ADR 0049, the logic never prints): sort.by promises a count of its table's elements, so a rule given it is a table to the claims at the
// call, and the body, proven already, reads the rule (eval/claim.go, ownRules). Given the claims' table, it made one and copied it.
func TestAClaimsTableIsNotTheProgramsOwn(t *testing.T) {
	const src = "use sort\nexport fn f(t ∈ Array(0..99)) (Array(Int)) where len(t) <= 1000 { sort.by(array { k : k ∈ 0..len(t)-1 }, fn(i, j) { t[i] - t[j] }) }\n"
	tables := func() int {
		out, err := genGo(t, src)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(out, "make([]")
	}
	own := tables()
	// with the claims' table given to the program, sort.places, which sorts a rule itself, is not proven, and the library says so first
	eval.PlantClaimsTableRun = true
	out, err := genGo(t, src)
	eval.PlantClaimsTableRun = false
	if given := strings.Count(out, "make([]"); own != 2 || err == nil && given <= own || err != nil && !strings.Contains(err.Error(), "sort.places") {
		t.Errorf("want the sort's two tables, got %d, and %d with the claims' given it, %v", own, given, err)
	}
}
