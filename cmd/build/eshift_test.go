package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/ir/plan"
	"github.com/hamzamez/oroboros/planted"
)

// THE SELECTION'S OTHER OPERATIONS ARE THE THEORY'S (docs/eshapes-research.md §3): a shift by a constant kept in the double
// word, of each reading, and an or of a value of E, each read back. The theory's eshl, eshru, eshrs and eor on Go; the
// printers' on the JVM and windows; each answers ℤ's. The inputs from a loop's counter, so nothing folds.
func TestTheSelectionsOperationsAreTheDoubleWords(t *testing.T) {
	planted.Beside(t)
	const src = "use io\n\n" +
		"fn shr(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1) (-2^62..2^62) { ((a * b) >> 5) / 2^60 }\n\n" +
		"fn shru(a ∈ 0..2^63-1, b ∈ 0..2^63-1) (0..2^62) { ((a * b) >> 70) / 2^50 }\n\n" +
		"fn shl(a ∈ 0..2^61, b ∈ 0..2^61) (0..2^62) { ((a * b) << 2) / 2^62 }\n\n" +
		"fn orr(a ∈ 0..2^61, b ∈ 0..2^61, c ∈ 0..2^63-1) (0..2^62) { ((a * b) | c) / 2^62 }\n\n" +
		"export fn main() {\n" +
		"    loop i = 0 {\n" +
		"        i < 3 -> {\n" +
		"            a = -9223372036854775807 + i * 7686143364045646500\n" +
		"            b = 9223372036854775807 - i * 6148914691236517205\n" +
		"            ua = 9223372036854775807 - i * 3074457345618258602\n" +
		"            ub = 9223372036854775806 - i\n" +
		"            sa = 2305843009213693952 - i * 768614336404564650\n" +
		"            sb = 2305843009213693951 - i * 3\n" +
		"            c = 9223372036854775807 - i * 1234567890123456789\n" +
		"            ignore(io.print_int(shr(a, b)))\n" +
		"            ignore(io.print_int(shru(ua, ub)))\n" +
		"            ignore(io.print_int(shl(sa, sb)))\n" +
		"            ignore(io.print_int(orr(sa, sb, c)))\n" +
		"            again(i + 1)\n" +
		"        }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	const want = "-2305843009213693951 63 4611686018427387902 1152921504606846975 -128102389400760775 42 " +
		"3074457345618258598 768614336404564649 -512409557603043099 21 1537228672809129299 384307168202282325"
	for _, tg := range []string{"go", "java", "windows"} {
		got, err := runOn(t, src, tg)
		if err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: want %s, got %q, %v", tg, want, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	// a read-back nothing uses reads no digit: shru's product keeps only its high digit
	plan.PlantDeadReadsDigits, golang.PlantUnreadLeft = true, true // which would be said to be unread, and compile
	defer func() { plan.PlantDeadReadsDigits, golang.PlantUnreadLeft = false, false }()
	if _, err := runOnMayFail(t, src, "go"); err == nil {
		t.Error("with PlantDeadReadsDigits, Go should refuse the unread digit, so the witness can fail")
	}
}
