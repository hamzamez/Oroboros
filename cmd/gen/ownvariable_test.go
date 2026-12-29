package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A PARAMETER NAMED AS A QUANTIFIER'S VARIABLE IS (eval/lemma.go, ownVariable): the compiler calls a ∀'s variable x1, and `∀ k ∈ 0..3 : k < x1` in a function of the logic whose parameter is x1 was ∀ x1 : x1 < x1. So f(4) == 0
// was proven, and f(4) is 1. The same of what a host's function says of itself.
func TestAParameterNamedAsAQuantifiersVariable(t *testing.T) {
	planted.Beside(t)
	const f = "fn f(NAME ∈ Nat) (Int) { if NAME == 0 { 0 } else if (∀ k ∈ 0..3 : k < NAME) { 1 } else { f(NAME - 1) } }\n"
	const h = "provides go held {\n    pub fn far(NAME ∈ 0..9) (r ∈ 0..1) pure ensure (∀ k ∈ 0..3 : k < NAME) || r == 0 { host expr \"far(${NAME})\" }\n}\n"
	of := func(src, name string) string { return strings.ReplaceAll(src, "NAME", name) }
	host := func(name, claim string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": "use held\nexport fn g() (Int) { assert " + claim + "; held.far(5) }\n", "held/go.oro": of(h, name)})
		return err
	}
	for _, name := range []string{"n", "x1", "x2"} {
		logicAsk(t, []logicCase{
			{"true of " + name, of(f, name) + "export fn g() (Int) { assert f(4) == 1; 1 }", ""},
			{"false of " + name, of(f, name) + "export fn g() (Int) { assert f(4) == 0; 1 }", "is false: f(4) == 0"},
			{"where it does not fall, by its name", strings.Replace(of(f, name), "if "+name+" == 0 { 0 } else ", "", 1) + "export fn g() (Int) { 1 }", "where " + name + " does not fall to a smaller one of its set: (" + name + " - 1) < " + name},
		})
		if err := host(name, "held.far(2) == 0"); err != nil {
			t.Errorf("%s: the host says so: %v", name, err)
		}
		if err := host(name, "held.far(5) == 0"); err == nil {
			t.Errorf("%s: the host does not say so", name)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantParameterCaptured = true
	defer func() { eval.PlantParameterCaptured = false }()
	if err := logicGen(t, of(f, "x1")+"export fn g() (Int) { assert f(4) == 0; 1 }"); err != nil {
		t.Errorf("with the fault the false claim passes, so the test can see it: %v", err)
	}
	if err := host("x1", "held.far(5) == 0"); err != nil {
		t.Errorf("with the fault the host's false claim passes, so the test can see it: %v", err)
	}
}
