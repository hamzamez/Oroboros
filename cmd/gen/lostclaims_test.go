package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// lostClaim is a claim that was asked of nobody until every claim was numbered (claimends-2026-12-25): a false program, the reason it is refused for, the fault that loses its claim
// again, and what is then told of it.
type lostClaim struct {
	what, target, src, why string
	plant                  *bool
	told                   string
}

func lostClaims(t *testing.T, cases []lostClaim) {
	t.Helper()
	for _, c := range cases {
		if c.target == "" {
			c.target = "go"
		}
		gen := func() error {
			_, err := surfaceGen(t, c.target, map[string]string{"p.oro": c.src + "\n"})
			return err
		}
		if err := gen(); c.why == "" && err != nil || c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s: want %q, got %v", c.what, c.why, err)
		}
		if c.plant == nil || !planted.Due(t) {
			continue
		}
		planting(t, []*bool{c.plant}, func() {
			if err := gen(); err == nil || !strings.Contains(err.Error(), askedOfNobody) || !strings.Contains(err.Error(), c.told) {
				t.Errorf("%s, lost: want %q told, got %v", c.what, c.told, err)
			}
		})
		planting(t, []*bool{c.plant, &eval.PlantUnaskedUntold}, func() {
			if err := gen(); err != nil {
				t.Errorf("%s, lost and nobody told: it compiled, and now %v", c.what, err)
			}
		})
	}
}

// WHAT A CELL HOLDS WHEN IT IS LENT IS IN THE SET IT IS LENT AT, `x ∈ S inout`, as what the body leaves in it is: a cell of 500 was lent to an x ∈ 0..5 and 500 answered. One the host may
// change is asked of what is stored in it.
func TestACellLentIsInItsSet(t *testing.T) {
	const bump = "use io\nfn bump(x ∈ 0..5 inout) (0..5) { x }\n"
	lostClaims(t, []lostClaim{
		{"a cell past its set", "", bump + "export fn main() {\n    var x := 500\n    io.print_int(bump(x))\n}", "bump's parameter x is in 0..5, and is given a value outside it", &eval.PlantCellLentUnclaimed,
			"bump, line 2: the set of its parameter x"},
		{"a cell in it", "", bump + "export fn main() {\n    var x := 4\n    io.print_int(bump(x))\n}", "", nil, ""},
		{"one written before", "", bump + "export fn f(n ∈ 0..9) (Int) {\n    var x := 1\n    x := n\n    bump(x)\n}", "bump's parameter x is in 0..5, which is not proven here", nil, ""},
	})
}

// A MAP'S RECORDS ARE OF THEIR FIELDS' KINDS, asked once the map's columns are typed: a map given a number, or a record of a text and a text, was one of records of a number and a text.
func TestAMapsRecordsAreOfTheirKinds(t *testing.T) {
	const head = "use io\nset T = record { a ∈ Int, b ∈ String }\nfn f(m ∈ Map(String, T)) (Int) { len(m) }\n"
	of := func(v string) string {
		return head + "export fn main() {\n    var m := map(4)\n    m[\"x\"] := " + v + "\n    io.print_int(f(m))\n}"
	}
	lostClaims(t, []lostClaim{
		{"a record of another kind", "", of("record { a : \"s\", b : \"k\" }"), "is required here", &ir.PlantProductKindUnasked, "f, line 3: the set of its parameter m"},
		{"a number for a record", "", of("1"), "is required here", &ir.PlantProductKindUnasked, "f, line 3: the set of its parameter m"},
		{"a record of its kinds", "", of("record { a : 1, b : \"k\" }"), "", nil, ""},
	})
}

// A DEFINITION PROVEN IN THE MIDDLE OF ANOTHER'S PROOF LEAVES THAT ONE A PROOF: the outer was then staged as code that runs, and took its invariant as known.
func TestAProofWithinAProof(t *testing.T) {
	planted.Beside(t)
	const src = "use go/math/bits\nfn ones(n ∈ 0..9) (r ∈ 0..64) ensure r <= 64 { bits.OnesCount64(n) }\n" +
		"fn nine(n ∈ 0..9) (r ∈ 0..9) where ones(n) <= 9 ensure r == 9 {\n    loop i = n invariant i == 9 { i >= 5 -> i; else -> again(i + 1) }\n}\n" +
		"export fn f(n ∈ 5..9) (Int) where ones(n) <= 9 { nine(n) }"
	if err := logicGen(t, src); err == nil || strings.Contains(err.Error(), askedOfNobody) {
		t.Errorf("an invariant that is false, behind a `where` whose definition is proven first: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&eval.PlantProofForgets, &eval.PlantUnaskedUntold}, func() {
		if err := logicGen(t, src); err != nil {
			t.Errorf("with the proof forgotten it compiled, so this test cannot see the rule: %v", err)
		}
	})
}

