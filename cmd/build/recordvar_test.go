package build

import (
	"testing"
)

// A STORED RECORD KEEPS ITS PROGRAM'S VARIABLES (the book's finding 191). The pass that places records opens the
// residual by its binders' hints, and reduction leaves two binders of one hint, the outer read under the inner.
func TestAStoredRecordKeepsItsVariables(t *testing.T) {
	t.Parallel()
	const src = `use io
fn say(n) { io.print_int(n); n }
fn k(a) { x = say(a + 1); a * 100 + x }
export fn main() {
    var ps := array { record { p : 1, q : 2 }, record { p : 3, q : 4 } }
    x = say(7)
    n = k(x)
    ps[1] := record { p : n, q : 5 }
    io.print_int(ps[1].p)
}
`
	for _, target := range []string{"go", "browser", "java", "windows"} {
		if got, err := runOn(t, src, target); err != nil || got != "7 8 708" {
			t.Errorf("%s: %q, %v; want 7 8 708", target, got, err)
		}
	}
}
