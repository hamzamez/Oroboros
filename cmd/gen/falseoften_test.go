package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/presburger"
)

// A CLAIM FALSE AT TWO CALLS IS REFUSED AS ONE FALSE AT ONE IS (the raylib session's wall 60). What the first call does to its number, a congruence twice, is known at the second, and sent the question to the Omega test for its whole budget, again and
// again: nothing was said in a hundred seconds. A model is found from the inside of the terms out (presburger's TestAModelIsFoundFromTheInside), and no question is given to the Omega test.
func TestAClaimFalseAtTwoCallsIsRefused(t *testing.T) {
	const src = `use io
use os
fn chance(k ∈ 0..2^20, n ∈ 1..1000) (r ∈ 0..999) ensure r < n {
    a = (k * 1103515245 + 12345) % 2^31
    b = ((a / 1024 + a % 1024 * 7919) * 1103515245 + 12345) % 2^31
    b / 65536 % n
}
export fn main() {
    s = len(os.Args()) % 1000
    io.print_int(loop k = 0, sum = 0 {
        k >= 384 -> sum
        else -> { me = k * 8 + s * 4096; again(k + 1, (sum + chance(me, 45) + chance(me + 1, 180)) % 1000) }
    })
}
`
	from := presburger.ExactN.Get()
	err := logicGen(t, src)
	if n := presburger.ExactN.Get() - from; n != 0 {
		t.Errorf("%d questions were given to the Omega test", n)
	}
	if said := errText(err); !strings.Contains(said, "chance's parameter k is in 0..2^20, which is not proven here") || !strings.Contains(said, "false at: k = ") {
		t.Errorf("the refusal is %s", said)
	}
	if err := logicGen(t, strings.Replace(src, "0..2^20", "0..2^23", 1)); err != nil {
		t.Errorf("and where it is true it is refused: %v", err)
	}
}
