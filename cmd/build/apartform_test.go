package build

import (
	"strings"
	"testing"
)

// THREE FORMS A PROGRAM WRITES AND THE STATE TRANSLATION REFUSED (the book's findings 183,
// 184 and 185), each an equation of the core: a tuple applied to what takes it apart is its
// bindings; the unit is the product of no factors, and no closure over a buffer; and a
// call's one result, a sum or a pair, taken apart where the call is made is that result
// bound and taken apart.
func TestATupleIsTakenApartWhereItIsWritten(t *testing.T) {
	t.Parallel()
	const src = `use io
fn swap(b ∈ Array(0..99) inout, i ∈ 0..len(b)-1, j ∈ 0..len(b)-1) {
    (x, y) = (b[i], b[j])
    b[i] := y
    b[j] := x
}
export fn main() {
    var t := array { 5, 4, 3, 2, 1, 0 }
    (p, q) = (t[0], t[1])
    t[0] := 9
    swap(t, 2, 3)
    io.print_int(p * 10 + q)
    loop i = 0 { i >= 6 -> (); else -> { io.print_int(t[i]); again(i + 1) } }
}
`
	everyTarget(t, src, "54 9 4 2 3 1 0")
}

func TestABlockWithABufferEndsInALoop(t *testing.T) {
	t.Parallel()
	const src = `use io
export fn main() {
    var t := array { 5, 4 }
    t[0] := 7
    loop i = 0 { i >= 2 -> (); else -> { io.print_int(t[i]); again(i + 1) } }
}
`
	everyTarget(t, src, "7 4")
}

func TestACallsResultIsTakenApartWhereItIsMade(t *testing.T) {
	t.Parallel()
	const cell = `use go/encoding/json
use io
use result
export fn main() {
    var n := 0
    case json.Unmarshal(utf8_encode("42"), n) {
        result.'ok(u) -> io.print_int(n)
        result.'err(e) -> io.print_int(0)
    }
}
`
	if out, err := runOn(t, cell, "go"); err != nil || out != "42" {
		t.Errorf("a call that fills a cell: %q, %v", out, err)
	}
	const lent = `use io
use os
use result
export fn main() {
    var b := array { 46 : _ ∈ 0..15 }
    (k, r) = os.ReadAt("no such file", 0, b)
    case r { result.'ok(u) -> io.print_int(1); result.'err(e) -> io.print_int(2) }
    io.print_int(k + b[0])
}
`
	everyTarget(t, lent, "2 46")
}

func everyTarget(t *testing.T, src, want string) {
	t.Helper()
	for _, target := range targetsFor(t, src) {
		if out, err := runOn(t, src, target); err != nil || out != want {
			t.Errorf("%s: %q, %v; want %q", target, out, err, want)
		}
	}
}

// targetsFor is every target a program is run on: the four, but a program that reads files (`use os`) is refused by the
// browser, which has none (ADR 0223), and that refusal is checked here instead of its answer.
func targetsFor(t *testing.T, src string) []string {
	t.Helper()
	if !strings.Contains(src, "use os") {
		return []string{"go", "browser", "java", "windows"}
	}
	if _, err := runOn(t, src, "browser"); err == nil || !strings.Contains(err.Error(), "is not bound") {
		t.Errorf("a program that reads files on the browser: want it refused, a page has no files (ADR 0223), got %v", err)
	}
	return []string{"go", "java", "windows"}
}
