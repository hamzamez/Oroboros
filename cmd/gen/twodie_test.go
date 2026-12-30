package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TWO TABLES THAT DIE AT ONE LOOP'S END are given back in one order, that they are made in: of the two, one is handed out of the loop and given back after it, and which it was followed a Go
// map's order, so examples/win/drivers.oro had two texts (the full check's second sweep, 2026-12-24).
func TestTwoTablesDieAtOneLoopsEnd(t *testing.T) {
	const src = `use win/print
fn step(a ∈ Array(0..255) inout, b ∈ Array(0..255) inout, n ∈ 0..99) (0..510) { a[n] := n; b[n + 1] := n; a[0] + b[1] }
export fn main() {
    var a := array { k % 256 : k ∈ 0..255 }
    var b := array { k % 256 : k ∈ 0..1023 }
    c = loop n = 0 {
        n >= 99 -> n
        else -> if step(a, b, n) > 400 { n } else { again(n + 1) }
    }
    ignore(print.print_str(decimal(c)))
}
`
	texts := func() int {
		seen := map[string]bool{}
		for range 16 {
			out, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
			if err != nil {
				t.Fatal(err)
			}
			seen[out] = true
		}
		return len(seen)
	}
	if n := texts(); n != 1 {
		t.Errorf("one program has %d texts", n)
	}
	if !planted.Due(t) {
		return
	}
	defer func() { ir.PlantReleaseAnyOrder = false }()
	ir.PlantReleaseAnyOrder = true
	if texts() == 1 {
		t.Error("planted, any order, and there is one text")
	}
}
