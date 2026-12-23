package build

import (
	"strings"
	"testing"
)

// A NATURAL OF THE DOUBLE WORD DIVIDED BY A RUN-TIME WORD (docs/eshapes-research.md §2): the theory's divw, the 2-by-1
// division behind the two-digit lemma's guard h < w, which the site's quotient proven a word makes true (⌊x / w⌋ < 2^64 ⇔
// h < w); its remainder beside it from the quotient, l − q·w in the ring. Answers ℤ's on Go (by the theory), the JVM and
// windows; the inputs from a loop's counter, so nothing folds. cmd/gen's TestADivisionByAWordIsTheTheorysOnGo reads the code.
func TestADivisionByAWordIsTheDoubleWords(t *testing.T) {
	t.Parallel()
	const src = "use io\n\n" +
		"fn q(a ∈ 0..2^63-1, w ∈ 4..2^63-1) (0..2^63-1) { (a * 3) / w }\n\n" +
		"fn qr(a ∈ 0..2^63-1, w ∈ 4..2^63-1) (Int) {\n" +
		"    x = a * 3\n" +
		"    x / w + x % w\n" +
		"}\n\n" +
		"export fn main() {\n" +
		"    loop i = 0 {\n" +
		"        i < 3 -> {\n" +
		"            a = 9223372036854775807 - i * 3074457345618258602\n" +
		"            w = 4 + i * 3074457345618258601\n" +
		"            ignore(io.print_int(q(a, w)))\n" +
		"            ignore(io.print_int(qr(a, w)))\n" +
		"            again(i + 1)\n" +
		"        }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	const want = "6917529027641081855 6917529027641081856 5 3074457345618258595 1 3074457345618258604"
	for _, tg := range []string{"go", "java", "windows"} {
		got, err := runOn(t, src, tg)
		if err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: want %s, got %q, %v", tg, want, got, err)
		}
	}
}