// A SET OF NUMBERS WITH FRACTIONS IS A CLAIM WHEREVER A SET IS WRITTEN, a definition's result and a table's elements as a parameter's.
func TestANumbersSetIsAClaimEverywhere(t *testing.T) {
	const price = "set Cents = 0..10^6\nset Price = set { n ÷ 100 : n ∈ 0..100 }\n"
	const u = "set U = set { x ∈ F64 : 0 <= x && x <= 1 }\n"
	lostClaims(t, []lostClaim{
		{"a definition's result", "", price + "fn price(c ∈ Cents) (Price) { c ÷ 100 }\nexport fn f(c ∈ Cents) (Bool) { price(c) < 3 }", "price", &eval.PlantNumbersSayNothing, "price, line 3: its result's set"},
		{"the second of one set", "", price + "fn price(c ∈ 0..100) (Price) { c ÷ 100 }\n\nfn dear(c ∈ Cents) (Price) { c ÷ 100 }\nexport fn f(c ∈ 0..100) (Bool) { price(c) < 3 && dear(c) < 3 }", "dear", &eval.PlantNumbersSayNothing, "dear, line 5: its result's set"},
		{"an entry point's", "", price + "export fn f(c ∈ Cents) (Price) { c ÷ 100 }", "f", nil, ""},
		{"a double's", "", u + "fn g(x ∈ set { x ∈ F64 : 0 <= x && x <= 100 }) (U) { x }\nexport fn f(x ∈ set { x ∈ F64 : 0 <= x && x <= 100 }) (Bool) { g(x) < 3.0 }", "g", &eval.PlantNumbersSayNothing,
			"g, line 2: its result's set"},
		{"one that holds", "", price + "fn price(c ∈ 0..100) (Price) { c ÷ 100 }\nexport fn f(c ∈ 0..100) (Bool) { price(c) < 3 }", "", nil, ""},
	})
}

// A NUMBER WITH A FRACTION IS NO INTEGER, told by the typing where nothing before it knows: a cell a loop sets to i ÷ 2.
func TestANumberIsNoInteger(t *testing.T) {
	planted.Beside(t)
	of := func(e string) string {
		return "fn g(d ∈ 0..100) (Bool) { d == 1 }\nexport fn f(n ∈ 0..100) (Bool) {\n    var d := 1\n    loop i = 0 { i >= n -> g(d); else -> { d := " + e + "; again(i + 1) } }\n}"
	}
	if err := logicGen(t, of("i ÷ 2")); err == nil || strings.Contains(err.Error(), askedOfNobody) {
		t.Errorf("a half given for an integer: %v", err)
	}
	if err := logicGen(t, of("i / 2")); err != nil {
		t.Errorf("a quotient given for an integer: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&ir.PlantFractionAsInteger}, func() {
		if err := logicGen(t, of("i ÷ 2")); err != nil {
			t.Errorf("with a number taken for an integer it compiled, so this test cannot see the rule: %v", err)
		}
	})
}

// WHAT A SET SAYS OF THE TABLE A HOST WRITES IS ASKED OF IT, `out set { t ∈ Array(V) : len(t) <= n }`: V of what is written, and a condition of anything but the length is refused, since
// the length alone is what is given the host. Both were read past.
func TestAnOutTableIsInItsSet(t *testing.T) {
	planted.Beside(t)
	of := func(set string) string {
		return "use os\nuse io\nexport fn main() {\n    (buf, read) = os.ReadAt(\"x\", 3, out set { t ∈ " + set + " })\n    (n, r) = read\n    ignore(r)\n    io.print_int(n + buf[0])\n}"
	}
	for _, c := range []struct{ set, why string }{{"Array(0..5) : len(t) <= 4", "0..5"}, {"Array(0..255) : len(t) <= 4 && t[0] == 7", "len"}, {"Array(0..255) : len(t) <= 4", ""}} {
		if err := logicGen(t, of(c.set)); c.why == "" && err != nil || c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why) || strings.Contains(err.Error(), askedOfNobody)) {
			t.Errorf("%s: want %q, got %v", c.set, c.why, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&core.PlantOutTableUnclaimed, &eval.PlantUnaskedUntold}, func() {
		for _, set := range []string{"Array(0..5) : len(t) <= 4", "Array(0..255) : len(t) <= 4 && t[0] == 7"} {
			if err := logicGen(t, of(set)); err != nil {
				t.Errorf("%s: read past, it compiled, so this test cannot see the rule: %v", set, err)
			}
		}
	})
}

