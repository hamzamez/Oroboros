package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// AN ASCRIPTION CHOOSES NOTHING (ADR 0150, rhotrace-2026-12-02). An inlined definition's declared result is an ascription,
// `square(n) / 2^40`'s `Nat` on n·n; n·n ≤ 2⁸⁰ lies in the double word, so ρ holds it there and the quotient comes back into the
// word. The rung read the ascription as ADR 0079's consent and held n·n in ℤ (`big.Int` on Go, refused on windows). The
// program is the book's, and the fault puts the consent back.
func TestAnAscriptionKeepsTheDoubleWord(t *testing.T) {
	src := filepath.Join("..", "..", "docs", "book", "code", "integers", "down.oro")
	gen := func(target string) (string, error) {
		out := filepath.Join(t.TempDir(), "o")
		if err := run("../../targets", src, target, out, "", "../../lib", false, ""); err != nil {
			return "", err
		}
		b, err := os.ReadFile(out)
		return string(b), err
	}
	check := func(why string) {
		text, err := gen("go")
		if err != nil {
			t.Fatalf("%s: go: %v", why, err)
		}
		if strings.Contains(text, "big.") || !strings.Contains(text, "bits.Mul64") {
			t.Errorf("%s: n·n is not held in the double word on go:\n%s", why, text)
		}
		if _, err := gen("windows"); err != nil {
			t.Errorf("%s: windows refuses it: %v", why, err)
		}
	}
	check("as built")
	for _, f := range []struct {
		name string
		on   *bool
	}{{"PlantAscriptionDemands", &ir.PlantAscriptionDemands}} {
		*f.on = true
		text, err := gen("go")
		*f.on = false
		if err != nil {
			t.Fatalf("%s: go: %v", f.name, err)
		}
		if !strings.Contains(text, "big.") {
			t.Errorf("%s: n·n is still in the double word, so this test cannot see the fault", f.name)
		}
	}
}
