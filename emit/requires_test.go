package emit_test

import (
	"strings"
	"testing"
)

// A DEFINITION'S CONTRACT IS CHECKED AT ITS CALLS (ADR 0028). Each test pins one rule with a program whose verdict changes when
// the rule is removed, compiled by the compiler that ships. These ran the old pipeline's two steps, reduce with the contracts
// marked and DischargeRequires; its test that the marks change nothing they do not check (TestTheMarksLeaveTheResidualUnchanged)
// was of the reducer's marks, and retired with them: a claim is a statement of IR_A now (ADR 0204), decided with the rest.

// dischargeGo is src compiled on Go, answering its refusal (compileOn).
func dischargeGo(t *testing.T, src string) (struct{}, error) {
	t.Helper()
	_, err := compileOn(t, "go", src)
	return struct{}{}, err
}

// A RANGE, AT A CALL: an argument the caller cannot keep inside the declared
// range is refused, one it can is not, and a literal is decided as the call
// reduces. `digits18` given a value past 10^18 printed its low 18 digits.
func TestADeclaredRangeIsAnObligationAtTheCall(t *testing.T) {
	const g = `fn g(x ∈ 0..9) (Int) { x + 1 }
`
	if _, err := dischargeGo(t, g+`export fn f(n ∈ 0..1000) (Int) { g(n) }`); err == nil || !strings.Contains(err.Error(), "g's parameter x") {
		t.Errorf("n ∈ [0, 1000] is not inside g's [0, 9]; got %v", err)
	}
	if _, err := dischargeGo(t, g+`export fn f(n ∈ 0..9) (Int) { g(n) }`); err != nil {
		t.Errorf("n ∈ [0, 9] keeps g's contract: %v", err)
	}
	if _, err := dischargeGo(t, g+`export fn f(n ∈ Int) (Int) { g(12) }`); err == nil || !strings.Contains(err.Error(), "a call passes 12") {
		t.Errorf("the literal 12 is outside [0, 9]; got %v", err)
	}
}

// EACH LAYER PROVES WHAT IT CAN. `Rem64(h, l, k)` is ≥ 0 by its declared result,
// which the interval analysis reads, and < k by its `ensures`, which only the
// refinement layer reads: neither proves `[0, k − 1]` alone.
func TestIntervalsAndEnsuresShareARange(t *testing.T) {
	_, err := dischargeGo(t, `use go/math/bits as b
fn d(g ∈ 0..999999999999999999) (Int) { g % 10 + 1 }
export fn f(h ∈ 0..2^64-1, l ∈ 0..2^64-1) (Int) { d(b.Rem64(h, l, 1000000000000000000)) }`)
	if err != nil {
		t.Errorf("Rem64's result is in [0, 10^18 − 1] by its range and its ensures together: %v", err)
	}
	// With no primitive around the argument — the definition returns it — the
	// walk collects nothing on its way down, and the mark must collect the
	// guarantee itself.
	_, err = dischargeGo(t, `use go/math/bits as b
fn d(g ∈ 0..999999999999999999) (Int) { g }
export fn f(h ∈ 0..2^64-1, l ∈ 0..2^64-1) (Int) { d(b.Rem64(h, l, 1000000000000000000)) }`)
	if err != nil {
		t.Errorf("the mark collects Rem64's ensures when nothing above it does: %v", err)
	}
}

// ABOVE THE WORD, A RANGE IS EXACT (ADR 0179, which replaced ADR 0029's bit length): `fact(25 + n)` is at most 40!, about
// 2^159, which is in a parameter declared 0..2^200 and not in one declared 0..2^100, which is refused.
func TestARangeAboveTheWordIsExact(t *testing.T) {
	const src = `fn fact(n ∈ 0..40) (0..2^200) {
    loop acc = 1, i = 2 { i > n -> acc; else -> again(acc * i, i + 1) }
}
fn render(x ∈ 0..RANGE) (Int) { if x == 0 { 0 } else { 1 } }
export fn f(n ∈ 0..15) (Int) { render(fact(25 + n)) }`
	if _, err := dischargeGo(t, plantOnce(t, src, "RANGE", "2^200")); err != nil {
		t.Errorf("the same type as argument and as result is one set: %v", err)
	}
	if _, err := dischargeGo(t, plantOnce(t, src, "RANGE", "2^100")); err == nil {
		t.Error("a 201-bit result does not fit a 101-bit parameter")
	}
	// Where bit length and exactness DISAGREED: a result declared up to 2^201 − 1 into a parameter declared up to 2^200. ADR
	// 0029 accepted it as one set of 201 bits; exactly, what the call owes is of the value its argument is, at most 40!, which
	// is in 0..2^200 whatever fact's header says, so it is accepted for that reason now.
	wider := plantOnce(t, plantOnce(t, src, "RANGE", "2^200"),
		"fn fact(n ∈ 0..40) (0..2^200)", "fn fact(n ∈ 0..40) (0..2^201-1)")
	if _, err := dischargeGo(t, wider); err != nil {
		t.Errorf("40! is in 0..2^200, whatever fact's wider claim: %v", err)
	}
}

