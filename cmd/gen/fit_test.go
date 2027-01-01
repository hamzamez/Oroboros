package gen

import (
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/presburger"
)

// A FIT IS A CLAIM (ir/fit.go, ADR 0239): an operation no interval places in a word is asked of the prover, which knows how its terms are related. Every order of a sum whose value is proven small is a word's.
func TestAFitIsAClaim(t *testing.T) {
	sum := func(e string) string {
		return "export fn f(a ∈ 0..2^63-1, b ∈ 0..2^63-1, c ∈ 0..2^63-1) (0..1000) where a + b - c <= 1000 && a + b - c >= 0 { " + e + " }"
	}
	const big = "export fn f(q ∈ 0..2) (Int) { (q + 1) * 10^15 * 10^15 }"
	for _, target := range []string{"go", "windows"} {
		for _, e := range []string{"a + b - c", "a - c + b", "b - c + a", "0 - c + a + b", "0 - c + b + a"} {
			if h, err := heldBy(t, target, sum(e)); h != inWords {
				t.Errorf("%s on %s: held %v, %v", e, target, h, err)
			}
		}
		if _, err := heldBy(t, target, sum("a - c + b + 1")); err == nil {
			t.Errorf("a sum one past its bound is accepted on %s", target)
		}
		if h, err := heldBy(t, target, big); h != inAnySize {
			t.Errorf("(q + 1) * 10^30 on %s: held %v, %v", target, h, err)
		}
		if target != "go" { // a fault makes every step of windows' library again
			continue
		}
		ir.PlantFitUnasked = true
		_, err := heldBy(t, target, sum("a - c + b"))
		ir.PlantFitUnasked = false
		if err == nil || !strings.Contains(err.Error(), "cannot be proven to stay inside the word") {
			t.Errorf("with no fit asked a - c + b is to be refused on %s, got %v", target, err)
		}
		// A QUESTION STATES NOTHING: that 10^15·10^15 is in a word is asked, and is false; taken as known by the next question, it put 3·10^30 in a word
		// A run says no to it before it is stated (runFirst), so the fault is seen with that off.
		ir.PlantQuestionBelieved = true
		ir.PlantQuestionUnrun = true
		h, err := heldBy(t, target, big)
		ir.PlantQuestionBelieved = false
		ir.PlantQuestionUnrun = false
		if h == inAnySize {
			t.Errorf("with a question believed (q + 1) * 10^30 is to be held wrongly on %s, got %v, %v", target, h, err)
		}
	}
}

// A DIGIT OF A LONG DIVISION IS A DIGIT: (r·B + d) / k < B where r < k and d < B, by the quotient's law, and r < k since every turn gives r a remainder by k. The prover finds both.
func TestADigitOfALongDivisionIsADigit(t *testing.T) {
	planted.Beside(t)
	src := func(b, k string) string {
		return "export fn f(t ∈ Array(0..2^64-1), k ∈ " + k + ") (Int) {\n    loop i = len(t) - 1, r = 0 {\n        i < 0 -> r\n        else -> { cur = r * 2^64 + t[i]; assert cur / k <= " + b + "; again(i - 1, cur % k) }\n    }\n}"
	}
	const no = "does not follow at its point"
	logicAsk(t, []logicCase{
		{"a digit", src("2^64 - 1", "1..2^28-1"), ""},
		{"by any word", src("2^64 - 1", "1..2^63-1"), ""},
		{"less than a digit", src("2^64 - 2", "1..2^28-1"), no},
	})
	logicPlanted(t, &ir.PlantQuotientUnbounded, "with the quotient's law unread", src("2^64 - 1", "1..2^28-1"), no)
	logicPlanted(t, &ir.PlantRemainderUnproposed, "with no remainder's bound proposed", src("2^64 - 1", "1..2^28-1"), no)
}