// A FUNCTION IS OF THE HOST'S SETS THE HOST CALLS, and of no other: one was given for a `browser.Event`, and nothing said.
func TestAFunctionIsOfNoOtherSet(t *testing.T) {
	of := func(set string) string {
		return "use browser\nuse browser/document\nuse browser/EventTarget\nfn on(id ∈ String, type ∈ String, f ∈ browser." + set + ") () {\n" +
			"    case document.getElementById(id) { 'none -> (); 'some(e) -> EventTarget.addEventListener(e, type, f) }\n}\nexport fn main() { on(\"a\", \"click\", fn(_) { () }) }"
	}
	named := func(set string) string {
		return strings.Replace(of(set), "fn(_) { () }) }", "heard) }\nfn heard(e ∈ browser.Event) () { () }", 1)
	}
	lostClaims(t, []lostClaim{
		{"an event", "browser", of("Event"), "is a function, but browser.Event is required here", &eval.PlantFunctionAtAnySet, "on, line 4: the set of its parameter f"},
		{"a listener", "browser", of("EventListener"), "", nil, ""},
		{"an event, the function by its name", "browser", named("Event"), "is a function, but browser.Event is required here", &eval.PlantFunctionAtAnySet, "on, line 4: the set of its parameter f"},
		{"a listener by its name", "browser", named("EventListener"), "", nil, ""},
	})
}

// A TABLE GIVEN BY A RULE IS OF ITS ENTRIES' KIND THOUGH NO TABLE IS MADE, its length alone being read.
func TestARulesEntriesAreOfTheirKind(t *testing.T) {
	of := func(e string) string {
		return "fn w(n ∈ 0..100) (Array(String)) { array { " + e + " : k ∈ 0..n - 1 } }\nexport fn f(n ∈ 0..100) (Int) { len(w(n)) }"
	}
	some := func(over string) string {
		return "fn w(n ∈ 0..9) (Array(Option(Int))) { array { 'some(\"a\") : " + over + " } }\nexport fn f(n ∈ 0..9) (Int) { len(w(n)) }"
	}
	floats := func(e string) string { // a host's own set
		return "use llvm\nuse num\nfn count(t ∈ Array(llvm.float)) (Int) { len(t) }\nexport fn f(n ∈ 0..9) (Int) { count(array { " + e + " : k ∈ 0..n }) }"
	}
	lostClaims(t, []lostClaim{
		{"numbers for texts", "", of("k"), "k is Int, but String is required here", &eval.PlantRuleKindUnasked, "w, line 1: its result's set"},
		{"texts", "", of("\"a\""), "", nil, ""},
		{"options of texts for options of numbers", "", some("k ∈ 0..n"), "'some: a string literal is String, but Int is required here", &eval.PlantRuleOfVariantsUnasked, "w, line 1: its result's set"},
		{"as many as are said", "", some("k ∈ 0..3"), "'some: a string literal is String, but Int is required here", &eval.PlantRuleOfVariantsUnasked, "w, line 1: its result's set"},
		{"options of numbers", "", strings.ReplaceAll(some("k ∈ 0..n"), "\"a\"", "k"), "", nil, ""},
		{"C's floats", "windows", floats("round(num.F32, k)"), "", &eval.PlantRuleOfHostsUnasked, "count, line 3: the set of its parameter t"},
		{"texts for C's floats", "windows", floats("\"a\""), "is String, but llvm.float is required here", nil, ""},
	})
}

