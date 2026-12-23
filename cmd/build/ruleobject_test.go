package build

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE'S RULE THAT ASKS A HOST'S OBJECT IS MADE WHERE IT IS WRITTEN (ruleobject-2026-12-22), found asking each reader of `pure` whether it means "does nothing" or "always the same". A rule is staged where the table is read, which is right
// of what never changes; a pure call of an object answers of it as it is (ADR 0256), so `t = array { size(l) + k : … }; push(l); t[0]` gave the size after the push. Through a definition, in a loop, and out of the definition that made it, the same.
// `far` is given its list back, `l' ↦ _`, and asks it all the same. Planted: PlantRuleReadsObjectLate.
func TestARuleReadsAnObjectWhereItIsWritten(t *testing.T) {
	planted.Beside(t)
	const hx = `provides go hx {
    pub set L = host "*list.List"
    pub fn mk(n ∈ 0..9) (L) pure { host expr "func(n int) *list.List { l := list.New(); for range n { l.PushBack(n) }; return l }(${n})" import "container/list" }
    pub fn size(l ∈ L) (0..2^31) pure { host expr "${l}.Len()" }
    pub fn far(l ∈ L) (0..2^31) pure ensure l' ↦ _ { host expr "${l}.Len()" }
    pub fn push(l ∈ L) () { host stmt "${l}.PushBack(1)" }
}
`
	const made = "t = array { hx.size(l) + k : k ∈ 0..3 }; hx.push(l); "
	cases := []struct{ name, body, want string }{
		{"a rule", made + "10 * t[0] + t[2]", "35"},
		{"through a definition", "t = array { twice(l) + k : k ∈ 0..3 }; hx.push(l); t[0]", "6"},
		{"read in a loop that changes it", made + "loop i = 0, s = 0 { i >= 4 -> s; else -> { hx.push(l); again(i + 1, s + t[i]) } }", "18"},
		{"made in a definition that changes it", "t = grown(l); t[0]", "3"},
		{"of a list given back", "t = array { hx.far(l) + k : k ∈ 0..3 }; hx.push(l); t[0]", "3"},
		{"by a function held, which asks when it is called", "g = fn(k) { hx.size(l) + k }; t = array { g(k) : k ∈ 0..3 }; hx.push(l); 10 * t[0] + g(0)", "34"},
	}
	var b strings.Builder
	b.WriteString("use hx\nuse io\nfn twice(l ∈ hx.L) (Int) { 2 * hx.size(l) }\nfn grown(l ∈ hx.L) (Array(Int)) { " + made + "t }\n")
	var calls, want []string
	for i, c := range cases {
		fmt.Fprintf(&b, "fn f%d(l ∈ hx.L) (Int) { %s }\n", i, c.body)
		calls, want = append(calls, fmt.Sprintf("io.print_int(f%d(hx.mk(3)))", i)), append(want, c.want)
	}
	b.WriteString("export fn main() { " + strings.Join(calls, "; ") + "; 0 }\n")
	if out, err := runWith(t, hx, b.String()); err != nil || out != strings.Join(want, " ") {
		t.Errorf("%s, %v; want %s", out, err, strings.Join(want, " "))
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRuleReadsObjectLate = true
	defer func() { eval.PlantRuleReadsObjectLate = false }()
	out, err := runWith(t, hx, b.String())
	if err != nil {
		t.Fatal(err)
	}
	for i, x := range strings.Fields(out) {
		if i < len(want) && x == want[i] {
			t.Errorf("PlantRuleReadsObjectLate, %s: %s still, the plant unseen", cases[i].name, x)
		}
	}
}