// A LIBRARY'S FACTS GO WITH ITS COPY (ir/fit.go, carry): windows divides an integer of any size by a word by a step of its library, and where the word is a loop's variable the program's own facts do not prove it.
func TestALibrarysFactsGoWithItsCopy(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nfn f(n ∈ 0..12, k ∈ 1..9) (Int) { loop i = 0, b = 10^40 { i >= n -> b; else -> again(i + 1, b / k) } }\n" +
		"export fn main() () { loop q = 0 { q >= 3 -> (); else -> { io.print_int(f(q, q + 1)); again(q + 1) } } }"
	if _, err := genWin(t, src); err != nil {
		t.Fatal(err)
	}
	if planted.Due(t) {
		ir.PlantLibraryFactsLeft = true
		_, err := genWin(t, src)
		ir.PlantLibraryFactsLeft = false
		if err == nil || !strings.Contains(err.Error(), "cannot be proven to stay inside the word") {
			t.Errorf("with its facts left behind the library's division is to be refused where it is copied, got %v", err)
		}
	}
}

// A TEST'S NAME IS ITS VALUE (ir/names.go): what a value is held in does not change where an arm reads it by the name its test gave. Read as another value, a product of two words tested and then divided was an integer of any size.
func TestATestsNameIsItsValue(t *testing.T) {
	src := func(body string) string {
		return "export fn f(a ∈ 0..2^62, b ∈ 0..2^62) (0..2^62) { " + body + " }"
	}
	const named = "x = a * b; if x > 2^40 { x / 2^62 } else { 1 }"
	for _, body := range []string{named, "x = a * b; if x > 2^40 { if x < 2^100 { x / 2^62 } else { 2 } } else { 1 }", "x = a * b; y = if x > 2^40 { x } else { 2^40 }; y / 2^62"} {
		for _, target := range []string{"go", "windows"} {
			if h, err := heldBy(t, target, src(body)); h != inTwoWords {
				t.Errorf("%s on %s: held %v, %v", body, target, h, err)
			}
		}
	}
	// and a set said of it chooses nothing
	const said = "export fn f(c ∈ 0..2^63-1) (-999..999) { x ∈ Int = 1000 + c; x % 1000 }"
	for _, target := range []string{"go", "windows"} {
		if h, err := heldBy(t, target, said); h != inWords {
			t.Errorf("a set said of a word on %s: held %v, %v", target, h, err)
		}
	}
	ir.PlantAscriptionDemands = true
	if h, _ := heldBy(t, "go", said); h == inWords {
		t.Error("with a claim's set demanded the word is to be an integer of any size")
	}
	ir.PlantAscriptionDemands = false
	ir.PlantNameIsAValue = true
	h, err := heldBy(t, "go", src(named))
	ir.PlantNameIsAValue = false
	if h <= inTwoWords {
		t.Errorf("with a name read as another value the product is to be held past two words, or refused, got %v, %v", h, err)
	}
}

