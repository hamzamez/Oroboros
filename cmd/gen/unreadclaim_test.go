package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
)

// A CLAIM ON WHAT A BODY DOES NOT READ IS OWED AT EVERY SIZE (finding 224). A parameter's range was dropped with its argument
// where an end is past int64, and a table's where its element's is; so the `ensure` a definition's claims prove of any n in its set was a
// false fact of one outside it, and the last program here read past its table's end on every target.
func TestAnUnreadClaimIsOwedAtEverySize(t *testing.T) {
	for _, c := range []struct {
		what, src, good, bad, msg string
		plant                     *bool
	}{
		{"a parameter", "fn f(n ∈ 0..2^64-1) (0..1) { 0 }\nexport fn r(x ∈ RANGE) { f(x) }\n", "0..2^64-1", "-5..5", "requires 0 <= x", &core.PlantHoistedPastWord},
		{"past the double word", "fn f(n ∈ 0..2^130) (0..1) { 0 }\nexport fn r(x ∈ RANGE) { f(x) }\n", "0..2^130", "0..2^131", "does not follow", &core.PlantHoistedPastWord},
		{"a record's component", "fn f(p ∈ record { a ∈ 0..2^64-1, b ∈ Int }) (Int) { p.b }\nexport fn r(x ∈ RANGE) { f(record { a : x, b : 1 }) }\n",
			"0..5", "-5..5", "requires 0 <= x", &core.PlantHoistedPastWord},
		{"a binder", "export fn r(x ∈ RANGE) { y ∈ 0..2^64-1 = x\n 5 }\n", "0..5", "-5..5", "the claim y ∈ 0..2^64-1", &core.PlantHoistedPastWord},
		{"a table", "fn f(t ∈ Array(0..2^64-1)) (Int) { len(t) }\nexport fn r(x ∈ RANGE) { f(array { x, 7 }) }\n", "0..5", "-5..5",
			"takes a table in Array(0..18446744073709551615)", &core.PlantHoistedPastWord},
		{"a table's component", "fn f(t ∈ Array((0..2^64-1, 0..9))) (Int) { len(t) }\nexport fn r(x ∈ RANGE) { f(array { (x, 1), (3, 2) }) }\n", "0..5", "-5..5",
			"takes a table in Array(0..18446744073709551615)", &core.PlantHoistedPastWord},
		{"its ensure is a fact", "fn f(n ∈ 0..2^64-1) (r ∈ 0..1) ensure r <= n { 0 }\n" +
			"export fn r(t ∈ Array(0..9), x ∈ RANGE) (0..20) where len(t) == 6 { k = f(x)\n t[x] + k }\n", "0..5", "-5..5", "requires 0 <= x", &core.PlantHoistedPastWord},
	} {
		at := func(r string) string { return strings.ReplaceAll(c.src, "RANGE", r) }
		if _, err := onGo(t, at(c.good)); err != nil {
			t.Errorf("%s: %v", c.what, err)
		}
		// the old's words, or the evaluator's: the parameter's set, not proven of the argument
		if _, err := onGo(t, at(c.bad)); !says(err, c.msg+"|, which is not proven here") {
			t.Errorf("%s, false: want a refusal saying %q, got %v", c.what, c.msg, err)
		}
		func() {
			defer oldPath()() // the old reducer's hoisting, which the evaluator does not do: it goes at step 5(e1)
			*c.plant = true
			_, err := onGo(t, at(c.bad))
			*c.plant = false
			if err != nil {
				t.Errorf("%s: under its fault it is refused (%v), so the case cannot fail", c.what, err)
			}
		}()
	}
}

// AN INVARIANT READS THROUGH A CALL'S MARK (the book's finding 302), which is the identity on its value, and the mark is still owed: a
// parameter that only an invariant reads, or a ∀ does, is its call's claim as any other is.
func TestAnInvariantReadsThroughAMark(t *testing.T) {
	const loop = "fn q(n ∈ 0..2^31, b ∈ 2..2^31) {\n    loop a = n invariant 0 <= a && a <= n {\n        a >= b -> again(a - b)\n        else -> a\n    }\n}\n" +
		"export fn r(x ∈ 0..2^31, y ∈ 2..2^31) { q(x, y) }\n"
	if _, err := onGo(t, loop); err != nil {
		t.Errorf("the division by subtraction: %v", err)
	}
	func() {
		defer oldPath()() // the old reducer's marks: they go at step 5(e1)
		core.PlantBoundMarkOpaque = true
		_, err := onGo(t, loop)
		core.PlantBoundMarkOpaque = false
		if err == nil {
			t.Error("with a mark left in the invariant it should be refused on entry, so the case cannot fail")
		}
	}()
	for what, src := range map[string]string{
		"an invariant": "fn q(n ∈ 0..10, b ∈ 2..100) { loop a = 0 invariant 0 <= a && a <= n { a >= b -> again(0); else -> a } }\n" +
			"export fn r(x ∈ RANGE, y ∈ 2..100) { q(x, y) }\n",
		"a ∀": "fn q(n ∈ 0..10) (0..1) { assert ∀ k ∈ 0..3 : k <= n || k <= 3\n 0 }\nexport fn r(x ∈ RANGE) { q(x) }\n",
	} {
		at := func(r string) string { return strings.ReplaceAll(src, "RANGE", r) }
		if _, err := onGo(t, at("0..10")); err != nil {
			t.Errorf("%s: %v", what, err)
		}
		if _, err := onGo(t, at("0..100")); !says(err, "q's parameter n, declared in 0..10, requires|q's parameter n is in 0..10, which is not proven here") {
			t.Errorf("%s: want the call refused, got %v", what, err)
		}
		func() {
			defer oldPath()() // the old reducer's marks, which the evaluator does not make: they go at step 5(e1)
			core.PlantBoundMarkUnowed = true
			_, err := onGo(t, at("0..100"))
			core.PlantBoundMarkUnowed = false
			if err != nil {
				t.Errorf("%s: with a mark under a binder owed by nothing it is refused (%v), so the case cannot fail", what, err)
			}
		}()
	}
}

