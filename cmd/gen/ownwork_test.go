package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A PURE ARROW TAKES A FUNCTION THAT WRITES A TABLE OF ITS OWN, which nobody outside it sees, or that stops the program; and none that writes a table it captured or that calls the world.
func TestAPureArrowTakesWhatWritesItsOwn(t *testing.T) {
	planted.Beside(t)
	const two = "fn two(f ∈ fn(x ∈ Int) (Int) pure, n ∈ 0..9) (r ∈ Int) ensure r == f(n) { f(n) }\n"
	const own = two + `fn turned(x ∈ Int) (Int) { var t := array { 0 : _ ∈ 0..3 }; t[2] := x; u = alloc(t); u[2] }
export fn g(n ∈ 0..9) (Int) { two(fn(x) { turned(x) }, n) }`
	const captured = two + `export fn g(n ∈ 0..9) (Int) {
    var t := array { 0 : _ ∈ 0..3 }
    r = two(fn(x) { t[2] := t[2] + 1; x + t[2] }, n)
    r + t[2]
}`
	logicAsk(t, []logicCase{
		{"a table of its own", own, ""},
		{"written in the function given", two + "export fn g(n ∈ 0..9) (Int) { two(fn(x) { var t := array { 0 : _ ∈ 0..3 }; t[2] := x; t[2] }, n) }", ""},
		{"a map of its own", two + "export fn g(n ∈ 0..9) (Int) { two(fn(x) { var m := map(4); m[1] := 3; case m[1] { 'some(v) -> v + x; 'none -> x } }, n) }", ""},
		{"one that may stop", two + "export fn g(n ∈ 0..9) (Int) { two(fn(x) { if x > 100 { abandon(\"too many\") } else { x } }, n) }", ""},
		{"a table it captured", captured, "at its pure arrow f, writes t"},
		{"the world", "use io\n" + two + "export fn g(n ∈ 0..9) (Int) { two(fn(x) { io.print_int(x); x }, n) }", "at its pure arrow f, runs an effect"},
		{"the world, by a definition that has a table too", "use io\n" + two + "fn told(x ∈ Int) (Int) { var t := array { 0 : _ ∈ 0..3 }; t[2] := x; io.print_int(t[2]); x }\nexport fn g(n ∈ 0..9) (Int) { two(fn(x) { told(x) }, n) }",
			"at its pure arrow f, runs an effect"},
	})
	logicPlanted(t, &eval.PlantOwnTableIsAnEffect, "its own table an effect", own, "at its pure arrow f, runs an effect")
}
