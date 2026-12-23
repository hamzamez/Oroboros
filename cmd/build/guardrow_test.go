package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A GUARD OVER A DOUBLE WORD'S VALUE IS IN ITS SOURCE'S ROW (ir/double.go; nestedpi-2026-12-21): n's interval, [-3, 2^63+2], is the double word's, and under `n >= 9 && n < 2^63-1` its name is a word, taken down; the π of the
// guard `n <= 2^32` beneath kept the double word's interval over a source of the word's, and IR_P did not verify (W6). The random guards found it at seed 350342900 in the run from scratch of 2026-12-18; its program, as drawn
// then. It was first answered in the expansion, each π's interval met with its source's (metInRow), which TestANameBelowOneTakenDownIsTheWords's program, on windows, never reached: one cause, answered where it is.
func TestAGuardOverADoubleWordValueIsInItsRow(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn f(n ∈ Int, m ∈ Int) () { ignore(io.print_int(if n >= 9 && n < 9223372036854775807 { v2 = ((m + m) % 10); if m >= 2147483648 && m < 4294967296 { v3 = ((v2 * v2) * (n / 7)); if n <= 4294967296 { v4 = v2; (0 - 1) } else { (v3 / 10) } } else { if m <= 9 { v3 = ((9 / 4294967296) - n); ((m / 4294967296) + (n * m)) } else { (((0 - 1) - v2) - (m - v2)) } } } else { if m == 9223372036854775808 { v2 = m; if n == 18446744073709551616 { v3 = ((m + 4294967296) - (n - n)); ((0 + v2) % 1099511627776) } else { ((9 % 3) - (v2 - v2)) } } else { if n >= 4611686018427387904 && n < 18446744073709551615 { v2 = (2 + (0 - m)); ((m - m) + v2) } else { (m * (n / 10)) } } })) }
fn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 7 -> (); else -> { n = case { k == 0 -> 9223372036854775808; k == 1 -> 9223372036854775807; k == 2 -> 2147483647; k == 3 -> (0 - 1); k == 4 -> 9007199254740991; k == 5 -> 4611686018427387904; k == 6 -> 7; k == 7 -> 2; else -> 0 }; m = case { k == 0 -> 9223372036854775808; k == 1 -> 10; k == 2 -> 2147483648; k == 3 -> 4611686018427387904; k == 4 -> 4294967296; k == 5 -> 9223372036854775808; k == 6 -> (0 - 9223372036854775809); k == 7 -> (0 - 7); else -> 0 }; f(mk(q, n), mk(q, m)); again(k + 1) } } }
export fn main() () { run(2) }
`
	const want = "0 -8 -1 0 -4294967297 -9223372036854775809 0 0"
	if got, err := runOn(t, src, "go"); err != nil || got != want {
		t.Errorf("on go: %q, %v; want %s", got, err, want)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantNameBelowKeepsRow = true
	defer func() { ir.PlantNameBelowKeepsRow = false }()
	if _, err := runOn(t, src, "go"); err == nil || !strings.Contains(err.Error(), "W6") {
		t.Errorf("with the name below keeping its row, IR_P should not verify (W6), so the witness can fail: %v", err)
	}
}
