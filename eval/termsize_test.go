package eval

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TERM IN A CLAIM IS OF A SIZE, WRITTEN OUT (termSize): x + x - x of itself forty times is forty terms and 3^40 parts, and whoever writes it out does not end. Asked where a name is bound to it, it is undecided, and the claim is proven at its elements.
// The program it was met in is raylib's games/roundelay/test.oro, compiled before each merge.
func TestATermInAClaimIsOfASize(t *testing.T) {
	grown := func(k int) term {
		x := &ir.Expr{K: ir.EVar, X: "x"}
		for range k {
			x = &ir.Expr{K: ir.ESub, L: &ir.Expr{K: ir.EAdd, L: x, R: x}, R: x}
		}
		return term{x}
	}
	asked := func(k int) (why string) {
		defer func() {
			if u, ok := recover().(undecided); ok {
				why = u.what
			}
		}()
		e := &ev{}
		e.logic = &claimant{}
		e.named([]Val{tup{vs: []Val{dyn{0}, grown(k)}}})
		return ""
	}
	if why := asked(8); why != "" {
		t.Errorf("3^8 parts are few enough: %s", why)
	}
	if why := asked(40); why != termTooLong {
		t.Errorf("3^40 parts are asked for: %q", why)
	}
	(&ev{}).named([]Val{grown(40)}) // the program's own, which is code
	if !planted.Due(t) {
		return
	}
	PlantTermOfAnySize = true
	defer func() { PlantTermOfAnySize = false }()
	if why := asked(40); why != "" {
		t.Errorf("planted, a term of any size is to be taken: %s", why)
	}
}
