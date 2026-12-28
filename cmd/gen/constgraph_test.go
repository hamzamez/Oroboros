package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A CONSTANT'S TABLE IS COMPUTED ONCE A COMPILE, however many definitions are decided that read it.
func TestAConstantsTableIsComputedOnce(t *testing.T) {
	const src = `fn up(n ∈ -9..10) { d = if n < 0 { 3 ^ (0 - n) } else { 1 }; 3 ^ (n + 9) * d / d }
powers = array { up(i - 9) : i ∈ 0..19 }
fn a(i ∈ 0..19) (r ∈ 1..3^19) { powers[i] }
fn b(i ∈ 0..18) (r ∈ 3..3^19) { powers[i + 1] }
fn c(i ∈ 0..9) (r ∈ 1..3^18) { powers[i * 2] }
export fn f(i ∈ 0..9) (Int) { a(i) + b(i) + c(i) + powers[19 - i] }
`
	computed := func() uint64 {
		was := eval.GraphsComputed.Get()
		if _, err := genGo(t, src); err != nil {
			t.Fatal(err)
		}
		return uint64(eval.GraphsComputed.Get() - was)
	}
	if n := computed(); n != 1 {
		t.Errorf("the table is computed %d times", n)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantConstantGraphEach = true
	defer func() { eval.PlantConstantGraphEach = false }()
	if n := computed(); n < 4 {
		t.Errorf("PlantConstantGraphEach computes it %d times, so the test cannot fail", n)
	}
}
