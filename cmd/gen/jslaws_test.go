package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/hamzamez/Oroboros/ir/js"
	"github.com/hamzamez/Oroboros/ir/plan"
)

// THE PRINTERS' LAWS ON JAVASCRIPT (ir/js/laws.go, the third printer's, ir/plan/laws.go): an operation with its identity element
// is its other operand, with its absorbing element that element (x · 0 = 0, x & 0 = 0), whether the IR's or its realization's
// (js.xor-u32 is ℤ's ⊕ on its domain, ADR 0088), and a closed value its literal. Each law is seen on a program of the corpus where
// it applies, and each planted fault shows the operation as written again.
func TestJavaScriptHasThePrintersLaws(t *testing.T) {
	gen := func(src, target string) string {
		t.Helper()
		dir := t.TempDir()
		out := filepath.Join(dir, "p.mjs")
		if err := run("../../targets", filepath.Join("..", "..", src), target, out, "", "../../lib", false, ""); err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	cases := []struct {
		what, src, target string
		gone              *regexp.Regexp
		plant             *bool
	}{
		// heron's x · 0, the product's absorbing element
		{"x · 0", "examples/num/heron.oro", "browser", regexp.MustCompile(`\* 0\)`), &plan.PlantNoAbsorbing},
		// the pair's exclusive or with a constant high digit 0, realized as js.xor-u32
		{"a realization's x ⊕ 0", "gauntlet/differential/cases/fnv64.oro", "browser", regexp.MustCompile(`\^ 0\)`), &plan.PlantRealizedNoLaw},
		// the pair's product by a constant whose high digit is 0: the partial product a₀·0 folded to 0, then 0 + x is x
		{"a folded 0", "gauntlet/differential/cases/fnv64.oro", "browser", regexp.MustCompile(`\(0 \+ `), &js.PlantJSNoFold},
		// x · 1 at a value staging cannot fold: ledger showed it and reads a file, which a page has not (ADR 0223)
		{"x · 1", "cmd/gen/testdata/identity.oro", "browser", regexp.MustCompile(`\* 1\)`), &js.PlantJSNoIdentity},
		// json's offsets, 4·i + 0
		{"x + 0", "examples/json/tree.oro", "browser", regexp.MustCompile(`\+ 0\)\]`), &js.PlantJSNoIdentity},
	}
	for _, c := range cases {
		if code := gen(c.src, c.target); c.gone.MatchString(code) {
			t.Errorf("%s: %s is still written in %s", c.what, c.gone, c.src)
		}
		*c.plant = true
		code := gen(c.src, c.target)
		*c.plant = false
		if !c.gone.MatchString(code) {
			t.Errorf("%s: with the law's fault planted, %s should be written again in %s", c.what, c.gone, c.src)
		}
	}
}
