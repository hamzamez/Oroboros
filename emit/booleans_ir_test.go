package emit_test

import (
	"strings"
	"testing"
)

// `and`, `or` and `not` are reader sugar over `if` (ADR 0017), and each backend
// must put the HOST's operator back. Emitting the conditional would be lowering
// further than the target requires — the objection that kept them primitives in
// ADR 0012, and the reason the recogniser exists.
func TestConnectiveEmitsHostOperator(t *testing.T) {
	// exports stating their sets (ADR 0206), the words', compiled by the compiler that ships (staged_ir_test.go)
	const head = "export fn t(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1) (Bool) "
	for _, c := range []struct{ src, want string }{
		{head + "{ go.`<`(a, b) && go.`<`(b, 9) }", "&&"},
		{head + "{ go.`<`(a, b) || go.`<`(b, 9) }", "||"},
		{head + "{ !go.`<`(a, b) }", "!"},
	} {
		code, err := compiledCode(t, "go", "use go\n"+c.src+"\n")
		if err != nil {
			t.Fatalf("%s: %v", c.src, err)
		}
		if !strings.Contains(code, c.want) {
			t.Errorf("%s did not emit %q:\n%s", c.src, c.want, code)
		}
		if strings.Contains(code, "if ") {
			t.Errorf("%s lowered to a conditional:\n%s", c.src, code)
		}
	}
}