// A FIT IS OWED WHERE A VALUE IS READ (ir/demand.go): what lies between is the ring's, computed in the word whatever its size, where the value it ends in is proven in the word. Read by a quotient, a comparison or another thing than the ring, it is the integer that is asked for.
func TestAFitIsOwedWhereAValueIsRead(t *testing.T) {
	src := func(set, body string) string {
		return "export fn f(x ∈ 0..2^63-1, y ∈ 0..2^63-1) (" + set + ") { " + body + " }"
	}
	for _, target := range []string{"go", "windows"} {
		for _, c := range []struct {
			set, body string
			want      held
		}{
			{"0..1", "x * y - x * y + 1", inWords},
			{"0..1", "(x + y) * (x + y) - x * x - 2 * x * y - y * y + 1", inWords},
			{"0..7000", "7 * x + 7 * (1000 - x)", inWords},
			{"Int", "(x * y) / 2^63", inTwoWords},
			{"Bool", "x * y - x < 7", inTwoWords},
			{"0..1", "x * y * y - x * y + 1", refused}, // which is none
		} {
			if h, err := heldBy(t, target, src(c.set, c.body)); h != c.want {
				t.Errorf("%s on %s: held %v and want %v, %v", c.body, target, h, c.want, err)
			}
		}
	}
	ir.PlantRingUnread = true
	h, _ := heldBy(t, "go", src("0..1", "x * y - x * y + 1"))
	ir.PlantRingUnread = false
	if h == inWords {
		t.Error("with the ring unread x * y is to be held past a word")
	}
	// through a choice, a loop's variable and a name
	for what, src := range map[string]string{
		"a choice": "export fn f(a ∈ 0..2^62, c ∈ 0..2^63-1) (Bool) { x = if a < c { a + 3 * c } else { 3 * c + a }; x - 3 * c < 1000 }",
		"a loop":   "export fn f(a ∈ 0..2^63-1, n ∈ 0..9) (0..9) { s = loop i = 0, s = 3 * a { i >= n -> s; else -> again(i + 1, s + 1) }; s - 3 * a }",
	} {
		if h, err := heldBy(t, "go", src); h != inWords {
			t.Errorf("%s: held %v, %v", what, h, err)
		}
		ir.PlantRingNoJoins = true
		h, _ := heldBy(t, "go", src)
		ir.PlantRingNoJoins = false
		if h == inWords {
			t.Errorf("%s: with no join of residues it is to be held past a word", what)
		}
	}
	// what was known of the rest by unfolding the term is carried through the rewrite
	const rest = "export fn f(a ∈ 0..2^63-1, b ∈ 0..1000) (-2000..0) { 0 - b - a + a - b }"
	if h, err := heldBy(t, "go", rest); h != inWords {
		t.Errorf("0 - b - a + a - b: held %v, %v", h, err)
	}
	ir.PlantRingForgets = true
	h, _ = heldBy(t, "go", rest)
	ir.PlantRingForgets = false
	if h == inWords {
		t.Error("with what was known left behind the last of it is to be held past a word")
	}
}

// A QUESTION IS LEFT where the simplex does not answer it (ir/prove.go, proveWith): a cube's identity asks of twelve products past 2^120, and each was given the Omega test's whole budget, a minute of it.
func TestAQuestionIsLeft(t *testing.T) {
	const cube = "export fn h(x ∈ 0..2^40, y ∈ 0..2^40) (0..2^41) { (x + y) * (x + y) * (x + y) - x * x * x - y * y * y - 3 * x * y * (x + y) + x + y }"
	// every question, to either decision; and the rule alone, with no round ended by a model: since quicksat-2026-12-15 a model ends this cube's every round, pursued or left
	asked := func() int { return presburger.ExactN.Get() + presburger.QuickN.Get() }
	ir.PlantModelUnbelieved = true
	defer func() { ir.PlantModelUnbelieved = false }()
	t0, n := time.Now(), asked()
	// the twelve pursued are twelve minutes; a loaded machine takes 40 s for what a quiet one does in 5 (2026-12-26), so the limit is far from both
	if h, err := heldBy(t, "go", cube); h != inWords || time.Since(t0) > 3*time.Minute {
		t.Errorf("held %v after %v, %v", h, time.Since(t0), err)
	}
	left := asked() - n
	if !planted.Due(t) {
		return
	}
	steps, rows := presburger.DecisionBudget, presburger.RowBudget
	presburger.DecisionBudget, presburger.RowBudget, n = 200, 2000, asked() // small, or it is the minute
	ir.PlantQuestionPursued = true
	_, _ = heldBy(t, "go", cube)
	ir.PlantQuestionPursued = false
	presburger.DecisionBudget, presburger.RowBudget = steps, rows
	if pursued := asked() - n; pursued <= left {
		t.Errorf("%d questions asked, and %d with every one pursued: want more", left, pursued)
	}
}

