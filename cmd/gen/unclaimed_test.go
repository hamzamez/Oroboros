package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A RESULT THAT CLAIMS NOTHING IS HELD AS ITS YIELDS ARE (ADR 0062 item 8), the unsigned word's where every yield is proven in
// U and one outside S. A program's main yields its last value, here n, 1.6·10¹⁹; once a constant of U was U's
// literal (ADR 0211) main's `int` result refused it (the book's chapter 7, square.oro). PlantUnclaimedResultInS keeps it S.
func TestAnUnclaimedResultIsHeldAsItsYields(t *testing.T) {
	const src = "use io\n\nexport fn main() {\n    n = 16000000000000000000\n    io.print_int(n)\n    n\n}\n"
	if _, err := onGo(t, src); err != nil {
		t.Errorf("a U constant printed: %v; want it compiled", err)
	}
	ir.PlantUnclaimedResultInS = true
	_, err := onGo(t, src)
	ir.PlantUnclaimedResultInS = false
	if err == nil || !strings.Contains(err.Error(), "a result is") {
		t.Errorf("PlantUnclaimedResultInS: %v, so this test cannot see the result held in U", err)
	}
}