// WHAT A TARGET'S DEFINITION ANSWERS IS IN ITS MODULE'S SET: `(CODE)` in windows/near is windows/near's 0..9. The name was read as the program's are and was no set, so one that answers 100, and one that answers a
// text, were taken at their word.
func TestADefinitionsAnswerIsInItsModulesSet(t *testing.T) {
	for _, c := range []struct{ body, why, told string }{
		{"n", "the body does not establish 0 <= result && result <= 9", ""}, // a name that is no set says no range, and nothing is told
		{"\"a\"", "a string literal is String, but 0..9 is required here", "windows/near`.f, line 3: its result's set"},
		{"n % 10", "", ""},
	} {
		dir := t.TempDir()
		write := func(name, src string) {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write("windows/near.oro", "module windows/near {\n    pub set CODE = 0..9\n    pub fn f(n ∈ 0..100) (CODE) { "+c.body+" }\n}\n")
		write("p.oro", "use win/print\nuse windows/near\nexport fn main(n ∈ 0..100) (Int) { k = near.f(n); ignore(print.print_int(1)); 3 }\n")
		gen := func() error {
			return run(dir+string(os.PathListSeparator)+"../../targets", filepath.Join(dir, "p.oro"), "windows", filepath.Join(dir, "p.ll"), "", "../../lib", false, "")
		}
		if err := gen(); c.why == "" && err != nil || c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s: want %q, got %v", c.body, c.why, err)
		}
		if c.why == "" || !planted.Due(t) {
			continue
		}
		planting(t, []*bool{&eval.PlantAnswerInNoModule}, func() {
			if err := gen(); c.told == "" && err != nil || c.told != "" && (err == nil || !strings.Contains(err.Error(), askedOfNobody) || !strings.Contains(err.Error(), c.told)) {
				t.Errorf("%s, its set read as no module's: want %q told, got %v", c.body, c.told, err)
			}
		})
	}
}

// A NUMBER THAT IS LOST BETWEEN THE READER AND THE COMPILER IS TOLD, whatever lost it: the ledger asks of the number the syntax gave, and not of what it was handed.
func TestALostNumberIsTold(t *testing.T) {
	planted.Beside(t)
	const src = "export fn f(n ∈ 0..9) (Int) { x ∈ 0..9 = n; x }"
	if err := logicGen(t, src); err != nil {
		t.Fatal(err)
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&core.PlantBinderNumberDropped}, func() {
		if err := logicGen(t, src); err == nil || !strings.Contains(err.Error(), askedOfNobody) || !strings.Contains(err.Error(), "f, line 1: the claim on x") {
			t.Errorf("a binder's number dropped on its way: want it told, got %v", err)
		}
	})
}

// A CLAIM ASKED OF A LOOP'S FIRST VALUE ALONE, in code staged and thrown away when the variable was seen to change, is asked of nobody.
func TestWhatIsThrownAwayAskedNothing(t *testing.T) {
	planted.Beside(t)
	const src = "fn g(d ∈ 0..100) (Bool) { d == 1 }\nexport fn f(n ∈ 0..100) (Bool) {\n    var d := 1\n    loop i = 0 { i >= n -> g(d); else -> { d := i ÷ 2; again(i + 1) } }\n}"
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&eval.PlantKindLeftUnasked}, func() {
		if err := logicGen(t, src); err == nil || !strings.Contains(err.Error(), askedOfNobody) {
			t.Errorf("the claim of its first value alone was asked: want it told, got %v", err)
		}
	})
	planting(t, []*bool{&eval.PlantKindLeftUnasked, &eval.PlantThrownAwayAsked}, func() {
		if err := logicGen(t, src); err != nil {
			t.Errorf("with what was thrown away counted it compiled, so this test cannot see the rule: %v", err)
		}
	})
}

// A PROOF THAT ASKED NOTHING OF ONE OF ITS CLAIMS IS STORED FOR NOBODY, or the next compile takes it for one that asked.
func TestAProofThatLostAClaimIsNotKept(t *testing.T) {
	planted.Beside(t)
	const src = "use order\nfn nine(a ∈ Array(Int), b ∈ Array(Int), n ∈ 0..9) (r ∈ 0..9) ensure r == 9 {\n    assert order.compare(a, b) == 0\n" +
		"    loop i = n invariant i <= 9 { i >= 9 -> i; else -> again(i + 1) }\n}\nexport fn f(a ∈ Array(Int), b ∈ Array(Int), n ∈ 0..9) (Int) { nine(a, b, n) }"
	if !planted.Due(t) {
		return
	}
	lose := []*bool{&ir.PlantProofPruned, &ir.PlantPrunedClaimUnheard}
	twice := func() (first, second error) { first = logicGen(t, src); return first, logicGen(t, src) }
	planting(t, lose, func() {
		if first, second := twice(); first == nil || second == nil || !strings.Contains(second.Error(), "nine, line 3: an `assert`") {
			t.Errorf("an assertion lost in a proof is told at each compile: %v, then %v", first, second)
		}
	})
	planting(t, append([]*bool{&eval.PlantMemoKeepsALoss}, lose...), func() {
		if _, second := twice(); second != nil {
			t.Errorf("with the proof kept, the next compile should take it, so this test cannot see the rule: %v", second)
		}
	})
}

