package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION OF THE LOGIC SAYS THE SET OF ITS VALUES as any function does: it is proven once, by the induction its descent gives, and is known wherever its equation is. It had to be in `(Int)`, and a theorem to say the rest, used by name at each place.
func TestAFunctionOfTheLogicSaysTheSetOfItsValues(t *testing.T) {
	planted.Beside(t)
	const g = "export fn g(n ∈ 0..100) (Int) { n }"
	const turns = "fn turns(k ∈ Nat, n ∈ Nat) (0..k) { if n <= 0 { 0 } else { if turns(k, n - 1) < k { turns(k, n - 1) + 1 } else { 0 } } }\n"
	const up = "fn up(n ∈ Nat) (0..9) { if n <= 0 { 0 } else { up(n - 1) + 1 } }\n"
	// its value is 10 at each: that back(20 - n) is in the set may not be known at an n under 11, where it is of a larger one
	const back = "fn back(n ∈ 0..20) (0..9) { if n > 10 { back(20 - n) } else { 10 } }\n"
	logicAsk(t, []logicCase{
		{"of a parameter", turns + "fn L(k ∈ Nat, n ∈ Nat) () ensure 0 <= turns(k, n) && turns(k, n) <= k { }\n" + g, ""},
		{"which it does not say", turns + "fn L(k ∈ Nat, n ∈ Nat) () ensure turns(k, n) < k { }\n" + g, "does not establish its `ensure`"},
		{"a count of a table's", "fn low(t ∈ Array(Int), n ∈ Nat) (Nat) { if n <= 0 { 0 } else { if t[n - 1] < 0 { low(t, n - 1) + 1 } else { low(t, n - 1) } } }\n" +
			"export fn g(t ∈ Array(Int)) (Int) { assert low(t, len(t)) >= 0; 1 }", ""},
		{"with a condition", "fn even(n ∈ Nat) (set { r ∈ Int : r % 2 == 0 }) { if n <= 0 { 0 } else { even(n - 1) + 2 } }\nfn L(n ∈ Nat) () ensure even(n) % 2 == 0 { }\n" + g, ""},
		{"not in it", up + g, "up says its values lie in 0..9, which does not follow from its equation"},
		{"not in it, of a parameter", "fn up(k ∈ Nat, n ∈ Nat) (0..k) { if n <= 0 { 0 } else { up(k, n - 1) + 1 } }\n" + g, "says of each of its values, result, that result <= k, which does not follow"},
		{"past where it falls", back + g, "back says its values lie in 0..9"},
		{"a promise besides", "fn f(n ∈ Nat) (r ∈ 0..9) ensure r != 3 { if n <= 0 { 0 } else { f(n - 1) } }\n" + g, "what is true of it past the set of its values is a theorem's to say"},
	})
	logicPlanted(t, &eval.PlantSetOfItself, "the values of back lie in 0..9 because they do", back+g, "")
	logicPlanted(t, &eval.PlantSetAtEveryUse, "back's value of a larger number is known", back+g, "")

	// ONE THAT TAKES A FUNCTION is in its set where that function keeps to its own: a fold of a sum that stays below ten is below ten, and of any sum it is not
	const fold = "fn fold(n ∈ Nat, op ∈ fn(a ∈ 0..9, b ∈ 0..9) (0..9) pure) (0..9) { if n <= 0 { 0 } else { op(fold(n - 1, op), 1) } }\n"
	least := fold + "fn L(n ∈ Nat) () ensure fold(n, fn(a, b) { if a + b > 9 { 9 } else { a + b } }) <= 9 { }\n" + g
	anySum := fold + "fn L(n ∈ Nat) () ensure fold(n, fn(a, b) { a + b }) <= 9 { }\n" + g
	logicAsk(t, []logicCase{
		{"by an operation that stays in it", least, ""},
		{"by one that does not", anySum, "does not establish its `ensure`"},
		{"of a table's parts", foldOfParts, ""},
	})
	logicPlanted(t, &eval.PlantSetOfAnyFunction, "its set known of any function", anySum, "")
}

