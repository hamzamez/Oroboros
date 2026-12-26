package gen

import (
	"math"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// THE CASES OF A RANGE ARE COUNTED, whatever its ends: `hi - lo` of -2^63..2^62 is below 0 in a word and was few cases, and after the case 2^63 - 1 came the first of the word. A true claim over either had the compiler never end;
// the fault is asked of the count, since a program would not come back.
func TestTheCasesOfARangeAreCounted(t *testing.T) {
	const lo, hi = math.MinInt64, math.MaxInt64
	cases := []struct{ lo, hi, n int64 }{
		{0, 9, 10}, {3, 3, 1}, {4, 3, 0}, {hi, lo, 0}, {hi - 2, hi, 3}, {lo, lo + 1, 2}, {lo, 1 << 62, hi}, {lo, hi, hi}, {0, hi, hi}, {1, hi, hi}, {-1, hi - 2, hi},
	}
	wrong := func() (n int) {
		for _, c := range cases {
			if ir.CasesOf(c.lo, c.hi) != c.n {
				n++
			}
		}
		return n
	}
	if n := wrong(); n != 0 {
		t.Errorf("%d of %d ranges are miscounted", n, len(cases))
	}
	planting(t, []*bool{&ir.PlantCasesWrap}, func() {
		if wrong() == 0 {
			t.Error("counted in the word, every range is right: the cases cannot fail")
		}
	})
	src := func(claim string) map[string]string {
		return map[string]string{"p.oro": "export fn f(n ∈ 0..9) (r ∈ 0..9) ensure (" + claim + ") { n }\n"}
	}
	for _, claim := range []string{"∀ k ∈ -2^63..2^62 : k + 1 > k", "∀ k ∈ 2^63-3..2^63-1 : k < 2^63", "∃ k ∈ 2^63-3..2^63-1 : k == 2^63 - 1"} {
		if _, err := surfaceGen(t, "go", src(claim)); err != nil {
			t.Errorf("%s: want it proven, got %v", claim, err)
		}
	}
	for _, claim := range []string{"∀ k ∈ 2^63-3..2^63-1 : k < 2^63 - 1", "∀ k ∈ -2^63..2^62 : k > 0 - 2^63"} {
		if _, err := surfaceGen(t, "go", src(claim)); err == nil {
			t.Errorf("%s: false, and accepted", claim)
		}
	}
}
