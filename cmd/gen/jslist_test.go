package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir/js"
	"github.com/hamzamez/oroboros/planted"
)

// A LIST GIVEN AT A CALL IS THE CALL'S ARGUMENTS on JavaScript as on Go (ADR 0046 item 5): `console.log("a", n)`, and no table made to be spread. One that is a value of its own is spread.
func TestAListIsTheCallsArguments(t *testing.T) {
	planted.Beside(t)
	text := func(body string) string {
		t.Helper()
		out, err := surfaceGen(t, "browser", map[string]string{"p.oro": "use js/console\nuse js\nexport fn f(n ∈ 0..100, s ∈ String) () { " + body + " }"})
		if err != nil {
			t.Fatalf("%s: %v", body, err)
		}
		return out
	}
	for body, want := range map[string]string{
		`console.log()`: "console.log();", `console.log(s)`: "console.log(v1);", `console.log("a", n, 2.5, s)`: `console.log("a", v0, 2.5, v1);`, `console.time()`: "console.time();",
		`xs = array { s ++ "c" : _ ∈ 0..n }; console.log(xs...)`: "console.log(...v",
	} {
		if out := text(body); !strings.Contains(out, want) {
			t.Errorf("%s: no %s in\n%s", body, want, out)
		}
	}
	if !planted.Due(t) {
		return
	}
	js.PlantListSpread = true
	defer func() { js.PlantListSpread = false }()
	if out := text(`console.log("a", n)`); !strings.Contains(out, "...") {
		t.Errorf("planted, no list is spread in\n%s", out)
	}
}
