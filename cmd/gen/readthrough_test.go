package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// pastWord says Go's text holds a value past the word: ℤ's rung, or the double word's.
func pastWord(code string) bool {
	return strings.Contains(code, "big.Int") || strings.Contains(code, "bits.Add64")
}

// AN ASCRIPTION IS READ THROUGH (ir/relate.go): the claim a definition's parameter owes at its call is an ascription on the
// IR, the identity on its value (ADR 0208), so the term relate hands the Omega test reads the operand behind it, the ascription's
// fact one more hypothesis. a = c − 2⁶²·i and b = −c + (2⁶³ − 1)·i, each claimed in S at g's call: a + b is (2⁶² − 1)·i, in the
// word, where the claims' boxes put it in [−2⁶³, 2⁶⁴ − 2]. Read as an atom (PlantAscriptionOpaque), a + b was held in ℤ by the
// evaluator, the old route's K(ℕ*) refusal reached on windows (cmd/build's TestAnIfInTheDoubleWordIsAJoin).
func TestAnAscriptionIsReadThrough(t *testing.T) {
	const src = "use io\n\n" +
		"fn g(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1) (-2^63..2^63-1) { (a + b) / 2 }\n\n" +
		"export fn main(n ∈ 0..3) () {\n" +
		"    loop i = 0 {\n" +
		"        i < n -> {\n" +
		"            a = 9223372036854775807 - i * 4611686018427387904\n" +
		"            b = -9223372036854775807 + i * 9223372036854775807\n" +
		"            io.print_int(g(a, b))\n" +
		"            again(i + 1)\n" +
		"        }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	gen := func(tg string) (string, error) { return surfaceGen(t, tg, map[string]string{"p.oro": src}) }
	code, err := gen("go")
	if err != nil || pastWord(code) {
		t.Errorf("on Go, want a + b in the word: %v\n%s", err, code)
	}
	if _, err := gen("windows"); err != nil {
		t.Errorf("on windows: %v", err)
	}
	ir.PlantAscriptionOpaque, ir.PlantFitUnasked = true, true
	code, err = gen("go")
	ir.PlantAscriptionOpaque, ir.PlantFitUnasked = false, false
	if err != nil || !pastWord(code) {
		t.Errorf("with PlantAscriptionOpaque, a + b should be past the word on Go, so the witness can fail: %v\n%s", err, code)
	}
}

