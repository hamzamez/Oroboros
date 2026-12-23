package build

import (
	"testing"

	"github.com/hamzamez/oroboros/ir/plan"
	"github.com/hamzamez/oroboros/planted"
)

// A CALL READS WHAT THE FUNCTION IT IS GIVEN READS (ruleobject-2026-12-22), as it does what that function does (ADR 0143's latent effect). A printer writes a pure call where its answer is used, past no store to what it reads, and asked that of
// what the call is given alone: `i = strings.IndexFunc(s, fn(c) { … b[0] … }); b[0] := 5` was written after the store. So with a map's count, and with a host's object the function asks. Planted: PlantLatentReadMoves.
func TestACallReadsWhatItsFunctionReads(t *testing.T) {
	planted.Beside(t)
	const hx = `provides go hx {
    pub set L = host "*list.List"
    pub fn mk(n ∈ 0..9) (L) pure { host expr "func(n int) *list.List { l := list.New(); for range n { l.PushBack(n) }; return l }(${n})" import "container/list" }
    pub fn size(l ∈ L) (0..2^31) pure { host expr "${l}.Len()" }
    pub fn push(l ∈ L) () { host stmt "${l}.PushBack(1)" }
}
`
	const src = `use hx
use io
use go/strings
fn stored() (Int) { var b := array { 3 : k ∈ 0..3 }; i = strings.IndexFunc("0123456789", fn(c) { c - 48 >= b[0] }); b[0] := 5; 10 * i + b[0] }
fn counted() (Int) { var m := map(4); m[1] := 3; i = strings.IndexFunc("0123456789", fn(c) { c - 48 >= len(m) }); m[2] := 5; 10 * i + len(m) }
fn asked(l ∈ hx.L) (Int) { i = strings.IndexFunc("0123456789", fn(c) { c - 48 >= hx.size(l) }); hx.push(l); 10 * i + hx.size(l) }
export fn main() { io.print_int(stored()); io.print_int(counted()); io.print_int(asked(hx.mk(3))); 0 }
`
	const want = "35 12 34"
	if out, err := runWith(t, hx, src); err != nil || out != want {
		t.Errorf("%s, %v; want %s", out, err, want)
	}
	if !planted.Due(t) {
		return
	}
	plan.PlantLatentReadMoves = true
	defer func() { plan.PlantLatentReadMoves = false }()
	if out, err := runWith(t, hx, src); err != nil || out != "55 22 44" {
		t.Errorf("PlantLatentReadMoves: %s, %v; the plant is unseen", out, err)
	}
}
