package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir/js"
	"github.com/hamzamez/oroboros/planted"
)

// A LIST GIVEN AT A CALL IS THE CALL'S ARGUMENTS on JavaScript as on Go (ADR 0046 item 5): `console.log("a", n)`, and no table made to be spread. One that is a value of its own is spread.
func TestAListIsTheCallsArguments(t *testing.T) {
	planted.Beside(t)
	text := func(body string) string {
		t.Helper()
		out, err := surfaceGen(t, "browser", map[string]string{"p.oro": "use js/console\nuse js/Array\nuse js\nexport fn f(n ∈ 0..100, s ∈ String) () { " + body + " }"})
		if err != nil {
			t.Fatalf("%s: %v", body, err)
		}
		return out
	}
	for body, want := range map[string]string{
		`console.log()`: "console.log();", `console.log(s)`: "console.log(v1);", `console.log("a", n, 2.5, s)`: `console.log("a", v0, 2.5, v1);`, `console.time()`: "console.time();",
		`console.log(5, 6)`: "console.log(5, 6);", "a = js.Array(0); console.log(Array.push(a, 5))": "console.log(v3);",
		`xs = array { s ++ "c" : _ ∈ 0..n }; console.log(xs...)`: "console.log(...v",
	} {
		if out := text(body); !strings.Contains(out, want) {
			t.Errorf("%s: no %s in\n%s", body, want, out)
		}
	}
	// and in a claim, a symbol of them: what the arms of a test say of the one call
	inClaim := func() error {
		_, err := surfaceGen(t, "browser", map[string]string{"p.oro": `use js
use js/Math
fn least(x ∈ js.number, y ∈ js.number) (0..9) { z = Math.min(x, y); if js.safe(z) { n = js.word_of(z); if n < 0 { 0 } else if n > 9 { 9 } else { n } } else { 0 } }
fn all(s ∈ Array(js.number)) (Array(0..9)) { array { least(s[k], 1.0) : k ∈ 0..len(s) - 1 } }
export fn f(s ∈ Array(js.number)) (Array(0..9)) { all(s) }
`})
		return err
	}
	if err := inClaim(); err != nil {
		t.Errorf("a list in a claim: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantListIsATable = true
	if err := inClaim(); err == nil {
		t.Error("planted, a list in a claim is a table, and nothing is asked of it")
	}
	eval.PlantListIsATable = false
	js.PlantListSpread = true
	defer func() { js.PlantListSpread = false }()
	if out := text(`console.log("a", n)`); !strings.Contains(out, "...") {
		t.Errorf("planted, no list is spread in\n%s", out)
	}
}
