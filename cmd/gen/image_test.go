package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A CLAIM OF WHAT A FEW SMALL SETS GIVE IS ITS IMAGE'S (ir/image.go): the true one beside one too narrow at either end, and one over sets too many to give.
func TestAFloorsClaimIsItsImage(t *testing.T) {
	planted.Beside(t)
	up := func(q, set string) string {
		return "fn up(q ∈ " + q + ") (" + set + ") { q + (((0 - ((q * 1262611) >> 22)) * 1741647) >> 19) + 1 }\nexport fn f(q ∈ " + q + ") (" + set + ") { up(q) }\n"
	}
	logicAsk(t, []logicCase{
		{"from 1 to 4", up("-1074..971", "1..4"), ""},
		{"4 is reached", up("-1074..971", "1..3"), "does not establish"},
		{"1 is reached", up("-1074..971", "2..4"), "does not establish"},
		{"one point past the end", "fn h(q ∈ 0..99) (0..10) { ((q * 77) >> 7) / 5 }\nexport fn f(q ∈ 0..99) (0..10) { h(q) }\n", "does not establish"},
		{"a divisor that may be 0 gives nothing", "export fn f(a ∈ 0..3, b ∈ 0..3) (0..3) where b > 0 { (a / b) / b }\n", ""},
	})
	logicPlanted(t, &ir.PlantImageOfHalf, "with half the points given", "fn h(q ∈ 0..99) (0..10) { ((q * 77) >> 7) / 5 }\nexport fn f(q ∈ 0..99) (0..10) { h(q) }\n", "")
}
