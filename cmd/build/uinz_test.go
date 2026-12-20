package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// THE UNSIGNED WORD IS INCLUDED IN ℤ (ι_U : U ↪ ℤ, assessment-2026-12-04's item 2). io.print_int is over ℤ, so it demands its
// argument there, and a value of U past S, a 64-bit FNV-1a hash, is widened by the inclusion: Go's SetUint64, the JVM's
// unsigned BigInteger, and K(ℕ*)'s numeral on windows, whose `of` is total on S ∪ U. Only S ↪ ℤ was built, so the program was
// refused on every target with a word ("only a value in the signed word widens"); constants of U escaped it only by being ℤ.
// PlantUNoInclusion refuses it again.
func TestTheUnsignedWordIsIncludedInZ(t *testing.T) {
	everyLoopCode(t)
	const src = "use io\n" +
		"fn h(n ∈ 0..255) (0..2^64-1) {\n" +
		"    loop i = 0, x = 0xCBF29CE484222325 {\n" +
		"        i < n -> again(i + 1, ((x ⊕ i) * 1099511628211) mod 2^64)\n" +
		"        else -> x\n    }\n}\n" +
		"export fn main() {\n    io.print_int(h(7))\n}\n"
	const want = "9519443742921688584"
	for _, tg := range []string{"go", "java", "windows", "windows32"} {
		if got, err := runOnMayFail(t, src, tg); err != nil || strings.TrimSpace(got) != want {
			t.Errorf("%s: %q, %v; want %s", tg, got, err, want)
		}
	}
	// and where it is multiplied past every word, which is ℤ's (printed, it is the unsigned word's own)
	cube := strings.Replace(src, "io.print_int(h(7))", "z = h(7); io.print_int(z * z * z)", 1)
	if got, err := runOnMayFail(t, cube, "go"); err != nil || strings.TrimSpace(got) != "862650175432387822606872047370510369503340038260554760704" {
		t.Errorf("a cube of it: %q, %v", got, err)
	}
	ir.PlantUNoInclusion = true
	_, err := runOnMayFail(t, cube, "go")
	ir.PlantUNoInclusion = false
	if err == nil || !strings.Contains(err.Error(), "only a value in the signed word widens") {
		t.Errorf("PlantUNoInclusion: %v, so this test cannot see the inclusion", err)
	}
}