// WHAT A LOOP ENDED WITH IS KNOWN WHERE IT WAS COME TO (ir/content.go, joined): a table from either arm of a choice, and a claim of it and of something else. What the other arm's loop kept true is no fact of this one. Accepted from 2026-12-01, with the division
// after it by what may be 0; found by running what the library's fits were proven from (reached-2026-12-14).
func TestALoopNotComeToSaysNothing(t *testing.T) {
	planted.Beside(t)
	src := func(claim string) string {
		return "export fn f(n ∈ 1..9, q ∈ 0..9) (Int) {\n    t = if q > 5 { var w := array { 0 : _ ∈ 0..n-1 }; loop i = 0 invariant i < q { i >= n || i >= 5 -> (); else -> { w[i] := i; again(i + 1) } }; w } else { alloc(array { 0 : _ ∈ 0..n-1 }) }\n" +
			"    assert " + claim + "\n    10 / (q + 1)\n}"
	}
	logicAsk(t, []logicCase{
		{"of what the loop was beside", src("t[0] < 0 || q > 0"), "does not follow at its point"},
		{"where the loop was", src("q > 5 || t[0] == 0"), ""},
		{"of either arm", src("t[0] >= 0"), ""},
	})
	logicPlanted(t, &ir.PlantJoinAnywhere, "with a loop's end known anywhere", src("t[0] < 0 || q > 0"), "")
}

// WHAT A TABLE HOLDS IS KNOWN WHERE IT WAS MADE (ir/content.go, where): the loop of the arm not taken kept its table's elements above 5 and below a length, which no table's are anywhere else, and from the two anything followed (holds-2026-12-14).
func TestATableNotMadeSaysNothing(t *testing.T) {
	planted.Beside(t)
	src := func(claim string) string {
		return "export fn f(a ∈ Array(0..9), k ∈ 0..9) (Int) where len(a) >= 2 && len(a) <= 50 {\n    n = len(a)\n    t = if k < k { var w := array { 0 : _ ∈ 0..n - 1 }; loop i = 0 invariant k < k { i >= n -> (); else -> { w[i] := 1; again(i + 1) } }; w } else { alloc(array { n : i ∈ 0..n - 1 }) }\n" +
			"    assert " + claim + "\n    n\n}"
	}
	logicAsk(t, []logicCase{
		{"of a table not made", src("t[0] >= 6"), "does not follow at its point"},
		{"of the one that was", src("t[0] >= 2"), ""},
	})
	logicPlanted(t, &ir.PlantTableAnywhere, "with what a table holds known anywhere", src("t[0] >= 6"), "")
}

// AN ASSUMPTION HOLDS WHERE IT IS (ir/holds.go): an invariant of a loop in one arm says nothing of the other, nor of what is after. Taken for known everywhere, p was below 1000 and p · p · 4 a word's: an accepted program, with no false claim in it, that answered 1 for 2^40 (holds-2026-12-14).
func TestAnAssumptionHoldsWhereItIs(t *testing.T) {
	const squares = "export fn f(p ∈ 0..2^40) (Int) {\n    y = if p / 2 >= 500 { 1 } else { loop i = 0 invariant p / 2 < 500 { i >= 3 -> i; else -> again(i + 1) } }\n    p * p * 4 + y\n}"
	for _, target := range []string{"go", "windows", "browser"} {
		if h, err := heldBy(t, target, squares); err != nil || h == inWords {
			t.Errorf("%s: a square of 2^40 held in words, or refused: %v, %v", target, h, err)
		}
	}
	ir.PlantAssumptionStays = true
	h, err := heldBy(t, "go", squares)
	ir.PlantAssumptionStays = false
	// the word it is given is refused since by the last decision, which asks each product again
	if seen := err == nil && h == inWords || err != nil && strings.Contains(err.Error(), "cannot be proven to stay inside the word"); !seen {
		t.Errorf("with an assumption known everywhere, the square is to be a word's: %v, %v", h, err)
	}
	src := func(claim string) string {
		return "export fn f(p ∈ -5..5) (Int) {\n    y = if p / 2 >= 0 { 9 } else { loop i = 0 invariant p / 2 < 0 { i >= 3 -> (); else -> again(i + 1) }; p }\n    assert " + claim + "\n    y\n}"
	}
	logicAsk(t, []logicCase{
		{"past the arm", src("p < 0"), "does not follow at its point"},
		{"of what the arm gave", src("y == 9 || y < 0"), ""},
	})
	logicPlanted(t, &ir.PlantAssumptionStays, "past the arm, with it known everywhere", src("p < 0"), "")
}

