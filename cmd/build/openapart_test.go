package main

import (
	"testing"

	"oroboros/core"
)

// TWO BINDERS OF ONE HINT, the outer read under the inner, stay two: a block's `p` bound again, its first version read by the second
// and after it, and the block's value a conditional of records. The rule that takes such a value apart opened each binder by its hint and
// closed it, and the second closing took the first one's reads.
func TestARecordsFieldsAreNamedApart(t *testing.T) {
	const src = `use io
fn f(n) {
    s = {
        p = record { x : (n * 7 + 1) mod 11, y : 1 }
        p = record { x : (p.x * p.x + 3) mod 13, y : p.x * p.x }
        if n > 4 { record { x : p.x * p.x, y : p.y } } else { record { x : p.y, y : p.x * p.x } }
    }
    s.x * s.x * 1000 + s.y * s.y + s.y
}
fn show(n ∈ 0..9) (Int) { io.print_int(f(n)) }
export fn main() {
    var b := array { k : k ∈ 0..9 }
    ignore(show(b[0] mod 10)); ignore(show(b[1] mod 10)); ignore(show(b[5] mod 10)); ignore(show(b[9] mod 10))
}
`
	// computed apart: f(0), f(1), f(5) and f(9)
	const want = "1272 4096020 20736090 1302642"
	for _, target := range []string{"go", "node", "java", "windows"} {
		if got, err := runOn(t, src, target); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %s", target, got, err, want)
		}
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantOpenedByHint = true
	defer func() { core.PlantOpenedByHint = false }()
	if got, err := runOn(t, src, "go"); err != nil || got != "256272 16020 20756880 1297332" {
		t.Errorf("each opened by its hint: %q, %v; want the wrong 256272 16020 20756880 1297332: the case cannot fail", got, err)
	}
}
