package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TWO EQUAL CONSTANTS ARE ONE PARAMETER (storechain-2026-12-21, Plotkin's least general generalization): a digit of base32's two
// alphabets, its two instances one outlined function, the constants they disagree on its parameters. 57 is in the `&&`'s test and
// again in its arm's π; made two parameters, the π was no longer implied by its arm's guard, and windows' IR_P did not verify (W6).
func TestTwoEqualConstantsAreOneParameter(t *testing.T) {
	planted.Beside(t)
	const src = `use io

fn digit(l ∈ 0..255, hex ∈ Bool) (0..32) {
    if hex {
        case { l >= 48 && l <= 57 -> l - 48; l >= 65 && l <= 86 -> l - 55; else -> 32 }
    } else {
        case { l >= 65 && l <= 90 -> l - 65; l >= 50 && l <= 55 -> l - 24; else -> 32 }
    }
}

export fn main() () {
    s = alloc(array { digit(l, false) : l ∈ 0..255 })
    h = alloc(array { digit(l, true) : l ∈ 0..255 })
    ignore(io.print_int(s[66] + s[51] * 100 + h[57] * 10000 + h[70] * 1000000))
}
`
	// B is 1 and 3 is 27 in the standard alphabet; 9 is 9 and F is 15 in the hex one
	want := "15092701"
	for _, target := range []string{"windows", "go"} {
		if got, err := runOnMayFail(t, src, target); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %s", target, got, err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	// and a made function's π that no guard implies kept in it, which is dropped since (ascribed-2026-12-26)
	ir.PlantConstantsApart, ir.PlantPiOfMadeKept = true, true
	defer func() { ir.PlantConstantsApart, ir.PlantPiOfMadeKept = false, false }()
	if _, err := runOnMayFail(t, src, "windows"); err == nil || !strings.Contains(err.Error(), "W6") {
		t.Errorf("with each constant a parameter of its own, windows still verifies (%v): the test cannot see the fault", err)
	}
}