// A PROGRAM IS THE SAME THE SECOND TIME: a definition given a set with a condition is asked whether the one at the plain set says as much, which makes the one at the plain set. Where it does not, nothing calls that one. The proof that
// failed had asked its claims, and with that answer stored nobody did, so the second compile of a right program told of a claim asked of nobody.
func TestAProgramIsTheSameTheSecondTime(t *testing.T) {
	planted.Beside(t)
	const src = `fn top(S, m ∈ Int) (Bool) { ∀ x ∈ S : x <= m }
fn capped(S, m ∈ Int, y ∈ S) (r ∈ Int) where top(S, m) ensure r <= m { y }
export fn f(n ∈ 3..9) (Int) { capped(0..n, n, 2) }
`
	for i := range 2 {
		if err := logicGen(t, src); err != nil {
			t.Errorf("compile %d: %v", i+1, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&eval.PlantBaseMemberLeft}, func() {
		for range 2 { // the first writes what this fault's store has not
			if err := logicGen(t, src); err != nil && strings.Contains(err.Error(), "asked of nobody") {
				return
			}
		}
		t.Error("with the unused one left, the second compile tells of a claim asked of nobody, so this test cannot see the rule")
	})
}

// A CLAIM IN A NOTATION'S BLOCK IS ASKED OF ITS RUN: the block's value is all that is kept of it, and what its code claimed went with the code, proven by nobody.
func TestANotationsClaimsAreAskedOfItsRun(t *testing.T) {
	planted.Beside(t)
	block := func(set, body string) string {
		return "use io\nfn far(g, src ∈ Array(" + set + ")) where len(src) < 100 {\n    " + body + "\n}\npub notation peg(w ∈ String) {\n    src = utf8_encode(w)\n    far(1, src)\n}\n" +
			"export fn main() { io.print_int(peg { abc }) }"
	}
	sum := func(k string) string {
		return "loop i = 0, s = 0 invariant s <= " + k + " * i { i >= len(src) -> s; else -> again(i + 1, s + src[i]) }"
	}
	for _, src := range []string{block("0..255", "src[0] + g"), block("0..255", sum("99"))} {
		if err := logicGen(t, src); err != nil {
			t.Errorf("a claim that holds at the run was refused: %v\n%s", err, src)
		}
	}
	// what the run does not come to is thrown away with the code, and nothing is owed of it
	const unmet = `use io
fn trace(b ∈ Array(0..255), goal) (far ∈ Nat, t ∈ Array(Int)) where len(b) < 2^24 ensure far <= len(b) {
    var c := array { 0 : _ ∈ 0..7 }
    far = loop i = 0, far = 0 invariant 0 <= i && 0 <= far && far <= len(b) {
        i >= len(b) -> far
        b[i] == goal -> { c[i % 8] := b[i]; again(i + 1, i) }
        else -> again(i + 1, far)
    }
    (far, c)
}
pub notation k(w) {
    b = utf8_encode(w)
    var c := array { 0 : _ ∈ 0..7 }
    loop i = 0 { i >= len(b) -> (); else -> { c[0] := b[i]; again(i + 1) } }
    if c[0] == 32 { 0 } else { (p, _) = trace(b, 98); (q, _) = trace(b, 97); p + q }
}
export fn main() { io.print_int(k { abc }) }
`
	if err := logicGen(t, unmet); err != nil {
		t.Errorf("a claim of an arm the run does not take was refused: %v", err)
	}
	// a table asked of at every turn and written at one: what was answered of it stands until then
	filled := func(least string) string {
		return `use io
pub notation k(w) {
    b = utf8_encode(w)
    var c := array { 5 : _ ∈ 0..63 }
    loop i = 0 invariant 0 <= i && (∀ j ∈ 0..63 : c[j] >= ` + least + `) {
        i >= len(b) -> ()
        else -> { if b[i] == 98 { c[7] := 3 } else { () }; again(i + 1) }
    }
    c[7]
}
export fn main() { io.print_int(k { aaaabaaa }) }
`
	}
	if err := logicGen(t, filled("3")); err != nil {
		t.Errorf("an invariant over a table, true at each turn, was refused: %v", err)
	}
	wrong := []logicCase{
		{"a table written since", filled("4"), "a loop's invariant does not hold at every iteration"},
		{"a table", block("0..90", "src[0] + g"), "far's parameter src is in Array(0..90), and is given a value outside it: the entry at index 1 is 97"},
		{"an invariant", block("0..255", sum("60")), "a loop's invariant does not hold at every iteration"},
	}
	for _, c := range wrong {
		if err := logicGen(t, c.src); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("want %q, got %v\n%s", c.want, err, c.src)
		}
	}
	if !planted.Due(t) {
		return
	}
	// the invariant's first instance, 0 <= 0, is true by its constants, and one instance answered is the claim heard of: the fault that owes it stands beside
	planting(t, []*bool{&ir.PlantUnreachedOwed}, func() {
		if err := logicGen(t, unmet); err == nil || !strings.Contains(err.Error(), askedOfNobody) {
			t.Errorf("with the fault planted the claim of the arm not taken is told as lost, got %v", err)
		}
	})
	planting(t, []*bool{&ir.PlantTableAsItWas}, func() {
		if err := logicGen(t, wrong[0].src); err != nil {
			t.Errorf("with a written table taken as it was, still refused, by another rule: %v", err)
		}
	})
	planting(t, []*bool{&ir.PlantRunClaimsUnasked, &eval.PlantPlainClaimOwed}, func() {
		if err := logicGen(t, wrong[2].src); err == nil || !strings.Contains(err.Error(), askedOfNobody) {
			t.Errorf("want the claims of the block told, got %v", err)
		}
	})
}