// AN ASSUMED ≠ DISCHARGES THE SAME ≠ AT A CALL (the book's finding 301), as it does at a primitive's.
func TestAnAssumedDisequalityIsACalls(t *testing.T) {
	const src = "set I32 = -2^31..2^31-1\nfn divide(x ∈ I32, y ∈ I32) where y != 0 { x / y }\nexport fn run(x ∈ I32, y ∈ I32) where y != 0 { divide(x, y) }\n"
	if _, err := onGo(t, src); err != nil {
		t.Error(err)
	}
	if _, err := onGo(t, strings.Replace(src, "y ∈ I32) where y != 0 { divide", "y ∈ I32) where y != 1 { divide", 1)); err == nil ||
		!strings.Contains(err.Error(), "divide requires y != 0") { // `at a call`, the old's; `which does not follow here`, the evaluator's
		t.Errorf("y != 1: want y != 0 refused, got %v", err)
	}
	defer oldPath()() // the refinement layer's, the old compiler's: it goes at step 5(e1)
	emit.PlantNeGoalUnmatched = true
	_, err := onGo(t, src)
	emit.PlantNeGoalUnmatched = false
	if err == nil {
		t.Error("with an assumed ≠ unread the call should be refused, so the case cannot fail")
	}
}

// A RECORD IS HANDED ON (the book's finding 308): a definition that takes a record calls another that does with its own.
func TestARecordIsHandedOn(t *testing.T) {
	const src = "set Place = record { lat ∈ -90..90, lon ∈ -180..180 }\n" +
		"fn north?(p ∈ Place) (Bool) { p.lat > 0 }\nfn east?(p ∈ Place) (Bool) { p.lon > 0 }\n" +
		"fn away(p ∈ Place) (Place) { p with { lat : if p.lat < 0 { 0 - p.lat } else { p.lat } } }\n" +
		"fn code(p ∈ Place) (0..3) { (if north?(p) { 1 } else { 0 }) + (if east?(p) { 2 } else { 0 }) }\n" +
		"fn both(p ∈ Place, q ∈ Place) (0..33) { code(away(away(p))) * 10 + code(q) }\n" +
		"export fn f(a ∈ -90..90, b ∈ -90..90) (Int) { both(record { lat : a, lon : 2 }, record { lat : b, lon : 2 }) }\n"
	if _, err := onGo(t, src); err != nil {
		t.Error(err)
	}
	if _, err := onGo(t, strings.Replace(src, "a ∈ -90..90", "a ∈ -91..90", 1)); !says(err, "declared in -90..90|p.lat is in -90..90, which is not proven here") {
		t.Errorf("a latitude past the pole: want it refused, got %v", err)
	}
	defer oldPath()() // the old reducer's currying: it goes at step 5(e1)
	core.PlantCurriedCallsCurried = true
	_, err := onGo(t, src)
	core.PlantCurriedCallsCurried = false
	if err == nil || !strings.Contains(err.Error(), "arity") {
		t.Errorf("with the calls of a curried definition as they were: want an arity error, got %v", err)
	}
}

// A CHOICE IN A TAIL IS A TAIL (ADR 0202): tailOK reads each of its arms, and the differential case `tail-choice` runs it.
func TestAChoiceInATailIsATail(t *testing.T) {
	const src = "export fn f(n ∈ 0..1000) (0..1001) {\n    loop i = 0, s = 0 {\n        i >= n -> i\n        else -> {\n            j = i + 1\n" +
		"            case {\n                j > 500 -> again(j, 1)\n                else -> if j > 400 { again(j, 2) } else { again(j, 3) }\n            }\n        }\n    }\n}\n"
	if _, err := onGo(t, src); err != nil {
		t.Error(err)
	}
	bad := strings.Replace(src, "again(j, 2)", "again(j)", 1)
	if _, err := onGo(t, bad); err == nil || !strings.Contains(err.Error(), "again takes 2 argument(s)") {
		t.Errorf("an arm of another arity: want it refused, got %v", err)
	}
}
