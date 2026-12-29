package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TWO TEXTS WRITTEN OUT ARE ONE OR ARE NOT, in a claim as in a computation: `f("gc")` under `where s == "gc"` was refused, since the prover has no rule of texts but that a thing is itself.
func TestTwoTextsWrittenOutAreCompared(t *testing.T) {
	planted.Beside(t)
	is := func(where, call string) string {
		return "fn f(s ∈ String) (r ∈ Bool) where " + where + " { true }\nexport fn g(s ∈ String) (Bool) { " + call + " }\n"
	}
	same, apart := is(`s == "gc"`, `f("gc")`), is(`s != "gc"`, `f("gd")`)
	logicAsk(t, []logicCase{
		{"one text", same, ""},
		{"two", apart, ""},
		{"another than is asked", is(`s == "gc"`, `f("gd")`), "is false"},
		{"the one that is not to be", is(`s != "gc"`, `f("gc")`), "is false"},
		{"any", is(`s == "gc"`, `f(s)`), "does not follow here"},
		{"a guard's", is(`s == "gc"`, `if s == "gc" { f(s) } else { false }`), ""},
		{"another guard's", is(`s == "gc"`, `if s == "g" { f(s) } else { false }`), "is false"},
	})
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&eval.PlantTextsUncompared, &ir.PlantTextsNamed}, func() { // either decides it
		for _, src := range []string{same, apart} {
			if err := logicGen(t, src); err == nil || !strings.Contains(err.Error(), "does not follow here") {
				t.Errorf("with no rule of two texts: want it does not follow, got %v", err)
			}
		}
	})
}
