package build

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// THE DOUBLE WORD IS ITS THEORY ON GO (iota-research §3.1): a value of E its two digits of U, each operation the theory's inlined
// (ir.ExpandDouble). A difference past every word, compared with 0, answers ℤ's order; with a word entering E with its digits
// swapped (the fault), it does not.
func TestTheDoubleWordIsItsTheoryOnGo(t *testing.T) {
	planted.Beside(t)
	src, err := os.ReadFile(filepath.Join("testdata", "double-theory.oro"))
	if err != nil {
		t.Fatal(err)
	}
	const want = "-1 1 0 1099511627776 -6588122883467697005 6588122883467697005 0 0 " +
		"-1 1 0 1099511627774 -6588122883467697004 6588122883467697004 6 -4 " +
		"-1 1 0 1099511627772 -6588122883467697003 6588122883467697003 3 -1 620399 368015"
	if out, err := runOn(t, string(src), "go"); err != nil || out != want {
		t.Errorf("%q, %v; want %q", out, err, want)
	}
	if !planted.Due(t) {
		return
	}
	for name, plant := range map[string]*bool{
		"PlantDoubleDigitsSwapped": &ir.PlantDoubleDigitsSwapped,
		// the 2-by-1 division's precondition h < d undecided where it is inlined: the program refused
		"PlantDigitFactsDropped": &ir.PlantDigitFactsDropped,
		"PlantDoubleNoCompose":   &ir.PlantDoubleNoCompose,
		// a table of E's digits stored the other way round from how they are read
		"PlantStrideSwapped": &ir.PlantStrideSwapped,
	} {
		*plant = true
		out, err := runOn(t, string(src), "go")
		*plant = false
		if err == nil && out == want {
			t.Errorf("%s: the answers stand, so this program cannot see the fault", name)
		}
	}
}
