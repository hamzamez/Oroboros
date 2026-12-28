package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/plan"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT THE RANDOM TERMS FOUND (randombits-2026-12-12), each as the smallest program that shows it, with the fault that brings it
// back.

// A closed value's operation is written nowhere, so what it alone read is unread: `0 & (b·b mod m)` kept the remainder's variable on
// Go, which refuses one nothing reads ("declared and not used").
func TestWhatAClosedValueReadIsUnread(t *testing.T) {
	const src = "export fn f(b ∈ 0..2^40) (Int) { ((5 >> 63) & ((b * b) mod 1029971112)) + b }\n"
	gen := func() string {
		out, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if out := gen(); strings.Contains(out, ":=") {
		t.Errorf("nothing is left to compute but b:\n%s", out)
	}
	plan.PlantFoldedReads = true
	planted := gen()
	plan.PlantFoldedReads = false
	if !strings.Contains(planted, ":=") {
		t.Errorf("with the folded operation's operands counted as read, the remainder should be written again:\n%s", planted)
	}
}

// The rung takes ADR 0082's operations as it takes + and ·: one past the word whose reader brings it back is held exactly. And a
// value of U the pair cannot divide by a number that is no power of two leaves for ℤ at a `mod` as at a `%`.
func TestAShiftPastTheWordIsTheIntegersOwn(t *testing.T) {
	for _, c := range []struct{ src, refused string }{
		{"export fn f(a ∈ -2^51..2^41) (Int) { ((a << 20) mod 1000) + 1 }\n", "cannot be proven to stay inside the word"},
		{"export fn f(a ∈ 0..2^52) (Int) { ((a * 1024) mod 1000) + 1 }\n", "not a power of two: not built"},
	} {
		prog := func() error {
			_, err := surfaceGen(t, "browser", map[string]string{"p.oro": c.src})
			return err
		}
		if err := prog(); err != nil {
			t.Errorf("%s: %v", c.src, err)
		}
		ir.PlantBitsNotTheLanguages = true
		err := prog()
		ir.PlantBitsNotTheLanguages = false
		if err == nil || !strings.Contains(err.Error(), c.refused) {
			t.Errorf("with the Boolean operations a host's at the rung: want %q of %s, got %v", c.refused, c.src, err)
		}
	}
}

// On ℕ the Euclidean remainder is the truncating one, so a `mod` of a value past 2^63 held in the unsigned word is U's `%`.
func TestAModOfTheUnsignedWordIsItsRemainder(t *testing.T) {
	const src = "export fn f(a ∈ 0..2^32-1, m ∈ 1..2^40) (Int) { ((a * a) mod m) + 1 }\n"
	for target, want := range map[string]string{"go": "% uint64(", "windows": "urem i64"} {
		out, err := surfaceGen(t, target, map[string]string{"p.oro": src})
		if err != nil || !strings.Contains(out, want) {
			t.Errorf("%s: want %q, got %v\n%s", target, want, err, out)
		}
		// BY 2^64 IT IS THE MASK, the same function on every integer, where the dividend is no fused term: a shift's, or a quotient's (the book's 34)
		const low = "export fn f(a ∈ 0..2^64-1, b ∈ 0..2^64-1) (0..2^64-1) { ((a * b) >> 1) mod 2^64 }\n"
		if out, err := surfaceGen(t, target, map[string]string{"p.oro": low}); err != nil || strings.Contains(out, "math/big") || strings.Contains(out, "nat.") {
			t.Errorf("%s: want it in words: %v", target, err)
		}
		if !planted.Due(t) {
			continue
		}
		ir.PlantModOutsideU = true
		_, err = surfaceGen(t, target, map[string]string{"p.oro": src})
		ir.PlantModOutsideU = false
		if err == nil || !strings.Contains(err.Error(), "UNSIGNED word") {
			t.Errorf("%s: with the mod left to the signed word: want it refused, got %v", target, err)
		}
		ir.PlantMod64Kept = true
		out, err = surfaceGen(t, target, map[string]string{"p.oro": low})
		ir.PlantMod64Kept = false
		if err == nil && !strings.Contains(out, "math/big") && !strings.Contains(out, "nat.") {
			t.Errorf("%s: with the mod by 2^64 kept: want integers of any size, got words", target)
		}
	}
}

// A fused term reads a literal's residue, and a literal outside the word is written as that: staging makes one of a pair's digit
// shifted up, (2^32 - 1)·2^24 under `mod 2^32`, and JavaScript refused the term, whose operand its word does not hold.
func TestAFusedLiteralIsItsResidue(t *testing.T) {
	const src = "export fn f(a ∈ 0..2^32-1) (Int) { (((~a) | 333480) << 24) mod 1099511627776 }\n"
	out, err := surfaceGen(t, "browser", map[string]string{"p.oro": src})
	if err != nil || !strings.Contains(out, "-16777216 |") {
		t.Errorf("the digit's residue, -2^24: %v\n%s", err, out)
	}
	const wide = "72057594021150720"
	gen := func(plants ...*bool) string {
		for _, p := range plants {
			*p = true
		}
		out, err := surfaceGen(t, "browser", map[string]string{"p.oro": src})
		for _, p := range plants {
			*p = false
		}
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	// WITH THE LITERAL KEPT it is `|`'s operand, and right still: the residue's operation is stated (ADR 0226), and ToInt32 of the
	// literal is its residue
	if out := gen(&ir.PlantWideLiteralKept); !strings.Contains(out, wide) {
		t.Errorf("with the literal past the word kept it should be |'s operand:\n%s", out)
	}
	// WITHOUT THAT STATEMENT the first realization, the split, would take it, wrong: f(0) is 4278190080 where 1099494850560 is meant.
	// The theory's instance at that digit is refused, an operand no word holds, and the general instance taken; with the refusal
	// gone too the split takes the literal.
	if out := gen(&ir.PlantWideLiteralKept, &ir.PlantWrapUnstated); strings.Contains(out, wide) {
		t.Errorf("an operand no word holds should reach no first realization:\n%s", out)
	}
	if out := gen(&ir.PlantWideLiteralKept, &ir.PlantWrapUnstated, &ir.PlantOperandPastTheWord); !strings.Contains(out, "})("+wide) {
		t.Errorf("with the operand unasked too, the split should take the literal:\n%s", out)
	}
}
