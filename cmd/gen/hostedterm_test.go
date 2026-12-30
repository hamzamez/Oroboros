package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A NUMBER COMPUTED OF A CLAIM'S VARIABLE AND GIVEN TO A HOST'S OPERATION is no value of the logic: ⌊bits(round(k)) / 256^j⌋ mod 256 has no formula, and at one element of the table it is a byte. So the claim is asked there. Met where a
// definition of a target's part is proven at its call, in what raylib's binding writes its points out by (what was left of wall 50).
func TestATermGivenToAHostIsAskedAtTheElements(t *testing.T) {
	planted.Beside(t)
	const bits = `provides windows bits {
    use llvm
    pub set V = record { x ∈ llvm.float, y ∈ llvm.float }
    pub fn bytes(t ∈ Array(V)) (b ∈ Array(0..MOST)) ensure len(b) == 8 * len(t) {
        w = array { if k mod 2 == 0 { llvm.to_bits_float(t[k / 2].x) } else { llvm.to_bits_float(t[k / 2].y) } : k ∈ 0..2 * len(t) - 1 }
        array { w[k / 4] / 256^(k mod 4) mod 256 : k ∈ 0..8 * len(t) - 1 }
    }
}
`
	const main = `use bits
use num
use win/print
fn f(k ∈ -2^24..2^24) { round(num.F32, k) }
export fn main() { ignore(print.print_str(decimal(bits.bytes(array { record { x : f(k), y : f(0) } : k ∈ 0..9 })[26]))) }
`
	compile := func(most string) error {
		_, err := surfaceGen(t, "windows", map[string]string{"p.oro": main, "bits/windows.oro": strings.Replace(bits, "MOST", most, 1)})
		return err
	}
	if err := compile("255"); err != nil {
		t.Errorf("bytes are refused as bytes: %v", err)
	}
	if err := compile("254"); err == nil || !strings.Contains(err.Error(), "Array(0..254)") {
		t.Errorf("255 is taken for no more than 254: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantTermIsNoValue = true
	defer func() { eval.PlantTermIsNoValue = false }()
	if err := compile("255"); err == nil || !strings.Contains(err.Error(), "a term of the logic as a value") {
		t.Errorf("planted, the claim has a formula: %v", err)
	}
}
