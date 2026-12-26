package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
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

// A FORM'S COEFFICIENT IS AN INTEGER: k · 2³⁰ · 2³⁰ · 2³⁰ is 2⁹⁰ of k, and in 64 bits it is none of it, so a loop that
// adds it was believed never to grow, and printed 0 for 3 · 2⁹⁰.
func TestAFormsCoefficientIsAnInteger(t *testing.T) {
	const src = `use time
use io
use int
export fn main() () {
    k = if time.unix() > 2^40 { 1 } else { 0 }
    (p, q) = loop i = 0, p = 0, q = 0 {
        i >= 3 -> (p, q)
        else -> again(i + 1, p + k * 2^30 * 2^30 * 2^30, q + k)
    }
    ignore(io.print_line(int.decimal(p - q)))
}
`
	const want = "3713820117856140824697372669"
	answersOn(t, src, want, "go", "browser", "java", "windows", "windows32")
	if !planted.Due(t) {
		return
	}
	ir.PlantFormWraps = true
	defer func() { ir.PlantFormWraps = false }()
	if got, ok := answeredOn(t, src, want, "go"); ok && got == want {
		t.Error("with coefficients of 64 bits the answer is right: the case cannot fail")
	}
}

// A NUMBER READ DIGIT BY DIGIT IS A WORD'S, wherever the sum's parentheses stand: at most three steps from 0 pass no 999.
// So it is where the digit is taken from 48 before it is added and where it is after.
func TestANumeralReadIsAWordsHoweverItsSumIsWritten(t *testing.T) {
	src := func(step string) string {
		return `use time
use io
fn word(n ∈ 0..999) (Int) { n }
fn number(b ∈ Array(0..255)) (Int) {
    loop i = 0, n = 0 { i >= len(b) || i >= 3 -> n; b[i] < 48 || b[i] > 57 -> 0; else -> again(i + 1, ` + step + `) }
}
export fn main() () { ignore(io.print_int(word(number(utf8_encode(if time.unix() > 2^40 { "407" } else { "" }))))) }
`
	}
	steps := []string{"10 * n + (b[i] - 48)", "10 * n + b[i] - 48", "b[i] + n * 10 - 48", "b[i] - 48 + 8 * n + 2 * n", "n * 10 - 48 + b[i]"}
	for _, s := range steps {
		answersOn(t, src(s), "407", "go", "windows")
	}
	// and a sum that is more than a digit is no word of three
	answersOn(t, src("10 * n + b[i] - 47"), "!0..999", "go")
	if !planted.Due(t) {
		return
	}
	for name, p := range map[string]*bool{"PlantHornerByShape": &ir.PlantHornerByShape, "PlantAtomsUnnamed": &ir.PlantAtomsUnnamed} {
		func() {
			*p = true
			defer func() { *p = false }()
			if got, ok := answeredOn(t, src(steps[1]), "407", "go"); ok && got == "407" {
				t.Errorf("%s: accepted, so the case cannot fail", name)
			}
		}()
	}
}
