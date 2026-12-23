package emit

import (
	"regexp"
	"strings"
	"testing"
)

// THE TARGETS' OWN DECLARATIONS AND RELATIONS, kept when the old checker's internal tests retired with their layer (step 4c,
// reducerdel-2026-12-06): what they asked of a target's data, which the compiler that ships reads as the old layer did.

// A LANGUAGE TYPE IS NEVER A HOST TYPE BY REALIZATION, in either direction (ADR 0030); string ≤ go.bytestring is the declared
// edge, and its converse would admit host bytes as ours. (hoststring_test.go)
func TestALanguageTypeIsNotAHostTypeByRealization(t *testing.T) {
	t.Parallel()
	tg, err := LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	if tg.SameHostType("string", "go.bytestring") || tg.SameHostType("go.bytestring", "string") {
		t.Error("string and go.bytestring were identified by their realization")
	}
	if !tg.Subsumes("string", "go.bytestring") {
		t.Error("string ≤ go.bytestring is the declared edge")
	}
	if tg.Subsumes("go.bytestring", "string") {
		t.Error("go.bytestring ≤ string would admit host bytes as ours")
	}
}

// A BIGNUM'S DIVISION KEEPS THE LANGUAGE'S CONVENTION: the quotient truncates toward zero and the remainder takes the dividend's
// sign, so the host's Euclidean forms are not ours. (bigrep_test.go)
func TestBignumDivisionKeepsTheLanguagesConvention(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ dir, badQuo, badRem string }{
		{"../targets/go", "Div(", "Mod("},
		{"../targets/java", ".mod(", ".mod("},
	} {
		tg, err := LoadTarget(c.dir)
		if err != nil {
			t.Fatal(err)
		}
		if f := tg.Prims.At("big/").Form; strings.Contains(f, c.badQuo) {
			t.Errorf("%s: big division is Euclidean (%s); the language truncates toward zero", c.dir, f)
		}
		if f := tg.Prims.At("big%").Form; strings.Contains(f, c.badRem) {
			t.Errorf("%s: big remainder is Euclidean (%s); the language takes the dividend's sign", c.dir, f)
		}
	}
}

// JAVASCRIPT'S BigInt PRINTS WITH AN `n` but by `String`, so `decimal` is `String`; and `===`, not `==`, compares two of them,
// `1n == 1` being true. (bigrep_test.go)
func TestJavaScriptBigStringHasNoSuffix(t *testing.T) {
	t.Parallel()
	tg, err := LoadTarget("../targets/js")
	if err != nil {
		t.Fatal(err)
	}
	if f := tg.Prims.At("decimal").Form; !strings.Contains(f, "String(") {
		t.Errorf("js decimal is %q; a BigInt rendered any other way carries an `n` suffix", f)
	}
	if f := tg.Prims.At("big=").Form; !strings.Contains(f, "===") {
		t.Errorf("js big= is %q, which compares across representations", f)
	}
}

// withWord gives a test fixture the word the Go, JVM and windows target files declare, when the fixture says none: ADR 0026
// makes the word required of every target, and a fixture about something else should not have to repeat it. A fixture that
// declares its own word, or tests its absence, is left alone. (word_test.go)
func withWord(src string) string {
	if regexp.MustCompile(`(?m)^\s*repr .* word\s*$`).MatchString(src) || strings.Contains(src, "no-word") {
		return src
	}
	return "repr -2^63..2^63-1 word\n" + src
}
