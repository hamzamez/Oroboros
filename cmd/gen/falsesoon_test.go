package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
	"github.com/hamzamez/oroboros/presburger"
)

// A FALSE CLAIM IS REFUSED SOON (the raylib session's wall 8, 2026-12-25): the quick decision has a model of what is known, so the Omega test, whose work is worst where there is one, is asked of nothing. The claim is
// false: the remainder of a number that may be negative may be negative. The second is the first with the numbers a sound needs, and was not refused in a minute.
func TestAFalseClaimIsRefusedSoon(t *testing.T) {
	planted.Beside(t)
	asked := func(src string) int {
		from := presburger.ExactN.Get()
		if err := logicGen(t, src); err == nil || !strings.Contains(err.Error(), "does not establish") {
			t.Fatalf("the false claim: %v", err)
		}
		return presburger.ExactN.Get() - from
	}
	const small = "export fn phase(k ∈ 0..100, n ∈ 1..100, a ∈ 20..80, b ∈ 20..80) (0..99) where k <= n { (k * a + (b - a) * (k * k / n)) % 100 }\n"
	const sound = `export fn phase(k ∈ 0..44100, n ∈ 1..44100, a ∈ 20..8000, b ∈ 20..8000) (0..65535) where k <= n {
    (k * a * 65536 / 22050 + (b - a) * (k * k / n) * 32768 / 22050) % 65536
}
`
	if n := asked(small); n != 0 {
		t.Errorf("the Omega test was asked %d times of what has a model already found", n)
	}
	if n := asked(sound); n != 0 {
		t.Errorf("a sound's numbers: the Omega test was asked %d times", n)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantModelForgotten = true
	defer func() { ir.PlantModelForgotten = false }()
	if n := asked(small); n == 0 {
		t.Error("the model forgotten, and the Omega test is asked of nothing")
	}
}
