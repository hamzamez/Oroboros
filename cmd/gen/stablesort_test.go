package gen

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE MADE BY A RULE IS THE RULE (stablesort-2026-12-13): alloc(f)(i) = f(i), whatever is in f, since substitution passes through every operation. It stopped at a sum, so
// `alloc(array { a[i] % 10 : … })` was a table of which nothing was known. THE PLANTED FAULT stops it there; a rule's neighbour is refused.
func TestATableMadeByARuleIsTheRule(t *testing.T) {
	ask := func(rule, is string) error {
		_, err := onGo(t, "export fn f(a ∈ Array(0..999)) (Int) {\n    n = len(a)\n    h = alloc(array { "+rule+" : i ∈ 0..n - 1 })\n    assert ∀ i ∈ 0..n - 1 : h[i] == "+is+"\n    len(h)\n}\n")
		return err
	}
	for _, r := range []string{"a[i] + 1", "a[i] / 10", "a[i] % 10", "a[i] / 10 % 10", "(a[i] + i) / 7"} {
		if err := ask(r, r); err != nil {
			t.Errorf("a table of %s: %v", r, err)
		}
	}
	for r, is := range map[string]string{"a[i] / 10 % 10": "a[i] / 10 % 11", "a[i] % 10": "a[i]", "(a[i] + i) / 7": "a[i] / 7"} {
		if err := ask(r, is); err == nil || !strings.Contains(err.Error(), "does not follow") {
			t.Errorf("a table of %s said to be of %s: %v; want it refused", r, is, err)
		}
	}
	ir.PlantInstanceOfSumsAlone = true
	defer func() { ir.PlantInstanceOfSumsAlone = false }()
	if ask("a[i] / 10", "a[i] / 10") == nil {
		t.Error("planted: a quotient's instance is known still")
	}
}

