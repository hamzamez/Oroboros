package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// THE SIGNED READING OF AN UNSIGNED WORD COMPILES (gauntlet/results/residue-2026-12-02.md). σ(u) = ((u + 2^63) mod 2^64) − 2^63,
// the residue map's representative in S, is proven in S by its box: [0, 2^64) − 2^63. The words pass converts the
// difference's operand, a value of U past 2^63, into S by r, which changes its integer; the decision taken again over ℤ on the
// residues read [0, 2^64) and refused it, on every target with a word. The operation is computed in S's ring and its result
// ascribed what was proven of it. The inputs from a loop's counter, so nothing folds, each answer compared in the program (a
// value printed by io.print_int is demanded in ℤ, and the rung reads the constant 2^63, a point of U, as ℤ's supply: owed).
func TestTheSignedReadingOfAnUnsignedWordCompiles(t *testing.T) {
	planted.Beside(t)
	const src = "use io\n\n" +
		"fn sigma(u ∈ 0..2^64-1) (-2^63..2^63-1) { (u + 2^63) mod 2^64 - 2^63 }\n\n" +
		"export fn main() {\n" +
		"    loop i = 0 {\n" +
		"        i < 3 -> {\n" +
		"            w = array { -1, -9223372036854775808, 1 }\n" +
		"            io.print_line(if sigma(18446744073709551615 - i * 9223372036854775807) == w[i] { \"right\" } else { \"wrong\" })\n" +
		"            again(i + 1)\n" +
		"        }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	const want = "right right right"
	for _, tg := range []string{"go", "java", "windows"} {
		got, err := runOn(t, src, tg)
		if err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: want %s, got %q, %v", tg, want, got, err)
		}
	}
	// AND PRINTED: io.print_int's parameter is ℤ, which demands σ's value, proven in S and widened where it is read. The
	// constant 2^63 is a point of U, ρ of which is U where the target realizes it: supplied to ℤ, it took the difference
	// into ℤ, and the value of U beside it could not widen
	printed := strings.Replace(src,
		"            w = array { -1, -9223372036854775808, 1 }\n"+
			"            io.print_line(if sigma(18446744073709551615 - i * 9223372036854775807) == w[i] { \"right\" } else { \"wrong\" })\n",
		"            io.print_int(sigma(18446744073709551615 - i * 9223372036854775807))\n", 1)
	const wantPrinted = "-1 -9223372036854775808 1"
	for _, tg := range []string{"go", "java", "windows"} {
		got, err := runOn(t, printed, tg)
		if err != nil || strings.Join(strings.Fields(got), " ") != wantPrinted {
			t.Errorf("%s, printed: want %s, got %q, %v", tg, wantPrinted, got, err)
		}
	}
	// and a difference of a value of U past S and the constant 2^63, a word added, into ℤ: the constant is the unsigned
	// word's literal beside a value that cannot widen
	const into = "use io\n\n" +
		"fn s(u ∈ 0..2^64-1, v ∈ 0..2^62) (Int) { u - 2^63 + v }\n\n" +
		"export fn main() {\n" +
		"    loop i = 0 {\n" +
		"        i < 3 -> {\n" +
		"            io.print_int(s(18446744073709551615 - i * 9223372036854775807, i))\n" +
		"            again(i + 1)\n" +
		"        }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	const wantInto = "9223372036854775807 1 -9223372036854775805"
	for _, tg := range []string{"go", "java", "windows"} {
		got, err := runOn(t, into, tg)
		if err != nil || strings.Join(strings.Fields(got), " ") != wantInto {
			t.Errorf("%s, into ℤ: want %s, got %q, %v", tg, wantInto, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for name, c := range map[string]struct {
		plant *bool
		src   string
	}{
		// the residue's own rule, its mode, is cmd/gen's TestAnOperationOverResiduesIsTheRings
		// PlantUConstantSupply no longer refuses σ printed: since U ↪ ℤ (big-of-u64) the value of U beside the constant
		// widens, so the fault costs representation only; it is witnessed by hash64 (TestIntIsTheIntegersAtTheBoundary)
		"PlantRepresentationRedecided": {&ir.PlantRepresentationRedecided, into},
	} {
		*c.plant = true
		ir.PlantRungForgets = true // which hides it (pastrung-2026-12-28 §1)
		_, err := runOnMayFail(t, c.src, "go")
		ir.PlantRungForgets = false
		*c.plant = false
		if err == nil {
			t.Errorf("with %s, the program should be refused again, so the witness can fail", name)
		}
	}
}
