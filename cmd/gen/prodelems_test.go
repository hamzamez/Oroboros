package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

// A TABLE OF PRODUCTS OWES ITS ELEMENTS (the book's finding 212), at a call, of a buffer lent, of what a definition answers or leaves in
// one; so does a table that a variant holds. Each program is accepted with n in the set, and refused with n past it, and each fault
// accepts the second: with f's answer believed, u[k] is read past u's end.
func TestATableOfProductsOwesItsElements(t *testing.T) {
	const mk = "fn mk(n ∈ 0..TOP) { var b := array { (0, 0) : _ ∈ 0..3 }\n b[0] := (n, 1)\n b }\n"
	const mkr = "fn mk(n ∈ 0..TOP) { var b := array { record { x : 0, y : 0 } : _ ∈ 0..3 }\n b[0] := record { x : n, y : 1 }\n b }\n"
	const use = "    u = array { 1, 2, 3, 4, 5, 6, 7, 8, 9, 10 }\n    k = f(mk(n))\n    u[k]\n}\n"
	const elems, result = "requires ∀", "is in Array(0..9)"
	for _, c := range []struct {
		what, src, msg string
		plant          *bool
	}{
		{"a table of tuples", mk + "fn f(t ∈ Array((0..9, 0..9))) (r ∈ 0..9) ensure 0 <= r && r <= 9 { if len(t) > 0 { t[0][0] } else { 0 } }\n" +
			"export fn g(n ∈ 0..TOP) (Int) {\n" + use, elems, &emit.PlantProductElementsUnowed},
		{"a table of records", mkr + "fn f(t ∈ Array(record { x ∈ 0..9, y ∈ 0..9 })) (r ∈ 0..9) ensure 0 <= r && r <= 9 { if len(t) > 0 { t[0].x } else { 0 } }\n" +
			"export fn g(n ∈ 0..TOP) (Int) {\n" + use, elems, &emit.PlantProductElementsUnowed},
		{"a literal's column", "fn f(t ∈ Array((0..255, 0..9))) (r ∈ 0..255) ensure 0 <= r { if len(t) > 0 { t[0][0] } else { 0 } }\n" +
			"export fn g(n ∈ 0..TOP) (Int) { f(array { (n * 20, 1), (3, 4) }) }\n", "takes a table in Array(0..255)", &emit.PlantProductElementsUnowed},
		{"a buffer lent", "fn f(t ∈ Array((0..9, 0..9)) linear) (r ∈ 0..9) ensure 0 <= r && r <= 9 { if len(t) > 0 { t[0][0] } else { 0 } }\n" +
			"export fn g(n ∈ 0..TOP) (Int) { var b := array { (0, 0) : _ ∈ 0..3 }\n b[0] := (n, 1)\n f(b) }\n", elems, &emit.PlantProductElementsUnowed},
		{"what is left in one", "fn f(t ∈ Array((0..9, 0..9)) linear, n ∈ 0..TOP) (Int) { if len(t) > 0 { t[0] := (n, 1) }\n 0 }\n" +
			"export fn g(n ∈ 0..TOP) (Int) { var b := array { (0, 0) : _ ∈ 0..3 }\n f(b, n) }\n", result, &ir.PlantProductResultUnclaimed},
		{"and by a record's component", "fn f(t ∈ Array(record { x ∈ 0..9, y ∈ 0..9 }) linear, n ∈ 0..TOP) (Int) { if len(t) > 0 { t[0].x := n }\n 0 }\n" +
			"export fn g(n ∈ 0..TOP) (Int) { var b := array { record { x : 0, y : 0 } : _ ∈ 0..3 }\n f(b, n) }\n", result, &core.PlantHeaderUnshaped},
		{"what is answered", "fn mk(n ∈ 0..TOP) (Array((0..9, 0..9))) { var b := array { (0, 0) : _ ∈ 0..3 }\n b[0] := (n, 1)\n b }\n" +
			"export fn g(n ∈ 0..TOP) (Int) { t = mk(n)\n len(t) }\n", result, &ir.PlantProductResultUnclaimed},
		{"records answered", "fn mk(n ∈ 0..TOP) (Array(record { x ∈ 0..9, y ∈ 0..9 })) { var b := array { record { x : 0, y : 0 } : _ ∈ 0..3 }\n" +
			" b[0] := record { x : n, y : 1 }\n b }\nexport fn g(n ∈ 0..TOP) (Int) { t = mk(n)\n len(t) }\n", result, &ir.PlantProductResultUnclaimed},
		{"a table an option holds", "fn f(m ∈ Option(Array(0..9))) (r ∈ 0..9) ensure 0 <= r { case m { 'some(t) -> if len(t) > 0 { t[0] } else { 0 }; 'none -> 0 } }\n" +
			"export fn g(n ∈ 0..TOP) (Int) { f('some(array { n, 3 })) }\n", "takes a table in Array(0..9)", &core.PlantPayloadElementsUnowed},
	} {
		at := func(top string) string { return strings.ReplaceAll(c.src, "TOP", top) }
		if _, err := onGo(t, at("9")); err != nil {
			t.Errorf("%s: %v", c.what, err)
		}
		// the old says a table's set by what it takes, the evaluator by its sentence, "f's parameter t is in Array(…)"
		if _, err := onGo(t, at("1000")); !says(err, c.msg+"|requires ∀|the body does not establish its result in|the body does not establish that|, which is not proven here") {
			t.Errorf("%s, false: want a refusal saying %q, got %v", c.what, c.msg, err)
		}
		restore := oldPath() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
		*c.plant = true
		_, err := onGo(t, at("1000"))
		*c.plant = false
		restore()
		if err != nil {
			t.Errorf("%s: under its fault it is refused (%v), so the case cannot fail", c.what, err)
		}
	}
	// what a header says of a table of records, or of products, is read flat
	for what, p := range map[string]*bool{"records": &emit.PlantRecordTableKept, "a result": &emit.PlantResultUnflattened} {
		restore := oldPath() // the old compiler's fault: its rule and this witness go at step 5(e1)
		*p = true
		_, err := onGo(t, "fn mk(n ∈ 0..9) (Array(record { x ∈ 0..9, y ∈ 0..9 })) { var b := array { record { x : 0, y : 0 } : _ ∈ 0..3 }\n"+
			" b[0] := record { x : n, y : 1 }\n b }\nexport fn g(n ∈ 0..9) (Int) { t = mk(n)\n len(t) }\n")
		*p = false
		restore()
		if err == nil {
			t.Errorf("%s unflattened at a header: accepted, so the case cannot fail", what)
		}
	}
}

