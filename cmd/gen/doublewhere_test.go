package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// { x ∈ F64 : φ } AND x ∈ F64 where φ ARE ONE CLAIM (ADR 0062): the bounds of either are what the body's roundings are proven by, in an export, whose caller owes them, and in a definition, which is proven at any x its header lets in.
func TestADoublesWhereIsItsSet(t *testing.T) {
	planted.Beside(t)
	of := func(where string) string {
		return "export fn sq(x ∈ F64, y ∈ F64) (r ∈ F64) where " + where + " { round(F64, round(F64, x * x) + y) }"
	}
	const over = "may overflow F64"
	both := of("-1000.0 <= x && x <= 1000.0 && y > -5.0 && 5 > y")
	inner := "fn sq(x ∈ F64) (r ∈ F64) where -1000.0 <= x && x <= 1000.0 ensure r >= 0.0 { round(F64, x * x) }\nexport fn main(z ∈ F64) (Bool) { if z > -10.0 && z < UP { sq(z) < 5.0 } else { false } }"
	at := func(up string) string { return strings.Replace(inner, "UP", up, 1) }
	logicAsk(t, []logicCase{
		{"both ends", both, ""},
		{"one end", of("x <= 1000.0 && y <= 5.0"), over},
		{"the other's", of("-1000.0 <= y && y <= 1000.0"), over},
		{"too wide", of("-1e200 <= x && x <= 1e200 && -1.0 <= y && y <= 1.0"), over},
		{"the wrong way", of("(x <= -1000.0 || x >= 1000.0) && -1.0 <= y && y <= 1.0"), over},
		{"a definition's", at("20.0"), ""},
		{"and its caller owes them", at("2000.0"), "sq requires"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantDoubleWhereUnread, "the sets alone are read", both, over)
}
