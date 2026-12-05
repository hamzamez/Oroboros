package main

import (
	"strings"
	"testing"

	"oroboros/emit"
)

// A READ NAMED BEFORE A STORE IS ITS COMPONENTS (the book's finding 175). What is read is a product, a map's
// option or a tuple of a buffer, so the name is λk. k ē, η's, and the read stays where it is written.
func TestAReadNamedBeforeAStore(t *testing.T) {
	const option = `use io
export fn main() {
    var m := map(4)
    m[5] := 1
    r = m[5]
    m[5] := 2
    case r { 'some(v) -> io.print_int(v); 'none -> io.print_int(0) }
    case m[5] { 'some(v) -> io.print_int(v); 'none -> io.print_int(0) }
}
`
	const pair = `use io
export fn main() {
    var m := map(4)
    m[1] := (1, 2)
    q = m[1]
    m[1] := (3, 4)
    case q { 'some(x) -> { (c, d) = x; io.print_int(c * 10 + d) }; 'none -> io.print_int(0) }
}
`
	const tuple = `use io
export fn main() {
    var t := array { (1, 2), (3, 4) }
    p = t[0]
    t[0] := (5, 6)
    (a, b) = p
    (c, d) = t[0]
    io.print_int(a * 1000 + b * 100 + c * 10 + d)
}
`
	for _, c := range []struct{ src, want string }{{option, "1 2"}, {pair, "12"}, {tuple, "1256"}} {
		for _, target := range []string{"go", "node", "java", "windows"} {
			if got, err := runOn(t, c.src, target); err != nil || got != c.want {
				t.Errorf("%s: %q, %v; want %q\n%s", target, got, err, c.want, c.src)
			}
		}
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for _, c := range []struct {
		src, reason string
		plant       *bool
	}{
		{option, "5 < len", &emit.PlantReadNamedWhole},
		{tuple, "after it has already been handed on", &emit.PlantRedexBodyFirst},
	} {
		*c.plant = true
		_, err := buildAndRunNoExec(t, c.src, "go")
		*c.plant = false
		if err == nil || !strings.Contains(err.Error(), c.reason) {
			t.Errorf("want it refused with %q, got %v: the case cannot fail", c.reason, err)
		}
	}
}
