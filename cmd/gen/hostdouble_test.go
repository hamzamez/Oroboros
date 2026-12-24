package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// AN INTEGER IS A DOUBLE TO A HOST WHERE IT IS ONE: within ±2^53 it is an element of F64, and `math.Sqrt(n)` is math.Sqrt of round(F64, n). A constant was taken so, and one known when the program runs reached the IR's verifier.
func TestAnIntegerIsADoubleToAHost(t *testing.T) {
	planted.Beside(t)
	of := func(set string) string {
		return "use go\nuse go/math\nexport fn f(n ∈ " + set + ") (go.float64) { math.Sqrt(n) }\n"
	}
	logicAsk(t, []logicCase{
		{"one digit", of("0..9"), ""},
		{"all that are one", of("0..2^53"), ""},
		{"one that may be none", of("0..2^53+1"), "must be within ±2^53"},
		{"a constant", "use go\nuse go/math\nexport fn f() (go.float64) { math.Sqrt(3) }\n", ""},
	})
	if planted.Due(t) {
		logicPlanted(t, &eval.PlantIntegerNoDouble, "one digit", of("0..9"), "is the host's 0..9, but go.float64 is required here")
	}
}
