package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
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
		{"another guard's", is(`s == "gc"`, `if s == "g" { f(s) } else { false }`), "does not follow here"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &eval.PlantTextsUncompared, "one text", same, "does not follow here")
	logicPlanted(t, &eval.PlantTextsUncompared, "two", apart, "does not follow here")
}
