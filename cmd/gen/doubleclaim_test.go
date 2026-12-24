package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A DOUBLE IN A CLAIM IS NO INTEGER (ir/dgrid.go): F64 lies in 2⁻¹⁰⁷⁴ℤ, so a claim of doubles is one of integers there, and not at ℤ, where from x < 1 a proof had x ≤ 0.
// Each false claim stands beside the true one of its shape. THE PLANTED FAULT: PlantDoubleReadAsInteger, a double read as an integer, which proves the false ones.
func TestADoubleInAClaim(t *testing.T) {
	planted.Beside(t)
	one := func(where, claim string) string {
		return "export fn f(x ∈ F64, y ∈ F64, n ∈ 0..9) (F64) where " + where + " { assert " + claim + "; x }"
	}
	table := func(where, claim string) string {
		return "export fn f(t ∈ Array(F64)) (F64) where len(t) == 2 && (" + where + ") { assert " + claim + "; t[0] }"
	}
	const no = "does not follow"
	below := one("x < 1", "x <= 0")
	count := "fn c(t ∈ Array(F64), n ∈ Nat) (Int) { if n == 0 { 0 } else { if t[n - 1] < 1 { c(t, n - 1) + 1 } else { c(t, n - 1) } } }\n"
	logicAsk(t, []logicCase{
		{"below 1 is not at most 0", below, no},
		{"below 1 is below 1.5", one("x < 1", "x < 1.5"), ""},
		{"below a half is below three quarters", one("x < 0.5", "x < 0.75"), ""},
		{"below a half is not below a quarter", one("x < 0.5", "x < 0.25"), no},
		{"below another", one("x < y", "x <= y"), ""},
		{"below another is not 1 below", one("x < y", "x <= y - 1"), no},
		{"below an integer", one("x < n", "x < 9"), ""},
		{"below an integer is not 1 below", one("x < n", "x <= n - 1"), no},
		{"a sum", one("x < 1", "x + 1 < 2"), ""},
		{"itself", one("x < 1", "x == x"), ""},
		{"what is known of two does not contradict", one("0 < x && x < 1", "1 == 2"), "false"},
		{"an entry", table("t[0] < 1", "t[0] < 2"), ""},
		{"an entry, not at most 0", table("t[0] < 1", "t[0] <= 0"), no},
		{"every entry", table("∀ i ∈ 0..1 : t[i] < 1", "t[1] < 1.5"), ""},
		{"every entry, not at most 0", table("∀ i ∈ 0..1 : t[i] < 1", "t[1] <= 0"), no},
		{"a Boolean function's", "fn p(x ∈ F64) (Bool) { x < 1 }\nexport fn f(x ∈ F64) (F64) where p(x) { assert x <= 0; x }", no},
		{"a result's", "export fn f(x ∈ F64) (r ∈ F64) where x < 1 ensure r <= 0 { x }", "does not establish"},
		{"a function of the logic given doubles", count + "export fn f(t ∈ Array(F64)) (Int) where len(t) == 1 && t[0] < 1 { assert t[0] <= 0 || c(t, 1) == 7; 1 }", no},
		{"a guard gives a where", "fn half(x ∈ F64) (F64) where 0 <= x && x <= 1 { round(F64, x ÷ 2) }\nexport fn f(y ∈ F64) (F64) { if 0 <= y && y <= 1 { half(y) } else { y } }", ""},
		{"a constant gives a where", "fn half(x ∈ F64) (F64) where 0 <= x && x <= 1 { round(F64, x ÷ 2) }\nexport fn f() (F64) { half(round(F64, 0.5)) }", ""},
		{"a guard that gives none", "fn half(x ∈ F64) (F64) where 1 <= x { x }\nexport fn f(y ∈ F64) (F64) { if 0 < y { half(y) } else { y } }", "half requires"},
		{"a host's double is not itself", "use go/math\nexport fn f(x ∈ F64) (F64) { y = math.Sqrt(x); assert y == y; y }", no}, // NaN
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantDoubleReadAsInteger, "a double read as an integer", below, "")
}
