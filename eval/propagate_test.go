package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/ir"
)

// AN INVARIANT'S TERMS BOUND EACH OTHER (the book's finding 300, ir/propagate.go): an exported quotient by repeated doubling, its
// result bounded by `ans + ans + a <= n` and `0 <= a` alone, which give ans <= n / 2. Read one comparison at a time, ans was
// unbounded, `ans + ans` held in ℤ, and the result's `(0..2^31)` refused as arbitrary precision. The planted fault reads each
// comparison once, alone.
func TestAQuotientsResultIsBoundedByItsInvariant(t *testing.T) {
	const src = `export fn quotient(n ∈ 0..2^31, b ∈ 2..2^31) (0..2^31) {
    loop a = n, ans = 0, t = b, m = 1
        invariant 0 <= a && 0 <= ans && ans + ans + a <= n && 1 <= m && m + m <= t && b <= t
    {
        a >= t + t -> again(a, ans, t + t, m + m)
        a >= t -> again(a - t, ans + m, b, 1)
        else -> ans
    }
}
`
	p := filepath.Join(t.TempDir(), "q.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"go", "windows"} {
		if _, err := compile(target, p, "", "gen", false); err != nil {
			t.Errorf("%s: %v", target, err)
		}
	}
	ir.PlantAssumedOneAtATime, ir.PlantFitUnasked = true, true // the prover, asked the fit, knows the invariant whole
	_, err := compile("go", p, "", "gen", false)
	ir.PlantAssumedOneAtATime, ir.PlantFitUnasked = false, false
	if err == nil || !strings.Contains(err.Error(), "arbitrary precision") {
		t.Errorf("PlantAssumedOneAtATime: want the result refused as arbitrary precision, got %v", err)
	}
}

// AN ENTRY POINT'S VARIANT PARAMETER IS NOT BUILT (ADR 0165; the book's finding 307): a program's own variant is one as Option(T)
// is. The evaluator's unknown of it, its tag and its slot, had made `wait(l ∈ Light)` a function of two integers, the tag's
// numbering a representation no caller was given. The planted fault reads only an applied set there as a variant, as before.
func TestAnEntryPointsVariantIsRefused(t *testing.T) {
	const src = "set Light = 'red ∪ 'green ∪ 'amber\n" +
		"export fn wait(l ∈ Light) (0..60) { case l { 'red -> 60; 'green -> 0; 'amber -> 5 } }\n"
	p := filepath.Join(t.TempDir(), "light.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := compile("go", p, "", "gen", false)
	if err == nil || !strings.Contains(err.Error(), "is a variant, and wait is an entry point") {
		t.Fatalf("an entry point's own variant: want it refused as ADR 0165's, got %v", err)
	}
	core.PlantOwnSumParam = true
	_, err = compile("go", p, "", "gen", false)
	core.PlantOwnSumParam = false
	if err != nil {
		t.Errorf("PlantOwnSumParam: the variant read as no variant should compile, so the test can fail: %v", err)
	}
}
