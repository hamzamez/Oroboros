package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A CLAIM FOUND FALSE STAYS FALSE, whoever asks again. It is met where the definition is first called, and a loop is tried by running it before it is made as code: the refusal was taken for "it is not
// to be run", and the call made as code was told that the claim is each call's. A definition over sets is asked at its calls alone, so there nobody asked before.
func TestAClaimFoundFalseStaysFalse(t *testing.T) {
	planted.Beside(t)
	const push = "set Low(S) = set { l ∈ record { items ∈ Array(S), size ∈ Nat } : l.size <= len(l.items) && len(l.items) <= 100 }\n" +
		"fn push(S, l ∈ Low(S) inout, x ∈ S) () ensure l'.size == l.size + 1\n{\n" +
		"    if l.size >= len(l.items) { l.items := array { x : _ ∈ 0..500 } } else { () }\n    l.items[l.size] := x\n    l.size := l.size + 1\n}\n"
	of := func(body string) string {
		return push + "export fn main() (Int) {\n    var l := record { items : array { 0 : _ ∈ 0..15 }, size : 0 }\n    " + body + "\n    l.size\n}"
	}
	const says = "push(Int), line 6: the body does not establish its `ensure`, l' ∈ set {"
	inLoop := of("loop i = 0 invariant 0 <= i { i > 9 -> (); else -> { push(l, i); again(i + 1) } }")
	logicAsk(t, []logicCase{
		{"called once", of("push(l, 7)"), says},
		{"in a loop that ends before", inLoop, says},
		{"in a loop within a loop", of("loop i = 0 { i > 2 -> (); else -> { loop j = 0 { j > 2 -> (); else -> { push(l, j); again(j + 1) } }; again(i + 1) } }"), says},
	})
	logicPlanted(t, &eval.PlantFalseClaimForgotten, "forgotten by the loop that ran it", inLoop, "")
}

// A RECORD THAT IS LENT SAYS ITS SETS as one that is given does.
func TestALentRecordSaysItsSets(t *testing.T) {
	planted.Beside(t)
	const pop = "fn pop(S, l ∈ record { items ∈ Array(S), size ∈ Nat } inout) (x ∈ S) where 0 < l.size && l.size <= len(l.items) { l.size := l.size - 1; l.items[l.size] }\n"
	const src = pop + "export fn f(n ∈ 0..9) (Int) { var l := record { items : array { k : k ∈ 0..15 }, size : 3 }; pop(l) + n }"
	logicAsk(t, []logicCase{
		{"integers", src, ""},
		{"texts", pop + "export fn f(n ∈ 0..9) (Int) { var l := record { items : array { \"a\" : k ∈ 0..15 }, size : 3 }; pop(l) + n }", "String"},
	})
	logicPlanted(t, &eval.PlantLentRecordUnread, "a cell of a record unread", src, "is left out of this call, and nothing given says which it is")
}

// A DEFINITION OVER SETS THAT NOTHING CALLS IS ASKED ITS CLAIMS, at texts: it was asked at the sets it is called at, and so at none.
func TestADefinitionOverSetsIsAskedUncalled(t *testing.T) {
	planted.Beside(t)
	const g = "export fn g(n ∈ 0..9) (Int) { n }"
	const lost = "fn lost(S, t ∈ Array(S)) (r ∈ Array(S)) ensure len(r) == len(t) + 1 { t }\n" + g
	const up = "fn up(S, x ∈ S) (r ∈ Int) ensure r == x + 1 { x + 1 }\n" + g
	const alike = "fn L(S, x ∈ S, y ∈ S) () ensure x == y { }\n" + g
	logicAsk(t, []logicCase{
		{"a false one", lost, "the body does not establish its `ensure`, len(r) == len(t) + 1"},
		{"a true one", "fn same(S, t ∈ Array(S)) (r ∈ Array(S)) ensure len(r) == len(t) { alloc(array { t[k] : k ∈ 0..len(t) - 1 }) }\n" + g, ""},
		{"one of numbers alone, which texts say nothing of", up, ""},
		{"a false theorem", alike, "L(String), line 1: the body does not establish its `ensure`, x == y"},
		{"a true one", "fn L(S, x ∈ S, y ∈ S) () where x == y ensure y == x { }\n" + g, ""},
		{"a theorem of numbers alone", "fn L(S, x ∈ S) () where x > 0 ensure x + 1 > 1 { }\n" + g, ""},
	})
	logicPlanted(t, &eval.PlantUncalledTheoremUnasked, "a theorem asked nothing", alike, "")
	logicPlanted(t, &eval.PlantUncalledFamilyUnasked, "asked nothing", lost, "")
	logicPlanted(t, &eval.PlantMemberForgottenAgain, "the member at texts, taken for the program's own", up, "up(String): ")
}

// A CLAIM'S LINE IS THAT OF THE HEADER WHICH WROTE IT, where two name one set. It is seen in what is said of a claim nobody asks, so a fault that asks nobody stands beside.
func TestTwoHeadersOfOneSetAreTwoPlaces(t *testing.T) {
	planted.Beside(t)
	const src = "set Price = set { n ÷ 100 : n ∈ 0..100 }\nfn price(c ∈ 0..100) (Price) { c ÷ 100 }\n\nfn dear(c ∈ 0..10^6) (Price) { c ÷ 100 }\nexport fn f(c ∈ 0..100) (Bool) { price(c) < 3 && dear(c) < 3 }"
	logicAsk(t, []logicCase{{"the second's", src, "dear, line 4: "}})
	if !planted.Due(t) {
		return
	}
	told := func(want string, faults ...*bool) {
		t.Helper()
		planting(t, faults, func() {
			if err := logicGen(t, src); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("want %q told, got %v", want, err)
			}
		})
	}
	told("dear, line 4: its result's set", &eval.PlantNumbersSayNothing)
	told("dear, line 1: its result's set", &eval.PlantNumbersSayNothing, &core.PlantSetsLineShared)
}
