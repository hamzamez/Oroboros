package main

import (
	"strings"
	"testing"

	"oroboros/ir"
	"oroboros/planted"
)

// A NATURAL'S HIGH DIGIT IS ZERO (rhotrace-2026-12-02). A word entering the double word is its sign extension, (x >> 63, x),
// whose high digit is 0 where the facts prove x ≥ 0; Go's printer writes that digit as the constant, so a product's
// corrections fold away (`bits.Mul64` alone). The JVM's needs no fact: the signed product of two words is `Math.multiplyHigh`
// alone, its corrections cancelling whatever the signs. The rule's premise on Go is the fact: a word that may be negative
// read as a natural computes another product, which PlantSignedReadNatural does, so the program is one of each, its inputs a
// loop's counter the compiler does not see through; on the JVM the fault writes the corrections back, the same answer.
func TestANaturalsHighDigitIsZero(t *testing.T) {
	src := `use io

fn signed(a ∈ -2^40..2^40, b ∈ 0..2^40) (Int) { (a * b) / 2^40 }

fn natural(a ∈ 0..2^40, b ∈ 0..2^40) (Int) { (a * b) / 2^40 }

export fn main() {
    loop i = 0 {
        i < 2 -> {
            io.print_int(signed(i * 1000000000000 - 1099511627776, 1099511627775 - i))
            again(i + 1)
        }
        else -> ()
    }
    loop j = 0 {
        j < 2 -> {
            io.print_int(natural(1099511627776 - j, 1099511627775 - j))
            again(j + 1)
        }
        else -> ()
    }
}
`
	want := "-1099511627775 -99511627775 1099511627775 1099511627773"
	norm := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	for _, target := range []string{"go", "java", "windows"} {
		if out, err := runOn(t, src, target); err != nil || norm(out) != want {
			t.Errorf("%s: %q, %v; want %q", target, norm(out), err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	// the Go printer's own code for the double word, which the expansion bypasses where it takes the function (iota)
	ir.PlantSignedReadNatural, ir.DoubleExpansionOff = true, true
	defer func() { ir.PlantSignedReadNatural, ir.DoubleExpansionOff = false, false }()
	for _, target := range []string{"go"} {
		if out, err := runOn(t, src, target); err == nil && norm(out) == want {
			t.Errorf("%s: PlantSignedReadNatural still answers %q, so this program cannot see the fault", target, want)
		}
	}
}
