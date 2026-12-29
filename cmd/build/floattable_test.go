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
	if !planted.Due(t) {
		return
	}
	ir.PlantFloatTableUnproven = true
	if got := says("windows", both); got != "0.10000000149011612\n0.10000000149011612" {
		t.Errorf("PlantFloatTableUnproven: 0.1 put in the table comes back 0.10000000149011612, and here\n%s", got)
	}
	ir.PlantFloatTableUnproven = false
}
