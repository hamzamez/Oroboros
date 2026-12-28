package build

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/internal/randguard"
	"github.com/hamzamez/oroboros/ir"
)

// RANDOM GUARDS OVER THE INTEGERS, WITH AN ORACLE (guards-2026-12-13): nested tests of two integers of any size against the ends of the words and around them, with arithmetic in the
// arms, each compared with the same tree computed on math/big. The first forty found a wrong answer on the browser, `m / 2^32` at a word below 2^31, and refused more than half.
// guardProgram draws one, and what it prints (internal/randguard).
var guardProgram = randguard.Program

func TestRandomGuards(t *testing.T) {
	planted.Beside(t)
	seed := planted.Seed(t) % 1e9
	targets := []string{"go", "browser", "go", "browser", "go", "browser", "go", "browser", "windows"}
	if planted.Sample(len(targets)) < len(targets) { // a plain run's sample: one of each target
		targets = []string{"go", "browser", "windows"}
	}
	for k, target := range targets {
		src, want := guardProgram(seed + int64(k))
		if got, err := runOn(t, src, target); err != nil || got != want {
			t.Errorf("seed %d on %s: %v\n%s\ngot  %s\nwant %s", seed+int64(k), target, err, src, got, want)
		}
	}
	// the generator reaches the rule most of them rest on; each other has a program of its own (cmd/gen's TestGuardsOverTheIntegers)
	if !planted.Due(t) {
		return
	}
	ir.PlantPastTheWordTested = true
	ir.PlantDeadPastTheRung = true // an operation never computed is 0 past the rung too, which hides it in these twelve (pastrung-2026-12-28 §2)
	failed := 0
	for k := int64(1); k <= 12; k++ {
		src, want := guardProgram(k)
		if got, err := runOn(t, src, []string{"go", "browser"}[k%2]); err != nil || got != want {
			failed++
		}
	}
	ir.PlantPastTheWordTested = false
	ir.PlantDeadPastTheRung = false
	if failed == 0 {
		t.Error("a test past the words left a test: none of twelve fixed programs fails")
	}
}

// A CHAIN OF CONVERSIONS STARTS AT THE VARIABLE IT PASSES (ir/golang): (n - m) + m, its difference a word and the sum the unsigned word's, copied the difference's expression past the
// variable that held it, and Go refuses a variable nothing reads. One of 1,400 random programs.
func TestAConversionChainStartsAtItsVariable(t *testing.T) {
	t.Parallel()
	const src = `use io
fn f(n ∈ Int, q ∈ 0..2, k ∈ 0..1) () {
    m = loop i = 0, x = if k == 0 { 2^63 } else { -1 } { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) }
    io.print_int(if n == 2^63 - 1 { if m < 2^62 { 1 } else { (n - m) + m } } else { 2 })
}
export fn run(q ∈ 0..2, k ∈ 0..1) () { f(2^63 - 1, q, k); f(2^63, q, k) }
export fn main() () { run(2, 0); run(1, 1) }
`
	if got, err := runOn(t, src, "go"); err != nil || strings.Join(strings.Fields(got), " ") != "9223372036854775807 2 1 2" {
		t.Errorf("%q, %v", got, err)
	}
}
