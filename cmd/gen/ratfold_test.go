package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
)

// A CONSTANT OF ℚ IS AN ELEMENT OF ℚ (eval/numbers.go, ratfold-2026-12-08): + − · ÷ of constants, a comparison of two, and a
// rounding of one are their values while staging, by the rounding's own definition (numbers.md §3), as is a string of constants;
// so `num.decimal` of a constant is a loop over static state, run by staging (ADR 0217), and prints its numeral. The values are
// numbers.md §3's, worked by hand: −2.5 to the nearest is −2 (the even neighbour), half away −3, down −3, up −2, toward zero −2,
// away −3; 4.5 saturated into 0..3 is 3; 0.125 and 0.375 at two places are 0.12 and 0.38, two ties to the even neighbour. A value
// a rounding puts outside its set is the code's, which refuses it as before. THE PLANTED FAULT leaves every one to the code.
func TestAConstantOfQIsItsValue(t *testing.T) {
	const src = "use io\nuse num\n\nexport fn main() {\n" +
		"    io.print_int(round(Int, 0 - 2.5))\n" +
		"    io.print_int(round(Int, 0 - 2.5, 'half_away))\n" +
		"    io.print_int(round(Int, 0 - 2.5, 'down))\n" +
		"    io.print_int(round(Int, 0 - 2.5, 'up))\n" +
		"    io.print_int(round(Int, 0 - 2.5, 'zero))\n" +
		"    io.print_int(round(Int, 0 - 2.5, 'away))\n" +
		"    io.print_int(round(0..3, 9 ÷ 2, 'sat))\n" +
		"    io.print_line(num.decimal(1 ÷ 8, 2) ++ \" \" ++ num.decimal(3 ÷ 8, 2))\n}\n"
	out, err := genGo(t, src)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, l := range strings.Split(out, "\n") {
		// an integer's numeral is a constant too (ADR 0235)
		if i := strings.Index(l, `fmt.Println("`); i >= 0 && !strings.Contains(l, "0.12") {
			got = append(got, strings.TrimSuffix(strings.TrimSpace(l[i+len(`fmt.Println("`):]), `")`))
		}
	}
	if want := "-2 -3 -3 -2 -2 -3 3"; strings.Join(got, " ") != want || !strings.Contains(out, `fmt.Println("0.12 0.38")`) || strings.Contains(out, "for ") {
		t.Errorf("want %s and the numerals 0.12 0.38 printed as constants, no loop; got %v\n%s", want, got, out)
	}
	// outside its set: 4.5 to the nearest is 4, not in 0..3, which the code refuses
	const outside = "use io\n\nexport fn main() {\n    io.print_int(round(0..3, 9 ÷ 2))\n}\n"
	if _, err := genGo(t, outside); err == nil {
		t.Errorf("4.5 rounded into 0..3 should be refused")
	}
	// a refusal names a folded constant as the program wrote it (the book's finding 313)
	const named = "use io\n\nexport fn main() {\n    io.print_int(0.5 + 0.5)\n}\n"
	if _, err := genGo(t, named); err == nil || !strings.Contains(err.Error(), "0.5 + 0.5 is N") {
		t.Errorf("want 0.5 + 0.5 named in the refusal, got %v", err)
	}
	eval.PlantFoldedUnnamed = true
	_, err = genGo(t, named)
	eval.PlantFoldedUnnamed = false
	if err == nil || strings.Contains(err.Error(), "0.5 + 0.5 is N") {
		t.Errorf("under PlantFoldedUnnamed the refusal should name a literal, got %v", err)
	}
	eval.PlantRationalUnfolded = true
	defer func() { eval.PlantRationalUnfolded = false }()
	if out, err := genGo(t, src); err != nil || !strings.Contains(out, "for ") {
		t.Errorf("under the planted fault the numerals should be computed by a loop, got %v\n%s", err, out)
	}
}
