package build

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// rationals is the rational of any size (numbers.md §6.4): the harmonic sum of
// 1..100, whose denominator has 40 digits in lowest terms and 158 as the
// product it is held over; its rounding onto hundredths at each step, another
// number; comparisons; a quotient by a negative value; a conditional of a
// rational and a number on a grid; a loop whose grid grows at each step.
const rationals = `use io

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

fn harmonic(n ∈ 0..1000) { loop i = 1, s = 0.0 { i > n -> s; else -> again(i + 1, s + 1 ÷ i) } }

fn rounded(n ∈ 0..1000) {
    loop i = 1, s = 0.0 { i > n -> s; else -> again(i + 1, s + round(D(2, 0..1), 1 ÷ i)) }
}

fn halves(x ∈ 0..1000, n ∈ 0..200) { loop i = 0, y = x * 1.0 { i < n -> again(i + 1, y * 0.5); else -> y } }

export fn main() {
    var t := array { 0, 0, 0 }
    t[0] := 100
    t[1] := 1
    t[2] := 7
    a = t[0]
    k = t[2]
    if a >= 0 && a <= 1000 && k >= 1 && k <= 200 {
        h = harmonic(a)
        io.print_int(round(Int, h * 10^12))
        io.print_int(round(Int, rounded(a) * 100))
        io.print_int(bit(h < 5.1873776) + 2 * bit(h > 5.1873775) + 4 * bit(h == h + 0) + 8 * bit(h != h + 1 ÷ (a + 1)))
        io.print_int(round(Int, h ÷ (0 - (a + 1)) * 10^6))
        c = if a > 50 { h } else { 0.25 }
        io.print_int(round(Int, (0 - c) * 1000, 'down))
        io.print_int(round(Int, halves(a, k) * 10^6))
        io.print_int(bit(halves(3, k) * 2 ÷ 3 == 1 ÷ 64))
        0
    } else { 0 }
}
`

const rationalsWant = "5187377517640 514 15 -51360 -5188 781250 1"

// A RATIONAL OF ANY SIZE IS TWO INTEGERS (numbers.md §6.4, ADR 0150 on each),
// on every target. Planted: a quotient's denominator left negative, so a
// comparison by cross products turns, and two rationals compared by their
// numerators. Under -words the sum is refused, its integers leaving the word.
func TestARationalOfAnySize(t *testing.T) {
	loopsAsCode(t) // its loops over constants are the witness's subject, so code (ADR 0250)
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, rationals, target); err != nil || out != rationalsWant {
			t.Errorf("%s: %q, %v; want %q", target, out, err, rationalsWant)
		}
	}
	ir.WordsOnly = true
	out, err := runOn(t, rationals, "go")
	ir.WordsOnly = false
	if err == nil {
		t.Errorf("under -words the sum should be refused, and answered %q", out)
	}
	if !planted.Due(t) {
		return
	}
	for name, plant := range map[string]*bool{"unsigned": &ir.PlantPairUnsigned, "uncrossed": &ir.PlantPairUncrossed} {
		*plant = true
		out, err := runOn(t, rationals, "go")
		*plant = false
		if err == nil && out == rationalsWant {
			t.Errorf("%s: the planted fault gives the right answer, so the test cannot fail", name)
		}
		t.Logf("%s: %q, %v", name, out, err)
	}
	// an `if` of the double word joins a word of all S (eshapes-research §1): W5 reads its sort there, not its range
	// on windows, whose LLVM joins the double word as its own i128 (the theory takes it on Go and the JVM, jvmkernel-2026-12-03)
	// of the program's last line alone, which has both and none of the big numerals' theory: a fault builds that again, 15 s of it each (heldfailure-2026-12-22)
	i, j, k := strings.Index(rationals, "        h = harmonic(a)"), strings.Index(rationals, "        io.print_int(bit(halves("), strings.Index(rationals, "        0\n    } else")
	halves := rationals[:i] + rationals[j:k] + rationals[k:]
	if out, err := runOn(t, halves, "windows"); err != nil || out != "1" {
		t.Errorf("windows, halves alone: %q, %v; want 1", out, err)
	}
	ir.PlantW5DoubleJoinRange = true
	if _, err := runOnMayFail(t, halves, "windows"); err == nil || !strings.Contains(err.Error(), "W5") {
		t.Error("with PlantW5DoubleJoinRange, windows' rationals should be refused, so the witness can fail")
	}
	ir.PlantW5DoubleJoinRange = false
	// the outliner's: a block whose loop yields a double word made a function, handing E across its boundary (W14)
	func() {
		ir.PlantDoubleOutlined = true
		defer func() { ir.PlantDoubleOutlined = false }()
		if _, err := runOnMayFail(t, halves, "windows"); err == nil || !strings.Contains(err.Error(), "W14") {
			t.Error("ir.PlantDoubleOutlined: windows' rationals still build, so this test cannot see E outlined")
		}
	}()
}

// A NUMBER IS RETURNED ON ITS GRID. An entry point's result of sort N with no
// declared grid is a numerator over a denominator no caller knows: refused.
// Planted: it builds, its answer the numerator alone.
func TestANumberIsReturnedOnItsGrid(t *testing.T) {
	const src = "export fn main() { t = alloc(array { 7 }); x = t[0]; x * 1.0 + 0.5 }" // the run's value: a closed term is its literal, 1.5 a double (ratfold-2026-12-08)
	if _, err := runOn(t, src, "js"); err == nil || !strings.Contains(err.Error(), "names no grid") {
		t.Errorf("a number returned on no grid: %v", err)
	}
	ir.PlantNumberReturned = true
	defer func() { ir.PlantNumberReturned = false }()
	if _, err := runOn(t, src, "js"); err != nil {
		t.Errorf("planted, the program should build, so the test can fail: %v", err)
	}
}

// THE RUNG'S REMAINDER IS KNOWN: a ≤ 1000 modulo a v of any size is in 0..1000,
// computed on the host's integers, or as a numeral by a library's function on
// windows, and the word read back from either has the fact that placed it there.
// Planted: the rung's operations and the read-back ⊤, and a − a mod v is refused.
// What reads it is a ⊕, which is the word's: printed, it was held in windows' double word and answered, right, once the arm of `v <= 0` was known dead (nightly-2026-12-22).
func TestTheRungsRemainderIsKnown(t *testing.T) {
	loopsAsCode(t) // its loops over constants are the witness's subject, so code (ADR 0250)
	const src = `use io
export fn main() {
    var t := array { 0, 0, 0 }
    t[0] := 100
    t[1] := 1
    t[2] := 5
    a = t[0]
    k = t[2]
    if a >= 0 && a <= 1000 && k >= 1 && k <= 200 {
        v = loop i = 0, y = 1 { i < k -> again(i + 1, y * 2); else -> y }
        if v <= 0 { io.print_int(0) } else { io.print_int(((a - a mod v) * 2) ⊕ 1) }
        0
    } else { 0 }
}
`
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, src, target); err != nil || out != "193" {
			t.Errorf("%s: %q, %v; want 193", target, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	// in the pipeline inlined: factored, a − a mod v is proven where the program was decided inlined, before the rung (ADR 0214)
	ir.PlantRungOpaque, eval.Factor = true, false
	defer func() { ir.PlantRungOpaque, eval.Factor = false, true }()
	for _, target := range []string{"go", "windows"} {
		if out, err := runOn(t, byDigits(src), target); err == nil {
			t.Errorf("%s: with the remainder ⊤ the program should be refused, and answered %q", target, out)
		}
	}
}
