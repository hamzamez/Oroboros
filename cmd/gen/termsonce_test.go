package gen

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TERM OF TERMS IS READ ONCE (ir/prove.go, lin; the raylib session's wall 46): products of complex numbers, each put into the next, are a graph whose nodes are four a product, and were read as the tree it stands for, four times larger at each.
func TestATermOfTermsIsReadOnce(t *testing.T) {
	named := int64(0) // and how many names its terms were said to be computed of
	read := func(n int) int64 {
		var b strings.Builder
		b.WriteString("set P = -2^21..2^21\nset C = record { x ∈ P, y ∈ P }\nfn part(v ∈ -2^50..2^50) (P) { ((v + 2^41) >> 20) mod 2^22 - 2^21 }\n" +
			"fn times(a ∈ C, b ∈ C) (C) { record { x : part(a.x * b.x - a.y * b.y), y : part(a.x * b.y + a.y * b.x) } }\n" +
			"export fn f(p ∈ P, q ∈ P) (Int) {\n    a0 = record { x : p, y : q }\n")
		for i := 1; i <= n; i++ {
			fmt.Fprintf(&b, "    a%d = times(a%d, a%d)\n", i, i-1, i-1)
		}
		fmt.Fprintf(&b, "    a%d.x\n}\n", n)
		ir.NoCache = true
		was := eval.CloseFrom
		eval.CloseFrom = 0 // eight products are over a hundred statements, and their body would be read once
		defer func() { ir.NoCache, eval.CloseFrom = false, was }()
		ir.TermsRead.Zero()
		ir.NamesComputedOf.Zero()
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": b.String()}); err != nil {
			t.Fatal(err)
		}
		named = int64(ir.NamesComputedOf.Get())
		return int64(ir.TermsRead.Get())
	}
	four := read(4)
	few := named
	eight := read(8)
	if named > 8*few { // each term names those before it once, so as the square of how many there are
		t.Errorf("the terms of eight products name %d others where those of four name %d", named, few)
	}
	if eight > 6*four {
		t.Errorf("eight products are read %d times where four are %d: more than they are", eight, four)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantComputedOfRepeats = true
	read(4)
	few = named
	read(8)
	ir.PlantComputedOfRepeats = false
	if named <= 20*few {
		t.Errorf("each name as often as it is met, they should be three times as many at each product: %d and %d", few, named)
	}
	ir.PlantTermsReadAsTrees = true
	defer func() { ir.PlantTermsReadAsTrees = false }()
	if a, b := read(4), read(7); b <= 10*a {
		t.Errorf("read as a tree they should be 4 times as many at each product, so the test can see it: %d and %d", a, b)
	}
}
