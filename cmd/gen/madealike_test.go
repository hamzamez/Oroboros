package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TWO OBJECTS MADE ALIKE ARE TWO (madealike-2026-12-22, found merging net/url's writers with its Clone). A pure call is a function of what it is given, and which object it gives is no part of that: `mk(3)` written twice gives two lists, alike
// when they are made. The logic named both `mk(3)`, and one written to, both had been: `size(a) == size(b)` was proven and the program printed 4 and 3. So was it through a conditional written twice; and of a `spec`, which never changes of one
// object, two copies of a list were one though the list had grown between them. The emitted code made two objects each time.
// Planted: PlantMadeAlikeIsOne accepts the first three again, PlantMakerTimeless the last.
func TestTwoObjectsMadeAlikeAreTwo(t *testing.T) {
	const reg = `provides go reg {
    pub set L = host "*list.List"
    pub spec born(l ∈ L) (0..2^31)
    pub fn mk(n ∈ 0..9) (L) pure { host expr "func(n int) *list.List { l := list.New(); for range n { l.PushBack(n) }; return l }(${n})" import "container/list" }
    pub fn count(l ∈ L) (L) pure { host expr "func(l *list.List) *list.List { r := list.New(); r.PushBack(l.Len()); return r }(${l})" import "container/list" }
    pub fn made(l ∈ L) (r ∈ 0..2^31) pure ensure r == born(l) { host expr "${l}.Front().Value.(int)" }
    pub fn size(l ∈ L) (0..2^31) pure { host expr "${l}.Len()" }
    pub fn push(l ∈ L) () { host stmt "${l}.PushBack(1)" }
}
`
	compile := func(body string) error {
		t.Helper()
		_, err := genTree(t, map[string]string{"reg/go.oro": reg, "p.oro": "use reg\nuse go/fmt\nfn same(a ∈ Int, b ∈ Int) where a == b { ignore(fmt.Println(a, b)) }\nexport fn f(k ∈ 0..1) () {\n    " + body + "\n}\n"})
		return err
	}
	const (
		one     = "a = reg.mk(3)\n    b = reg.mk(3)\n    reg.push(a)\n    same(reg.size(a), reg.size(b))"
		written = "a = reg.mk(3)\n    reg.push(a)\n    same(reg.size(a), reg.size(reg.mk(3)))"
		joined  = "a = if k == 1 { reg.mk(3) } else { reg.mk(4) }\n    b = if k == 1 { reg.mk(3) } else { reg.mk(4) }\n    reg.push(a)\n    same(reg.size(a), reg.size(b))"
		grown   = "a = reg.mk(3)\n    c = reg.count(a)\n    reg.push(a)\n    d = reg.count(a)\n    same(reg.made(c), reg.made(d))"
	)
	refused := func(name, body string) {
		t.Helper()
		if err := compile(body); err == nil || !strings.Contains(err.Error(), "same requires") {
			t.Errorf("%s: two objects proven one: %v", name, err)
		}
	}
	refused("one of two is written", one)
	refused("made again after a write", written)
	refused("two conditionals alike", joined)
	refused("a spec of two copies, the list grown between", grown)
	for name, body := range map[string]string{
		"alike while neither is written": "a = reg.mk(3)\n    b = reg.mk(3)\n    same(reg.size(a), reg.size(b))",
		"another was written":            "c = reg.mk(1)\n    reg.push(c)\n    a = reg.mk(3)\n    b = reg.mk(3)\n    same(reg.size(a), reg.size(b))",
		"one object, asked twice":        "a = reg.mk(3)\n    reg.push(a)\n    same(reg.size(a), reg.size(a))",
		"a spec of one, written between": "a = reg.count(reg.mk(3))\n    x = reg.made(a)\n    reg.push(a)\n    same(x, reg.made(a))",
		"a spec of two copies of one":    "a = reg.mk(3)\n    c = reg.count(a)\n    d = reg.count(a)\n    same(reg.made(c), reg.made(d))",
	} {
		if err := compile(body); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantMadeAlikeIsOne = true
	for name, body := range map[string]string{"one": one, "written": written, "joined": joined} {
		if err := compile(body); err != nil {
			t.Errorf("PlantMadeAlikeIsOne, %s: refused still, the plant unseen: %v", name, err)
		}
	}
	ir.PlantMadeAlikeIsOne, ir.PlantMakerTimeless = false, true
	defer func() { ir.PlantMakerTimeless = false }()
	if err := compile(grown); err != nil {
		t.Errorf("PlantMakerTimeless: refused still, the plant unseen: %v", err)
	}
}
