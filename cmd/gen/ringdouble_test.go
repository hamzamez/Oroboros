package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// codeOf is what gen writes of src for target.
func codeOf(t *testing.T, target, src string) (string, error) {
	t.Helper()
	return surfaceGen(t, target, map[string]string{"p.oro": src})
}

// THE DOUBLE WORD'S RING IS COMPUTED IN WORDS (ir/ringdouble.go): a number modulo 2^128 by its two digits, one product of two words held in two and the rest in one, whatever the term comes to on the way; and so is a value proven in two words whose term leaves them. Each of these was refused, or an integer of any size, and is again where a part of it is
// taken away. That each answers right is cmd/build's (TestRandomResiduesAnswer).
func TestTheDoubleWordsRing(t *testing.T) {
	const word, set = "a ∈ 0..2^63-1, b ∈ 0..2^63-1, c ∈ 0..2^63-1, d ∈ 0..2^63-1", "0..2^64-1"
	state := func(step, read string) string {
		return "export fn f(n ∈ 0..1000000) (" + set + ") { s = loop i = 0, s = 0x9E3779B97F4A7C15 { i >= n -> s; else -> again(i + 1, " + step + ") }; " + read + " }"
	}
	for _, c := range []struct {
		what, src, needs string // what Go's text holds where it is computed in words
		plant            *bool
	}{
		{"a product modulo 2^128", state("(s * 0xda942042e4dd58b5) mod 2^128", "s >> 64"), "bits.Mul64", &ir.PlantRingOfOneWordOnly},
		{"its state's high digit by a division", state("(s * 0xda942042e4dd58b5) mod 2^128", "s / 2^64"), "bits.Mul64", &ir.PlantRingOfOneWordOnly},
		{"a square and a number of two words", state("(s * s + 0x5851f42d4c957f2d14057b7ef767814f) mod 2^128", "s >> 64"), "bits.Add64", &ir.PlantRingOfOneWordOnly},
		{"a modulus between the words", state("(s * s - 3) mod 2^96", "s >> 64"), "bits.Sub64", &ir.PlantRingOfOneWordOnly},
		{"a value in two words, its term in none", "export fn f(" + word + ") (0..2^62-1) { (a * b * 4 + c * d * 4 - c * d * 4) / 2^66 }", "bits.Mul64", &ir.PlantFitOfOneWord},
		{"one that may be negative", "export fn f(" + word + ") (-2^62..2^62) { (a * b * 4 + c * d * 2 - a * b * 5) >> 66 }", "bits.Mul64", &ir.PlantFitOfOneWord},
		{"a rotation of a word", "export fn f(x ∈ " + set + ", r ∈ 0..63) (" + set + ") { ((x >> r) | (x << ((64 - r) mod 64))) mod 2^64 }", "<<", &ir.PlantShiftByAConstantOnly},
		{"a shift by nothing", "export fn f(" + word + ") (0..2^44-1) { ((a * b) >> 0) mod 2^44 }", "*", &ir.PlantShiftByNothingKept},
		{"a shift by a parameter (the book's finding 322)", "export fn f(x ∈ " + set + ", k ∈ 0..63) (" + set + ") { (x << k) mod 2^64 }", "<<", &ir.PlantShiftCountComputedOnly},
	} {
		code, err := codeOf(t, "go", c.src)
		if err != nil || strings.Contains(code, "big.") || !strings.Contains(code, c.needs) {
			t.Errorf("%s is to be computed in words, by %s: %v\n%s", c.what, c.needs, err, code)
		}
		if _, err := codeOf(t, "windows", c.src); err != nil {
			t.Errorf("%s, on windows: %v", c.what, err)
		}
		*c.plant = true
		// a shift by nothing, kept, is the shift by a count of the run at 0 (constrow-2026-12-19): refused where that one is not built
		ir.PlantRunShiftUnbuilt = c.plant == &ir.PlantShiftByNothingKept
		// and what is asked of it holds these in a word by another way (ir/demand.go, ADR 0257): the fault is fusion's
		ir.PlantRingUnread = c.plant == &ir.PlantShiftByAConstantOnly || c.plant == &ir.PlantShiftCountComputedOnly || c.plant == &ir.PlantShiftByNothingKept
		ir.PlantComputedAgainApart = c.plant == &ir.PlantFitOfOneWord // a product computed twice is one value, and its difference with itself no fit to ask (guardname-2026-12-24)
		code, err = codeOf(t, "go", c.src)
		*c.plant = false
		ir.PlantRunShiftUnbuilt, ir.PlantRingUnread, ir.PlantComputedAgainApart = false, false, false
		if err == nil && !strings.Contains(code, "big.") {
			t.Errorf("%s: with the fault it is computed in words still\n%s", c.what, code)
		}
	}
	// a word of the unsigned one goes into a loop's variable of two
	ir.PlantUnsignedNotDouble = true
	_, err := codeOf(t, "windows", state("(s * 5) mod 2^128", "s >> 64"))
	ir.PlantUnsignedNotDouble = false
	if err == nil || !strings.Contains(err.Error(), "flows into a loop parameter") {
		t.Errorf("with no unsigned word let into two: %v", err)
	}
}

