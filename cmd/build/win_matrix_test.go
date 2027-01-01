//go:build windows

package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A MATRIX IS SAID THREE WAYS BY DIRECT2D'S HEADER, by two sets of names and as a table, all the same six floats: it is here by its first names, and Direct2D's own functions read and write it so.
// A quarter turn about (10, 0) takes (x, y) to (10 − y, x − 10), and the inverse of (x, y) ↦ (2x + 6, 4y + 8) is (x, y) ↦ (x/2 − 3, y/4 − 2).
func TestDirect2DsMatricesAreTheirNumbers(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use num
use double
use windows/dcommon
use windows/d2d1

fn show(x) () { case num.of_double(x) { 'some(y) -> io.print_line(double.decimal(y)); 'none -> io.print_line("none") } }

export fn main() () {
    m = d2d1.D2D1MakeRotateMatrix(90.0, record { x : 10.0, y : 0.0 })
    show(m.m12); show(m.m21); show(m.dx); show(m.dy)
    s = record { m11 : 2.0, m12 : 0.0, m21 : 0.0, m22 : 4.0, dx : 6.0, dy : 8.0 }
    var t := s
    io.print_int(d2d1.D2D1IsMatrixInvertible(s))
    io.print_int(d2d1.D2D1InvertMatrix(t))
    show(t.m11); show(t.m22); show(t.dx); show(t.dy)
    flat = record { m11 : 0.0, m12 : 0.0, m21 : 0.0, m22 : 0.0, dx : 6.0, dy : 8.0 }
    io.print_int(d2d1.D2D1IsMatrixInvertible(flat))
}
`
	for _, target := range []string{"windows", "windows32"} {
		got, err := ran(t, target, src, "", "")
		if err != nil || strings.Join(strings.Fields(got), " ") != "1 -1 10 -10 1 1 0.5 0.25 -3 -2 0" {
			t.Errorf("%s: %v %s", target, err, got)
		}
	}
}