// A MEMBER TAKES A RECORD (core/family.go): a function of the logic over a set calls itself at the set it is of, and a record of functions among its arguments is one written and several read. The call was
// not known for its own, so nothing was asked of its descent, and nothing known of its set.
func TestAMemberTakesARecord(t *testing.T) {
	planted.Beside(t)
	const way = "use next/algebra\n"
	const good = way + "fn f(S, t ∈ Array(S), n ∈ 0..len(t), m ∈ algebra.Way(S)) (S) { if n <= 0 { m.unit } else { m.op(f(S, t, n - 1, m), t[n - 1]) } }\n" +
		"fn L(S, t ∈ Array(S), n ∈ 0..len(t), m ∈ algebra.Way(S)) () ensure f(S, t, n, m) == f(S, t, n, m) && f(0..9, t, n, m) <= 9 { }\n" +
		"fn M(t ∈ Array(0..9), m ∈ algebra.Way(0..9)) () ensure 0 == 0 { assert L(0..9, t, len(t), m) }\n" + "export fn g(n ∈ 0..9) (Int) { n }"
	const bad = way + "fn f(S, x ∈ S, n ∈ Nat, m ∈ algebra.Way(S)) (Int) { f(S, x, n, m) + 1 }\n" +
		"fn M(x ∈ 0..9, m ∈ algebra.Way(0..9)) () ensure f(0..9, x, 1, m) == x { }\n" + "export fn g(n ∈ 0..9) (Int) { n }"
	logicAsk(t, []logicCase{
		{"it falls", good, ""},
		{"it does not", bad, "no parameter of it falls at every mention"},
	})
	// of all numbers what is so of it is asked at texts first, for every sort at once, where the fold has no term: so at its own set
	const whole = way + "fn L(S, a ∈ Array(S), b ∈ Array(S), n ∈ Nat, m ∈ algebra.Way(S)) () where n <= len(a) && n <= len(b) && (∀ k ∈ 0..n - 1 : a[k] == b[k])\n" +
		"    ensure algebra.folded(S, a, n, m) == algebra.folded(S, b, n, m) { if n > 0 { assert L(S, a, b, n - 1, m) } }\n" +
		"fn same(t ∈ Array(Int), n ∈ Nat) () ensure algebra.folded(t, n, algebra.sum) == algebra.folded(t, n, algebra.sum) { if n <= len(t) { assert L(Int, t, t, n, algebra.sum) } }\n" +
		"fn total(t ∈ Array(Int), n ∈ Nat) (Int) { algebra.folded(t, n, algebra.sum) }\n" + "export fn g(n ∈ 0..9) (Int) { n }"
	logicAsk(t, []logicCase{{"of all numbers", whole, ""}})
	if !planted.Due(t) {
		return
	}
	eval.PlantAnswersInTexts = true
	func() {
		defer func() { eval.PlantAnswersInTexts = false }()
		defer func() {
			if recover() == nil {
				t.Error("a fold asked at texts, where the function it is given is no symbol, stopped nothing")
			}
		}()
		if err := logicGen(t, whole); err != nil {
			panic(err)
		}
	}()
	logicPlantedTwo(t, &core.PlantMembersRecordForgotten, &eval.PlantUnseenUseAllowed, "and nothing asked of it", bad, "")
	logicPlanted(t, &core.PlantMembersRecordForgotten, "its own call not seen, and its equation speaking of itself", good, "no parameter of it falls at every mention")
}

// A LAW IS ASKED BY WHAT IS KNOWN EQUAL (ir/lawmatch.go): the step of an induction over a fold uses associativity of what the hypothesis says, where op(op(a, b), c) is nowhere written. Of every combination of terms the one needed
// was cut off, and by the terms' names alone it is not found.
func TestALawIsAskedByWhatIsKnownEqual(t *testing.T) {
	planted.Beside(t)
	const from = "use next/algebra\n" +
		"fn all(S, t ∈ Array(S), n ∈ 0..len(t), m ∈ algebra.Way(S)) (S) { if n <= 0 { m.unit } else { m.op(all(S, t, n - 1, m), t[n - 1]) } }\n" +
		"fn part(S, t ∈ Array(S), k ∈ 0..len(t), n ∈ 0..len(t) - k, m ∈ algebra.Way(S)) (S) { if n <= 0 { m.unit } else { m.op(part(S, t, k, n - 1, m), t[k + n - 1]) } }\n" +
		"fn cut(S, t ∈ Array(S), k ∈ Nat, n ∈ Nat, m ∈ algebra.Monoid(S)) () where k + n <= len(t) ensure all(S, t, k + n, m) == m.op(all(S, t, k, m), part(S, t, k, n, m)) { if n > 0 { assert cut(S, t, k, n - 1, m) } }\n"
	at := func(set, way string) string {
		return from + "fn L(t ∈ Array(" + set + "), k ∈ 0..len(t)) () ensure 0 <= k { assert cut(" + set + ", t, k, len(t) - k, " + way + ") }\n" + "export fn g(n ∈ 0..9) (Int) { n }"
	}
	ints, bytes := at("Int", "algebra.sum"), at("0..255", "algebra.modulo(256).plus")
	other := strings.Replace(ints, "algebra.Monoid(S)", "algebra.Way(S)", 1) // of an operation whose grouping matters it is not so
	logicAsk(t, []logicCase{{"of all numbers", ints, ""}, {"of a byte's", bytes, ""}, {"with no law", other, "does not establish its `ensure`"}})
	logicPlanted(t, &ir.PlantLawByNames, "by the terms' names", ints, "does not establish its `ensure`")
	logicPlanted(t, &ir.PlantNestedNamedApart, "one application by two names", ints, "does not establish its `ensure`")
	logicPlanted(t, &ir.PlantLawsWithoutEnd, "of what the law made, and again", ints, "does not establish its `ensure`")
	logicPlanted(t, &eval.PlantTriedIsOwed, "what was tried at texts owed", ints, "cut(String) is not proven")
}

