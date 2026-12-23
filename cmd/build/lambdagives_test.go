package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A λ GIVES ITS HOST, AND WHAT ITS COUNT SAYS (assessment-2026-12-21b, item 2): its answer is an argument of the host, so os.Expand's λ
// answers "1" as a call would give it, by the target's axiom String ⊆ bytestring; and subtle.WithDataIndependentTiming's `calls 1` bounds
// what its λ writes, c := c + 7 once, so c + 1 is proven. With every language answer refused, and with the count unread, each is refused.
func TestWhatALambdaGivesItsHost(t *testing.T) {
	planted.Beside(t)
	const lit = `use go
use go/os as gos
use go/fmt

export fn main() { ignore(fmt.Println(gos.Expand("a=$a b=${b}", fn(k) { if go.` + "`" + `==` + "`" + `(k, "a") { "1" } else { "two" } }))) }
`
	const once = `use io
use go/crypto/subtle

export fn main() {
    var c := 0
    ignore(subtle.WithDataIndependentTiming(fn() { c := c + 7 }))
    io.print_int(c + 1)
}
`
	for _, c := range []struct{ what, src, want string }{{"a literal answered", lit, "a=1 b=two"}, {"a cell written once", once, "8"}} {
		if got, err := runOnMayFail(t, c.src, "go"); err != nil || got != c.want {
			t.Errorf("%s: %q, %v; want %q", c.what, got, err, c.want)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantAnswerNoArgument = true
	_, err := runOnMayFail(t, lit, "go")
	eval.PlantAnswerNoArgument = false
	if err == nil {
		t.Errorf("with every language answer refused, the literal was answered")
	}
	ir.PlantCallsCountIgnored = true
	_, err = runOnMayFail(t, once, "go")
	ir.PlantCallsCountIgnored = false
	if err == nil {
		t.Errorf("with the count unread, c + 1 was proven")
	}
}
