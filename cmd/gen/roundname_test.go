package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// A ROUNDING NAMES A SET, as a header does (raylib's wall 61): num has no F64, and the second rounding was refused for what the first had given it.
func TestARoundingNamesASet(t *testing.T) {
	src := `use num
export fn f(n ∈ 0..999) (Bool) {
    z = round(num.F64, n ÷ 1280)
    x = round(num.F32, z)
    x > 1
}`
	const want = "names num.`F64`, which is no set"
	logicAsk(t, []logicCase{{"a rounding onto a name its module has not", src, want}})
	logicPlanted(t, &eval.PlantRoundedOntoNoSet, "with the fault, what a later one could not do is said", src, "no declaration of target")
}
