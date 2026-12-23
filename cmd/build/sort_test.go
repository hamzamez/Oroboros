package build

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// THE LANGUAGE'S SORT IS ONE ANSWER ON EVERY TARGET (lib/sort.oro,
// sort-research §4–§5): forty powers of 3 mod 1000 sorted by the last digit,
// every class of the comparator's zero with ties, printed on Go, JavaScript,
// the JVM and windows, and each is Go's slices.SortStableFunc on the same keys.
// THE ANTI-VACUITY GUARD: Go's unstable slices.SortFunc gives a different table
// on these keys, so a sort that was not stable would fail here; the table is
// the measurement of sort-research §4, 34 of 40 positions apart.
func TestTheLanguagesSortIsOneAnswer(t *testing.T) {
	t.Parallel()
	var keys []int
	x := 1
	for k := 0; k < 40; k++ {
		x = x * 3 % 1000
		keys = append(keys, x)
	}
	by := func(p, q int) int { return p%10 - q%10 }
	stable, unstable := slices.Clone(keys), slices.Clone(keys)
	slices.SortStableFunc(stable, by)
	slices.SortFunc(unstable, by)
	if slices.Equal(stable, unstable) {
		t.Fatal("the unstable sort agrees with the stable one on these keys: the test could not see a sort that is not stable")
	}
	var lit []string
	for _, k := range keys {
		lit = append(lit, fmt.Sprint(k))
	}
	src := "use io\nuse sort\n\nexport fn main() {\n    t = array { " + strings.Join(lit, ", ") + " }\n" +
		"    r = sort.by(t, fn(x, y) { x % 10 - y % 10 })\n" +
		"    loop i = 0 { i < len(r) -> { io.print_int(r[i]); again(i + 1) }; else -> () }\n}\n"
	var want []string
	for _, k := range stable {
		want = append(want, fmt.Sprint(k))
	}
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, src, target); err != nil || out != strings.Join(want, " ") {
			t.Errorf("%s: the sort by the last digit: %q, %v; want %s", target, out, err, strings.Join(want, " "))
		}
	}
}
