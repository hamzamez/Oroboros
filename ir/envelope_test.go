package ir

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"
)

// AN ENVELOPE PAST THE PROCEDURES IS NO FACT (prove.go's envelope; squares-2026-12-16). b1 and b2 are carried round a loop
// past 10^600, so the corners of b1·b2·(b1·b2), products of its factors' ends, are some 8,000 bits, past the procedures'
// integers: written, the whole question was an overflow, and `%` by b1·b2·(b1·b2) + 3, nonzero as a square plus 3, was refused
// (TestALoopsIntegersGoRound). Left out, the square's own fact settles it. THE PLANTED FAULT writes the envelope whatever its
// size, and the program is refused.
func TestAnEnvelopePastTheProceduresIsNoFact(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nfn f7(n ∈ 0..12, k ∈ 1..9) (Int) {\n" +
		"    last = loop i = 0, b1 = k * 10^30, b2 = k * 10^30, b3 = k {\n" +
		"        i >= n -> b2\n" +
		"        else -> {\n" +
		"            x4 = if (b2 * 9) < (k - b1) { ((k / (b3 * b3 + 1)) * (0 + i)) } else { (b2 + i) }\n" +
		"            x5 = ((x4 * x4) * (b1 % (b2 * b2 + 3)))\n" +
		"            x6 = (((0 - 2) * i) % ((b1 * b2) * (b1 * b2) + 3))\n" +
		"            again(i + 1, x5, ((x6 - (x4 * i)) % 10^300), b1)\n" +
		"        }\n" +
		"    }\n" +
		"    last\n" +
		"}\n" +
		"export fn main() () { loop q = 0 { q >= 3 -> (); else -> { ignore(io.print_int(f7(q * 2, q + 1))); again(q + 1) } } }\n"
	if _, err := compiledWith(t, "go", src); err != nil {
		t.Fatalf("a square plus 3 as a divisor: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	PlantEnvelopeAnySize = true
	_, err := compiledWith(t, "go", src)
	PlantEnvelopeAnySize = false
	if err == nil || !strings.Contains(err.Error(), "does not follow here") {
		t.Errorf("with the envelope written whatever its size: want the divisor refused, got %v", err)
	}
}