// v mod 2^64 of an integer of any size is an unsigned word (ir/exact.go): what it is made of is held exactly, and the word it is proven in is what a caller is given.
func TestTheResidueOfAnIntegerIsAWord(t *testing.T) {
	const src = "export fn f(a ∈ 0..2^64-1, n ∈ 0..9) (0..2^64-1) { v = loop j = 0, v = a + 1 { j >= n -> v; else -> again(j + 1, (0 - v) * 7) }; v mod 2^64 }"
	for _, target := range []string{"go", "windows"} {
		if _, err := codeOf(t, target, src); err != nil {
			t.Errorf("on %s: %v", target, err)
		}
	}
	ir.PlantTaintThroughAWord, ir.PlantRingUnread = true, true // asked a word of, v is one (ir/demand.go), and no integer of any size is left to see
	_, err := codeOf(t, "go", src)
	ir.PlantTaintThroughAWord, ir.PlantRingUnread = false, false
	if err == nil {
		t.Error("with a word's value taken for ℤ's carrier it is accepted still")
	}
}

// THE RESIDUE OF AN INTEGER HELD EXACTLY IS ITS LOW BITS, and not its retraction onto a word (ir/big.go): (v + q) mod 2^64 of a v of any size lost its top bit on windows, and on Go read what math/big calls undefined.
func TestTheResidueOfAnIntegerHeldExactly(t *testing.T) {
	const src = "export fn f(q ∈ 0..9, n ∈ 0..9) (0..2^64-1) { v = loop i = 0, v = q + 3 { i >= n -> v; else -> again(i + 1, v * 0xda942042e4dd58b5da942042e4dd58b5) }; (v / 3 + q) mod 2^64 }"
	code, err := codeOf(t, "go", src)
	if err != nil || strings.Contains(code, ".Int64()") || !strings.Contains(code, ".And(") || !strings.Contains(code, ".Uint64()") {
		t.Errorf("the low bits are to be taken, by And and Uint64: %v\n%s", err, code)
	}
	ir.PlantResidueRetracted, ir.PlantRingUnread, ir.PlantWrapMadeExact = true, true, true // and not asked a word of, nor the sum kept in the word's ring
	code, err = codeOf(t, "go", src)
	ir.PlantResidueRetracted, ir.PlantRingUnread, ir.PlantWrapMadeExact = false, false, false
	if err == nil && !strings.Contains(code, ".Int64()") {
		t.Errorf("with the residue taken for the retraction:\n%s", code)
	}
}