// A CLAIM OVER A SUM IS ITS CASES' (the book's finding 180): ∀ m ∈ 1 + X : R(f(m)) is R(f('none)) ∧ ∀ p ∈ X : R(f('some(p))), the sum
// inside a sum, beside another, and a variant of the program's.
func TestAClaimOverASumIsItsCases(t *testing.T) {
	for _, c := range []struct{ what, yes, no, msg string }{
		{"an option", "fn f(m ∈ Option(0..9)) (0..9) { case m { 'some(x) -> 9 - x; 'none -> 0 } }\nexport fn g(n ∈ 0..9) (Int) { f('some(n)) }\n",
			"fn f(m ∈ Option(0..9)) (0..9) { case m { 'some(x) -> 10 - x; 'none -> 0 } }\nexport fn g(n ∈ 0..9) (Int) { f('some(n)) }\n", "where m is 'some"},
		{"its other case", "fn f(m ∈ Option(0..9)) (1..9) { case m { 'some(x) -> if x > 0 { x } else { 1 }; 'none -> 1 } }\nexport fn g(n ∈ 0..9) (Int) { f('some(n)) }\n",
			"fn f(m ∈ Option(0..9)) (1..9) { case m { 'some(x) -> if x > 0 { x } else { 1 }; 'none -> 0 } }\nexport fn g(n ∈ 0..9) (Int) { f('some(n)) }\n", "where m is 'none"},
		{"two", "fn f(m ∈ Option(0..9), k ∈ 0..9, o ∈ Option(0..9)) (0..18) { (case m { 'some(x) -> x; 'none -> k }) + (case o { 'some(x) -> x; 'none -> 0 }) }\nexport fn g(n ∈ 0..9) (Int) { f('some(n), n, 'none) }\n",
			"fn f(m ∈ Option(0..9), k ∈ 0..9, o ∈ Option(0..9)) (0..17) { (case m { 'some(x) -> x; 'none -> k }) + (case o { 'some(x) -> x; 'none -> 0 }) }\nexport fn g(n ∈ 0..9) (Int) { f('some(n), n, 'none) }\n", "result <= 17"},
		{"one inside one", "fn f(m ∈ Option(Option(0..9))) (0..9) { case m { 'some(o) -> case o { 'some(x) -> x; 'none -> 1 }; 'none -> 0 } }\nexport fn g(n ∈ 0..9) (Int) { f('some('some(n))) }\n",
			"fn f(m ∈ Option(Option(0..9))) (0..8) { case m { 'some(o) -> case o { 'some(x) -> x; 'none -> 1 }; 'none -> 0 } }\nexport fn g(n ∈ 0..9) (Int) { f('some('some(n))) }\n", "result <= 8"},
		{"a program's own", "set S = 'a ∪ 'b ∪ 'c\nfn f(s ∈ S, n ∈ 0..9) (0..9) { case s { 'a -> 1; 'b -> n; 'c -> 9 - n } }\nexport fn g(n ∈ 0..9) (Int) { f('b, n) }\n",
			"set S = 'a ∪ 'b ∪ 'c\nfn f(s ∈ S, n ∈ 0..9) (0..9) { case s { 'a -> 1; 'b -> n; 'c -> 10 - n } }\nexport fn g(n ∈ 0..9) (Int) { f('b, n) }\n", "where s is 'c"},
	} {
		if _, err := onGo(t, c.yes); err != nil {
			t.Errorf("%s: %v", c.what, err)
		}
		// the old names the case a claim over a sum fails in; the evaluator decides it over the join, the same refusal
		if _, err := onGo(t, c.no); !says(err, c.msg+"|the body does not establish") {
			t.Errorf("%s, false: want a refusal saying %q, got %v", c.what, c.msg, err)
		}
		restore := oldPath() // the old compiler's fault: its rule and this witness go at step 5(e1)
		emit.PlantSumClaimRefused = true
		_, err := onGo(t, c.yes)
		emit.PlantSumClaimRefused = false
		restore()
		if err == nil || !strings.Contains(err.Error(), "a function has no set") {
			t.Errorf("%s: with no case taken %v; want the refusal as it was", c.what, err)
		}
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantVariantNoSet = true
	_, err := onGo(t, "set S = 'a ∪ 'b\nfn f(s ∈ S, n ∈ 0..9) (0..9) { case s { 'a -> 1; 'b -> n } }\nexport fn g(n ∈ 0..9) (Int) { f('b, n) }\n")
	emit.PlantVariantNoSet = false
	if err == nil {
		t.Error("with a program's variant no set it is accepted: the case cannot fail")
	}
	// a payload past its set is refused at the call
	if _, err := onGo(t, "fn f(m ∈ Option(Option(0..9))) (0..9) { case m { 'some(o) -> case o { 'some(x) -> x; 'none -> 1 }; 'none -> 0 } }\n"+
		"export fn g(n ∈ 0..10) (Int) { f('some('some(n))) }\n"); err == nil {
		t.Error("a payload past its set is accepted at the call")
	}
}