// A LAW KNOWN TWICE IS ONE LAW (ir/prove.go, quantified): it is known of a theorem's header and of each use of the theorem in its own proof, and that it fails is said at each unfolding of a fold over its operation. Each saying had
// its own instances of the same terms, and its own elements to be asked at.
func TestALawKnownTwiceIsOneLaw(t *testing.T) {
	was := ir.NoCache
	ir.NoCache = true
	defer func() { ir.NoCache = was }()
	const src = "use next/algebra\nfn L(t ∈ Array(0..255), k ∈ 0..len(t)) () ensure 0 <= k { assert algebra.split(0..255, t, k, len(t) - k, algebra.modulo(256).plus) }\n" + "export fn g(n ∈ 0..9) (Int) { n }"
	made := func() int {
		n := ir.InstancesMade.Get()
		if err := logicGen(t, src); err != nil {
			t.Error(err)
		}
		return ir.InstancesMade.Get() - n
	}
	once := made()
	if !planted.Due(t) {
		return
	}
	ir.PlantClaimTakenTwice = true
	twice := made()
	ir.PlantClaimTakenTwice = false
	ir.PlantWitnessEach = true
	each := made()
	ir.PlantWitnessEach = false
	t.Logf("instances: %d, a law taken apart at each saying %d, a witness at each %d", once, twice, each)
	if twice <= once || 10*each < 15*once {
		t.Errorf("%d instances made, %d with each law taken apart wherever it is said, %d with a witness at each place", once, twice, each)
	}
}

// foldOfParts is a fold that goes by the parts of a table: it is in its set where the table's things are, which the table's type says.
const foldOfParts = "fn before(t ∈ Array(0..255), k ∈ 0..len(t), op ∈ fn(a ∈ 0..255, b ∈ 0..255) (0..255) pure) (0..255) { if k <= 0 { 0 } else { op(before(t, k & (k - 1), op), t[k - 1]) } }\n" +
	"fn alike(a ∈ Array(0..255), b ∈ Array(0..255), n ∈ Nat, op ∈ fn(a ∈ 0..255, b ∈ 0..255) (0..255) pure) () where n <= len(a) && n <= len(b) && (∀ k ∈ 0..n - 1 : a[k] == b[k])\n" +
	"    ensure ∀ k ∈ 0..n : before(a, k, op) == before(b, k, op) { if n > 0 { assert alike(a, b, n - 1, op) } }\n" + "export fn g(n ∈ 0..9) (Int) { n }"

// WHAT A TABLE'S TYPE SAYS OF ITS ELEMENTS is known (ir/spec.go, elementsByFact), and is not asked at each use of a function's equation as a claim of every element.
func TestATablesTypeSaysWhatItHolds(t *testing.T) {
	was := ir.NoCache
	ir.NoCache = true
	defer func() { ir.NoCache = was }()
	made := func() int {
		n := ir.InstancesMade.Get()
		if err := logicGen(t, foldOfParts); err != nil {
			t.Error(err)
		}
		return ir.InstancesMade.Get() - n
	}
	known := made()
	if !planted.Due(t) {
		return
	}
	ir.PlantElementsByFactUnread = true
	asked := made()
	ir.PlantElementsByFactUnread = false
	t.Logf("instances: %d, %d with the elements' set asked at each use", known, asked)
	if asked <= known {
		t.Errorf("%d instances made, and %d with the elements' set asked at each use", known, asked)
	}
}
