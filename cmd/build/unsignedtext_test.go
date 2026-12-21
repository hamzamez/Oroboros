package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// AN UNSIGNED WORD IS RENDERED AS ONE (ADR 0095, 0234): render is ℤ's, and each target states its term or its host's at the unsigned word too, `decimal`'s later realization. Go
// refused a program that prints a value of 0..2^64-1 in no operation; FNV-1a's state and the ends of both words, one text on three targets.
func TestAnUnsignedWordIsRendered(t *testing.T) {
	const src = `use io
fn h(n ∈ 0..2^64-1) () { ignore(io.print_int(n)) }
export fn main() () {
    h(0); h(7); h(10); h(2^63); h(2^64-1); h(10^19)
    loop i = 0, x = 14695981039346656037 {
        i > 2 -> ()
        else -> { y = mod(x * 1099511628211, 2^64); h(y); again(i + 1, y) }
    }
    ignore(io.print_int(-2^63)); ignore(io.print_int(-5))
}
`
	const want = "0 7 10 9223372036854775808 18446744073709551615 10000000000000000000 " +
		"12638153115695167455 590684067820433389 15658191375538532279 -9223372036854775808 -5"
	for _, target := range []string{"go", "windows", "windows32"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: %q, %v; want %s", target, got, err, want)
		}
	}
	ir.PlantDecimalOneWord = true
	_, err := runOn(t, src, "go")
	ir.PlantDecimalOneWord = false
	if err == nil || !strings.Contains(err.Error(), "held in the UNSIGNED word") {
		t.Errorf("planted: Go should refuse an unsigned word at the word's rendering: %v", err)
	}
}