// AN INVARIANT IS NOT ITS OWN ENTRY (ir/holds.go, ends): assumed at the head, `i == n` made an n of 0..1000 the 0 that i begins at, and so was proven on entry, and t[n] read past a table of five. Found by changing one relation of a proven program (claims-2026-12-14).
func TestAnInvariantIsNotItsOwnEntry(t *testing.T) {
	planted.Beside(t)
	src := func(inv, after string) string {
		return "export fn f(n ∈ 0..1000, t ∈ Array(0..9)) (Int) where len(t) == 5 { x = loop i = 0 invariant " + inv + " { i >= n -> i; else -> again(i + 1) }; " + after + " }"
	}
	const entry = "a loop's invariant does not hold on entry"
	logicAsk(t, []logicCase{
		{"that its end is its start", src("i == n", "x"), entry},
		{"by a term of it", src("i == n / 2", "x"), entry},
		{"and what is read by it", src("i == n", "t[n] + x"), entry},
		{"one that holds", src("i <= n", "assert x == n; x"), ""},
	})
	logicPlanted(t, &ir.PlantClaimEnds, "with what it assumes known before it is claimed", src("i == n", "t[n] + x"), "")
}

// A SIZE IS NOT ITS ALLOCATOR'S TO SHOW: the program owes that it is no less than 0, and on windows the allocator's body, which assumes it, stands where the table is made (lengths-2026-12-14). The same of a map, whose capacity no one owes: an arm that tests it below 0 runs.
func TestASizeIsNotItsAllocatorsToShow(t *testing.T) {
	const src = "export fn f(n ∈ -5..5, k ∈ 0..4) (Int) { t = alloc(array { i * k : i ∈ 0..n - 1 }); len(t) }"
	made := func(target string) error {
		_, err := surfaceGen(t, target, map[string]string{"p.oro": src + "\n"})
		return err
	}
	for _, target := range []string{"go", "windows"} {
		if err := made(target); err == nil || !strings.Contains(err.Error(), "cannot be proven to have a size") {
			t.Errorf("%s: a table of a size in -5..5: %v", target, err)
		}
	}
	ir.PlantAssumedUnshown, ir.PlantAllocatorInlined = true, true // called, the allocator says nothing here (TestTheAllocatorIsCalled)
	err := made("windows")
	ir.PlantAssumedUnshown, ir.PlantAllocatorInlined = false, false
	if err != nil {
		t.Errorf("with the allocator's assumption put in unshown, it proves the size: %v", err)
	}
}

// A WRAPPED OPERATION IS NOT ITS TERM (ir/names.go, isTerm): one product read mod 2^40, by its low word, and mod 890181671, whole. The first is in a word, and for the prover both were a · b, so the second was proven to be: a wrong answer of 2026-12-14 alone, found by random terms (modes-2026-12-14).
func TestAWrappedOperationIsNotItsTerm(t *testing.T) {
	const src = "export fn f(a ∈ 0..4294967295, b ∈ 0..1099511627776) (Int) { (a * b) mod 1099511627776 + (a * b) mod 890181671 }"
	const oneWord = "(v0 * v1) % 890181671"
	out, err := genGo(t, src)
	if err != nil || strings.Contains(out, oneWord) || !strings.Contains(out, "bits.Mul64") {
		t.Errorf("the product's remainder is of the whole product: %v\n%s", err, out)
	}
	ir.PlantWrapIsItsTerm = true
	out, err = genGo(t, src)
	ir.PlantWrapIsItsTerm = false
	if err != nil || !strings.Contains(out, oneWord) {
		t.Errorf("with the wrapped product taken for the term, the remainder is of its low word: %v\n%s", err, out)
	}
}

