package gen

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// A PLACE A KEPT FUNCTION TOUCHES IS ONE FOR EACH RUN OF WHAT BINDS IT (ADR 0133, 0205): the host keeps the function, and the
// places it reads and writes become static slots, one for the whole run. A `var` bound in the body of a function the host
// keeps is a fresh cell at each of its calls, so no one slot can stand for it: a listener that made `var n` and gave it to
// another listener at each click shared one slot among all the inner listeners, every click resetting it, a wrong answer the
// old compiler had refused and the evaluator compiled (found when step 5(e1) unpinned kept_test's refusals). A definition's
// `var` is staged at each call, each its own slot (ADR 0205's gain, the book's no-page), and stays.
func TestAKeptPlaceIsOnePerRun(t *testing.T) {
	const head = "use browser\nuse browser/document\nuse browser/Node\nuse browser/EventTarget\n\n" +
		"fn up(n ∈ 0..1000 inout) () { x = n; if x < 1000 { n := x + 1 } else { () } }\n" +
		"fn show(n ∈ 0..1000) () {\n    case document.getElementById(\"count\") {\n        'none -> ()\n" +
		"        'some(e) -> Node.set_textContent(e, decimal(n))\n    }\n}\n"
	on := func(body string) string {
		return "    case document.getElementById(\"up\") {\n        'none -> ()\n" +
			"        'some(b) -> EventTarget.addEventListener(b, \"click\", fn(e) { " + body + " })\n    }\n"
	}
	const says = "a `var` of a scope that runs more than once"
	nested := head + "export fn main() {\n" + on("\nvar n := 0\n"+on("up(n); show(n)")) + "}\n"
	inLoop := head + "export fn main() {\n  loop i = 0 {\n    i < 2 -> again(i + 1)\n    else -> {\n      var n := 0\n" +
		on("up(n); show(n)") + "    }\n  }\n}\n"
	// a `var` around a jump (ADR 0205 item 4, the book's finding 314): refused by this rule and its reason, where the reader
	// had refused every `var` before a jump as "local state around a jump"
	aroundJump := head + "export fn main() {\n  loop i = 0 {\n    i < 2 -> {\n      var n := 0\n" +
		on("up(n); show(n)") + "      again(i + 1)\n    }\n    else -> ()\n  }\n}\n"
	perCall := head + "fn make() () {\n  var n := 0\n" + on("up(n); show(n)") + "}\nexport fn main() { make(); make() }\n"
	for what, src := range map[string]string{"a listener's own var, kept by another": nested, "a loop's var": inLoop, "a var around a jump": aroundJump} {
		if _, err := surfaceGen(t, "browser", map[string]string{"p.oro": src}); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: want it refused, %q, got %v", what, says, err)
		}
	}
	if _, err := surfaceGen(t, "browser", map[string]string{"p.oro": perCall}); err != nil {
		t.Errorf("a definition's var, staged at each call: %v", err)
	}
	eval.PlantKeptPlaceAnywhere = true
	_, err := surfaceGen(t, "browser", map[string]string{"p.oro": nested})
	eval.PlantKeptPlaceAnywhere = false
	if err != nil {
		t.Errorf("PlantKeptPlaceAnywhere: still refused, so this test cannot see the rule: %v", err)
	}
}

// AND A RUN IS MAIN'S: a function exported to other code runs at each of its calls, so the function the host keeps from one run would find the next run's state in
// the one place (kept-research §3). A `var` it does not give the host is its own as ever. Planted: PlantKeptOfAnyExport.
func TestAKeptPlaceIsMains(t *testing.T) {
	planted.Beside(t)
	const head = "use go/flag\nfn more(n ∈ 0..1000 inout) (Option(error)) { x = n; if x < 900 { n := x + 1; 'none } else { 'none } }\n"
	const body = "() (Int) {\n    var n := 0\n    flag.Func(\"a\", \"\", fn(s) { more(n) })\n    flag.Parse()\n    n\n}\n"
	const says = "which other code may call more than once"
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": head + "export fn setup" + body}); err == nil || !strings.Contains(err.Error(), says) {
		t.Errorf("an exported function's place: want it refused, %q, got %v", says, err)
	}
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": head + "export fn main" + body}); err != nil {
		t.Errorf("main's: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantKeptOfAnyExport = true
	defer func() { eval.PlantKeptOfAnyExport = false }()
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": head + "export fn setup" + body}); err != nil {
		t.Errorf("PlantKeptOfAnyExport: still refused, so this test cannot see the rule: %v", err)
	}
}