// A TABLE OF A FUNCTION OF CASES IS THE FUNCTION'S, however many they are (chosenAt): of three it was and of four not.
func TestATableOfAFunctionOfManyCases(t *testing.T) {
	planted.Beside(t)
	src := func(n int, off int) string {
		cases, says := "", ""
		for k := range n {
			cases += fmt.Sprintf("l < %d -> %d; ", 10*(k+1), k+1)
			is := k + 1
			if k == n-1 {
				is += off
			}
			says += fmt.Sprintf("(%d <= l && l < %d ⇒ d == %d) && ", 10*k, 10*(k+1), is)
		}
		return fmt.Sprintf("fn f(l ∈ 0..255) (d ∈ 0..99) { case { %selse -> 99 } }\n", cases) +
			fmt.Sprintf("export fn g(x ∈ 0..255) (Int) {\n    t = alloc(array { f(l) : l ∈ 0..255 })\n    assert ∀ l ∈ 0..255 : { d = t[l]; %s(l >= %d ⇒ d == 99) }\n    t[x]\n}\n", says, 10*n)
	}
	for _, n := range []int{2, 3, 4, 9} {
		if _, err := onGo(t, src(n, 0)); err != nil {
			t.Errorf("%d cases: %v", n, err)
		}
		if _, err := onGo(t, src(n, 1)); err == nil || !strings.Contains(err.Error(), "`assert`") {
			t.Errorf("%d cases, the last said to be one more: %v; want it refused", n, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantInnerChoiceApart = true
	defer func() { ir.PlantInnerChoiceApart = false }()
	if _, err := onGo(t, src(9, 0)); err == nil {
		t.Error("planted: with each case reached apart, a table of nine is known still")
	}
}

// AN ASSERTION STANDS BEFORE A JUMP, the statement before it (ADR 0236 item 3): a claim is a statement since ADR 0203, and it was refused there as long as it was a mark about the rest of its
// block. AND IT PROVES NOTHING OF ITSELF: told to the intervals as a fact of the value, which has no beginning, `assert i == 5` was known before its own proof and was it, so any claim that
// compares passed. What the intervals are told is a new name's (the next test).
func TestAnAssertionStandsBeforeAJump(t *testing.T) {
	t.Parallel()
	src := func(say string) string {
		return "fn half(n ∈ Nat) (Int) { if n == 0 { 0 } else { half(n - 1) + (if n % 2 == 0 { 1 } else { 0 }) } }\n" +
			"export fn f(a ∈ Array(Int)) (Int) {\n    loop i = 0, m = 0 invariant 0 <= i && i <= len(a) && m == half(i) {\n        i >= len(a) -> m\n" +
			"        (i + 1) % 2 == 0 -> { assert " + say + "; again(i + 1, m + 1) }\n        else -> again(i + 1, m)\n    }\n}\n"
	}
	for _, say := range []string{"i < len(a)", "0 <= i && i % 2 == 1"} {
		if _, err := onGo(t, src(say)); err != nil {
			t.Errorf("%s: %v", say, err)
		}
	}
	for _, say := range []string{"m < i - 1", "i == 5", "i < len(a) - 1", "m >= 1"} {
		if _, err := onGo(t, src(say)); err == nil || !strings.Contains(err.Error(), "`assert`") {
			t.Errorf("%s is false at some round: %v; want it refused", say, err)
		}
	}
}

// A CLAIMED BINDER'S COMPUTED END IS KNOWN (ADR 0236 item 4): `at ∈ 0..n - 1 = m` is a name of m, and from there on the intervals know it below n, so `at + 1` fits the word where what proves
// m < n is the logic's alone. A constant end was known and a computed one not. THE PLANTED FAULT knows none.
func TestABindersComputedEndIsKnown(t *testing.T) {
	src := func(result string) string {
		return "export fn f(n ∈ 1..9, m ∈ 0..100) (" + result + ") where m < n {\n    at ∈ 0..n - 1 = m\n    at\n}\n"
	}
	if _, err := onGo(t, src("0..8")); err != nil {
		t.Errorf("at ∈ 0..n - 1, n at most 9: %v", err)
	}
	if _, err := onGo(t, src("0..7")); err == nil || !strings.Contains(err.Error(), "its result is [0, 8]") {
		t.Errorf("at may be 8: %v; want 0..7 refused", err)
	}
	if _, err := onGo(t, strings.Replace(src("0..8"), " where m < n", "", 1)); err == nil || !strings.Contains(err.Error(), "the claim at ∈ 0..n - 1 is not proven") {
		t.Errorf("with nothing known of m: %v; want the claim refused", err)
	}
	// what a table says of its elements is the logic's alone, and one more than a word's last is past the word (the radix sort, whose witness this was, has tables of a known length since 2027-01-01, and needs it no more)
	const entry = "export fn f(t ∈ Array(0..2^63 - 1), i ∈ 0..99) (1..100) where i < len(t) && len(t) <= 100 && (∀ k ∈ 0..len(t) - 1 : t[k] < len(t)) {\n    at ∈ 0..len(t) - 1 = t[i]\n    at + 1\n}\n"
	if _, err := onGo(t, entry); err != nil {
		t.Errorf("one more than an entry below the table's length: %v", err)
	}
	eval.PlantComputedEndUnread = true
	defer func() { eval.PlantComputedEndUnread = false }()
	if _, err := onGo(t, entry); err == nil || !strings.Contains(err.Error(), "word") {
		t.Errorf("planted: %v; want the sum past the word", err)
	}
}

// RADIX SORT IS PROVEN, AND ITS MISTAKES ARE NOT (examples/logic/cards.oro): a run keeps the order of the cards of one pocket, so the last column goes first. Each mistake is one a
// programmer makes: the first column first, a column forgotten, a pocket picked up from the back, a pocket never read.
func TestARadixSortIsProven(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("proves five programs")
	}
	b, err := os.ReadFile("../../examples/logic/cards.oro")
	if err != nil {
		t.Fatal(err)
	}
	src := strings.ReplaceAll(string(b), "\r\n", "\n")
	if _, err := onGo(t, src); err != nil {
		t.Fatal(err)
	}
	for what, put := range map[string][]string{ // the reason first
		"the first column first": {"run requires ∀ p ∈ 0..len(a) - 1", "fn(x) { x % 10 }, fn(x) { 0 })\n    tens", "fn(x) { x / 100 }, fn(x) { 0 })\n    tens"},
		"a column forgotten":     {"sorted, line 95: the body does not establish its `ensure`", "all = run(tens, fn(x) { x / 100 }, fn(x) { x % 100 })", "all = tens"},
		"a pocket from the back": {"a loop's invariant does not hold at every iteration", "h[i] == v -> {", "h[n - 1 - i] == v -> {", "b[at] := a[i]", "b[at] := a[n - 1 - i]"},
		"nine pockets":           {"run, line 50: the body does not establish its `ensure`", "v > 9 -> b", "v > 8 -> b"},
	} {
		s, why := src, put[0]
		for i := 1; i < len(put); i += 2 {
			if !strings.Contains(s, put[i]) {
				t.Fatalf("%s: %q is not in the program", what, put[i])
			}
			s = strings.Replace(s, put[i], put[i+1], 1)
		}
		if _, err := onGo(t, s); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v, want %q", what, err, why)
		}
	}
}

// THE POSITIONS OF A SORTED TABLE KEEP TIES AS THEY STOOD (ADR 0236): compared by c and then by themselves, positions have no ties, so stability is `by`'s promise of another table. Ties turned
// round, and no rule for them, are refused.
func TestASortsPositionsKeepTies(t *testing.T) {
	t.Parallel()
	src := func(tie string) string {
		return "use sort\nuse order\nfn places(t ∈ Array(Int), c ∈ order.Preorder(elems(t))) (p ∈ Array(Int))\n" +
			"    ensure len(p) == len(t) && (∀ i ∈ 0..len(p) - 1 : 0 <= p[i] && p[i] < len(t)) &&\n" +
			"        (∀ i ∈ 0..len(p) - 1 : ∀ j ∈ 0..len(p) - 1 : i <= j ⇒ c(t[p[i]], t[p[j]]) < 0 || c(t[p[i]], t[p[j]]) == 0 && p[i] <= p[j])\n" +
			"{\n    sort.by(array { k : k ∈ 0..len(t) - 1 }, fn(i, j) { d = c(t[i], t[j]); if d != 0 { d } else { " + tie + " } })\n}\n" +
			"export fn f(t ∈ Array(0..99)) (Int) { len(places(t, fn(x, y) { x % 10 - y % 10 })) }\n"
	}
	if _, err := onGo(t, src("i - j")); err != nil {
		t.Errorf("ties by position: %v", err)
	}
	for _, tie := range []string{"j - i", "0"} {
		if _, err := onGo(t, src(tie)); err == nil {
			t.Errorf("ties by %s: accepted", tie)
		}
	}
	const use = "use sort\nexport fn f(t ∈ Array(0..99)) (Int) {\n    p = sort.places(t, fn(x, y) { x % 10 - y % 10 })\n" +
		"    assert ∀ i ∈ 0..len(p) - 1 : ∀ j ∈ 0..len(p) - 1 : i <= j && t[p[i]] % 10 == t[p[j]] % 10 ⇒ p[i] <= p[j]\n    len(p)\n}\n"
	if _, err := onGo(t, use); err != nil {
		t.Errorf("a caller told its ties stand: %v", err)
	}
}

// AN ORDER'S NUMBERS TURN ROUND WITH ITS ARGUMENTS, and not its signs alone (ir/rank.go): c(v, u) is −c(u, v) where the order's law says so. A theorem is proven of every order, and of none it is given.
func TestAnOrdersNumbersTurnRound(t *testing.T) {
	planted.Beside(t)
	const of = `use order
fn turns(t ∈ Array(Int), c ∈ order.Preorder(elems(t)), n ∈ Nat) () where len(t) > 1 ensure c(t[0], t[1]) == -c(t[1], t[0]) { assert n == n }
export fn g(t ∈ Array(Int)) (Int) where len(t) > 1 { assert turns(t, fn(x, y) { x - y }, 0); 0 }`
	logicAsk(t, []logicCase{
		{"the turned number", of, ""},
		{"of texts", strings.NewReplacer("Array(Int)", "Array(String)", "x - y", "order.compare_strings(x, y)").Replace(of), ""},
		{"another number", strings.Replace(of, "== -c(t[1], t[0])", "== 1 - c(t[1], t[0])", 1), "turns"},
	})
	if !planted.Due(t) {
		return
	}
	ir.PlantTurnedForgotten = true
	err := logicGen(t, of)
	ir.PlantTurnedForgotten = false
	if err == nil {
		t.Error("an order known by its signs alone: its numbers turn round all the same")
	}
}

// AN ENTRY A CLAIM READS IS THE PROGRAM'S (eval/element.go, entryRun): a call of it in a claim has the promise of the function, as the same call of `a = t[i]` had. Its index is owed as any read's.
func TestAnEntryInAClaimIsRead(t *testing.T) {
	planted.Beside(t)
	of := func(claim string) string {
		return "use order\nexport fn f(t ∈ Array(String)) (Int) {\n    assert " + claim + "\n    0\n}"
	}
	each := func(end, claim string) string { return of("∀ i ∈ 0..len(t) - " + end + " : " + claim) }
	const same = "order.compare_strings(t[i], t[i]) <= 0"
	logicAsk(t, []logicCase{
		{"an entry beside itself", each("1", same), ""},
		{"the one after it", each("2", "order.compare_strings(t[i + 1], t[i + 1]) == 0"), ""},
		{"two, turned round", each("1", "∀ j ∈ 0..len(t) - 1 : order.compare_strings(t[i], t[j]) == 0 - order.compare_strings(t[j], t[i])"), ""},
		{"what is false", each("1", "order.compare_strings(t[i], t[i]) < 0"), "does not follow"},
		{"what is not so of any two", each("1", "∀ j ∈ 0..len(t) - 1 : order.compare_strings(t[i], t[j]) <= 0"), "does not follow"},
		{"past the table", each("0", same), "t[i] is an indexing"},
	})
	logicPlanted(t, &eval.PlantEntryInClaimUnrun, "the entry a term", each("1", same), "does not follow")
}

// A NAME IN A PRODUCT IS WHAT IT NAMES (multiplied): p·r of an r that is -s and an a that is -p was no product of theirs.
func TestANameInAProductIsWhatItNames(t *testing.T) {
	planted.Beside(t)
	src := func(where, says, gives string) string {
		return "fn g(p ∈ Int, a ∈ Int, s ∈ Int) (r ∈ Int) where " + where + " ensure " + says + " { " + gives + " }\nexport fn f(p ∈ 0..9) (Int) { g(p, -p, 3) }"
	}
	const no = "does not establish its `ensure`"
	logicAsk(t, []logicCase{
		{"a is -p", src("a == -p", "p * r == a * s", "-s"), ""},
		{"a and p are opposite", src("a + p == 0", "p * r == a * s", "-s"), ""},
		{"by a sum", src("a == -p", "p * r + a == a * s", "1 - s"), ""},
		{"the other sign", src("a == -p", "p * r == a * s", "s"), no},
		{"one more", src("a == -p", "p * r == a * s", "1 - s"), no},
		{"where it is so on one way alone", src("a == -p || s == 1", "p * r == a * s", "-s"), no},
	})
	logicPlanted(t, &ir.PlantNameInAProduct, "with no equation multiplied", src("a == -p", "p * r == a * s", "-s"), no)
}
