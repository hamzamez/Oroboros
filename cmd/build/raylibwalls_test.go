package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION C CALLS MAY ANSWER NOTHING, C's `void (*)(int, int, LPARAM)` (the raylib session's wall 39): gdi32's LineDDA calls one at each point of a line but its last, and nothing is drawn.
func TestACallbackThatAnswersNothing(t *testing.T) {
	planted.Beside(t)
	const held = `provides TARGET held {
    pub set Point = fn(x ∈ -2^31..2^31-1, y ∈ -2^31..2^31-1) () ordered
    repr Point c(x, y, ctx) stdcall
    pub fn line(x ∈ -2^31..2^31-1, y ∈ -2^31..2^31-1, a ∈ -2^31..2^31-1, b ∈ -2^31..2^31-1, f ∈ Point) (r ∈ -2^31..2^31-1) ensure f' ↦ _ {
        host expr call LineDDA(x, y, a, b, f, ctx(f)) stdcall lib "gdi32"
    }
}
`
	const src = `use held
use win/print
export fn main() {
    var n := 0
    var s := 0
    ok = held.line(1, 1, 6, 6, fn(x, y) { n := (n + 1) mod 1000; s := (s + 10 * x + y) mod 1000 })
    print.print_int(ok)
    print.print_int(n)
    print.print_int(s)
}
`
	on := func(target string) string {
		return strings.Join(strings.Fields(ownedRun(t, target, src, strings.ReplaceAll(held, "TARGET", target))), " ")
	}
	const want = "1 5 165" // 11, 22, 33, 44, 55
	for _, target := range []string{"windows", "windows32"} {
		if got := on(target); got != want {
			t.Errorf("%s: %s", target, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantCallbackAnswersSomething = true
	if got := on("windows"); got == want {
		t.Error("PlantCallbackAnswersSomething: it is given all the same")
	}
	ir.PlantCallbackAnswersSomething = false
}

// A MODULE OF A TARGET DEFINES A SET ONCE (the raylib session's wall 45): of two, the last was taken and nobody was told.
func TestASetIsDefinedOnce(t *testing.T) {
	planted.Beside(t)
	const held = "provides windows held {\n    pub set Few = 0..9\n    pub set Few = 0..99\n    pub fn same(x ∈ Few) (Int) { x }\n}\n"
	const src = "use held\nuse win/print\nexport fn main() { print.print_int(held.same(50)) }\n"
	if got := ownedRun(t, "windows", src, held); !strings.Contains(got, "line 3: set Few is defined twice in one module") {
		t.Errorf("two sets of one name: %s", got)
	}
	if got := ownedRun(t, "windows", src, strings.Replace(held, "    pub set Few = 0..9\n", "", 1)); got != "50" {
		t.Errorf("one: %s", got)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantHostSetTwice = true
	if got := ownedRun(t, "windows", src, held); got != "50" {
		t.Errorf("PlantHostSetTwice: %s", got)
	}
	core.PlantHostSetTwice = false
}
