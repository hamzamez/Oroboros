package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// saidOf says the program p is refused with why, or accepted where why is "".
func saidOf(t *testing.T, p, why string) bool {
	_, err := surfaceGen(t, "go", map[string]string{"p.oro": p})
	return err == nil && why == "" || err != nil && why != "" && strings.Contains(err.Error(), why)
}

// A NAME ALONE WHERE A SUCCESS IS TAKEN APART is said to be one (the book's finding 375): it was read as a constructor that nobody wrote.
func TestATryOfANameAloneIsSaid(t *testing.T) {
	planted.Beside(t)
	program := func(body string) string {
		return "use io\nuse result\nfn half(n ∈ Int) (result.Result(Int, String)) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(\"odd\") } }\n" +
			"fn quarter(n ∈ Int) (result.Result(Int, String)) { " + body + " }\nexport fn main() { case quarter(12) { result.'ok(q) -> io.print_int(q); result.'err(e) -> io.print_line(e) } }\n"
	}
	const alone = "takes a success apart, and `a` is a name alone: write its constructor"
	cases := []struct{ body, why string }{
		{"try result.'ok(a) = half(n) { half(a) }", ""},
		{"try a = half(n) { half(a) }", "`try` " + alone},
		{"expect result.'ok(a) = half(n) else \"odd\"; half(a)", ""},
		{"expect a = half(n) else \"odd\"; half(a)", "`expect` " + alone},
	}
	for _, c := range cases {
		if !saidOf(t, program(c.body), c.why) {
			_, err := surfaceGen(t, "go", map[string]string{"p.oro": program(c.body)})
			t.Errorf("%s: %v; want %q", c.body, err, c.why)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantBareNameAConstructor = true
	defer func() { core.PlantBareNameAConstructor = false }()
	if saidOf(t, program(cases[1].body), cases[1].why) {
		t.Error("the fault is not seen")
	}
}

// A FORMAT WHOSE NUMBERS A DOUBLE DOES NOT HOLD says which of its four is why (the book's finding 378).
func TestAFormatOutsideDoublesIsSaid(t *testing.T) {
	planted.Beside(t)
	program := func(f string) string {
		return "use io\nset S = set { y ∈ F64 : -1 <= y && y <= 1 }\nfn f(x ∈ S) (" + f + ") { round(" + f + ", x) }\nexport fn main() { ignore(f(round(F64, 0.5))); io.print_int(1) }\n"
	}
	cases := []struct{ f, why string }{
		{"float(2, 24, -126, 127)", ""},
		{"float(2, 53, -1022, 1023)", ""},
		{"float(10, 16, -383, 384)", "base 10"},
		{"float(2, 54, -1022, 1023)", "elements no double is"},
		{"float(2, 53, -1023, 1023)", "elements no double is"},
		{"float(2, 11, -14, 1024)", "elements no double is"},
		{"float(2, 0, -14, 15)", "no element but 0"},
		{"float(2, 11, 15, -14)", "no element but 0"},
	}
	const named = "use io\n\nset Quad = float(2, 113, -16382, 16383)\n\nexport fn main() { io.print_int(1) }\n"
	if !saidOf(t, named, "line 3: ") {
		t.Error("a format is refused at another line than its own (the book's finding 382)")
	}
	for _, c := range cases {
		if !saidOf(t, program(c.f), c.why) {
			_, err := surfaceGen(t, "go", map[string]string{"p.oro": program(c.f)})
			t.Errorf("%s: %v; want %q", c.f, err, c.why)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantFormatNextLine = true
	if saidOf(t, named, "line 3: ") {
		t.Error("PlantFormatNextLine: the fault is not seen")
	}
	core.PlantFormatNextLine = false
	core.PlantFormatUnbound = true
	defer func() { core.PlantFormatUnbound = false }()
	if saidOf(t, program(cases[2].f), cases[2].why) {
		t.Error("the fault is not seen")
	}
}
