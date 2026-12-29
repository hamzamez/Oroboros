package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// AN INTEGER THAT WAS CHOSEN IS ONE INTEGER WHEREVER IT GOES, and a double where a double is asked, by the inclusion (ir/include.go): `n = if c { 1 } else { 3 }` stored in a table of doubles took the table's kind, so that n + 1 beside it was a
// number of N, refused, and a second place that asked for n's double converted a double. A literal alone is of the kind of its place, and one that a choice or a loop hands on is a value.
func TestAChosenIntegerIsOneBesideADouble(t *testing.T) {
	planted.Beside(t)
	program := func(body string) string {
		return "use io\nuse double\nuse time\nexport fn main() () {\n    n = if time.unix() < 0 { 1 } else { 3 }\n    m = loop i = 0, m = 2 { i >= n -> m; else -> again(i + 1, 5) }\n" + body + "\n}\n"
	}
	stored := program("    s = time.unix() mod 1\n    var b := array { round(F64, (s + 3) * 0.5), 1.5 }\n    b[1] := n\n    io.print_int(n + 1)\n    io.print_line(double.decimal(b[1]))\n    io.print_line(double.decimal(b[0]))")
	stored = strings.Replace(stored, "    m = loop i = 0, m = 2 { i >= n -> m; else -> again(i + 1, 5) }\n", "", 1) // where n is compared, and so an integer already
	given := program("    io.print_int(m + n)\n    io.print_line(double.decimal(m))")
	for _, c := range []struct{ src, want string }{
		{stored, "4 3 1.5"},
		{given, "8 5"},
		{program("    io.print_line(double.decimal(n))\n    var b := array { round(F64, n * 0.5), 1.5 }\n    b[1] := n\n    io.print_line(double.decimal(b[1]))"), "3 3"},
		{program("    io.print_int(m + n)\n    t = array { round(F64, 0.5), m, n }\n    io.print_line(double.decimal(t[n / 2]))\n    y = loop i = 0, y = m { i >= n -> y; else -> again(i + 1, round(F64, y * 0.5)) }\n    io.print_line(double.decimal(y))"), "8 5 0.625"},
	} {
		answersOn(t, c.src, c.want, "go", "windows", "browser")
	}
	// one that may be no double is refused, whichever way it comes to be asked
	large := strings.Replace(given, "again(i + 1, 5)", "again(i + 1, 2^53 + 1)", 1)
	answersOn(t, large, "!must be within ±2^53", "go")
	if !planted.Due(t) {
		return
	}
	withFault(t, &ir.PlantChosenIsItsPlaces, stored, "4 3 1.5", "go")
	withFault(t, &ir.PlantCallsIntegerLeft, given, "8 5", "go")
}

// AN INTEGER AMONG ANYTHING IS ONE, whatever stands beside it: what fmt.Println is given is a table of no set, and its integer was printed as the double beside it is, 5.430005e+11 (the acceptance program of `time` told).
func TestAnIntegerAmongAnythingIsOne(t *testing.T) {
	planted.Beside(t)
	const src = "use go/fmt\nuse time\nfn f(n ∈ 0..100) (Int) { n * 5430005000 }\n" +
		"export fn main() () { n = if time.unix() < 0 { 1 } else { 100 }; x = round(F64, n / 8); fmt.Println(f(n), \"x\", x); fmt.Println(x, f(n)) }\n"
	const want = "543000500000 x 12 12 543000500000"
	answersOn(t, src, want, "go")
	if !planted.Due(t) {
		return
	}
	withFault(t, &ir.PlantAnythingIsADouble, src, want, "go")
}
