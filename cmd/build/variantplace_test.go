package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A PLACE MAY HOLD A VARIANT, and one that does is lent as any place: `k ∈ Option(T) inout` was "cell(option(…)) is not a type", where a record with an Option
// in it was lent, a parameter's set may be a variant (ADR 0165) and a table's (finding 363).
func TestAPlaceOfAVariantIsLent(t *testing.T) {
	planted.Beside(t)
	const src = `use io
set Shape = 'dot ∪ 'line(0..9)
fn draw(s ∈ Shape inout, n ∈ 0..9) () { case s { 'dot -> { s := 'line(n) }; 'line(_) -> { s := 'dot } } }
fn put(k ∈ Option(0..9) inout, n ∈ 0..9) () { k := 'some(n) }
fn next(k ∈ Option(0..9) inout) (0..10) { case k { 'some(n) -> { k := 'none; n + 1 }; 'none -> 0 } }
fn at(k ∈ 0..9) (0..9) { k }
export fn main() () { var k := 'none; io.print_int(next(k)); put(k, 9); io.print_int(next(k)); io.print_int(next(k)); put(k, 4); case k { 'some(n) -> io.print_int(at(n)); 'none -> () }
  var s := 'dot; draw(s, 7); case s { 'line(n) -> io.print_int(at(n)); 'dot -> () }; draw(s, 8); case s { 'line(_) -> io.print_int(-2); 'dot -> io.print_int(-1) } }
`
	answersOn(t, src, "0 10 0 4 7 -1", "go", "browser", "windows")
	const head = "use io\nset Shape = 'dot ∪ 'line(0..9)\n"
	for _, c := range []struct{ what, src, want string }{
		{"left outside an Option's set", "fn put(k ∈ Option(0..9) inout, n ∈ 0..9) () { k := 'some(n + 5) }\nexport fn main() () { var k := 'none; put(k, 3); case k { 'some(n) -> io.print_int(n); 'none -> () } }\n",
			"what it leaves in the cell it is lent is in Option(0..9)"},
		{"left outside a variant's", "fn put(k ∈ Shape inout, n ∈ 0..9) () { k := 'line(n + 5) }\nexport fn main() () { var k := 'dot; put(k, 3); case k { 'line(n) -> io.print_int(n); 'dot -> () } }\n",
			"what it leaves in the cell it is lent is in Shape"},
		{"lent outside it", "fn put(k ∈ Option(0..9) inout, n ∈ 0..9) () { k := 'some(n) }\nexport fn main() () { var k := 'none; k := 'some(50); put(k, 3); case k { 'some(n) -> io.print_int(n); 'none -> () } }\n",
			"put's parameter k is in Option(0..9), and is given a value outside it"},
		{"of another variant", "fn put(k ∈ Shape inout, n ∈ 0..9) () { k := 'line(n) }\nexport fn main() () { var k := 'some(1); put(k, 3); case k { 'some(n) -> io.print_int(n); 'none -> () } }\n",
			"put's k is an Option, but Shape is required here"},
		{"an entry point's", "export fn put(k ∈ Option(0..9) inout, n ∈ 0..9) () { k := 'some(n) }\nexport fn main() () { io.print_int(1) }\n",
			"k ∈ Option(0..9) inout is a variant, and put is an entry point"},
		{"an entry point's, the program's own", "export fn put(k ∈ Shape inout, n ∈ 0..9) () { k := 'line(n) }\nexport fn main() () { io.print_int(1) }\n",
			"k ∈ Shape inout is a variant, and put is an entry point"},
	} {
		if got, err := runOnMayFail(t, head+c.src, "go"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %q, %v; want %q", c.what, got, err, c.want)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantVariantPlaceNoSet = true
	got, err := runOnMayFail(t, src, "go")
	core.PlantVariantPlaceNoSet = false
	if err == nil || !strings.Contains(err.Error(), "is not a type") {
		t.Errorf("PlantVariantPlaceNoSet: %s, %v, so the test cannot see the rule", got, err)
	}
}
