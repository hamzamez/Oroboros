package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A CONSTANT ROUNDED ONTO A FLOATING SET IS THE SET'S NEAREST NUMBER, IN A CLAIM TOO (numbers.md §3; raylib's wall 50): a claim that read an entry of `array { round(F32, 1) : … }` was not decided. A tenth is no number of 32 bits, nor of 64: the nearest
// of 32 is 13421773/134217728, 0.10000000149…, more than a tenth, and rounded down it is less.
func TestARoundedConstantIsReadInAClaim(t *testing.T) {
	planted.Beside(t)
	of := func(value, claim string) string {
		return `set F32 = float(2, 24, -126, 127)
fn holds(t ∈ Array(F32), u ∈ F64) (r ∈ 0..9) where ∀ k ∈ 0..len(t) - 1 : ` + claim + ` { len(t) mod 10 }
export fn f(u ∈ F64) (r ∈ 0..9) { holds(array { ` + value + ` : _ ∈ 0..2 }, u) }`
	}
	const no = "requires"
	logicAsk(t, []logicCase{
		{"a number of the set is itself", of("round(F32, 1)", "0 < t[k] && t[k] <= 1"), ""},
		{"a tenth is more than a tenth", of("round(F32, 0.1)", "0.1 < t[k] && t[k] < 0.10000001"), ""},
		{"and not a tenth", of("round(F32, 0.1)", "t[k] <= 0.1"), no},
		{"down it is less", of("round(F32, 0.1, 'down)", "t[k] < 0.1"), ""},
		{"a quotient", of("round(F32, 1 ÷ 3)", "0.3333333 < t[k] && t[k] < 0.3333334"), ""},
		{"and one that is false of it", of("round(F32, 1 ÷ 3)", "t[k] < 0.3333333"), no},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &eval.PlantRoundedConstantOfNoClaim, "it has no value", of("round(F32, 1)", "0 < t[k] && t[k] <= 1"), "does not follow")
}
