//go:build windows

package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A DECLARATION PROMISES OF AN OBJECT LEFT THROUGH A POINTER is known as it is of one answered, and where the object may not be there, of it where it is.
func TestAPromiseOfWhatIsLeft(t *testing.T) {
	planted.Beside(t)
	const c = `
#define OUT __declspec(dllexport)
typedef struct { unsigned w; } Box;
static Box b;
OUT int both(unsigned w, Box **p) { b.w = w; *p = &b; return 7; }
OUT int maybe(unsigned w, Box **p) { b.w = w; *p = w == 9 ? 0 : &b; return 8; }
OUT unsigned char at(Box *p, unsigned x) { return (unsigned char)(100 + x + p->w); }
`
	const held = `provides TARGET held {
    set I = -2^31..2^31-1
    set U = 0..2^32-1
    pub set Box = host "BOX__*"
    pub fn wide(b ∈ Box) (U)
    pub fn both(w ∈ U) (b ∈ Box, r ∈ I) ensure wide(b) == w { host expr call both(w, &b) lib "cfloat" }
    pub fn maybe(w ∈ U) (b ∈ Option(Box), r ∈ I) ensure wide(b) == w { host expr call maybe(w, &b) lib "cfloat" }
    pub fn at(b ∈ Box, x ∈ U) (0..255) where x < wide(b) { host expr call at(b, x) lib "cfloat" }
}
`
	src := func(x string) string {
		return `use held
use io
fn show(w ∈ 1..100) () { case held.maybe(w) { ('some(b), r) -> { io.print_int(held.at(b, ` + x + `)); io.print_int(r) }; ('none, r) -> io.print_int(-r) } }
export fn main() () {
    (b, r) = held.both(50)
    io.print_int(held.at(b, 49)); io.print_int(r)
    show(20); show(9)
}
`
	}
	for _, target := range []string{"windows", "windows32"} {
		if got := strings.Join(strings.Fields(besideC(t, target, c, held, src("w - 1"))), " "); got != "199 7 139 8 -8" {
			t.Errorf("%s: %s", target, got)
		}
	}
	const past = "requires 20 < held.wide(b), which does not hold"
	if got := besideC(t, "windows", c, held, src("w")); !strings.Contains(got, past) {
		t.Errorf("one past its width: %s", got)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantLeftOptionUnsaid = true
	got := besideC(t, "windows", c, held, src("w - 1"))
	eval.PlantLeftOptionUnsaid = false
	if !strings.Contains(got, "does not follow here") {
		t.Errorf("PlantLeftOptionUnsaid: %s, so the test cannot see the rule", got)
	}
}