// A HOST'S OPERATION IN A BODY PROVEN WHOLE IS COUNTED WHERE THE PROOF CALLED IT: a table that is a part of a buffer at the call was a table there, and the operation has two names.
func TestAPartsOperationIsAskedInItsProof(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nuse windows/bcrypt\nfn tagged(m ∈ Array(0..255), b ∈ Array(0..255)) {\n    var t := array { 0 : i ∈ 0..31 }\n" +
		"    if bcrypt.BCryptHash(bcrypt.BCRYPT_HMAC_SHA256_ALG_HANDLE(), m, b, t) != 0 { t[0] := 1 }\n    t\n}\n" +
		"export fn main() {\n    var k := array { i : i ∈ 0..63 }\n    x = tagged(k[0:32], k[32:64])\n    y = tagged(k[32:64], k[0:32])\n    io.print_int(x[0] + y[1])\n}\n"
	gen := func() error {
		_, err := surfaceGen(t, "windows32", map[string]string{"p.oro": src})
		return err
	}
	if err := gen(); err != nil {
		t.Fatal(err)
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&eval.PlantBelievedCallCounted}, func() {
		if err := gen(); err == nil || !strings.Contains(err.Error(), askedOfNobody) {
			t.Errorf("the call counted where its claims are believed: want it told, so this test cannot see the rule, got %v", err)
		}
	})
}

