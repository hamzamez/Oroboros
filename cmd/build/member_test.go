package build

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// MEMBERSHIP IS THE CHARACTERISTIC FUNCTION (ADR 0061): `e ∈ S` is χ_S(e), on four
// targets, at each set's ends, through a union, an intersection, a difference and a
// complement, with an effect in e run once; with the upper end tested strictly, 9
// leaves 0..9 and the answers change.
func TestMembershipIsTheCharacteristicFunction(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	const src = `use io

fn noisy(n) { io.print_int(n); n }

fn b(x) { if x { 1 } else { 0 } }

export fn main() {
    loop i = -1 {
        i <= 20 -> {
            io.print_int(b(i ∈ 0..9) + 2 * b(i ∈ 0..9 ∪ 13..19) + 4 * b(i ∈ 0..20 ∖ 5..15) + 8 * b(i ∉ 1..19) + 16 * b(i ∈ Nat ∩ ..3))
            again(i + 1)
        }
        else -> ()
    }
    io.print_line(if noisy(7) ∈ 5..9 { "in" } else { "out" })
}
`
	var want string
	for i := -1; i <= 20; i++ {
		v := 0
		if 0 <= i && i <= 9 {
			v += 1
		}
		if 0 <= i && i <= 9 || 13 <= i && i <= 19 {
			v += 2
		}
		if 0 <= i && i <= 20 && !(5 <= i && i <= 15) {
			v += 4
		}
		if !(1 <= i && i <= 19) {
			v += 8
		}
		if 0 <= i && i <= 3 {
			v += 16
		}
		want += itoa(v) + " "
	}
	want += "7 in"
	onFour(t, src, want)
	core.PlantChiOpenAbove = true
	got, err := runOnMayFail(t, src, "go")
	core.PlantChiOpenAbove = false
	if err == nil && got == want {
		t.Error("with a range's upper end tested strictly the answers should change: the witness cannot fail")
	}
}
