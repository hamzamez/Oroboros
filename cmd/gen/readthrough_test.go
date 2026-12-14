package main

import (
	"strings"
	"testing"

	"oroboros/ir"
)

// AN ASCRIPTION IS READ THROUGH (ir/relate.go): the claim a definition's parameter owes at its call is an ascription on the
// IR, the identity on its value (ADR 0208), so the term relate hands the Omega test reads the operand behind it, the ascription's
// fact one more hypothesis. a = c − 2⁶²·i and b = −c + (2⁶³ − 1)·i, each claimed in S at g's call: a + b is (2⁶² − 1)·i, in the
// word, where the claims' boxes put it in [−2⁶³, 2⁶⁴ − 2]. Read as an atom (PlantAscriptionOpaque), a + b was held in ℤ by the
// evaluator, the old route's K(ℕ*) refusal reached on windows (cmd/build's TestAnIfInTheDoubleWordIsAJoin).
func TestAnAscriptionIsReadThrough(t *testing.T) {
	const src = "use io\n\n" +
		"fn g(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1) (-2^63..2^63-1) { (a + b) / 2 }\n\n" +
		"export fn main() {\n" +
		"    loop i = 0 {\n" +
		"        i < 3 -> {\n" +
		"            a = 9223372036854775807 - i * 4611686018427387904\n" +
		"            b = -9223372036854775807 + i * 9223372036854775807\n" +
		"            ignore(io.print_int(g(a, b)))\n" +
		"            again(i + 1)\n" +
		"        }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	gen := func(tg string) (string, error) { return surfaceGen(t, tg, map[string]string{"p.oro": src}) }
	code, err := gen("go")
	if err != nil || strings.Contains(code, "big.Int") {
		t.Errorf("on Go, want a + b in the word: %v\n%s", err, code)
	}
	if _, err := gen("windows"); err != nil {
		t.Errorf("on windows: %v", err)
	}
	ir.PlantAscriptionOpaque, ir.PlantFitUnasked = true, true
	code, err = gen("go")
	ir.PlantAscriptionOpaque, ir.PlantFitUnasked = false, false
	if err != nil || !strings.Contains(code, "big.Int") {
		t.Errorf("with PlantAscriptionOpaque, a + b should be held in ℤ on Go, so the witness can fail: %v\n%s", err, code)
	}
}
