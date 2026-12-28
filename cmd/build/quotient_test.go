package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// quotients is ÷ as N's own operation (ADR 0188): a third three times, degrees
// minutes and seconds on fixed(3600, …), the mean of three prices on
// fixed(300, …), a negative constant divisor, a sum of two grids neither of
// which holds the other, a quotient of a loop's value, and a rounding of a
// quotient bound to a name and read once more.
const quotients = `use io
use num

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

fn dms(d ∈ 0..359, m ∈ 0..59, s ∈ 0..59) (fixed(3600, 0..360)) { d + m ÷ 60 + s ÷ 3600 }

fn mean3(a ∈ D(2, 0..10^6), b ∈ D(2, 0..10^6), c ∈ D(2, 0..10^6)) (fixed(300, 0..10^6)) { (a + b + c) ÷ 3 }

fn sixths(a ∈ 0..100, b ∈ 0..100) (fixed(6, 0..100)) { a ÷ 2 + b ÷ 3 }

fn product(a ∈ fixed(6, 0..100), b ∈ fixed(4, 0..100)) (fixed(24, 0..10000)) { a * b }

export fn main() {
    t = alloc(array { 12, 34, 56, 5, 7 })
    third = 1 ÷ 3
    io.print_int(bit(third < 0.34))
    io.print_int(bit(third + third + third == 1))
    if t[0] < 360 && t[0] >= 0 && t[1] < 60 && t[1] >= 0 && t[2] < 60 && t[2] >= 0 && t[3] >= 0 && t[3] < 50 && t[4] >= 0 && t[4] < 50 {
        x = dms(t[0], t[1], t[2])
        io.print_line(num.decimal(x, 6))
        io.print_line(num.decimal(x ÷ (0 - 2.5), 6))
        s = sixths(t[3], t[4])
        io.print_line(num.decimal(s, 4))
        io.print_int(bit(s == 29 ÷ 6))
        io.print_line(num.decimal(product(s, t[3] ÷ 4), 4))
        0
    } else { 0 }
    io.print_line(num.decimal(mean3(1.00, 2.00, 4.00), 2))
    h = loop i = 0, y = 0.0 { i < 3 -> again(i + 1, y + 6); else -> y }
    p = t[4]
    if p >= 1 && p <= 7 {
        io.print_line(num.decimal(1 ÷ p + 1 ÷ 12, 6))
        io.print_int(bit(t[3] ÷ (0 - p) == -5 ÷ 7))
        0
    } else { 0 }
    q = h ÷ 7
    io.print_line(num.decimal(q, 5))
    io.print_int(round(Int, q, 'up))
}
`

const quotientsWant = "1 1 12.582222 -5.032889 4.8333 1 6.0417 2.33 0.226190 1 2.57143 3"

// A QUOTIENT IS EXACT, on every target: 34 ÷ 60 is a word of sixtieths. Planted:
// two denominators joined by the greater (1/2 + 1/3 at 3), a product's
// denominator the lcm of its operands', a negative divisor's sign lost, and a bounded divisor's lcm one short. Each
// must give another answer, or none.
func TestAQuotientIsExact(t *testing.T) {
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, quotients, target); err != nil || out != quotientsWant {
			t.Errorf("%s: %q, %v; want %q", target, out, err, quotientsWant)
		}
	}
	if !planted.Due(t) {
		return
	}
	for name, plant := range map[string]*bool{"lcm as max": &ir.PlantLcmAsMax,
		"a product by lcm": &ir.PlantProductByLcm, "an lcm one short": &ir.PlantLcmOneShort, "the sign": &ir.PlantQuotientSign} {
		*plant = true
		out, err := runOn(t, quotients, "go")
		*plant = false
		if err == nil && out == quotientsWant {
			t.Errorf("%s: the planted fault gives the right answer, so the test cannot fail", name)
		}
		t.Logf("%s: %q, %v", name, out, err)
	}
}

