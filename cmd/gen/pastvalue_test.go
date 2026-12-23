package gen

import (
	"github.com/hamzamez/oroboros/planted"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A VALUE PAST THE WORDS RULES AN ARM OUT (ir/decidedguards.go; pidigits-2026-12-13): b is 10^50 or more, so `b < 0` is false, and what stands in its arm is never computed. Found by
// the random programs: a correct program refused, for an operation no execution reaches.
func TestAValuePastTheWordsDecides(t *testing.T) {
	planted.Beside(t)
	src := func(c string) string {
		return "export fn f(n ∈ 0..12, k ∈ 1..9) (Int) { loop i = 0, a = 2, b = k * 10^50 { i >= n -> a; else -> { x = if " + c + " { a * k } else { 9 }; again(i + 1, x, b + 1) } } }"
	}
	for _, c := range []string{"b < 0", "b == 5", "0 > b", "b < 10^51", "b < 0 || k > 3"} {
		if err := logicGen(t, src(c)); err != nil {
			t.Errorf("%s: %v", c, err)
		}
	}
	logicPlanted(t, &ir.PlantPastValueAlive, "with what stands in the arm computed", src("b < 0"), "cannot be proven to stay inside the word")
}
