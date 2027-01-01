package emit

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

type lent struct{ writes, keeps bool }

func lentOf(p Prim, i int) lent { return lent{p.Writes(i), p.keeps(i)} }

// A CALL'S SIGNATURE IS ITS DECLARATION'S (ADR 0261 item 1): each way of writing a parameter, and the row the ADR's table gives it. PlantUnsaidIsNothing reads a claim nobody made.
func TestACallsSignatureIsItsDeclarations(t *testing.T) {
	planted.Beside(t)
	x := map[string]bool{"x": true}
	arg := func(ty string) Prim {
		return Prim{Kind: "expr", Form: "f(%s)", Names: []string{"x"}, Args: []string{ty}}
	}
	with := func(p Prim, f func(*Prim)) Prim { f(&p); return p }
	const table, buffer, cell = "array int 0 255", "buffer int 0 255", "cell int 0 255"
	for _, c := range []struct {
		name string
		p    Prim
		want lent
	}{
		{"nothing said", arg(table), lent{true, true}},
		{"x' == x", with(arg(table), func(p *Prim) { p.Unwritten = x }), lent{false, true}},
		{"x' ↦ _", with(arg(table), func(p *Prim) { p.Back = x }), lent{true, false}},
		{"both", with(arg(table), func(p *Prim) { p.Unwritten, p.Back = x, x }), lent{false, false}},
		{"linear", arg(buffer), lent{true, false}},
		{"inout", arg(cell), lent{true, false}},
		{"inout kept", with(arg(cell), func(p *Prim) { p.Kept = map[int]bool{0: true} }), lent{true, true}},
		{"pure", with(arg(table), func(p *Prim) { p.Pure = true }), lent{false, true}},
		{"pure, x' ↦ _", with(arg(table), func(p *Prim) { p.Pure, p.Back = true, x }), lent{false, false}},
		{"a struct passed _In_", with(arg(cell), func(p *Prim) { p.InStructs = []int{0} }), lent{false, false}},
		{"a function of the program", with(arg(table), func(p *Prim) { p.Program = true }), lent{false, false}},
	} {
		if got := lentOf(c.p, 0); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
	if got := lentOf(arg(table), 3); got != (lent{true, true}) {
		t.Errorf("a parameter past the declared ones is unsaid: %+v", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantUnsaidIsNothing = true
	got := lentOf(arg(table), 0)
	PlantUnsaidIsNothing = false
	if got == (lent{true, true}) {
		t.Error("PlantUnsaidIsNothing: unseen")
	}
}

// AND EACH ROW IS READ FROM A DECLARATION AS IT IS WRITTEN: what the loader makes of `linear`, `inout`, `x' == x` and `x' ↦ _` is the row, where the test above makes the loader's work by hand.
// The last two parameters are a text and a host's object, whose rows are no different.
func TestAWrittenDeclarationsRow(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		decl string
		want lent
	}{
		{"fn f(x ∈ Array(0..255)) ()", lent{true, true}},
		{"fn f(x ∈ Array(0..255)) () ensure x' == x", lent{false, true}},
		{"fn f(x ∈ Array(0..255)) () ensure x' ↦ _", lent{true, false}},
		{"fn f(x ∈ Array(0..255)) () ensure x' == x && x' ↦ _", lent{false, false}},
		{"fn f(x ∈ Array(0..255) inout) ()", lent{true, false}},
		{"fn f(x ∈ Array(0..255)) (r ∈ Int) pure", lent{false, true}},
		{"fn f(x ∈ Array(0..255)) (r ∈ Int) pure ensure x' ↦ _", lent{false, false}},
		{"fn f(x ∈ String) ()", lent{true, true}},
		{"fn f(x ∈ String) () ensure x' ↦ _", lent{true, false}},
		{"fn f(x ∈ T) ()", lent{true, true}},
		{"fn f(x ∈ T) () ensure x' ↦ _", lent{true, false}},
	} {
		kind := "stmt"
		if strings.Contains(c.decl, "(r ") {
			kind = "expr"
		}
		tg, err := loadMine(t, "module my/host {\n    pub set T = host \"T\"\n    pub "+c.decl+" { host "+kind+" \"f(${x})\" }\n}\n")
		if err != nil {
			t.Errorf("%s: %v", c.decl, err)
			continue
		}
		p := tg.Prims.At("my/host.f")
		if len(p.Args) != 1 {
			t.Errorf("%s: the test reads no declaration of one parameter: %+v", c.decl, p)
			continue
		}
		if got := lentOf(p, 0); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.decl, got, c.want)
		}
	}
}
