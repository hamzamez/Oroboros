package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const floatTables = "use num\nuse os\nuse io\nuse double\n" +
	"fn say(x ∈ F64) () { io.print_line(double.decimal(x)) }\n" +
	"fn total(t ∈ Array(num.F32)) (F64) { loop i = 0, s = 0.0 { i < len(t) && i < 9 -> again(i + 1, round(F64, s + t[i])); else -> s } }\n" +
	"fn half(b ∈ Array(num.F32) inout) () { loop i = 0 { i < len(b) -> { b[i] := round(num.F32, b[i] ÷ 2); again(i + 1) }; else -> () } }\n"

// A TABLE OF C's `float` IS FOUR BYTES AN ELEMENT ON WINDOWS (ADR 0291 item 5): each number narrowed where it is put and widened where it is read, exactly, so that a program says there what it says on Go, which holds it in doubles.
func TestATableOfFloatsIsFourBytesAnElement(t *testing.T) {
	planted.Beside(t)
	const numbers = "a = array { round(num.F32, (k + 1) ÷ 10) : k ∈ 0..5 }\n"
	says := func(target, body string) string {
		return ownedRun(t, target, floatTables+"export fn main() {\n"+body+"\n}\n", "")
	}
	for _, c := range []struct{ what, body string }{
		{"handed on and read", numbers + "say(total(a))"},
		{"written in place", "var b := array { round(num.F32, 0.1), round(num.F32, 16777215), 0.25 }\nb[1] := round(num.F32, 1 ÷ 3)\nhalf(b)\nsay(b[0])\nsay(b[1])\nsay(b[2])\nsay(total(b))"},
		{"zero where nothing was put", "var b := array { 0.0 : _ ∈ 0..4 }\nb[3] := round(num.F32, 0.3)\nhalf(b)\nsay(b[2])\nsay(b[3])"},
		{"a table of doubles beside it", numbers + "d = array { round(F64, k ÷ 10) : k ∈ 0..5 }\nsay(total(a))\nsay(d[1])"},
	} {
		on, want := says("windows", c.body), says("go", c.body)
		if on != want || strings.HasPrefix(want, "refused") {
			t.Errorf("%s: on windows\n%s\nand on go\n%s", c.what, on, want)
		}
	}
	// ONE TABLE IS ONE STORAGE: a number of F64 put where the numbers of F32 are would be rounded, and the program wrote no rounding, so that table is of doubles.
	const both = "n = if len(os.Args()) > 0 { 1 } else { 2 }\nvar b := array { round(num.F32, (k + 1) ÷ 10) : k ∈ 0..n }\nb[n] := round(F64, 0.1)\nloop i = 0 { i < len(b) -> { say(b[i]); again(i + 1) }; else -> () }"
	if got := says("windows", both); got != "0.10000000149011612\n0.1" {
		t.Errorf("a double put beside floats: %s", got)
	}
	// A CALLER'S TABLE IS HELD AS ITS CALLER HOLDS IT, so a double put there is refused: there is no other table to put it in
	const lent = "use num\nexport fn first(b ∈ Array(num.F32) inout) (F64) where len(b) > 0 { x = b[0]; b[0] := round(F64, 0.1); x }\nexport fn main() { () }\n"
	if got := ownedRun(t, "windows", lent, ""); !strings.HasPrefix(got, "refused") || !strings.Contains(got, "one table is held in one way") {
		t.Errorf("a double put in a caller's table of floats: %s", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantFloatTableUnproven = true
	if got := says("windows", both); got != "0.10000000149011612\n0.10000000149011612" {
		t.Errorf("PlantFloatTableUnproven: 0.1 put in the table comes back 0.10000000149011612, and here\n%s", got)
	}
	ir.PlantFloatTableUnproven = false
}

// A SQUARE IS NO LESS THAN 0, and so is what it is rounded to.
func TestASquareIsNoLessThanZero(t *testing.T) {
	planted.Beside(t)
	const near = "set Near = set { x ∈ F64 : -8 <= x && x <= 8 }\nuse io\nuse double\nfn sq(x ∈ Near) (r ∈ F64) ensure 0 <= r { round(F64, x * x) }\n"
	says := func(e string) string {
		return ownedRun(t, "go", near+"export fn main() { x ∈ Near = round(F64, -3 ÷ 2); io.print_line(double.decimal("+e+")) }\n", "")
	}
	if got := says("sq(x)"); got != "2.25" {
		t.Errorf("a square is 0 or more: %s", got)
	}
	// of two numbers it is not so
	two := strings.Replace(near, "fn sq(x ∈ Near) (r ∈ F64) ensure 0 <= r { round(F64, x * x) }", "fn sq(x ∈ Near) (r ∈ F64) ensure 0 <= r { y = round(F64, x + 1); round(F64, x * y) }", 1)
	if got := ownedRun(t, "go", two+"export fn main() { io.print_line(double.decimal(sq(round(F64, 1 ÷ 2)))) }\n", ""); !strings.Contains(got, "ensure") || !strings.HasPrefix(got, "refused") {
		t.Errorf("x(x + 1) is below 0 at -1/2, and it is accepted: %s", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantSquareOfTwo = true
	if got := says("sq(x)"); !strings.HasPrefix(got, "refused") {
		t.Errorf("PlantSquareOfTwo: a product of two numbers of -8..8 may be below 0, and here %s", got)
	}
	ir.PlantSquareOfTwo = false
	ir.PlantDoubleComparedByTheGrid = true
	if got := says("sq(x)"); !strings.HasPrefix(got, "refused") {
		t.Errorf("PlantDoubleComparedByTheGrid: the prover knows no interval of a double, and here %s", got)
	}
	ir.PlantDoubleComparedByTheGrid = false
}

// A DECLARATION MAY SAY THAT ITS ANSWER IS ONE OF TWO: it lies then between the least and the greatest of both, and no nearer.
func TestADeclarationMaySayOneOfTwo(t *testing.T) {
	planted.Beside(t)
	const host = `provides go hx {
    pub fn max(x ∈ F64, y ∈ F64) (r ∈ F64) ensure r == x || r == y { host expr "max(${x}, ${y})" }
    pub fn small(x ∈ F64) (r ∈ F64) ensure r == x || 0 <= r && r <= 1 { host expr "min(${x}, 1)" }
}
`
	says := func(e string) string {
		out, err := runWith(t, host, "use io\nuse double\nuse hx\nset Unit = set { x ∈ F64 : 0 <= x && x <= 1 }\nexport fn main() { a ∈ Unit = round(F64, 1 ÷ 4); b ∈ Unit = round(F64, 1 ÷ 2); io.print_line(double.decimal("+e+")) }\n")
		if err != nil {
			return "refused: " + err.Error()
		}
		return out
	}
	for e, want := range map[string]string{"round(F64, 100 * hx.max(a, b))": "50", "round(F64, 100 * hx.max(a, 7))": "700", "round(F64, 100 * hx.small(b))": "50"} {
		if got := says(e); got != want {
			t.Errorf("%s: %s", e, got)
		}
	}
	// the greater of the two may be the one that is large
	const large = "round(F64, 10 * hx.max(a, round(F64, 10^308)))"
	if got := says(large); !strings.Contains(got, "may overflow F64") {
		t.Errorf("one of 1/4 and 10^308, ten times: it is %s", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantEitherUnread = true
	if got := says("round(F64, 100 * hx.max(a, b))"); !strings.Contains(got, "may overflow F64") {
		t.Errorf("PlantEitherUnread: nothing is known of the answer, and here %s", got)
	}
	ir.PlantEitherUnread = false
}
