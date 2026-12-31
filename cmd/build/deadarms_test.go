package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TEST OF A NAME OF A VALUE PAST THE WORDS IS ANSWERED WHERE THE TESTS ABOVE IT ANSWER IT (ir/decidedguards.go; deadarms-2026-12-22): the arm it rules out is no part of the program. Left a test, the arm was compiled as if it ran, of facts the rung and the
// double word had lost: a result in the unsigned word that nothing claims, an operation of nothing asked for a proof. By an interval (PlantFlowForgotten and PlantFlowAskedAlone, together), and by the one thing said of a number that no interval says, x ≠ c (PlantUnequalUnread).
func TestASettledTestOfAPastValue(t *testing.T) {
	planted.Beside(t)
	src := func(f, ns, ms string) string {
		return "use io\nfn f(n ∈ Int, m ∈ Int) () { io.print_int(" + f + ") }\nfn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }\n" +
			"export fn run(q ∈ 0..3) () { loop k = 0 { k > 3 -> (); else -> { n = case { " + ns + " }; m = case { " + ms + " }; f(mk(q, n), mk(q, m)); again(k + 1) } } }\nexport fn main() () { run(2) }\n"
	}
	wide := "k == 0 -> 2^64 - 1; k == 1 -> 2^63 - 1; k == 2 -> 0 - 2^70; else -> 0"
	between := src("if m >= 9 && m < 2^53 { if m > 0 - 7 { (m + 1) % 2^32 } else { if 1 == 2^64 - 1 { (m + 2^32) + n } else { n } } } else { 0 }", "k == 0 -> 2^64 - 1; k == 1 -> 2^31 - 1; else -> 11", "k == 0 -> 2^100; k == 1 -> 10; k == 2 -> 2^32; else -> 0 - 2^63 - 1")
	unequal := src("if n == 2^63 - 1 { 1 } else { if n == 2^63 - 1 { n / 3 } else { m } }", wide, "k == 0 -> 9; k == 1 -> 12; k == 2 -> 2^90; else -> 0 - 3")
	// the second test is answered under the first of its own conjunction, and what it says of its arm is stated of another copy of 2^63: that name goes by what the guard implies, which no list of the tests answered said (dropUnimplied)
	copied := src("if n >= 2^53 && n < 2^100 { 1 } else { if n >= 2^31 && n < 2^63 { n } else { 2 } }", "k == 0 -> 0 - 2^63 - 1; k == 1 -> 2^40; k == 2 -> 2^63 - 2; else -> 0", "else -> 0")
	for _, target := range []string{"go", "windows"} {
		for _, c := range []struct{ src, want string }{{between, "0 11 1 0"}, {unequal, "9 1 1237940039285380274899124224 -3"}, {copied, "2 1099511627776 1 2"}} {
			if got, err := runOn(t, c.src, target); err != nil || got != c.want {
				t.Errorf("%s: %q, %v; want %s", target, got, err, c.want)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantFlowForgotten, ir.PlantFlowAskedAlone = true, true
	_, err := runOn(t, between, "windows")
	ir.PlantFlowForgotten, ir.PlantFlowAskedAlone = false, false
	if err == nil {
		t.Error("PlantFlowForgotten and PlantFlowAskedAlone: unseen")
	}
	for _, p := range []struct {
		name string
		on   *bool
		src  string
	}{{"PlantUnequalUnread", &ir.PlantUnequalUnread, unequal}, {"PlantPiFault", &ir.PlantPiFault, copied}} {
		*p.on = true
		_, err := runOn(t, p.src, "windows")
		if err == nil {
			_, err = runOn(t, p.src, "go")
		}
		*p.on = false
		if err == nil {
			t.Errorf("%s: unseen", p.name)
		}
	}
}

// A WORD NAMED BY A GUARD AGAINST A DOUBLE WORD'S VALUE IS THAT WORD (ir/expanddouble.go). The guard is the theory's order once the value is its digits, so the name goes; what read it then read a name no one made (W2). PlantNameAgainstEUnnamed.
func TestAWordNamedAgainstADoubleWord(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn f(n ∈ Int, m ∈ Int) () { io.print_int(if n == 2^100 { v = m / 7; if v >= m && v < 0 { m } else { n } } else { 1 }) }
fn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 3 -> (); else -> { m = case { k == 0 -> 0 - 70; k == 1 -> 2^63; else -> 0 - 3 }; f(mk(q, if k == 3 { 7 } else { 2^100 }), mk(q, m)); again(k + 1) } } }
export fn main() () { run(2) }
`
	const want = "-70 1267650600228229401496703205376 1267650600228229401496703205376 1"
	for _, target := range []string{"go", "windows"} {
		if got, err := runOn(t, src, target); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %s", target, got, err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantNameAgainstEUnnamed = true
	defer func() { ir.PlantNameAgainstEUnnamed = false }()
	if _, err := runOn(t, src, "go"); err == nil {
		t.Error("PlantNameAgainstEUnnamed: unseen")
	}
}

// A CHOICE BETWEEN TWO WORDS IS OF ℤ: m − 1 is proven in the signed word and n − 1 in the unsigned, and the choice's set, −2^63 to 2^64 − 2, is in neither. Each word's inclusion into ℤ is there, and it was refused as an unsigned word at an `Int`.
func TestAChoiceBetweenTwoWords(t *testing.T) {
	t.Parallel()
	const src = `use io
fn f(n ∈ Int, m ∈ Int) () { io.print_int(if m > -2^63 { m - 1 } else { n - 1 }) }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 1 -> (); else -> { n = case { k == 0 -> 2^64 - 1; k == 1 -> -8; else -> 0 }; m = case { k == 0 -> -2^63 - 1; k == 1 -> 2^63; else -> 0 }; f(n, m); again(k + 1) } } }
export fn main() () { run(2) }
`
	for _, target := range []string{"go", "windows", "browser"} {
		got, err := runOn(t, src, target)
		if err != nil || strings.Join(strings.Fields(got), " ") != "18446744073709551614 9223372036854775807" {
			t.Errorf("%s: %q, %v", target, got, err)
		}
	}
}

// WHAT IS KNOWN OF A VALUE STAYS WITH THE VALUE (quotfact-2026-12-22): m / −5 is computed as −(m / 5), and what was known of the first was left on the second. Its set was negative numbers, m / 5 is natural, so the arm was one no execution enters and its values zeros: windows printed 0 0 0.
func TestAQuotientsFactIsItsOwn(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn f(n ∈ Int, m ∈ Int) () { io.print_int(if m == 2^64 { v = m / (0 - 5); if v == 2^53 { n } else { 0 + n } } else { 0 }) }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 2 -> (); else -> { n = case { k == 0 -> 2^63 + 1; k == 1 -> 7; else -> 0 - 2^63 - 1 }; m = case { k == 1 -> 2^64; else -> 0 }; f(n, m); again(k + 1) } } }
export fn main() () { run(2) }
`
	for _, target := range []string{"go", "windows", "browser"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != "0 7 0" {
			t.Errorf("%s: %q, %v", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantQuotientKeepsTheFact = true
	got, err := runOn(t, src, "windows")
	ir.PlantQuotientKeepsTheFact = false
	if err == nil && strings.Join(strings.Fields(got), " ") == "0 7 0" {
		t.Error("with the fact left on m / 5, windows still prints 0 7 0")
	}
}

// WHAT IS PROVEN IS CARRIED PAST THE RUNG (ir/big.go, carried; pastrung-2026-12-28): that v = (m + n) − (2^31 + n) is m − 2^31, so v / −5 a word's, is had by a relation of terms the rung computes exactly. Beside it, −(v / 5) was judged again by the
// set v / 5 is read back in, whose least has no negation: a right program was refused, drawn by TestRandomGuards.
func TestWhatIsProvenIsCarriedPastTheRung(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn f(n ∈ Int, m ∈ Int) () { io.print_int(if m > 10 && m <= 2^64 - 1 { v = (m + n) - (2^31 + n); (v / (0 - 5)) - (9 + v) } else { 0 }) }
fn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 3 -> (); else -> { n = case { k == 0 -> 2^100; k == 1 -> 11; k == 2 -> 0 - 2^90; else -> 5 }; m = case { k == 0 -> 2^64 - 1; k == 1 -> 11; k == 2 -> 2^31 + 5; else -> 2^64 }; f(mk(q, n), mk(q, m)); again(k + 1) } } }
export fn main() () { run(2) }
`
	const want = "-22136092885874481569 2576980355 -15 0"
	for _, target := range []string{"go", "windows", "browser"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: %q, %v", target, got, err)
		}
	}
	// a quotient of what two words hold: n past 2^53 is no round where m is −2^90. It is had with the fault too since two words are divided by any word (ADR 0309)
	const quotient = `use io
fn f(n ∈ Int, m ∈ Int) () { io.print_int(if n <= 2^53 { n } else { v2 = (1 - n) - (m - 2); if v2 >= 2^62 { m / (0 - 5) } else { v2 } }) }
fn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 2 -> (); else -> { n = case { k == 0 -> 2^62; k == 1 -> 1; else -> 2^100 }; m = case { k == 0 -> 2^63 - 1; k == 1 -> 0 - 2^90; else -> 7 }; f(mk(q, n), mk(q, m)); again(k + 1) } } }
export fn main() () { run(2) }
`
	if got, err := runOn(t, quotient, "windows"); err != nil || strings.Join(strings.Fields(got), " ") != "-13835058055282163708 1 -1267650600228229401496703205380" {
		t.Errorf("the quotient: %q, %v", got, err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantRungForgets = true
	_, err := runOn(t, src, "go")
	ir.PlantRungForgets = false
	if err == nil || !strings.Contains(err.Error(), "cannot be proven to stay inside the word") {
		t.Errorf("with the proof forgotten it should be refused, got %v", err)
	}
}

// A DIVISOR'S SQUARE IS KNOWN PAST THE RUNG (ir/big.go, carried; squareknown-2026-12-31): (k + b)·(k + b) + 3 is 3 or more by a law of the square, so c, which two words hold, is divided by a word. The rung reads b back from
// a numeral, the two sums are no longer one value, and the square was any product of their sets, below 0 as well: a correct program was refused on windows. Found by random loops, at seeds 21000107, 21000213 and 21000305.
func TestADivisorsSquareIsKnownPastTheRung(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use os
fn f(n ∈ 0..12, k ∈ 1..9) (Int) {
    loop i = 0, b = 1, c = k * 10^30 {
        i >= n -> c
        else -> again(i + 1, (4 - k) % 10^300, c % ((k + b) * (k + b) + 3))
    }
}
export fn main() () {
    a = len(os.Args()) mod 1
    loop q = 0 { q > 8 -> (); else -> { io.print_int(f(q + a, q + 1)); again(q + 1) } }
}
`
	const want = "1000000000000000000000000000000 8 2 4 5 13 12 8 1"
	for _, target := range []string{"go", "windows"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: %q, %v", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantSquareForgotten = true
	_, err := runOn(t, src, "windows")
	ir.PlantSquareForgotten = false
	if err == nil || !strings.Contains(err.Error(), "cannot be proven to stay inside the word") {
		t.Errorf("with the square forgotten it should be refused, got %v", err)
	}
}

