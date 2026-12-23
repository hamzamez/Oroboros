package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A NAME BELOW ONE TAKEN DOWN TO THE WORD IS THE WORD'S (ir/double.go; nestedpi-2026-12-21). m is past both words, and under `m >= -2^63 && m < 10` its name is a word, taken down by a read-back since io.print_int takes no
// double word. The guard inside that arm names it again, and that name kept the row its source had left: IR_P did not verify (W6). TestRandomGuards drew it at seed 975925802 in the merge's run from scratch of 2026-12-21;
// `twice` is it with a third guard below the second. PlantNameBelowKeepsRow leaves the names their row.
func TestANameBelowOneTakenDownIsTheWords(t *testing.T) {
	planted.Beside(t)
	const rest = `
fn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 5 -> (); else -> {
    m = case { k == 0 -> 2^63; k == 1 -> 9; k == 2 -> 0 - 2^63; k == 3 -> 0 - 2^63 - 1; k == 4 -> 2^100; else -> 0 - 7 };
    f(mk(q, m)); again(k + 1) } } }
export fn main() () { run(2) }
`
	cases := []struct{ name, f, want string }{
		{"once", "if m >= 0 - 2^63 && m < 10 { if m >= 0 - 2^63 - 1 && m < 0 - 1 { 1 } else { m } } else { 0 }", "0 9 1 0 0 1"},
		{"twice", "if m >= 0 - 2^63 && m < 10 { if m < 0 - 1 { if m < 0 - 8 { m + 1 } else { m } } else { m } } else { 0 }", "0 9 -9223372036854775807 0 0 -7"},
	}
	src := func(f string) string { return "use io\nfn f(m ∈ Int) () { ignore(io.print_int(" + f + ")) }" + rest }
	for _, c := range cases {
		for _, target := range []string{"windows", "go"} {
			if got, err := runOn(t, src(c.f), target); err != nil || got != c.want {
				t.Errorf("%s on %s: %q, %v; want %s", c.name, target, got, err, c.want)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantNameBelowKeepsRow = true
	defer func() { ir.PlantNameBelowKeepsRow = false }()
	if _, err := runOn(t, src(cases[0].f), "windows"); err == nil || !strings.Contains(err.Error(), "W6") {
		t.Errorf("with the name below keeping its row, IR_P should not verify (W6), so the witness can fail: %v", err)
	}
}
