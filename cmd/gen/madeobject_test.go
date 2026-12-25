package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// AN OBJECT NAMED BY WHAT MADE IT HAS ITS STATE TOO (madeobject-2026-12-22, found declaring flag.CommandLine). The logic names an object with the state it is read in (ADR 0256, 0261), and did so of one named by its value alone. One named by
// what gave it, a pure call or a table's element, had the call's name whatever changed it since: `count(c) == 0` was read before `fill(c)` and proven after it, and the program printed 2 where its function claims 0.
// Planted: PlantMadeObjectTimeless, each of the four accepted again.
func TestAnObjectNamedByWhatMadeItHasItsState(t *testing.T) {
	planted.Beside(t)
	const reg = `provides go reg {
    pub set Set = host "*flag.FlagSet"
    pub fn all() (Set) pure { host expr "flag.CommandLine" import "flag" }
    pub fn one(n ∈ 0..1) (Set) { host expr "flag.NewFlagSet(\"t\", flag.ErrorHandling(${n}))" import "flag" }
    pub fn look(s ∈ Set, n ∈ 0..9) (Set) pure { host expr "func(s *flag.FlagSet, n int) *flag.FlagSet { return s }(${s}, ${n})" import "flag" }
    pub fn these(s ∈ Set) (r ∈ Array(Set)) pure ensure len(r) == 1 && r ↦ _ { host expr "[]*flag.FlagSet{${s}}" import "flag" }
    pub fn count(s ∈ Set) (0..2^31) pure { host expr "${s}.NArg()" import "flag" }
    pub fn fill(s ∈ Set) () { host stmt "_ = ${s}.Parse([]string{\"a\", \"b\"})" import "flag" }
}
`
	compile := func(body string) error {
		t.Helper()
		_, err := genTree(t, map[string]string{"reg/go.oro": reg, "p.oro": "use reg\nuse go/fmt\nfn zero(n ∈ Int) where n == 0 { ignore(fmt.Println(n)) }\nexport fn main() {\n    " + body + "\n}\n"})
		return err
	}
	wrong := map[string]string{
		"a call of nothing":        "c = reg.all()\n    if reg.count(c) == 0 { reg.fill(c); zero(reg.count(c)) } else { () }",
		"the call written again":   "if reg.count(reg.all()) == 0 { reg.fill(reg.all()); zero(reg.count(reg.all())) } else { () }",
		"a call of what is filled": "s = reg.one(0)\n    c = reg.look(s, 3)\n    if reg.count(c) == 0 { reg.fill(s); zero(reg.count(c)) } else { () }",
		"a table's element":        "s = reg.one(0)\n    t = reg.these(s)\n    if reg.count(t[0]) == 0 { reg.fill(s); zero(reg.count(t[0])) } else { () }",
	}
	for name, body := range wrong {
		if err := compile(body); err == nil || !strings.Contains(err.Error(), "zero requires") {
			t.Errorf("%s: read before what filled it and proven after: %v", name, err)
		}
	}
	for name, body := range map[string]string{
		"nothing between":             "c = reg.all()\n    if reg.count(c) == 0 { zero(reg.count(c)) } else { () }",
		"asked after it, by its name": "c = reg.all()\n    reg.fill(c)\n    if reg.count(c) == 0 { zero(reg.count(c)) } else { () }",
	} {
		if err := compile(body); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	// The price of TestTwoObjectsMadeAlikeAreTwo: this call gives one object however often it is written, and nothing in its declaration says so, so after a write the call written again is another's. The program names it once.
	if err := compile("c = reg.all()\n    reg.fill(c)\n    if reg.count(c) == 0 { zero(reg.count(reg.all())) } else { () }"); err == nil {
		t.Errorf("the call written again after a write is the object written: true of this host, and not said by its declaration")
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantElementsGiven = true
	if err := compile(wrong["a table's element"]); err != nil {
		t.Errorf("PlantElementsGiven: refused still, the plant unseen: %v", err)
	}
	ir.PlantElementsGiven = false
	ir.PlantMadeObjectTimeless = true
	defer func() { ir.PlantMadeObjectTimeless = false }()
	for name, body := range wrong {
		if err := compile(body); err != nil {
			t.Errorf("PlantMadeObjectTimeless, %s: refused still, the plant unseen: %v", name, err)
		}
	}
}
