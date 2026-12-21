package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A NUMERAL IN A BASE IS A VALUE (ADR 0188 item 3): Horner's scheme over the digits and one exact division. Its
// numerator is bounded by Horner's recurrence (ir/trip.go, Theorem 3), so it is a word's and its rational a scaled
// word's; a digit outside the base is refused where the numeral is written.
func TestANumeralInABase(t *testing.T) {
	everyLoopCode(t)
	src := func(digits, places string) string {
		return `use io
use num
export fn main() {
    x = num.base(60, array { ` + digits + ` }, ` + places + `)
    io.print_line(num.sexagesimal(x, 3))
    io.print_line(num.sexagesimal(0 - x, 0))
    io.print_line(num.decimal(x * x, 12))
    io.print_line(num.decimal(num.base(2, array { 1, 0, 1, 1 }, 2), 2))
}
`
	}
	const want = "1;24,51,10 -1 1.999998304612 2.75"
	for _, target := range []string{"go", "browser", "java", "windows", "windows32"} {
		if got, err := runOn(t, src("1, 24, 51, 10", "3"), target); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", target, got, err, want)
		}
	}
	if _, err := buildAndRunNoExec(t, src("1, 24, 60, 10", "3"), "go"); err == nil || !strings.Contains(err.Error(), "num.base") {
		t.Errorf("a digit 60 in base 60: want num.base's `where` refused, got %v", err)
	}
	// the numeral read is bounded by its digits, so it passes where a word is asked; the printing asks none since ADR 0235
	const bounded = "use io\nuse num\nfn word(n ∈ 0..2^62) (Int) { n }\nexport fn main() {\n    x = num.base(60, array { 1, 24, 51, 10 }, 3)\n    io.print_int(word(round(Int, x * 216000)))\n}\n"
	if got, err := runOn(t, bounded, "go"); err != nil || got != "305470" {
		t.Errorf("a numeral in base 60 where a word is asked: %q, %v; want 305470", got, err)
	}
	ir.PlantNoHornerBound = true
	defer func() { ir.PlantNoHornerBound = false }()
	if _, err := buildAndRunNoExec(t, bounded, "go"); err == nil || !strings.Contains(err.Error(), "word") {
		t.Errorf("with no bound on p · f + g, want the word refused, got %v: the case cannot fail", err)
	}
}
