package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A PROGRAM THAT ENDS HAS GIVEN BACK WHAT IT BORROWED (ADR 0302). A windows program's `main` leaves by its own exit of 0, and what it was given and kept was asked of on Go and in a loop, and not there. One that stops, by `abandon` or an exit of another status, owes nothing.
func TestAProgramThatEndsHasGivenBack(t *testing.T) {
	planted.Beside(t)
	program := func(used string) string {
		return `use io
use int
use llvm/os
use windows/winuser
use windows/wingdi
export fn main() () {
    case winuser.GetDC('none) {
        'some(d) -> {
            n = wingdi.GetDeviceCaps(d, 8)
            ` + used + `
        }
        'none -> ()
    }
}
`
	}
	const back = "ignore(winuser.ReleaseDC('none, d))"
	const why = "GetDC gives is not given up on every path"
	const maybe = "if n < 3 { os.exit(n mod 3) }; "
	kept := program("io.print_line(int.decimal(n))")
	for _, c := range []struct{ what, src, why string }{
		{"given back", program("io.print_line(int.decimal(n)); " + back), ""},
		{"stops", program(`if n < 3 { abandon("a narrow screen") }; ` + back), ""},
		{"stops with a status", program("if n < 3 { os.exit(3) }; " + back), ""},
		{"kept to the end", kept, why},
		{"kept where it ends sooner", program("if n < 3 { os.exit(0) }; " + back), why},
		{"stops with one of several", program("if n < 3 { os.exit(1 + n mod 3) }; " + back), ""},
		{"stops with what is not 0", program("k = n & 7; if k != 0 { os.exit(k) }; " + back), ""},
		{"kept where its status may be 0", program(maybe + back), why},
	} {
		if _, err := buildOnly(t, c.src, "windows"); (err == nil) != (c.why == "") || c.why != "" && !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: %v, want %q", c.what, err, c.why)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantEndOwesNothing = true
	_, err := buildOnly(t, kept, "windows")
	ir.PlantEndOwesNothing = false
	if err != nil {
		t.Errorf("with nothing asked at the end: want it built, got %v", err)
	}
	ir.PlantRunsStatusStops = true
	_, err = buildOnly(t, program(maybe+back), "windows")
	ir.PlantRunsStatusStops = false
	if err != nil {
		t.Errorf("PlantRunsStatusStops: want it built, got %v", err)
	}
}