// AN `Int` RESULT BETWEEN THE TWO WORDS IS AN INTEGER as one past both is (ir/exact.go, ir/big.go): refused on windows where an operation made it, and on every target where a loop did.
func TestAnIntResultBetweenTheWords(t *testing.T) {
	const op, loop = "export fn f(a ∈ 0..2^63-1, c ∈ 1..2^40) (Int) { a + c }", "export fn f(a ∈ 0..2^63-1, n ∈ 0..9) (Int) { loop i = 0, s = a { i >= n -> s; else -> again(i + 1, (s + a) mod 2^64) } }"
	for _, target := range []string{"go", "windows"} {
		for _, src := range []string{op, loop} {
			if _, err := heldBy(t, target, src); err != nil {
				t.Errorf("%s on %s: %v", src, target, err)
			}
		}
	}
	ir.PlantResultDemandDropped = true
	_, err := heldBy(t, "go", loop)
	ir.PlantResultDemandDropped = false
	if err == nil || !strings.Contains(err.Error(), "outside target go's signed word") {
		t.Errorf("with the result's demand dropped the loop is to be refused, got %v", err)
	}
}

// A LONGER PROGRAM IS ASKED AS A SHORTER ONE: the fits are asked twenty-four at a time, and a round that proved all it asked is followed by another. Thirty sums, each of its own value and none placed by its
// interval, are ninety operations; one round left thirty-five of them unasked, and the program refused.
func TestALongerProgramIsAskedAsAShorterOne(t *testing.T) {
	planted.Beside(t)
	if !planted.Due(t) {
		return
	}
	src := func(n int, more string) string {
		s := "export fn f(t ∈ Array(-2^63..2^63-1) inout, a ∈ 0..2^63-1, b ∈ 0..2^63-1, c ∈ 0..2^63-1) where len(t) == 40 && a + b - c <= 1000 && a + b - c >= 0 {\n"
		for k := range n {
			s += fmt.Sprintf("    t[%d] := a - c + %d + b%s\n", k, k, more)
		}
		return s + "}\n"
	}
	for _, n := range []int{10, 30} {
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src(n, "")}); err != nil {
			t.Errorf("%d sums: %v", n, err)
		}
	}
	// what is in no word is refused at either length
	for _, n := range []int{10, 30} {
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src(n, " + 2^64")}); err == nil {
			t.Errorf("%d sums past both words are accepted", n)
		}
	}
	ir.PlantOneRound = true
	defer func() { ir.PlantOneRound = false }()
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src(30, "")}); err == nil || !strings.Contains(err.Error(), "cannot be proven to stay inside the word") {
		t.Errorf("asked one round, thirty sums are to be refused, got %v", err)
	}
}

// TestASizeBehindASumIsAsked: twenty-four sums that no word holds are asked first and not proven, and the size of the table after them is asked all the same.
func TestASizeBehindASumIsAsked(t *testing.T) {
	planted.Beside(t)
	src := "export fn f(a ∈ Int, n ∈ 0..2^20) (Int) {\n    x0 = a\n"
	for k := range 26 {
		src += fmt.Sprintf("    x%d = x%d + a + %d\n", k+1, k, k)
	}
	src += "    lo = n % 3\n    hi = (lo * 7 + 3) % 6\n    l = if lo > hi { 0 } else { len(alloc(array { k : k ∈ 0..2 * hi - lo - lo - 1 })) }\n    x26 + l\n}\n"
	if _, err := surfaceGen(t, "browser", map[string]string{"p.oro": src}); err != nil {
		t.Errorf("not asked: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantUnprovenRoundIsTheLast = true
	defer func() { ir.PlantUnprovenRoundIsTheLast = false }()
	if _, err := surfaceGen(t, "browser", map[string]string{"p.oro": src}); err == nil || !strings.Contains(err.Error(), "cannot be proven to have a size") {
		t.Errorf("with a round that proved not all the last, it is to be refused: %v", err)
	}
}