// A GUARD'S NAME IS READ THROUGH (ir/relate.go): a π is its source named on an arm, so the term relate hands the Omega test reads
// the source's definition behind it, the π's own fact and its guard two more hypotheses. x = (2³¹ + c) + c·a − (7 + c) counts c
// twice in its box, past 2^125 + 2^62; its definition, c cancelled, is 2³¹ − 7 + c·a, and x / 2⁶² is in the word. Unguarded the
// quotient was held in two words; under `if x > 2⁶²`, the π read as an atom of its source's box, it was past the word and the whole
// computation held in ℤ: the law of a value read where a test has named it, broken at seed 1061664131893 of the run from scratch
// (checktrim-2026-12-18). PlantPiReadAsAtom.
func TestAGuardsNameIsReadThrough(t *testing.T) {
	planted.Beside(t)
	const head = "export fn f(a ∈ 0..2^63-1, b ∈ -2^62..2^62, c ∈ -2^62..2^62) (Int) { x = (((2^31 + c) + (c * a)) + ((2^31 - 2^31) - (7 + c))); "
	for _, body := range []string{"x / 2^62 }", "if x > 2^62 { x / 2^62 } else { 1 } }"} {
		if code, err := onGo(t, head+body+"\n"); err != nil || strings.Contains(code, "big.Int") {
			t.Errorf("%s: want it held in two words, no integer of any size: %v\n%s", body, err, code)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantPiReadAsAtom = true
	defer func() { ir.PlantPiReadAsAtom = false }()
	ir.PlantHandedUnasked = true // the prover, asked, reads through the name too
	defer func() { ir.PlantHandedUnasked = false }()
	if code, err := onGo(t, head+"if x > 2^62 { x / 2^62 } else { 1 } }\n"); err != nil || !strings.Contains(code, "big.Int") {
		t.Errorf("with the guard's name read as an atom, the guarded quotient should be held in ℤ, so the witness can fail: %v", err)
	}
}

// AND WHERE THE GUARD LEAVES IT IN THE UNSIGNED WORD (ir/fit.go, handedAsInt; lawint-2026-12-19): x = (7 − c)·(1000 + b) is written so that
// its box is wider than it, and under `x > 1000` its quotient's is [0, 2⁶³ + 2000], the unsigned word's, so nothing was asked, where
// unguarded it was asked and found in the signed one. Handed out as an `Int`, a value past the signed word is an integer of any size: one
// test made all of it so. The seed 175042622890 of the law.
func TestAGuardedValueHandedOutIsAskedOfTheSignedWord(t *testing.T) {
	planted.Beside(t)
	const head = "export fn f(b ∈ -2^62..2^62, c ∈ -2^62..2^62) (Int) { x = ((7 + b) - (b + c)) * (1000 + b); "
	for _, body := range []string{"x / 2^62 }", "if x > 1000 { x / 2^62 } else { 1 } }", "y = x; if y > 1000 { y / 2^62 } else { 1 } }"} {
		if code, err := onGo(t, head+body+"\n"); err != nil || strings.Contains(code, "big.Int") {
			t.Errorf("%s: want it held in two words, no integer of any size: %v\n%s", body, err, code)
		}
	}
	// and one that is past it is an integer of any size still
	if code, err := onGo(t, "export fn f(b ∈ 0..2^63) (Int) { b + 1 }\n"); err != nil || !strings.Contains(code, "big.Int") {
		t.Errorf("2^63 + 1 handed out as an Int is the host's integer: %v\n%s", err, code)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantHandedUnasked = true
	defer func() { ir.PlantHandedUnasked = false }()
	if code, err := onGo(t, head+"if x > 1000 { x / 2^62 } else { 1 } }\n"); err != nil || !strings.Contains(code, "big.Int") {
		t.Errorf("with nothing asked, the guarded quotient should be held in ℤ, so the witness can fail: %v", err)
	}
}

// THE ARMS OF A CHOICE ARE ASKED OF ONE WORD (fit.go): each is in a word by its interval, one in the signed and one in the unsigned, and the choice in neither. The first is the pair a law's search found on 2026-12-30.
func TestTheArmsOfAChoiceAreAskedOfOneWord(t *testing.T) {
	planted.Beside(t)
	const head = "export fn f(a ∈ 0..1000, b ∈ 0..2^63-1, c ∈ 0..2^62) (Int) { x = "
	const e = "(b + c) - (c - 1000)"
	const twice = head + "if a < b { " + e + " } else { " + e + " }; x / 2^62 }\n"
	inTwo := func(code string) bool { return strings.Contains(code, "bits.") || strings.Contains(code, ">> 63") }
	for _, src := range []string{twice, head + "if a < b { " + e + " } else if c > 9 { " + e + " } else { 3 }; x / 2^62 }\n"} {
		if code, err := onGo(t, src); err != nil || inTwo(code) {
			t.Errorf("a natural below 2^64 in each arm is held in one word: %v\n%s\n%s", err, src, code)
		}
	}
	// and one arm that is below 0 keeps the two
	if code, err := onGo(t, head+"if a < b { "+e+" } else { a - 2000 }; x / 2^62 }\n"); err != nil || !inTwo(code) {
		t.Errorf("-2000 and 2^63 are in no one word: %v\n%s", err, code)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantJoinsArmsUnasked = true
	defer func() { ir.PlantJoinsArmsUnasked = false }()
	if code, err := onGo(t, twice); err != nil || !inTwo(code) {
		t.Errorf("with no arm asked, the choice should be held in two words, so the witness can fail: %v\n%s", err, code)
	}
}