// A `where`, AT A CALL, over the call's arguments — an exported definition's
// included, when the call is inside the program. A closed condition is decided
// with no context; one the caller's facts refute is refused.
func TestAWhereIsAnObligationAtTheCall(t *testing.T) {
	const h = `fn h(a ∈ Int, b ∈ Int) (Int) where a < b { b - a }
`
	if _, err := dischargeGo(t, h+`export fn f(n ∈ 0..10) (Int) { h(n, 20) }`); err != nil {
		t.Errorf("n ≤ 10 < 20: %v", err)
	}
	if _, err := dischargeGo(t, h+`export fn f(n ∈ 0..30) (Int) { h(n, 20) }`); err == nil || !strings.Contains(err.Error(), "h requires") {
		t.Errorf("n may reach 30, past 20; got %v", err)
	}
	if _, err := dischargeGo(t, h+`export fn f(n ∈ Int) (Int) { h(5, 3) }`); err == nil {
		t.Error("(< 5 3) is false at the call and must be refused")
	}
	// A PURE ARGUMENT GOES INTO THE CONDITION AS ITSELF. The table is used twice,
	// so β binds it to a name whose length nothing knows; read as the literal, its
	// length folds to 3 (examples/json/tokenize.oro's shape).
	if _, err := dischargeGo(t, `fn s2(s ∈ Array(Int)) (Int) where len(s) < 10 { s[0] + s[1] }
export fn f(n ∈ Int) (Int) { s2(array { 1, 2, 3 }) }`); err != nil {
		t.Errorf("a three-element literal is shorter than 10: %v", err)
	}
}

// AN INFINITE ENDPOINT'S FINITE SIDE IS STILL AN OBLIGATION: `(int 0 +inf)` is
// `0 <= n`, carried by the call's own condition.
func TestAnInfiniteRangesFiniteSideIsChecked(t *testing.T) {
	if _, err := dischargeGo(t, "fn k(n ∈ 0..) (Int) { n + 1 }\nexport fn f(m ∈ -5..5) (Int) { k(m) }"); err == nil {
		t.Error("m may be −5, below k's 0")
	}
}

// THE SIGN IS PART OF A PARAMETER'S SET, as an obligation at a call: a negative
// value is not in `(int 0 (pow 2 200))`, whether it arrives as a literal or as
// an interval the analysis found.
func TestTheSignIsPartOfAParametersSet(t *testing.T) {
	const g = "fn g(x ∈ LO..2^200) (Int) { if x == 0 { 0 } else { 1 } }\nexport fn f(n ∈ -5..5) (Int) "
	nat := plantOnce(t, g, "LO", "0")
	zed := plantOnce(t, g, "LO", "-2^200")
	if _, err := dischargeGo(t, nat+`{ g(-5) }`); err == nil || !strings.Contains(err.Error(), "a call passes -5") {
		t.Errorf("-5 is not in [0, 2^201); got %v", err)
	}
	if _, err := dischargeGo(t, zed+`{ g(-5) }`); err != nil {
		t.Errorf("-5 is in (−2^201, 2^201): %v", err)
	}
	if _, err := dischargeGo(t, nat+`{ g(n) }`); err == nil || !strings.Contains(err.Error(), "g's parameter x") {
		t.Errorf("n ∈ [−5, 5] is not in [0, 2^201); got %v", err)
	}
	if _, err := dischargeGo(t, nat+`{ g(n + 5) }`); err != nil {
		t.Errorf("n + 5 ∈ [0, 10] is in [0, 2^201): %v", err)
	}
}

// A DECLARED RESULT ABOVE THE WORD IS A CLAIM LIKE ANY OTHER (ADR 0179, amending 0029): every end of its set is decided at the
// definition, exactly at any size. Under ADR 0029 the bound was one per program, so `h`'s declared 2^100 was checked only at
// the program's 2^201 and h returned 2^150 into g's 0..2^100; now h's false claim is refused where it is made, whatever the
// program's widest set, and a true one proves g's obligation.
func TestADeclaredResultAboveTheWordIsDecidedExactly(t *testing.T) {
	const src = `fn h(n ∈ 0..1) (0..2^100) { (2^POW) * (n + 1) }
fn g(x ∈ 0..2^100) (0..2^200) { x + 0 }
export fn calc(n ∈ 0..1) (0..2^200) { g(h(n)) }`
	if _, err := dischargeGo(t, plantOnce(t, src, "POW", "150")); err == nil || !strings.Contains(err.Error(), "result <= 1267650600228229401496703205376") {
		t.Errorf("h's 2^150 against its 0..2^100 must be refused where it is claimed; got %v", err)
	}
	if _, err := dischargeGo(t, plantOnce(t, src, "POW", "99")); err != nil {
		t.Errorf("h's 2^99 · (n + 1) is in 0..2^100, which proves g's parameter: %v", err)
	}
	// and a signed program changes nothing: the claim is h's own
	signed := plantOnce(t, plantOnce(t, src, "POW", "150"), "export fn calc(n ∈ 0..1) (0..2^200)", "export fn calc(n ∈ 0..1) (-2^200..2^200)")
	if _, err := dischargeGo(t, signed); err == nil || !strings.Contains(err.Error(), "result <= 1267650600228229401496703205376") {
		t.Errorf("a signed program's widest set does not make h's false claim true; got %v", err)
	}
}
