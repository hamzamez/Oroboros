package main

import (
	"strings"
	"testing"

	"oroboros/ir"
)

// AN `if` WHOSE VALUE IS IN THE DOUBLE WORD IS A JOIN (docs/eshapes-research.md §1): r : ℤ → ℤ/2^128 commutes with the
// choice, so each arm's yield flows into the result as a break into a loop's (ADR 0153). x = a + b, a − b or a over full words,
// read back by x / 2, was refused on every target; it answers ℤ's quotient on Go (by the theory and by the printer), the JVM
// and windows. The inputs from a loop's counter, so nothing folds.
func TestAnIfInTheDoubleWordIsAJoin(t *testing.T) {
	const src = "use io\n\n" +
		"fn g(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1, k ∈ 0..2) (-2^63..2^63-1) {\n" +
		"    x = if k == 0 { a + b } else { if k == 1 { a - b } else { a } }\n" +
		"    x / 2\n" +
		"}\n\n" +
		"export fn main() {\n" +
		"    loop i = 0 {\n" +
		"        i < 3 -> {\n" +
		"            a = 9223372036854775807 - i * 4611686018427387904\n" +
		"            b = -9223372036854775807 + i * 9223372036854775807\n" +
		"            ignore(io.print_int(g(a, b, 0)))\n" +
		"            ignore(io.print_int(g(a, b, 1)))\n" +
		"            ignore(io.print_int(g(a, b, 2)))\n" +
		"            again(i + 1)\n" +
		"        }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	const want = "0 9223372036854775807 4611686018427387903 2305843009213693951 2305843009213693951 2305843009213693951 " +
		"4611686018427387903 -4611686018427387904 0"
	run := func(what, tg string) {
		got, err := runOn(t, src, tg)
		if err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: want %s, got %q, %v", what, want, got, err)
		}
	}
	for _, tg := range []string{"go", "java", "windows"} {
		run(tg, tg)
	}
	ir.DoubleExpansionOff = true // the Go printer's own code for the join
	run("go, the printer's", "go")
	ir.DoubleExpansionOff = false
	// its planted fault, the export refused again, is cmd/gen's TestAnIfInTheDoubleWordIsAJoinAtAnExport
}
