package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A HOST IS GIVEN THE ONE ZERO (ir/onezero.go; the Go review of 2026-12-24, 1.2): z is 0 and held as −0, and a host's pure function of z was not its function of 0.
func TestAHostIsGivenOneZero(t *testing.T) {
	planted.Beside(t)
	const goes = `use go/fmt
use go/math
use go/os
use io
fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }
export fn main() {
    n = len(os.Args()) % 5
    k = round(F64, 0 - n - 1)
    z = round(F64) { k * 0 }
    s = loop i = 0, s = z { if i < 3 { again(i + 1, round(F64) { s + z }) } else { s } }
    fmt.Println(z == 0, bit(math.Signbit(z)), math.Atan2(z, -1), z, s, round(F64) { z * z }, math.Signbit(round(F64) { k * k }))
}
`
	const want = "true 0 3.141592653589793 0 0 0 false"
	if got, err := runOn(t, goes, "go"); err != nil || got != want {
		t.Errorf("%q, want %q: %v", got, want, err)
	}
	if text, err := genOut(t, goes, ""); err != nil || strings.Count(text, "+ 0.0)") != 2 {
		t.Errorf("the zero is asked %d times, want of z and of s alone: %v\n%s", strings.Count(text, "+ 0.0)"), err, text)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantHostGivenTwoZeros = true
	got, err := runOnMayFail(t, goes, "go")
	ir.PlantHostGivenTwoZeros = false
	if err != nil || got == want {
		t.Errorf("given as it is held the host saw one zero, so this test cannot fail: %q, %v", got, err)
	}
}
