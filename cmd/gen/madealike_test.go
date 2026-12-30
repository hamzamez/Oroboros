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
// A claim that asks of what a call would give names it as the same call's value is named: a guard on `size(count(l))` is the fact the next call's `where` asks for, and none once l is written.
// Planted: PlantMadeAlikeIsOne accepts the first three again, PlantMakerTimeless the last; PlantAskedWithoutState refuses the claim of a call given nothing.
func TestTwoObjectsMadeAlikeAreTwo(t *testing.T) {
	planted.Beside(t)
	const reg = `provides go reg {
    pub set L = host "*list.List"
    pub fn born(l ∈ L) (0..2^31)
    pub fn mk(n ∈ 0..9) (L) pure { host expr "func(n int) *list.List { l := list.New(); for range n { l.PushBack(n) }; return l }(${n})" import "container/list" }
    pub fn count(l ∈ L) (L) pure { host expr "func(l *list.List) *list.List { r := list.New(); r.PushBack(l.Len()); return r }(${l})" import "container/list" }
    pub fn made(l ∈ L) (r ∈ 0..2^31) pure ensure r == born(l) { host expr "${l}.Front().Value.(int)" }
    pub fn size(l ∈ L) (0..2^31) pure { host expr "${l}.Len()" }
    pub fn all() (L) pure { host expr "all" import "container/list" }
    pub fn one(l ∈ L) () where reg.size(reg.count(l)) == 1 { host stmt "${l}.Init()" }
    pub fn whole() () where reg.size(reg.all()) == 1 { host stmt "all.Init()" }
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
	refused := func(name, body string, says ...string) {
		t.Helper()
		if err := compile(body); err == nil || !strings.Contains(err.Error(), append(says, "same requires")[0]) {
			t.Errorf("%s: two objects proven one: %v", name, err)
		}
	}
	refused("one of two is written", one)
	refused("made again after a write", written)
	refused("two conditionals alike", joined)
	refused("a spec of two copies, the list grown between", grown)
	refused("a claim of what a call gives, its argument written since", "a = reg.mk(3)\n    if reg.size(reg.count(a)) == 1 { reg.push(a); reg.one(a) } else { () }", "reg.one requires")
	refused("a claim of what a call given nothing gives, written since", "if reg.size(reg.all()) == 1 { reg.push(reg.all()); reg.whole() } else { () }", "reg.whole requires")
	for name, body := range map[string]string{
		"alike while neither is written":  "a = reg.mk(3)\n    b = reg.mk(3)\n    same(reg.size(a), reg.size(b))",
		"another was written":             "c = reg.mk(1)\n    reg.push(c)\n    a = reg.mk(3)\n    b = reg.mk(3)\n    same(reg.size(a), reg.size(b))",
		"one object, asked twice":         "a = reg.mk(3)\n    reg.push(a)\n    same(reg.size(a), reg.size(a))",
		"a spec of one, written between":  "a = reg.count(reg.mk(3))\n    x = reg.made(a)\n    reg.push(a)\n    same(x, reg.made(a))",
		"a claim of what a call gives":    "a = reg.mk(3)\n    if reg.size(reg.count(a)) == 1 { reg.one(a) } else { () }",
		"of a call that is given nothing": "if reg.size(reg.all()) == 1 { reg.whole() } else { () }",
		"a spec of two copies of one":     "a = reg.mk(3)\n    c = reg.count(a)\n    d = reg.count(a)\n    same(reg.made(c), reg.made(d))",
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
	ir.PlantMadeAlikeIsOne = false
	ir.PlantAskedWithoutState = true
	if err := compile("if reg.size(reg.all()) == 1 { reg.push(reg.all()); reg.whole() } else { () }"); err == nil || compile("if reg.size(reg.all()) == 1 { reg.whole() } else { () }") == nil {
		t.Errorf("PlantAskedWithoutState: a claim of a call given nothing is met still, the plant unseen")
	}
	ir.PlantAskedWithoutState = false
	ir.PlantMakerTimeless = true
	defer func() { ir.PlantMakerTimeless = false }()
	if err := compile(grown); err != nil {
		t.Errorf("PlantMakerTimeless: refused still, the plant unseen: %v", err)
	}
}

// A CLAIM OVER A TABLE IS OF WHEN IT IS READ (ir/prove.go, worded): a quantified claim is known by its words, and a call written in it that gives the host's own object says another thing once that object has changed, in the same words. What
// `grow` had promised of every element was known still after `clear` (setofvalues-2026-12-30).
func TestAClaimOverATableIsOfWhenItIsRead(t *testing.T) {
	planted.Beside(t)
	const reg = `provides go reg {
    pub set L = host "*list.List"
    pub fn size(l ∈ L) (0..2^31) pure { host expr "${l}.Len()" }
    pub fn all() (L) pure { host expr "all" import "container/list" }
    pub fn grow(t ∈ Array(Int)) () ensure t' == t && (∀ i ∈ 0..len(t) - 1 : t[i] <= reg.size(reg.all())) { host stmt "grow(${t})" }
    pub fn whole(t ∈ Array(Int)) () where (∀ i ∈ 0..len(t) - 1 : t[i] <= reg.size(reg.all())) ensure t' == t { host stmt "whole(${t})" }
    pub fn clear() () { host stmt "all.Init()" }
}
`
	compile := func(body string) error {
		_, err := genTree(t, map[string]string{"reg/go.oro": reg, "p.oro": "use reg\nexport fn f(t ∈ Array(Int)) () { " + body + " }\n"})
		return err
	}
	if err := compile("reg.grow(t); reg.whole(t)"); err != nil {
		t.Errorf("nothing changed between: %v", err)
	}
	const emptied = "reg.grow(t); reg.clear(); reg.whole(t)"
	if err := compile(emptied); err == nil || !strings.Contains(err.Error(), "reg.whole requires") {
		t.Errorf("the host's list emptied between: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantWordsTimeless = true
	err := compile(emptied)
	ir.PlantWordsTimeless = false
	if err != nil {
		t.Errorf("PlantWordsTimeless: refused still, the plant unseen: %v", err)
	}
}
