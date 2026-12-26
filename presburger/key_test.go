package presburger

import (
	"reflect"
	"testing"
)

// A FORMULA'S KEY IS ITS OWN: two that are read alike are two, and one made twice is one. The store of answers (ir/answer.go) rests on it.
func TestAFormulasKeyIsItsOwn(t *testing.T) {
	t.Parallel()
	x, y := Var("x"), Var("y")
	fs := []*Formula{
		True, False, Ge(x), Ge(y), Ge(x.Add(y, 1)), Ge(Var("x + 1·y")), {Kind: FEq, T: x}, Ge(x.Add(Const(1), 1)), Ge(x.Add(Const(-1), 1)), Ge(x.Scale(-1)), Ge(x.Scale(1 << 40).Scale(1 << 40)),
		Not(Ge(x)), {Kind: FProp, Name: "p"}, {Kind: FNProp, Name: "p"}, {Kind: FNot, Xs: []*Formula{{Kind: FProp, Name: "p"}}}, {Kind: FProp, Name: "¬p"},
		{Kind: FAnd, Xs: []*Formula{Ge(x), Ge(y)}}, {Kind: FOr, Xs: []*Formula{Ge(x), Ge(y)}}, {Kind: FAnd, Xs: []*Formula{Ge(y), Ge(x)}}, {Kind: FAnd, Xs: []*Formula{{Kind: FAnd, Xs: []*Formula{Ge(x)}}, Ge(y)}},
		Div(2, x), Div(3, x), {Kind: FExists, Var: "x", Xs: []*Formula{Ge(x)}}, {Kind: FForall, Var: "x", Xs: []*Formula{Ge(x)}}, {Kind: FForall, Var: "y", Xs: []*Formula{Ge(x)}},
	}
	seen := map[string]*Formula{}
	for _, f := range fs {
		k := string(f.Key(nil))
		if g := seen[k]; g != nil && !reflect.DeepEqual(f, g) {
			t.Errorf("%v and %v have one key", f.Kind, g.Kind)
		}
		seen[k] = f
	}
	if a, b := string(Ge(x.Add(y, 1)).Key(nil)), string(Ge(y.Add(x, 1)).Key(nil)); a != b {
		t.Error("x + y and y + x are one form and have two keys")
	}
	if Ge(x.Add(y, 1)).String() != Ge(Var("x + 1·y")).String() {
		t.Error("the witness is not read alike") // so a key made of what is read is one of both
	}
}
