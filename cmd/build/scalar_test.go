package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// wideSrc holds 3·10⁹, a natural in [2³¹, 2³²): outside S₃₂, so in the word on
// windows32, and the value a 32-bit register read signed gets wrong. Its range
// is [0, 3·10⁹], so a printer that took the naturals below 2³² for S₃₂ would
// hold it in an i32. It is computed, and read of a table: a sum is marked as one
// that does not overflow, and LLVM may compute it again at 64 bits, which hid the
// fault from this test (found by the night check of 2026-12-30); an element read
// goes through 32 bits as it is. And it is COMPARED, not only printed: what a function is given is said to
// be in its range, by which LLVM reads the printed one right again. And a sum and a product of values in S₃₂, a quotient, a
// remainder and both shifts, each printed at 32 bits.
const wideSrc = "use win/print\nuse os\n\n" +
	"export fn main() {\n" +
	"    a = len(os.Args())\n" +
	"    x = if a <= 1 { a * 1000000000 + 2000000000 } else { 0 }\n" +
	"    t = array { 7, 3000000000 }\n" +
	"    ignore(print.print_int(t[a mod 2]))\n" +
	"    ignore(print.print_int(if t[a mod 2] > 100 { 1 } else { 0 }))\n" +
	"    ignore(print.print_int(x))\n" +
	"    y = if a <= 1 { a * 7 - 100 } else { 0 }\n" +
	"    ignore(print.print_int(y * 3 + y / 7 + y % 5 + (y >> 2) + (a << 20)))\n" +
	"}\n"

// A SCALAR IS HELD WHERE ITS RANGE IS, RUN (ADR 0127): on windows32 the
// program prints what it prints on windows, whose integers are all the word's.
// THE PLANTED FAULT takes the naturals below 2³² for S₃₂: 3·10⁹ is then held
// in an i32, and the program answers otherwise, or traps where LLVM reads the
// poison of an `nsw` that no longer holds.
func TestAScalarIsHeldWhereItsRangeIsRun(t *testing.T) {
	planted.Beside(t)
	want, err := buildAndRun(t, wideSrc, "windows", "")
	if err != nil {
		t.Fatal(err)
	}
	if f := strings.Fields(want); len(f) != 4 || f[0] != "3000000000" || f[1] != "1" || f[2] != f[0] {
		t.Fatalf("windows: %q", want)
	}
	got, err := buildAndRun(t, wideSrc, "windows32", "")
	if err != nil || got != want {
		t.Fatalf("windows32: %q, %v; want windows's %q", got, err, want)
	}
	if !planted.Due(t) {
		return
	}
	llvm.PlantScalarWide = true
	exe, err := buildAndRunNoExec(t, wideSrc, "windows32")
	llvm.PlantScalarWide = false
	if err != nil {
		t.Fatalf("with the fault planted the program should still build: %v", err)
	}
	if out, err := program(exe).CombinedOutput(); err == nil && string(out) == want {
		t.Errorf("with naturals below 2^32 taken for S32 the program still printed %q", out)
	}
}
