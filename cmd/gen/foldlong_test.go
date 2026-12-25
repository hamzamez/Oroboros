package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A CONSTANT TOO LONG TO WRITE IS THE PROGRAM'S TO MAKE. 3 squared 20 times has half a million digits: the compiler had made them, and forty rounds of it never ended. Past its bound (eval's foldBits) the loop is the
// program's, and short of it a constant as it was.
func TestAConstantTooLongIsTheProgramsToMake(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	loops := func(rounds string) int {
		t.Helper()
		out, err := surfaceGen(t, "go", map[string]string{"p.oro": "use io\nexport fn main() { x = loop i = 0, x = 3 { i == " + rounds + " -> x; else -> again(i + 1, x * x) }; io.print_int(x mod 1000) }\n"})
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(out, "for ")
	}
	if n := loops("10"); n != 0 {
		t.Errorf("10 rounds: %d loops, want the constant", n)
	}
	if n := loops("20"); n != 1 {
		t.Errorf("20 rounds: %d loops, want the program's own", n)
	}
	eval.PlantFoldUnbounded = true
	defer func() { eval.PlantFoldUnbounded = false }()
	if n := loops("20"); n != 0 {
		t.Errorf("PlantFoldUnbounded is not seen: %d loops", n)
	}
}
