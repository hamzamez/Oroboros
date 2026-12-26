package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// A RESULT HOLDS A RESULT, and the inner one is owed where there is one: in the arm of 'ok it is used or the program is refused, by its name or by `_`; the arm of 'err has none, and was asked for it.
func TestAResultHoldsAResult(t *testing.T) {
	src := func(arms string) map[string]string {
		return map[string]string{"p.oro": `use result
fn g(n ∈ 0..9) (result.Result(Int, Int)) { if n > 3 { result.'ok(n) } else { result.'err(n) } }
fn twice(n ∈ 0..9) (result.Result(result.Result(Int, Int), Int)) { if n > 5 { result.'ok(g(n)) } else { result.'err(n) } }
fn value(r ∈ result.Result(Int, Int)) (Int) { case r { result.'ok(v) -> v; result.'err(e) -> e } }
export fn f(n ∈ 0..9) (Int) { case twice(n) { ` + arms + ` } }
`}
	}
	const taken = "result.'err(e) -> e; result.'ok(inner) -> value(inner)"
	for _, c := range []struct {
		arms string
		ok   bool
	}{
		{taken, true},
		{"result.'ok(inner) -> value(inner); result.'err(e) -> e", true},
		{"result.'ok(inner) -> value(inner); _ -> 0", true},
		{"result.'err(e) -> e; result.'ok(inner) -> { ignore(inner); 0 }", true},
		{"result.'err(e) -> e; result.'ok(inner) -> 0", false},
		{"result.'ok(inner) -> 0; result.'err(e) -> e", false},
		{"result.'err(e) -> e; _ -> 0", false},
		{"result.'err(e) -> e; result.'ok(inner) -> if n > 7 { value(inner) } else { 0 }", false},
	} {
		if _, err := surfaceGen(t, "go", src(c.arms)); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.arms, err, c.ok)
		}
	}
	planting(t, []*bool{&eval.PlantPayloadEverywhere}, func() {
		if _, err := surfaceGen(t, "go", src(taken)); err == nil {
			t.Error("with a payload asked of every arm the program is accepted, so this test sees nothing")
		}
	})
}
