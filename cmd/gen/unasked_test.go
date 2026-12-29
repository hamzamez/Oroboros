package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const askedOfNobody = "a claim was asked of nobody"

// planting switches faults on for one question, where its caller's are due.
func planting(t *testing.T, ps []*bool, ask func()) {
	if !planted.DueAt(t, 1) { // where the file that calls this changed
		return
	}
	for _, p := range ps {
		*p = true
	}
	eval.ToldUnderPlants = true
	defer func() {
		eval.ToldUnderPlants = false
		for _, p := range ps {
			*p = false
		}
	}()
	ask()
}

// EVERY CLAIM WRITTEN IS ASKED, OR THE COMPILER SAYS WHICH WAS NOT (ADR 0294 step 3; claimends-2026-12-25). The faults of docs/wrong-answers.md that lost a claim with nobody told, planted
// again one at a time: each program is one whose claim is false, each compiled with its fault alone, and each is now told, the claim named and its line. The answer of a function lent
// a buffer is cmd/build's (TestALentFunctionsAnswerIsDecided).
//
// THREE OF THE TWELVE ARE NOT OF THIS FORM. A failure dropped (entries 79 and 80) breaks a rule of use, that a value of a `relevant` set is used on every path (ADR 0043): no one writes it
// as a claim, and it has no number. A `host stmt` that answers another set (108) is believed on the host's word as every host's text is, and what was false is the declaration, which its
// loader judges.
func TestEveryClaimWrittenIsAsked(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		what, src string
		plants    []*bool
		told      string
	}{
		{"an export's own", "export fn f(n ∈ 0..9) (r ∈ Int) ensure r == 7 { 1 }", []*bool{&eval.PlantExportClaimUnasked}, "f, line 1: its `ensure`"},
		{"a result beside a buffer handed back", "export fn f(w ∈ Array(0..255) inout, n ∈ 0..99) (w' ∈ Array(0..255), k ∈ 0..3) where 1 <= len(w) { w[0] := n; n }", []*bool{&eval.PlantHandedNotGiven},
			"f, line 1: its result's set"},
		{"an assertion pruned", "use order\nexport fn f(a ∈ Array(Int), b ∈ Array(Int)) (Int) {\n    assert order.compare(a, b) == 0\n    0\n}", []*bool{&ir.PlantProofPruned, &ir.PlantPrunedClaimUnheard},
			"f, line 3: an `assert`"},
		{"a map's keys", "use io\nfn g(x ∈ Map(String, Int)) (Int) { len(x) }\nexport fn main() {\n    var m := map(4)\n    m[1] := 2\n    io.print_int(g(m))\n}", []*bool{&ir.PlantInnerKindsUnasked},
			"g, line 2: the set of its parameter x"},
		{"what a host writes in `out S`", "use go\nuse go/encoding/json\nuse go/fmt\nset digit = 0..5\nexport fn main() {\n    (n, s) = json.Unmarshal(go.bytes_of_string(\"85\"), out digit)\n    ignore(s)\n    ignore(fmt.Println(n))\n}",
			[]*bool{&eval.PlantOutsSetBelieved}, "main, line 6: "},
		{"a record's table", "use io\nset R = record { b ∈ Array(0..255), k ∈ Int }\nfn at(r ∈ R, i ∈ 0..2) (0..255) where len(r.b) == 3 { r.b[i] }\nexport fn main() { io.print_int(at(record { b : array { 72, 305, 33 }, k : 1 }, 1)) }",
			[]*bool{&eval.PlantPartUnowed}, "at, line 3: the set of its parameter r"},
		{"the host's object for another's", "use go/bytes\nuse go/strings\nfn show(t ∈ bytes.Reader) (Int) { 3 }\nexport fn f() (Int) { show(strings.NewReader(\"abc\")) }", []*bool{&ir.PlantHeaderTakesAnyObject},
			"show, line 3: the set of its parameter t"},
		{"a claim first asked within another definition", "fn a(n ∈ 0..9) (0..9) { b(n) }\nfn b(n ∈ 0..9) (0..5) { n }\nexport fn main() { }", []*bool{&eval.PlantNestedClaimSwallowed, &eval.PlantFalseClaimForgotten}, "b, line 2: its result's set"},
		{"a cell lent", "use io\nfn bump(x ∈ 0..5 inout) (0..5) { x }\nexport fn main() {\n    var x := 500\n    io.print_int(bump(x))\n}", []*bool{&eval.PlantCellLentUnclaimed},
			"bump, line 2: the set of its parameter x"},
		{"a kind known only once all is typed", "fn g(d ∈ 0..100) (Bool) { d == 1 }\nexport fn f(n ∈ 0..100) (Bool) {\n    var d := 1\n    loop i = 0 { i >= n -> g(d); else -> { d := i ÷ 2; again(i + 1) } }\n}",
			[]*bool{&eval.PlantKindLeftUnasked}, "g, line 1: the set of its parameter d"},
	} {
		if err := logicGen(t, c.src); err == nil || strings.Contains(err.Error(), askedOfNobody) {
			t.Errorf("%s: the claim is false, and is to be refused as it always is: %v", c.what, err)
		}
		planting(t, c.plants, func() {
			if err := logicGen(t, c.src); err == nil || !strings.Contains(err.Error(), askedOfNobody) || !strings.Contains(err.Error(), c.told) {
				t.Errorf("%s, lost: want %q told, got %v", c.what, c.told, err)
			}
		})
		planting(t, append([]*bool{&eval.PlantUnaskedUntold}, c.plants...), func() {
			if err := logicGen(t, c.src); err != nil {
				t.Errorf("%s, lost and nobody told: it compiled, and now %v", c.what, err)
			}
		})
	}
}
