package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A RECORD'S TABLE OF ZEROS IS THE HOST'S (adopt, ofZeros), as `var t := array { 0 : … }` is: a fresh buffer holds them, and a loop wrote them again.
func TestARecordsZerosAreTheHosts(t *testing.T) {
	const src = `use io
use os
fn put(l ∈ record { items ∈ Array(Int), on ∈ Array(Bool), size ∈ Nat } inout, x ∈ Int) () where l.size < len(l.items) && l.size < len(l.on) {
    l.items[l.size] := x
    l.on[l.size] := x > 1
    l.size := l.size + 1
}
export fn main() () {
    b = len(os.Args())
    var l := record { items : array { 0 : _ ∈ 0..15 }, on : array { false : _ ∈ 0..15 }, size : 0 }
    put(l, 2^40 + b)
    io.print_int(l.items[0] + l.items[1])
    if l.on[0] && !l.on[1] { io.print_line("yes") } else { io.print_line("no") }
}
`
	// written, given another table of zeros, and none of the first's numbers is in it
	const again = `use io
use os
export fn main() () {
    b = len(os.Args())
    var l := record { items : array { 0 : _ ∈ 0..7 }, x : array { 0.0 : _ ∈ 0..3 } }
    loop i = 0 invariant len(l.items) == 8 { i >= 8 -> (); else -> { l.items[i] := i - b; again(i + 1) } }
    l.x[1] := round(F64, 2.5)
    s = l.items[7]
    if b > 0 { l.items := array { 0 : _ ∈ 0..7 } } else { () }
    l.items[2] := 5
    io.print_int(s)
    io.print_int(l.items[0] + l.items[2] + l.items[7])
    if l.x[0] < l.x[1] { io.print_line("less") } else { io.print_line("not") }
}
`
	const text = `use io
export fn main() () { var l := record { items : array { 0 : _ ∈ 0..7 } }; l.items[1] := "a"; io.print_line(l.items[1]) }
`
	answersOn(t, src, "1099511627777 yes", "go", "windows")
	answersOn(t, again, "6 5 less", "go", "windows")
	answersOn(t, text, "!0, a number", "go")

	stored := func() int {
		t.Helper()
		if got, ok := answeredOn(t, src, "1099511627777 yes", "go"); !ok {
			t.Fatal(got)
		}
		lastCodeMu.Lock()
		defer lastCodeMu.Unlock()
		return strings.Count(lastCode, "] = false") + strings.Count(lastCode, "] = 0")
	}
	if n := stored(); n != 0 {
		t.Errorf("the zeros of two fresh tables are written %d times", n)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantZeroRuleFilled = true
	defer func() { eval.PlantZeroRuleFilled = false }()
	if n := stored(); n == 0 { // the numbers' is of the unsigned word, and its zero is written otherwise (wordclass-2026-12-29)
		t.Error("planted: the two are written by loops, and none is seen")
	}
}