// A NOTATION'S TABLE HOLDS BOOLEANS: a run while compiling put each as no integer and read false, so a block that marks what it has seen had seen nothing.
func TestANotationsTableOfTruths(t *testing.T) {
	planted.Beside(t)
	ask := func(to, answer, read string) string {
		out, err := surfaceGen(t, "go", map[string]string{"p.oro": "use io\npub notation seen(w ∈ String) {\n    b = utf8_encode(w)\n    var s := array { false : _ ∈ 0..3 }\n" +
			"    loop i = 0 { i >= len(b) -> (); else -> { s[b[i] % 4] := " + to + "; again(i + 1) } }\n    " + answer + "\n}\n" +
			"export fn main() { t = seen { a }; io.print_int(if " + read + " { 7 } else { 8 }) }\n"})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	for _, c := range []struct{ to, answer, read, want string }{
		{"true", "s", "t[1]", `"7"`}, {"true", "s", "t[2]", `"8"`}, {"true", "s[1]", "t", `"7"`}, {"true", "if s[1] { 1 } else { 0 }", "t == 1", `"7"`}, {"false", "s", "t[1]", `"8"`},
	} {
		if got := ask(c.to, c.answer, c.read); !strings.Contains(got, c.want) {
			t.Errorf("%s of a table marked %s, answered as %s: want %s in\n%s", c.read, c.to, c.answer, c.want, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTruthsUnheld = true
	defer func() { ir.PlantTruthsUnheld = false }()
	if got := ask("true", "if s[1] { 1 } else { 0 }", "t == 1"); !strings.Contains(got, `"8"`) {
		t.Errorf("with a Boolean put as no integer the block should read false, so this test cannot see the rule:\n%s", got)
	}
}

// AN EMPTY TABLE IS OF EVERY SET OF TABLES: in a record that holds a list of records, no items is a list of them, on a dialog of no controls among others (TestADialogIsAValue).
func TestAnEmptyTableIsOfEverySet(t *testing.T) {
	of := func(items string) string {
		return "set C = record { id ∈ 0..65535, text ∈ String }\nset D = record { n ∈ Int, items ∈ Array(C) }\nfn modal(items ∈ Array(C)) (D) { record { n : 1, items : items } }\n" +
			"export fn f(k ∈ 0..9) (Int) { d = modal(" + items + "); loop i = 0, n = 0 { i < len(d.items) && n < 1000000 -> again(i + 1, n + d.items[i].id); else -> n + k } }"
	}
	lostClaims(t, []lostClaim{
		{"none", "", of("array { }"), "", nil, ""},
		{"two", "", of("array { record { id : 3, text : \"a\" }, record { id : k, text : \"b\" } }"), "", nil, ""},
		{"one out of its set", "", of("array { record { id : k - 1, text : \"a\" } }"), "modal's parameter items is in Array(", nil, ""},
	})
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&eval.PlantEmptyTableAsked}, func() {
		if err := logicGen(t, of("array { }")); err == nil {
			t.Error("the fault is not seen")
		}
	})
}

// A RULE OF NO ENTRIES IS A TABLE, and has none to ask of (the raylib session's wall 48).
func TestAnEmptyRuleIsATable(t *testing.T) {
	const src = "use io\nfn sum(t ∈ Array(0..9)) (Int) { loop i = 0, s = 0 { i >= len(t) -> s; else -> again(i + 1, s + t[i]) } }\nexport fn main() () { io.print_int(sum(array { 0 : _ ∈ 0..N })) }"
	lostClaims(t, []lostClaim{
		{"of none", "", strings.Replace(src, "N", "-1", 1), "", &eval.PlantEmptyRuleUnsaid, "sum, line 2: the set of its parameter t"},
		{"of one", "", strings.Replace(src, "N", "0", 1), "", nil, ""},
	})
}

// A FUNCTION NOBODY CALLS ASKS NOTHING OF WHAT IT CALLS: its kinds are read on code that is thrown away. A module holding one whose table is by a rule that calls another refused every program that used the module (raylib's ReadFloats).
func TestAFunctionNobodyCallsAsksNothing(t *testing.T) {
	const m = `use llvm
set Byte = 0..255
fn whole(b ∈ Array(Byte), k ∈ 0..2^62) (r ∈ 0..2^32-1) where k + 4 <= len(b) { b[k] + 256 * b[k + 1] + 65536 * b[k + 2] + 16777216 * b[k + 3] }
fn real(b ∈ Array(Byte), k ∈ 0..2^62) (r ∈ llvm.float) where k + 4 <= len(b) { llvm.from_bits_float(whole(b, k)) }
pub fn reals(n ∈ 0..2^32-1) (Array(llvm.float)) {
    var b := array { 0 : _ ∈ 0..4 * n - 1 }
    if n > 0 { b[0] := 7 } else { () }
    array { real(b, 4 * i) : i ∈ 0..n - 1 }
}
pub fn three() (Int) { 3 }
`
	gen := func() error {
		_, err := surfaceGen(t, "windows", map[string]string{"held.oro": m, "p.oro": "use held\nuse win/print\nexport fn main() { print.print_int(held.three()) }\n"})
		return err
	}
	if err := gen(); err != nil {
		t.Error(err)
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&eval.PlantKindsAsked}, func() {
		if err := gen(); err == nil || !strings.Contains(err.Error(), askedOfNobody) {
			t.Errorf("with the fault the program is told so, and got %v", err)
		}
	})
}
