package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A LIBRARY'S OWN FUNCTION TAKES A CELL OF ITS SET (raylib's wall 56): written in a target's part, `inout` a set named by its module, its header was read with the program's names, where `Pair` is none, and the compile ended "a claim was asked of nobody".
// The set is asked of what the cell holds, a field, a range and a table's elements each.
func TestALibrarysOwnFunctionTakesACellOfItsSet(t *testing.T) {
	planted.Beside(t)
	const reg = `provides go reg {
    pub set Small = 0..9
    pub set Pair = record { a ∈ Small, b ∈ 0..9 }
    pub set List = Array(Small)
    pub fn first(p ∈ Pair inout) (r ∈ 0..9) { p.a }
    pub fn three(x ∈ Small inout) () { x := 3 }
    pub fn seven(t ∈ List inout) () where len(t) > 0 { t[0] := 7 }
}`
	ask := func(t *testing.T, body string) string {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": "use reg\nexport fn f(n ∈ 0..99) (r ∈ Int) {\n" + body + "\n}", "reg/go.oro": reg})
		return errText(err)
	}
	cases := []struct{ what, body, says string }{
		{"a record", "var p := record { a : n mod 10, b : 3 }\nreg.first(p)", ""},
		{"a field outside", "var p := record { a : n, b : 3 }\nreg.first(p)", "reg.first's parameter p"},
		{"a number", "var x := n mod 10\nreg.three(x)\nx", ""},
		{"a number outside", "var x := n\nreg.three(x)\nx", "reg.three's parameter x"},
		{"a table", "var t := array { n mod 10, 3 }\nreg.seven(t)\nt[1]", ""},
		{"an element outside", "var t := array { n, 3 }\nreg.seven(t)\nt[1]", "reg.seven's parameter t"},
	}
	for _, c := range cases {
		if got := ask(t, c.body); c.says == "" && got != "no refusal" || !strings.Contains(got, c.says) {
			t.Errorf("%s: want %q, got %s", c.what, c.says, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&eval.PlantCellInNoModule}, func() {
		if got := ask(t, cases[0].body); !strings.Contains(got, askedOfNobody) {
			t.Errorf("eval.PlantCellInNoModule: with the set read by the program's names: want a claim asked of nobody, got %s", got)
		}
	})
}