// A ROUNDED QUOTIENT IS EVERY TARGET'S (the book's findings 37 and 38): its
// operands' signs are made one by 0 − x, which each spells, and a constant
// divisor's sign is decided when compiling. Planted: a negation of its own, and
// Go has no spelling for it.
func TestARoundedQuotientIsEveryTargets(t *testing.T) {
	const src = `use io
use num
fn part(a ∈ D(2, 0..1000), b ∈ -20..20) (D(2, -1000..1000)) where b != 0 { round(D(2, -1000..1000), a ÷ b) }
export fn main() {
    io.print_int(round(Int, -7 ÷ 2, 'zero))
    io.print_int(round(Int, 7 ÷ -2, 'down))
    t = alloc(array { 3, -7 })
    io.print_line(num.decimal(round(D(2, 0..100), 100 ÷ 3), 2))
    b = t[1]
    if -20 <= b && b < 0 { io.print_line(num.decimal(part(100.0, b), 2)) } else { io.print_line("no") }
    0
}
`
	const want = "-3 -4 33.33 -14.29"
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, src, target); err != nil || out != want {
			t.Errorf("%s: %q, %v; want %q", target, out, err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantNegationUnspelled = true
	defer func() { ir.PlantNegationUnspelled = false }()
	if _, err := runOn(t, src, "go"); err == nil {
		t.Error("a negation of its own should have no spelling on Go, so the test can fail")
	}
}

// A DIVISOR IS PROVEN IN ITS SET. The set a denominator is chosen for is read
// before the numbers are integers, and proven after: a divisor that is a rounding
// plus 1 is in 2..10, and 1000 ÷ (9.0 + 1) is 100. Planted: a rounding's fact
// unset, [0, 0], and the divisor's set is {1}: refused, its proof failing. Planted
// with the proof skipped too, the answer is wrong.
func TestADivisorIsProvenInItsSet(t *testing.T) {
	const src = `use io
use num
fn f(a ∈ 0..1000, x ∈ D(1, 1..9)) {
    b = round(1..9, x) + 1
    num.decimal(a ÷ b, 3)
}
export fn main() {
    t = alloc(array { 1000, 90 })
    a = t[0]
    k = t[1]
    if a >= 0 && a <= 1000 && k >= 10 && k <= 90 { io.print_line(f(a, round(D(1, 1..9), k * 0.1))) } else { io.print_line("no") }
}
`
	if out, err := runOn(t, src, "go"); err != nil || out != "100.000" {
		t.Fatalf("%q, %v; want 100.000", out, err)
	}
	ir.PlantRoundingUnset = true
	defer func() { ir.PlantRoundingUnset = false }()
	if out, err := runOn(t, src, "go"); err == nil || !strings.Contains(err.Error(), "inside the set its denominator is chosen for") {
		t.Errorf("a rounding's fact unset should leave the divisor unproven: %q, %v", out, err)
	}
	ir.PlantDivisorUnproven = true
	defer func() { ir.PlantDivisorUnproven = false }()
	out, err := runOn(t, src, "go")
	if err == nil && out == "100.000" {
		t.Error("unproven, the answer should be wrong, so the test can fail")
	}
	t.Logf("unproven: %q, %v", out, err)
}

// A DIVISOR IS NOT 0 BY WHAT IS KNOWN OF IT (numbersets-2026-12-25): its interval has no hole, so a `where b != 0`, or a guard, was not read, and a definition that says what it answers was refused.
func TestADivisorKnownNotToBeZero(t *testing.T) {
	planted.Beside(t)
	program := func(where, body string) string {
		return "use io\nuse num\nfn part(a ∈ D(2, 0..1000), b ∈ -20..20) (D(2, -1000..1000))" + where + " { " + body + " }\nexport fn main() { io.print_line(num.decimal(part(100.0, -7), 2)) }\n"
	}
	const quo = "round(D(2, -1000..1000), a ÷ b)"
	compiles := func(src string) error {
		_, err := runOn(t, src, "go")
		return err
	}
	for _, c := range []struct{ where, body, why string }{
		{" where b != 0", quo, ""},
		{" where b * b > 0", quo, ""},
		{"", "if b == 0 { 0 } else { " + quo + " }", ""},
		{"", quo, "may be 0"},
		{" where b != 1", quo, "may be 0"},
		{"", "if b == 0 { " + quo + " } else { 0 }", "may be 0"},
		{" where b != 0", "round(D(2, -1000..1000), 2 * a ÷ b)", "value inside its set"},
	} {
		err := compiles(program(c.where, c.body))
		if (err == nil) != (c.why == "") || err != nil && !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s { %s }: %v; want %q", c.where, c.body, err, c.why)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantDivisorByItsInterval = true
	defer func() { ir.PlantDivisorByItsInterval = false }()
	if compiles(program(" where b != 0", quo)) == nil {
		t.Error("the fault is not seen")
	}
}
