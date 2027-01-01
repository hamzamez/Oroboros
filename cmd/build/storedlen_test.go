package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const growing = `fn push(t ∈ Array(0..255) inout, n ∈ Nat inout, x ∈ 0..255) () where n <= len(t) {
    if n >= len(t) { k = n; t := array { if i < k && i < len(t) { t[i] } else { 1 } : i ∈ 0..2 * k + 15 } }
    if n < len(t) { t[n] := x; n := n + 1 }
}
`

// A TABLE IS AS LONG AFTER A STORE AS BEFORE IT (kepttable-2027-01-01): |store(t, i, v)| = |t|, so what a loop was given and only stored into, its own filling too, and what both arms of a test stored into, is as long as it was made, and a push into a table that has room asks nothing.
// A state that a round gives another table is no such one.
func TestAStoredTableIsAsLong(t *testing.T) {
	const two = growing + `export fn two(a ∈ 0..255) (Int) {
    var b := array { 1 : _ ∈ 0..15 }
    var n := 0
    push(b, n, a)
    if a > 9 { b[3] := 4 } else { b[4] := 3 }
    push(b, n, 2)
    b[0] + b[1]
}
`
	makes := func(plants string) int { return strings.Count(emittedFor(t, two, "go", plants), "make(") }
	if n := makes(""); n != 1 {
		t.Errorf("two pushes into a table with room for sixteen make %d tables, want the one", n)
	}
	// forty into sixteen places, and how long the table is then
	const many = `use io
use os
` + growing + `export fn main() {
    var b := array { 1 : _ ∈ 0..15 }
    var n := 0
    loop i = 0 { i >= 40 + len(os.Args()) - len(os.Args()) -> (); else -> { push(b, n, i % 200); again(i + 1) } }
    io.print_int(len(b)); io.print_int(b[39]); io.print_int(b[0]); io.print_int(b[41])
}
`
	answersOn(t, strings.Replace(many, "io.print_int(b[39]); io.print_int(b[0]); io.print_int(b[41])", "if len(b) > 41 { io.print_int(b[39]); io.print_int(b[0]); io.print_int(b[41]) }", 1), "48 39 0 1", "go", "windows")
	if !planted.Due(t) {
		return
	}
	if n := makes("eval.PlantLoopForgetsLength"); n < 2 {
		t.Errorf("with a loop's table of a length unknown: %d tables, the case cannot fail", n)
	}
	ir.PlantExchangedStateKept = true
	got, err := runOnMayFail(t, strings.Replace(many, "io.print_int(b[39]); io.print_int(b[0]); io.print_int(b[41])", "", 1), "go")
	ir.PlantExchangedStateKept = false
	if err == nil && strings.Join(strings.Fields(got), " ") == "48" {
		t.Error("an exchanged state taken for one stored into: the table is still 48 long, the case cannot fail")
	}
}

// AN INDEX NO RUN COMES TO IS NO ERROR: behind `0 < p - 1` of a part p long, of a table one long, `u[1]` is no entry of it and is never read. Staging knows the table's length and not p's bound, which is the prover's.
func TestAnIndexNeverReachedIsNone(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use utf16
fn paired(u ∈ Array(0..65535)) (Bool) {
    n = len(u)
    loop i = 0, s = "" {
        i >= n -> false
        u[i] < 0xD800 -> again(i + 1, s ++ string_of(u[i]))
        i < n - 1 && u[i + 1] >= 0xDC00 -> true
        else -> false
    }
}
export fn main() () {
    if paired(utf16.encode("M")) { io.print_line("a pair") } else { io.print_line("none") }
}
`
	const reached = "export fn main() { var t := array { 1, 2 }; loop k = 0 { k > 4 -> (); else -> { t[k mod 2] := 3; if k > 2 { ignore(t[4]) }; again(k + 1) } } }\n"
	answersOn(t, src, "none", "go", "windows")
	part := strings.Replace(src, "u[i + 1] >= 0xDC00", "first(u[i + 1:i + 2]) >= 0xDC00", 1) + "fn first(t ∈ Array(0..65535)) (0..65535) where len(t) > 0 { t[0] }\n"
	answersOn(t, part, "none", "go")
	if _, err := runOnMayFail(t, reached, "go"); !says(err, "4 < len(t) is false here") {
		t.Errorf("an index outside that is reached: want it refused, got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantOutsideAtOnce, src, "none", "go")
	withFault(t, &eval.PlantOutsideAtOnce, part, "none", "go")
}

// A COPY AS LONG AS ITS TABLE IS THE TABLE, its length a constant written in two places.
func TestACopyOfAConstantLengthIsWhole(t *testing.T) {
	const src = `fn made(x ∈ 0..9) {
    var b := array { 0 : _ ∈ 0..79 }
    loop i = 0 { i >= 80 -> (); else -> { b[i] := (i + x) mod 24; again(i + 1) } }
    alloc(b)
}
export fn first(x ∈ 0..9) (Int) {
    t = made(x)
    loop i = 0, s = 0 { i >= len(t) -> s; else -> again(i + 1, s + t[i]) }
}
`
	makes := func(plants string) int { return strings.Count(emittedFor(t, src, "go", plants), "make(") }
	if n := makes(""); n != 1 {
		t.Errorf("a whole copy that is read alone: %d tables made, want the one", n)
	}
	if !planted.Due(t) {
		return
	}
	if n := makes("ir.PlantLengthByItsName"); n < 2 {
		t.Errorf("with a length known by its name alone: %d tables, the case cannot fail", n)
	}
}
