package main

import (
	"strings"
	"testing"

	"oroboros/ir"
	"oroboros/planted"
)

// A SIGNED QUOTIENT REACHING THE WORD'S END IS THE THEORY'S (found closing the expansion's declines, 2026-12-03): x / d of a
// value of E proven in S may be −2^63, whose magnitude 2^63 is no word of S. The theory's sgn takes a magnitude below 2^63, so
// `(a * 3) / 3` over the whole of S was left to Go's printer. sgnr puts the sign back as a residue, −Q mod B, read signed by σ:
// the program proved q in S, and σ ∘ r is the identity there (ADR 0210). Its answers ℤ's at both ends of S, on three targets.
func TestASignedQuotientReachingTheWordsEndIsTheTheorys(t *testing.T) {
	const src = "use io\n\n" +
		"fn f(a ∈ -2^63..2^63-1) (Int) { (a * 3) / 3 }\n\n" +
		"fn g(a ∈ -2^63..2^63-1) (Int) { (a * 5) / 7 }\n\n" +
		"export fn main() {\n" +
		"    loop i = 0 {\n" +
		"        i < 3 -> {\n" +
		"            a = -9223372036854775807 - 1 + i * 9223372036854775807\n" +
		"            ignore(io.print_int(f(a)))\n" +
		"            ignore(io.print_int(g(a)))\n" +
		"            again(i + 1)\n" +
		"        }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	const want = "-9223372036854775808 -6588122883467697005 -1 0 9223372036854775806 6588122883467697004"
	for _, tg := range []string{"go", "java", "windows"} {
		got, err := runOn(t, src, tg)
		if err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: want %s, got %q, %v", tg, want, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	// sgn alone, its magnitude below 2^63: its 0 − q at 2^63 is no word's, refused where the theory is inlined
	const why = "the double word's theory is not proven where it is inlined"
	ir.PlantSignSignedOnly = true
	defer func() { ir.PlantSignSignedOnly = false }()
	if _, err := runOnMayFail(t, src, "go"); err == nil || !strings.Contains(err.Error(), why) {
		t.Errorf("with PlantSignSignedOnly, want %q, so the witness can fail: %v", why, err)
	}
	// and decided under the site's facts only where the instance's verdicts, proven under its own parameters' sets, are not
	// copied to the site (Held): with them, sgn's 0 − q is believed and nothing is refused
	ir.PlantInlinedHeld = true
	defer func() { ir.PlantInlinedHeld = false }()
	if _, err := runOnMayFail(t, src, "go"); err == nil {
		t.Log("with PlantInlinedHeld, the site believes the instance's verdicts: the refusal above is the witness")
	} else {
		t.Errorf("with PlantInlinedHeld beside PlantSignSignedOnly, the program should compile, so the witness can fail: %v", err)
	}
}