// A PRODUCT IS BOUNDED BY ITS FACTORS (ir/prove.go, envelope; McCormick 1976): a claim of one past a word is proven from the two sets, and one that is a number too small is not.
func TestAProductIsBoundedByItsFactors(t *testing.T) {
	of := func(claim string) string {
		return "export fn f(s ∈ 0..2^20, c ∈ -2^30..2^30, d ∈ 0..1) (Int) { assert " + claim + "; s + c + d }"
	}
	for _, c := range []struct {
		claim string
		holds bool
	}{{"s * (c + d) <= 2^50 + 2^20", true}, {"s * (c + d) >= 0 - 2^50", true}, {"s * (c + d) <= 2^50", false}, {"s * (c - d) >= 0 - 2^50", false}} {
		if _, err := codeOf(t, "go", of(c.claim)); (err == nil) != c.holds {
			t.Errorf("%s: %v", c.claim, err)
		}
	}
	ir.PlantProductUnbounded, ir.PlantGuardsBoundNoProduct = true, true // a factor's bound bounds it too (within)
	_, err := codeOf(t, "go", of("s * (c + d) <= 2^50 + 2^20"))
	ir.PlantProductUnbounded, ir.PlantGuardsBoundNoProduct = false, false
	if err == nil {
		t.Error("with a product known by its signs alone, its bound is proven still")
	}
}

// A CONSTANT DIGIT IS IN ITS ROW (ir/words.go, asked; ringrow-2026-12-15, sixrules-2026-12-28): a loop's value of two words given a constant above 2^64 took the double word's instance at constant digits, whose answers are
// constants of no row, and a loop's digit, unsigned on Go, was given an `int`: IR_P did not verify. Found by the residues' random programs.
func TestAConstantDigitIsInItsRow(t *testing.T) {
	const src = `use io
fn f1(n ∈ 0..4, a ∈ 0..2^64-1, c ∈ -2^63..2^63-1) () {
    s = loop i = 0, s = 57 { i >= n -> s; else -> again(i + 1, ((((18446744073709551614 - 226524544175929130) + ((54821517857868959973961626522 mod 2^130) >> 37)) + (((c - c) mod 2^128) >> 53)) mod 2^128)) }
    io.print_int((s >> 57) mod 2^19)
    io.print_int((s >> 37) mod 2^12)
    io.print_int((s >> 2) mod 2^32)
    ()
}
export fn main() () {
    loop q = 0 {
        q >= 4 -> ()
        else -> {
            a = if q == 0 { 0 } else { if q == 1 { 18446744073709551615 } else { 12345678901234567 } }
            c = if q == 0 { (0 - 9223372036854775808) } else { if q == 1 { 9223372036854775807 } else { 77 } }
            f1(q + 1, a, c)
            again(q + 1)
        }
    }
}
`
	if _, err := genGo(t, src); err != nil {
		t.Errorf("on Go: %v", err)
	}
	ir.PlantOnlyValuesAsk = true
	_, err := genGo(t, src)
	ir.PlantOnlyValuesAsk = false
	if err == nil || !strings.Contains(err.Error(), "W5") {
		t.Errorf("with a constant answered by an instance in no word, want W5, got %v", err)
	}
}

