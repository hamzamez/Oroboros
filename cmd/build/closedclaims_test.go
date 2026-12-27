package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// cents counts the places after a point with nothing to say that they are two at most, and gives the count to a function that asks it.
const cents = `use io
use num
use time
fn price(digits ∈ 0..1000, places ∈ 0..2) {
    case { places == 2 -> digits * 0.01; places == 1 -> digits * 0.1; else -> digits * 1.0 }
}
fn total(b ∈ Array(0..255)) () {
    var places := 0
    var sum := 0.0
    loop i = 0 {
        i >= len(b) -> io.print_line(num.decimal(sum, 2))
        else -> {
            if b[i] == 46 { places := places + 1 }
            if sum < 1000 { sum := sum + price(b[i], places) }
            again(i + 1)
        }
    }
}
export fn main() {
    some = time.unix() < 0
    total(utf8_encode(if some { "1.2" } else { "1...2" }))
    total(utf8_encode(if some { "1.2" } else { "3.....4" }))
}
`

// A CLAIM IS THE TEXT'S HOWEVER IT IS WRITTEN AGAIN (ir.OfText): what a body's numbers are is chosen by a pass that writes each claim of them over, and the claim that did not follow was looked for where the
// first lay, was not found, and was taken for proven with the others. The program was compiled, and read a price of five places as one of none (closedwin-2026-12-27).
func TestAClaimWrittenAgainIsOwed(t *testing.T) {
	closing(t)
	const why = "price's parameter places is in 0..2, which is not proven here"
	answersOn(t, cents, "!"+why, "go", "windows")
	answersOn(t, strings.Replace(cents, "b[i] == 46 {", "b[i] == 46 && places < 2 {", 1), "55.02 57.96", "go", "windows")
	if !planted.Due(t) {
		return
	}
	ir.PlantOpenByItsPlace = true
	defer func() { ir.PlantOpenByItsPlace = false }()
	if got, ok := answeredOn(t, cents, "!"+why, "windows"); ok {
		t.Errorf("PlantOpenByItsPlace: the claim is owed all the same: %.200s", got)
	}
}
