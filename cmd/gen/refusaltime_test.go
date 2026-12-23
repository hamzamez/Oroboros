package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A REFUSAL ASKS OF ONE CLAIM (refusaltime-2026-12-13): which part of it fails, and whether it is false. Each was asked by proving the whole function again, so a function of n claims
// asked n more for each, and their loops' invariants searched with them. The refusal is the same either way.
func TestARefusalAsksOneClaim(t *testing.T) {
	src := "fn need(a ∈ Int, b ∈ Int) (Int) where a >= 0 && b <= a && b >= 5 { a - b }\nexport fn f(t ∈ Array(0..9), k ∈ 0..100) (Int) where len(t) == 10 {\n" +
		strings.Repeat("    assert k * 2 <= 200\n", 12) + "    need(k, k % 4)\n}\n"
	ask := func() (int, string) {
		ir.ClaimsAsked.Zero()
		_, err := genGo(t, src)
		if err == nil {
			t.Fatal("need's b >= 5 should be refused")
		}
		return ir.ClaimsAsked.Get(), err.Error()
	}
	one, said := ask()
	ir.PlantEveryClaimAsked = true
	all, same := ask()
	ir.PlantEveryClaimAsked = false
	if one >= all || all < 2*one {
		t.Errorf("%d claims asked, and %d with the function proven again for each question: want less than half", one, all)
	}
	if said != same {
		t.Errorf("the refusal changed:\n%s\n%s", said, same)
	}
}