// A PRODUCT BY A WORD OF THE RUN IS DIVIDED IN TWO WORDS (ir/double.go, dividesByWord; ADR 0309): no integer of any size is left, and one 2-by-1 division where the quotient is proven a digit.
func TestAProductByAWordIsDividedInTwoWords(t *testing.T) {
	planted.Beside(t)
	const src = "export fn run(a ∈ 0..2^63-1, b ∈ 0..2^63-1, n ∈ 1..2^63-1) (Int) { if a < n { a * b % n } else { a * b / n mod 2^40 } }\n"
	if s, err := genGo(t, src); err != nil || strings.Contains(s, "big.") || strings.Count(s, "bits.Div64") != 2 {
		t.Fatalf("want two divisions of two words, one in each arm, and no integer of any size: %v\n%s", err, s)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantQuotientInAWord = true
	s, err := genGo(t, src)
	ir.PlantQuotientInAWord = false
	if err != nil || !strings.Contains(s, "big.") {
		t.Errorf("with a quotient in a word or nowhere, the second arm should be an integer of any size: %v\n%s", err, s)
	}
}

// TWO WORDS ARE ASKED OF A GENERATOR of 128 bits read by its high half, and no more, whatever its rounds come to (ir/demand.go, ADR 0257): written with no `mod 2^128` it is held as written with one, and a first value that may be negative is of it. Held whole it is
// an integer of any size; and a loop whose first value two words hold has its body's words chosen as any has.
func TestTwoWordsAreAskedOfAGenerator(t *testing.T) {
	src := func(set, cut, first string) string {
		return "export fn f(a ∈ " + set + ", n ∈ 0..100) (0..2^64-1) { loop s = a" + first + ", i = 0 { i >= n -> (s >> 64) mod 2^64; else -> again((s * 0x5851f42d4c957f2d14057b7ef767814f - i)" + cut + ", i + 1) } }"
	}
	for _, c := range []string{src("0..2^62", "", ""), src("0..2^62", " mod 2^128", ""), src("-2^62..2^62", "", ""), src("-2^62..2^62", " mod 2^128", " mod 2^128"),
		"export fn f(a ∈ 0..2^62, b ∈ 0..2^62, q ∈ Bool) (0..2^32-1) { x = if q { a * b * a } else { b * b * b + 1 }; (x >> 70) mod 2^32 }"} {
		for _, target := range []string{"go", "windows"} {
			if h, err := heldBy(t, target, c); h != inTwoWords && h != inWords {
				t.Errorf("on %s held %v, %v\n%s", target, h, err, c)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTwoWordsUnwritten = true
	h, _ := heldBy(t, "go", src("0..2^62", "", ""))
	ir.PlantTwoWordsUnwritten = false
	if h <= inTwoWords {
		t.Errorf("with no residue of two words written it is to be of any size, and is held %v", h)
	}
	const narrow = "export fn f(a ∈ -2^50..2^50, b ∈ 0..2^50, m ∈ 0..6) (0..2^41) { x = 12345 * b; y = loop s = 3 * a, i = 0 { i >= m -> s; else -> again(x, i + 1) }; y / 7 mod 2^16 }"
	if _, err := heldBy(t, "windows", narrow); err != nil {
		t.Errorf("an unsigned word into a variable of two: %v", err)
	}
	ir.PlantNarrowPairKept = true
	_, err := heldBy(t, "windows", narrow)
	ir.PlantNarrowPairKept = false
	if err == nil {
		t.Error("with the variable's type the hull of what comes in the verifier is to refuse it")
	}
	ir.PlantLoopOfTwoWordsPassedOver = true
	_, err = heldBy(t, "go", src("-2^62..2^62", " mod 2^128", " mod 2^128"))
	ir.PlantLoopOfTwoWordsPassedOver = false
	if err == nil {
		t.Error("with the body of a loop that begins from two words passed over it is to be refused")
	}
}

// A PREMISE IS HELD ALIKE WHATEVER THE BODY (keepsItsFact): `a + b - c - d` of a `where` is in no word as it is written, and is taken out where the function is proven without it. Written as the premise is, the body's is the premise's own
// value and had its proof of it, so the premise stayed, computed in two words; with two terms changed about it went.
func TestAPremiseIsHeldAlikeWhateverTheBody(t *testing.T) {
	const head = "export fn f(a ∈ 0..2^63-1, b ∈ 0..2^63-1, c ∈ 0..2^63-1, d ∈ 0..2^63-1) (0..1000) where a + b - c - d <= 1000 && a + b - c - d >= 0 "
	for _, body := range []string{"{ a + b - c - d }", "{ a + b - d - c }", "{ 7 }"} {
		for _, tg := range []string{"go", "windows"} {
			if h, err := heldBy(t, tg, head+body); err != nil || h != inWords {
				t.Errorf("%s on %s: held %v, want in words: %v", body, tg, h, err)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantClaimsFactLeft, ir.PlantComputedAgainApart = true, true // the premise and the body, one value where a term computed again is one (guardname-2026-12-24)
	h, err := heldBy(t, "windows", head+"{ a + b - c - d }")
	ir.PlantClaimsFactLeft, ir.PlantComputedAgainApart = false, false
	if err != nil || h != inTwoWords {
		t.Errorf("with the claim's fact left with it the premise is to be held in two words: %v, %v", h, err)
	}
}
