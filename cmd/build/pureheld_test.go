package build

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A PURE CALL ANSWERS MAY HOLD WHAT IT WAS GIVEN (ownership-research §4, ir/modes.go): slog.Any(k, x) changes nothing, and has x from there on, so a loop's next integer is not written into x's
// object; and an address in a table is read after the table's own last use, so its storage is given to no other. Both were wrong answers.
func TestWhatAPureAnswerHoldsIsKept(t *testing.T) {
	planted.Beside(t)
	cases := []struct{ target, held, src, want string }{
		{"go", "", `use io
use int
use go
use go/log/slog
use go/log/slog/Attr
fn step(x ∈ Nat) (Nat) { x + x }
export fn main() () {
    loop i = 1, x = 3, a = slog.Any("k", 0) {
        i > 5 -> ()
        else -> {
            ignore(io.print_line(go.text(Attr.String(a)) ++ " before " ++ int.decimal(x)))
            b = slog.Any("k", x)
            y = step(x)
            again(i + 1, y, b)
        }
    }
}
`, "k=0 before 3\nk=3 before 6\nk=6 before 12\nk=12 before 24\nk=24 before 48"},
		{"windows", `provides windows held {
    pub set Rest = host "Rest__*"
    // the rest of a C text after its first letter: an address in p
    pub fn rest(p ∈ Array(0..255)) (r ∈ Rest) pure { host expr call CharNextA stdcall lib "user32" }
    pub fn long(r ∈ Rest) (n ∈ -2^31..2^31-1) pure { host expr call lstrlenA stdcall lib "kernel32" }
}
`, `use io
use int
use held
fn text(n ∈ 0..90, c ∈ 65..90) (Array(0..255)) { array { if k < n { c } else { 0 } : k ∈ 0..99 } }
export fn main() {
    loop i = 0 {
        i == 4 -> ()
        else -> {
            r = held.rest(text(10 + i, 65))
            s = held.rest(text(50 + i, 66))
            ignore(io.print_line(int.decimal(held.long(r)) ++ " " ++ int.decimal(held.long(s))))
            again(i + 1)
        }
    }
}
`, "9 49\n10 50\n11 51\n12 52"},
	}
	for _, c := range cases {
		if got := ownedRun(t, c.target, c.src, c.held); got != c.want {
			t.Errorf("%s prints\n%s", c.target, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range cases {
		ir.PlantAnswerHoldsNothing = true
		if got := ownedRun(t, c.target, c.src, c.held); got == c.want {
			t.Errorf("PlantAnswerHoldsNothing: on %s what an answer holds is given away, and it prints the same", c.target)
		}
		ir.PlantAnswerHoldsNothing = false
	}
}
