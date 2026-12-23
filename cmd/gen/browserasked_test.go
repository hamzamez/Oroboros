package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// THE BROWSER'S 32 BITS ARE ASKED OF TOO (ir/demand.go, ADR 0257): its Number is no ring, and its operators' 32 bits are one, so what is asked no more than 32 low bits is written `mod 2^32` where it is made, and computed by them: through a loop, an arm and two readers, where it was a BigInt that grew.
func TestABrowsersWordIsAskedToo(t *testing.T) {
	planted.Beside(t)
	srcs := map[string]string{
		"a generator read at its end": "export fn f(a ∈ 0..2^50, n ∈ 0..100) (0..2^32-1) { loop s = a, i = 0 { i >= n -> s mod 2^32; else -> again(s * 1103515245 + 12345, i + 1) } }",
		"an arm's":                    "export fn f(a ∈ 0..2^50, b ∈ 0..2^50, q ∈ Bool) (0..2^32-1) { x = if q { a * b * a } else { b * b * b + 1 }; x mod 2^32 }",
		"shifted down":                "export fn f(a ∈ 0..2^50, n ∈ 0..100) (0..2^16-1) { loop s = a, i = 0 { i >= n -> (s >> 8) mod 2^16; else -> again(s * s + i, i + 1) } }",
	}
	for what, src := range srcs {
		if code, err := codeOf(t, "browser", src); err != nil || strings.Contains(code, "BigInt") {
			t.Errorf("%s: %v\n%s", what, err, code)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantCutsOfTheWordOnly = true
	defer func() { ir.PlantCutsOfTheWordOnly = false }()
	for what, src := range srcs {
		if code, err := codeOf(t, "browser", src); err == nil && !strings.Contains(code, "BigInt") {
			t.Errorf("%s: with nothing cut to 32 bits it is to be a BigInt\n%s", what, code)
		}
	}
}
