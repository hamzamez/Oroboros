package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir/plan"
)

// AN OPERATION INSIDE AN EXPRESSION IS THE ONE THE IR CHOSE (exprform-2026-12-12, a wrong answer): where a conditional's value is
// read after it, JavaScript's printer writes `c ? a : b`, and each arm's operation by its default spelling. The default `&` is
// 32 bits, so f(2^32 - 1, 2^32 - 2) answered 2^32 less than the program's, and a product fused under mod 2^32 was the double's,
// rounded. Math.imul and the and read unsigned are what is looked for; gauntlet/differential/cases/bits-arm.oro runs them.
func TestAnOperationInAnExpressionIsTheOneChosen(t *testing.T) {
	const and = "export fn f(a ∈ 0..2^32-1, b ∈ 0..2^32-1) (Int) { x = if a > b { a & b } else { 7 }; x + b }\n"
	const prod = "export fn f(a ∈ 0..2^32-1, b ∈ 0..2^32-1) (Int) { x = if a > b { (a * b) mod 2^32 } else { 7 }; x + b }\n"
	gen := func(src string) string {
		out, err := surfaceGen(t, "browser", map[string]string{"p.oro": src})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	for _, c := range []struct{ what, src, has string }{
		{"an and read in U₃₂", and, "((v0 & v1) >>> 0)"},
		{"a product mod 2^32", prod, "Math.imul("},
	} {
		code := gen(c.src)
		if !strings.Contains(code, " ? ") {
			t.Errorf("%s: no conditional expression was written, so nothing is tested:\n%s", c.what, code)
		}
		if !strings.Contains(code, c.has) {
			t.Errorf("%s in an arm: want %q in\n%s", c.what, c.has, code)
		}
		plan.PlantExprDefaultForm = true
		planted := gen(c.src)
		plan.PlantExprDefaultForm = false
		if strings.Contains(planted, c.has) {
			t.Errorf("%s: with the default spelling planted the form should be lost:\n%s", c.what, planted)
		}
	}
}
