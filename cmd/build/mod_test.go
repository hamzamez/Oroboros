package build

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// The inputs are read from a table, so the reducer cannot fold `mod` on closed
// integers (ADR 0179) and every instance reaches the IR.
const modProg = "use io\n\n" +
	"fn clock(h ∈ -1000..1000) (0..23) { h mod 24 }\n" +
	"fn digit(n ∈ 0..1000000) (0..9) { n mod 10 }\n\n" +
	"export fn main() {\n    hs = array { -7, -2, -48, 25, 1000, -1000 }\n" +
	"    loop i = 0 {\n        i < len(hs) -> { io.print_int(clock(hs[i])); again(i + 1) }\n        else -> ()\n    }\n" +
	"    ns = array { 1234, 0, 999999 }\n" +
	"    loop i = 0 {\n        i < len(ns) -> { io.print_int(digit(ns[i])); again(i + 1) }\n        else -> ()\n    }\n}\n"

// `mod` IS THE LANGUAGE'S DEFINITION OVER `%` (ADR 0182, ir/mod.go): every
// target answers Euclid's remainder, the term where the dividend may be
// negative and the remainder alone where it is not (the forms are
// TestModIsExpandedByItsDefinition's). THE PLANTED FAULT: the fold taken
// unproven, the remainder of a negative dividend printed, −7 for −7 mod 24.
func TestModIsTheLanguagesDefinition(t *testing.T) {
	const want = "17 22 0 1 16 8 4 0 9"
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, modProg, target); err != nil || out != want {
			t.Errorf("%s: %q, %v; want %s", target, out, err, want)
		}
	}
	ir.PlantModFoldUnproven = true
	out, err := runOn(t, modProg, "go")
	ir.PlantModFoldUnproven = false
	if err != nil || out == want {
		t.Errorf("the fold unproven: a negative dividend's remainder should be printed: %q, %v", out, err)
	}
}
