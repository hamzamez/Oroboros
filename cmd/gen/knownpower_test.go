package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A POWER OF A KNOWN EXPONENT IS ITS PRODUCTS (ir/pow.go's powChain): as many as square-and-multiply makes, and no loop.
func TestAKnownPowerIsItsProducts(t *testing.T) {
	planted.Beside(t)
	const cube = "export fn f(x ∈ -100..100) (Int) { x ^ 3 }\n"
	for _, c := range []struct {
		src      string
		products int
	}{
		{cube, 2},
		{"export fn f(x ∈ -100..100) (Int) { x ^ 1 }\n", 0},
		{"export fn f(x ∈ -100..100) (Int) { x ^ 0 }\n", 0},
		{"export fn f(x ∈ -10..10) (Int) { x ^ 8 }\n", 3},
		{"export fn f(x ∈ -10..10) (Int) { x ^ 13 }\n", 5},
		// an exponent the ranges alone know
		{"export fn f(x ∈ -10..10, n ∈ 2..2) (Int) { x ^ n }\n", 1},
	} {
		code, err := onGo(t, c.src)
		if err != nil || strings.Count(code, " * ") != c.products || strings.Contains(code, "for ") {
			t.Errorf("%swant %d products and no loop: %v\n%s", c.src, c.products, err, code)
		}
	}
	// and one that is not known goes round
	if code, err := onGo(t, "export fn f(x ∈ 0..10, n ∈ 0..5) (Int) { x ^ n }\n"); err != nil || !strings.Contains(code, "for ") {
		t.Errorf("x ^ n: %v\n%s", err, code)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantKnownPowerLooped = true
	defer func() { ir.PlantKnownPowerLooped = false }()
	if code, err := onGo(t, cube); err != nil || !strings.Contains(code, "for ") {
		t.Errorf("with it looped as any other, there is to be a loop, so the witness can fail: %v\n%s", err, code)
	}
}
