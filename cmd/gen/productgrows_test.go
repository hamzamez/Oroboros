package gen

import (
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A PRODUCT GROWS WITH ITS FACTOR (ir/content.go, grows; shrink-2026-12-20): for c ≥ 0, a ≤ b gives c·a ≤ c·b. With it, the quotient's own law at a term, t ≤ a / b exactly where t·b ≤ a, and a factor's bound by a guard. So a row of n
// things cut in m ≤ n parts, ⌊x·n / m⌋ .. ⌊(x + 1)·n / m⌋ - 1, is cut in parts that are in the row and not empty. Each claim one more than these is false, and refused.
func TestAProductGrowsWithItsFactor(t *testing.T) {
	const box = "h ∈ 1..2^16, m ∈ 1..2^16, w ∈ 1..2^16"
	const host = "use go/image\nuse go/image/Rectangle as Box\nexport fn f(p ∈ image.Rectangle, m ∈ 1..2^16) (Int) { h = Box.Dy(p); w = Box.Dx(p); if h < 1 || h > 2^16 || w < 1 || w > 2^16 || m > w { 0 } else { assert "
	cases := []struct {
		src   string
		plant *bool // without which it is not proven
	}{
		{"export fn f(" + box + ") (Int) where m <= w { assert h * m <= h * w; 1 }", &ir.PlantProductsApart},
		{"export fn f(" + box + ") (Int) where m < w { assert h * m + h <= w * h; 1 }", &ir.PlantProductsApart},
		{"export fn f(" + box + ") (Int) where m <= w { assert h * m / w <= h; 1 }", &ir.PlantQuotientAgainstNumbers},
		{"export fn f(" + box + ", x ∈ 0..2^16) (Int) where m <= w && x < m { assert (x + 1) * w / m <= w; 1 }", &ir.PlantQuotientAgainstNumbers},
		{"export fn f(" + box + ", x ∈ 0..2^16) (Int) where m <= w { assert x * w / m < (x + 1) * w / m; 1 }", &ir.PlantQuotientAgainstNumbers},
		{"export fn f(" + box + ", x ∈ 0..2^16, l ∈ 0..2^16) (Int) where x < m { assert l + x * w / m <= 2^17; 1 }", nil},
		{"export fn f(x ∈ 0..100, n ∈ 1..10) (Int) { m = x / n; assert m * n <= x && x < m * n + n; 1 }", &ir.PlantQuotientNotUndone},
		{"export fn f(x ∈ 0..100, n ∈ 0..10) (Int) where n > 0 { assert n * (x / n) <= x; 1 }", &ir.PlantQuotientNotUndone},
		{host + "h * m <= 2^16 * m; 1 } }", &ir.PlantGuardsBoundNoProduct},
		{host + "h * m / w <= 2^16; 1 } }", &ir.PlantGuardsBoundNoProduct},
	}
	for _, c := range cases {
		if _, err := codeOf(t, "go", c.src); err != nil {
			t.Errorf("%s: %v", c.src, err)
		}
		if c.plant != nil && planted.Due(t) {
			*c.plant = true
			_, err := codeOf(t, "go", c.src)
			*c.plant = false
			if err == nil {
				t.Errorf("%s: proven without the law it rests on", c.src)
			}
		}
	}
	for _, src := range []string{
		"export fn f(" + box + ") (Int) where m <= w { assert h * m < h * w; 1 }",
		"export fn f(h ∈ -3..3, m ∈ 1..9, w ∈ 1..9) (Int) where m <= w { assert h * m <= h * w; 1 }",
		"export fn f(" + box + ") (Int) where m <= w { assert h * m / w < h; 1 }",
		"export fn f(" + box + ") (Int) { assert h * m / w <= h; 1 }",
		"export fn f(" + box + ", x ∈ 0..2^16) (Int) { assert x * w / m < (x + 1) * w / m; 1 }",
		"export fn f(" + box + ", x ∈ 0..2^16) (Int) where m <= w { assert x * w / m + 1 < (x + 1) * w / m; 1 }",
		"export fn f(x ∈ 0..100, n ∈ 1..10) (Int) { m = x / n; assert m * n < x; 1 }",
		"export fn f(x ∈ -100..100, n ∈ 1..10) (Int) { m = x / n; assert m * n <= x; 1 }", // the quotient is toward zero
		host + "h * m <= 2^16 * m - 1; 1 } }",
	} {
		if _, err := codeOf(t, "go", src); err == nil || !strings.Contains(err.Error(), "does not follow") && !strings.Contains(err.Error(), "false") {
			t.Errorf("%s: false, and %v", src, err)
		}
	}
}

// A CLAIM COMPUTES NOTHING (ir/prune.go, eraseCounters; shrink-2026-12-20): an invariant's arithmetic is of ℤ. A counter that only it reads is no variable of the loop, and its product past every word is made by no one, on each target; and the
// same program without the claim is the same text. The fault keeps both.
func TestAClaimComputesNothing(t *testing.T) {
	for _, c := range []string{"1000", "2^62"} {
		src := func(claim string) string {
			return "export fn f(k ∈ 0..1000, c ∈ 0.." + c + ") (Nat) {\n loop i = 0, n = 0, s = 0" + claim + " { i >= k -> s; else -> again(i + 1, n + 1, s + c) }\n}\n"
		}
		claim := " invariant s <= " + c + " * n"
		for _, target := range []string{"go", "js", "windows"} {
			with, err := codeOf(t, target, src(claim))
			if err != nil {
				t.Fatal(err)
			}
			without, err := codeOf(t, target, src(""))
			if err != nil {
				t.Fatal(err)
			}
			if text := func(s string) string { return tempName.ReplaceAllString(s, "v") }; text(with) != text(without) {
				t.Errorf("%s, c below %s: the claim is computed:\n%s\nand without it:\n%s", target, c, with, without)
			}
			if !planted.Due(t) {
				continue
			}
			ir.PlantCounterGhostKept = true
			kept, err := codeOf(t, target, src(claim))
			ir.PlantCounterGhostKept = false
			if err != nil || len(kept) <= len(without) {
				t.Errorf("%s, c below %s: with the ghosts kept the text is no longer, %v: the test cannot see one", target, c, err)
			}
		}
	}
}

// tempName is a value's name in an emitted text, numbered.
var tempName = regexp.MustCompile(`v\d+`)
