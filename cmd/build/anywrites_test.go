package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE GIVEN AT `Any` IS THE TABLE (ADR 0191): a call that is not pure and does not say it is left as it was may write it, whatever set the parameter is of. In a page
// `Array.pop(ns)` of a finished table compiled, `len(ns)` after it was believed, and the entry past the end was read (wrong-answers.md). The declaration that says it is taken.
func TestATableGivenAtAnyMayBeWritten(t *testing.T) {
	planted.Beside(t)
	const frag = hxHead + `
    pub fn first(x ∈ go.Value) () { host stmt "func(v any) { v.([]string)[0] = \"z\" }(${x})" }
    pub fn firsts(x ∈ Array(go.Value)) () variadic { host stmt "func(v ...any) { v[0].([]string)[0] = \"z\" }(${x}...)" }
    pub fn seen(x ∈ go.Value) () ensure x' == x { host stmt "func(v any) {}(${x})" }
    pub fn seens(x ∈ Array(go.Value)) () variadic ensure x' == x { host stmt "func(v ...any) {}(${x}...)" }
}
`
	src := func(call string) string {
		return "use go/strings\nuse hx\nuse go/fmt\nexport fn main() {\n    a = strings.Fields(\"a b\")\n    hx." + call + "\n    if 0 < len(a) { fmt.Println(a[0]) }\n}\n"
	}
	askedHost(t, frag, src("seen(a)"), "a", nil)
	askedHost(t, frag, src("seens(a, 1)"), "a", nil)
	refused := func() {
		t.Helper()
		for call, want := range map[string]string{"first(a)": "argument 1 of hx.first is a table the call may write", "firsts(a, 1)": "argument 1 of hx.firsts is a table the call may write"} {
			if err := genWith(t, frag, src(call)); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s: %v", call, err)
			}
		}
	}
	refused()
	if !planted.Due(t) {
		return
	}
	emit.PlantAnyWritesNothing = true
	defer func() { emit.PlantAnyWritesNothing = false }()
	askedHost(t, frag, src("first(a)"), "z", nil) // it wrote a finished table
}
