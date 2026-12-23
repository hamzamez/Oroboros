package ir

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"
)

// AN ARM'S NAME OF THE DOUBLE WORD IS A WORD WHERE THE ARM PROVES IT ONE (ADR 0234 at E; joinrow-2026-12-16). n is −7, 2⁶⁴ − 2
// or 0, so a join past both words, which the double word holds; the arm n ≤ 9 proves its name a signed word, and there n·2⁷⁰ is
// ℤ's. The double word typed the name as n and rejected n for that use, and the rung, whose need stops at a name an arm takes
// down, never took n: no row held it, and the words refused the program as "held in the UNSIGNED word" (TestRandomGuards'
// seeds 655399202 and 705492804). Taken down at the arm's head, the program prints −7·2⁷⁰. THE PLANTED FAULT types every name
// as its source again, and the program is refused.
func TestAnArmsNameOfTheDoubleWordIsAWord(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nexport fn main() () { loop k = 0 { k > 7 -> (); else -> { n = case { k == 1 -> 0 - 7; k == 4 -> 18446744073709551614; else -> 0 }; " +
		"ignore(io.print_int(if n > 9 { 0 } else { n * 2^70 })); again(k + 1) } } }\n"
	for _, tg := range []string{"windows", "go"} {
		p, err := compiledWith(t, tg, src)
		if err != nil {
			t.Fatalf("%s: %v", tg, err)
		}
		// on windows the double word is LLVM's i128, the join's type its range; Go holds it as a pair of words
		if text := Print(p.P); tg == "windows" && !strings.Contains(text, "(int -7 18446744073709551614)") {
			t.Errorf("%s: the join is not the double word's:\n%s", tg, text)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantDoubleNameKeepsRow = true
	_, err := compiledWith(t, "windows", src)
	PlantDoubleNameKeepsRow = false
	if err == nil || !strings.Contains(err.Error(), "UNSIGNED word") {
		t.Errorf("with every name typed as its source: want the join left in no row and refused, got %v", err)
	}
}

// A KNOWN PRODUCT KEEPS ITS OPERANDS (ringdouble.go; joinrow-2026-12-16). In s′ = ((a − a)·(s·i) + s·11021 mod 2¹²⁸) mod 2¹³⁰
// the double word's ring takes s·i, computed only as its digits, and drops its statement. Its one use, (a − a)·(s·i), is a known
// 0 where a is a constant, a word and no residue, so the rewrite leaves it as written, still naming s·i: with two copies, the
// second's a constant, no statement defined it (W2, TestRandomResiduesAnswer's seed 545806102319). A value is taken only where
// every use is rewritten. THE PLANTED FAULT takes it where a use merely reads digits, and IR_P does not verify.
func TestAKnownProductKeepsItsOperands(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nfn f4(n ∈ 0..4, a ∈ 0..2^64-1) () {\n" +
		"    s = loop i = 0, s = 4 { i >= n -> s; else -> again(i + 1, ((((a - a) * (s * i)) + ((s * 11021) mod 2^128)) mod 2^130)) }\n" +
		"    io.print_int((s >> 31) mod 2^28)\n    ()\n}\n" +
		"export fn main() () { loop q = 0 { q >= 4 -> (); else -> { f4(q + 1, 7); f4(q + 1, 9); again(q + 1) } } }\n"
	for _, tg := range []string{"windows", "go"} {
		if _, err := compiledWith(t, tg, src); err != nil {
			t.Fatalf("%s: %v", tg, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantRingDoubleUseUnrewritten, PlantRingUnread = true, true // nothing is asked of what a known 0 multiplies (demand.go), which is then no double word's
	_, err := compiledWith(t, "windows", src)
	PlantRingDoubleUseUnrewritten, PlantRingUnread = false, false
	if err == nil || !strings.Contains(err.Error(), "W2") {
		t.Errorf("with a use that reads digits counted as rewritten: want W2, a value nothing defines, got %v", err)
	}
}
