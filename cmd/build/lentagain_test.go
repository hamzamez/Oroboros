package build

import (
	"strings"
	"testing"
)

// A TABLE LENT TO A HOST AT EACH ENTRY OF ANOTHER, run: the heap was broken (cmd/gen's TestATableLentAtEachEntryDiesOnce reads where it is given back).
func TestATableLentAtEachEntryIsWhole(t *testing.T) {
	t.Parallel()
	const held = `provides windows held {
    pub set Two = record { a ∈ -2^31..2^31-1, b ∈ -2^31..2^31-1 }
    repr Two c(a, b)
    // two numbers of a table of bytes, which the host reads and does not keep
    pub fn two_at(b ∈ Array(0..255), at ∈ 0..2^63-1, n ∈ 0..2^64-1) (two ∈ Two) where n == 8 && at <= len(b) && at + 8 <= len(b) ensure b' == b && b' ↦ _ {
        host stmt call RtlMoveMemory(&two, &b[at], n) stdcall lib "kernel32"
    }
}
`
	const src = `use win/print
use held
fn numbers() (Array(Int)) {
    var b := array { 1 : _ ∈ 0..999 }
    array { held.two_at(b, 8 * i, 8).a : i ∈ 0..4 }
}
export fn main() {
    t = numbers()
    loop i = 0 { i >= len(t) -> (); else -> { print.print_int(t[i]); again(i + 1) } }
}
`
	if got := strings.Join(strings.Fields(ownedRun(t, "windows", src, held)), " "); got != "16843009 16843009 16843009 16843009 16843009" {
		t.Errorf("five numbers of 01 01 01 01: %s", got)
	}
}