// A DEAD OPERATION THAT READS WHAT IS PAST THE WORD IS 0 (ir/big.go, never; pastrung-2026-12-28 §2): n is no 9 where the last arm would run, and what no execution computes is in the empty set, which lies in every word. So (n + 1)·n was read back into one,
// and after the rung the test is the host's, nothing says the arm is dead, and the product is any number. The second is found dead by the last decision alone, after decideGuards has written those it saw. TestRandomGuards drew one such program in some hundreds.
func TestADeadOperationThatReadsPastTheWord(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn f(n ∈ Int, m ∈ Int) () { io.print_int(if n >= 5 && n < 2^100 { m } else { if n == 9 { 10 * ((n + 1) * n) } else { n } }) }
fn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 3 -> (); else -> { n = case { k == 0 -> 9; k == 1 -> 2^100; k == 2 -> 0 - 2^70; else -> 6 }; f(mk(q, n), mk(q, k)); again(k + 1) } } }
export fn main() () { run(2) }
`
	for _, target := range []string{"go", "windows", "browser"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != "0 1267650600228229401496703205376 -1180591620717411303424 3" {
			t.Errorf("%s: %q, %v", target, got, err)
		}
	}
	const late = `use io
fn f(n ∈ Int, m ∈ Int) () { io.print_int({ if m == 18446744073709551616 { m } else { if m >= (0 - 9223372036854775809) && m < 18446744073709551616 { v2 = ((n * 2147483648) - n); if v2 == 18446744073709551615 { ((v2 - m) - (v2 - m)) } else { n } } else { m } } }) }
fn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 7 -> (); else -> { n = case { k == 0 -> 18446744073709551616; k == 1 -> (0 - 1237940039285380274899124224); k == 2 -> (0 - 9223372036854775809); k == 3 -> 18446744073709551617; k == 4 -> 0; k == 5 -> 6; k == 6 -> (0 - 9223372036854775808); k == 7 -> 18446744073709551615; else -> 0 }; m = case { k == 0 -> (0 - 1); k == 1 -> (0 - 7); k == 2 -> 9007199254740992; k == 3 -> 9223372036854775808; k == 4 -> 1; k == 5 -> 9007199254740992; k == 6 -> (0 - 9223372036854775809); k == 7 -> 9223372036854775807; else -> 0 }; f(mk(q, n), mk(q, m)); again(k + 1) } } }
export fn main() () { run(2) }
`
	for _, target := range []string{"go", "windows", "browser"} {
		if got, err := runOn(t, late, target); err != nil || strings.Join(strings.Fields(got), " ") != "18446744073709551616 -1237940039285380274899124224 -9223372036854775809 18446744073709551617 0 6 -9223372036854775808 18446744073709551615" {
			t.Errorf("found dead late, %s: %q, %v", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantDeadPastTheRung = true
	_, err := runOn(t, src, "browser")
	_, err2 := runOn(t, late, "browser")
	ir.PlantDeadPastTheRung = false
	for _, err := range []error{err, err2} {
		if err == nil || !strings.Contains(err.Error(), "cannot be proven to stay inside the word") {
			t.Errorf("with the operation kept it should be refused, got %v", err)
		}
	}
}

// A VALUE JUST ABOVE THE LEAST WORD IS PUT TOGETHER FROM ITS HALVES INSIDE THE WORD (ir/pairs.go, toWord; pastrung-2026-12-28 §3): drawn by TestRandomGuards, refused on the browser for `mul [-9007199254740992, …]`, which no program says.
func TestAPairJustAboveTheLeastWord(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn f(n ∈ Int, m ∈ Int) () { io.print_int({ (m + (((m - 2147483648)) * (0 - 1))) }) }
fn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 7 -> (); else -> { n = case { k == 0 -> 1267650600228229401496703205376; k == 1 -> (0 - 9223372036854775807); k == 2 -> 0; k == 3 -> (0 - 7); k == 4 -> 1; k == 5 -> 18446744073709551615; k == 6 -> (0 - 1237940039285380274899124225); k == 7 -> 9; else -> 0 }; m = case { k == 0 -> 2; k == 1 -> 7; k == 2 -> 9007199254740992; k == 3 -> 9007199254740992; k == 4 -> 7; k == 5 -> 2147483648; k == 6 -> 4294967296; k == 7 -> 10; else -> 0 }; f(mk(q, n), mk(q, m)); again(k + 1) } } }
export fn main() () { run(2) }
`
	if got, err := runOn(t, src, "browser"); err != nil || strings.Join(strings.Fields(got), " ") != "2147483648 2147483648 2147483648 2147483648 2147483648 2147483648 2147483648 2147483648" {
		t.Errorf("%q, %v", got, err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantHighPartWhole = true
	_, err := runOn(t, src, "browser")
	ir.PlantHighPartWhole = false
	if err == nil || !strings.Contains(err.Error(), "mul [-9007199254740992") {
		t.Errorf("with the high part taken whole it should be refused, got %v", err)
	}
}

// WHAT FLOWS INTO A CHOICE IS IN THE SET OF THE CHOICE (ir/words.go, holds; pastrung-2026-12-28 §4): n is handed on only where it is at least m - 1, of an m from 2^63 - 1 up, so the choice is a natural, and n alone, which may be negative, was refused there.
func TestWhatFlowsIntoAChoiceOfWords(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn f(n ∈ Int, m ∈ Int) () { io.print_int(if m < 2^63 - 1 { 2^31 } else { if n - m >= 0 - 1 { n } else { n + m - 10 } }) }
fn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 3 -> (); else -> { n = case { k == 0 -> 2^62 - 1; k == 1 -> 2; k == 2 -> 0 - 6; else -> 2^63 - 1 }; m = case { k == 0 -> 7; k == 1 -> 2^63; k == 2 -> 2^62; else -> 0 - 2^90 }; f(mk(q, n), mk(q, m)); again(k + 1) } } }
export fn main() () { run(2) }
`
	for _, target := range []string{"go", "windows", "browser"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != "2147483648 9223372036854775800 2147483648 2147483648" {
			t.Errorf("%s: %q, %v", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantFlowAskedAlone = true
	_, err := runOn(t, src, "windows")
	ir.PlantFlowAskedAlone = false
	if err == nil || !strings.Contains(err.Error(), "not inside [0, 18446744073709551615]") {
		t.Errorf("with the value asked alone it should be refused, got %v", err)
	}
}

// A CHOICE BETWEEN TWO WORDS MAY STAND IN ANOTHER (ir/big.go, ofTwoWords; pastrung-2026-12-28 §5): drawn by TestRandomGuards, refused on windows as an unsigned word at an `Int`.
func TestAChoiceOfTwoWordsInAnother(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn f(n ∈ Int, m ∈ Int) () { io.print_int({ if m >= (0 - 1237940039285380274899124224) && m < 9223372036854775807 { 2147483648 } else { if ((n - m)) >= (0 - 1) { n } else { ((n + m) - 10) } } }) }
fn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 7 -> (); else -> { n = case { k == 0 -> 4611686018427387903; k == 1 -> 2; k == 2 -> (0 - 6); k == 3 -> 9; k == 4 -> 10; k == 5 -> (0 - 8); k == 6 -> (0 - 8); k == 7 -> 9223372036854775807; else -> 0 }; m = case { k == 0 -> 7; k == 1 -> 9223372036854775808; k == 2 -> 4611686018427387904; k == 3 -> (0 - 1237940039285380274899124224); k == 4 -> 7; k == 5 -> 7; k == 6 -> 2; k == 7 -> (0 - 1237940039285380274899124224); else -> 0 }; f(mk(q, n), mk(q, m)); again(k + 1) } } }
export fn main() () { run(2) }
`
	for _, target := range []string{"go", "windows", "browser"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != "2147483648 9223372036854775800 2147483648 2147483648 2147483648 2147483648 2147483648 2147483648" {
			t.Errorf("%s: %q, %v", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []*bool{&ir.PlantTwoWordsOneDeep, &ir.PlantTwoWordsUnjoined} { // the inner choice of neither; and no choice between the two held in ℤ
		*p = true
		_, err := runOn(t, src, "windows")
		*p = false
		if err == nil || !strings.Contains(err.Error(), "held in the UNSIGNED word") {
			t.Errorf("planted, it should be refused, got %v", err)
		}
	}
}

// AN ARM THAT A TEST OF A NUMBER PAST THE WORDS RULES OUT HANDS ON WHAT THE CHOICE IS (ir/big.go, flows; pastrung-2026-12-28 §4): after the rung nothing says that no execution enters it, and n was handed on where the choice had been a natural. Drawn by TestRandomGuards.
func TestAnUnseenArmHandsOnTheChoice(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn f(n ∈ Int, m ∈ Int) () { io.print_int({ if m >= (0 - 9223372036854775809) { if m >= (0 - 1237940039285380274899124224) && m < 9223372036854775807 { 2147483648 } else { if ((n - (m * m))) >= (0 - 1) { n } else { ((n + m) - 10) } } } else { 7 } }) }
fn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 7 -> (); else -> { n = case { k == 0 -> 4611686018427387903; k == 1 -> 2; k == 2 -> (0 - 6); k == 3 -> 9; k == 4 -> 10; k == 5 -> (0 - 8); k == 6 -> (0 - 8); k == 7 -> 9223372036854775807; else -> 0 }; m = case { k == 0 -> 7; k == 1 -> 9223372036854775808; k == 2 -> 4611686018427387904; k == 3 -> (0 - 1237940039285380274899124224); k == 4 -> 7; k == 5 -> 7; k == 6 -> 2; k == 7 -> (0 - 1237940039285380274899124224); else -> 0 }; f(mk(q, n), mk(q, m)); again(k + 1) } } }
export fn main() () { run(2) }
`
	for _, target := range []string{"go", "windows", "browser"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != "2147483648 9223372036854775800 2147483648 7 2147483648 2147483648 2147483648 7" {
			t.Errorf("%s: %q, %v", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantFlowForgotten = true
	_, err := runOn(t, src, "windows")
	ir.PlantFlowForgotten = false
	if err == nil || !strings.Contains(err.Error(), "held in the UNSIGNED word") {
		t.Errorf("with n handed on it should be refused, got %v", err)
	}
}

// A WRAPPED OPERAND IS NOT THE INTEGER IT WAS (ir/relate.go; pastrung-2026-12-28 §6): m + 1 in the unsigned word is m less 2^64 - 1 there, and the difference read as the integers' said that nothing arrives. Drawn by TestRandomGuards.
func TestAWrappedOperandIsNoIntegers(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn f(n ∈ Int, m ∈ Int) () { io.print_int({ if m == 9223372036854775807 { v2 = ((m - (0 - 1)) + (2147483648 + m)); (v2 - v2) } else { m } }) }
fn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 7 -> (); else -> { n = case { k == 0 -> 9223372036854775806; k == 1 -> 4611686018427387904; k == 2 -> 1; k == 3 -> 8; k == 4 -> 9223372036854775807; k == 5 -> 9; k == 6 -> (0 - 1); k == 7 -> 8; else -> 0 }; m = case { k == 0 -> (0 - 7); k == 1 -> 4294967296; k == 2 -> (0 - 1237940039285380274899124224); k == 3 -> 18446744073709551616; k == 4 -> (0 - 9223372036854775808); k == 5 -> 2; k == 6 -> 18446744073709551615; k == 7 -> 2; else -> 0 }; f(mk(q, n), mk(q, m)); again(k + 1) } } }
export fn main() () { run(2) }
`
	for _, target := range []string{"go", "windows"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != "-7 4294967296 -1237940039285380274899124224 18446744073709551616 -9223372036854775808 2 18446744073709551615 2" {
			t.Errorf("%s: %q, %v", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantWrappedReadExact = true
	_, err := runOn(t, src, "go")
	ir.PlantWrappedReadExact = false
	if err == nil || !strings.Contains(err.Error(), "[1, 0]") {
		t.Errorf("read as the integers' it should be refused, got %v", err)
	}
}
