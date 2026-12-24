package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A CLOSED LOOP READS WHAT A HOST WROTE (closedwritten-2026-12-24): a table of zeros given to a host to write is the same storage after the call, and a loop over it was run at compile time on the zeros, 0 for 4 (from ADR 0250's day). Asked too of a part of the table lent, `c[4:]`, and twice. THE PLANTED FAULT runs
// all three.
func TestAClosedLoopReadsWhatAHostWrote(t *testing.T) {
	const head = "use io\nuse go/encoding/hex\n\nexport fn main() {\n    var c := array { 0 : _ ∈ 0..9 }\n"
	count := "    ignore(io.print_int(loop i = 0 { i >= len(c) -> i; c[i] == 0 -> i; else -> again(i + 1) }))\n"
	cases := []struct{ what, body, want string }{
		{"the table lent", "    ignore(hex.Encode(c, array { 18, 52 }))\n" + count, "4"},
		{"a part of it lent", "    c[0] := 7\n    ignore(hex.Encode(c[1:], array { 18, 52 }))\n" + count, "5"},
		{"lent again after a loop", "    ignore(hex.Encode(c, array { 18 }))\n" + count + "    ignore(hex.Encode(c, array { 18, 52, 86 }))\n" + count, "2 6"},
	}
	ask := func(body string) string {
		out, err := buildAndRun(t, head+body+"}\n", "go", "")
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return strings.Join(strings.Fields(out), " ")
	}
	for _, c := range cases {
		if got := ask(c.body); got != c.want {
			t.Errorf("%s: %q, want %q", c.what, got, c.want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantClosedHostWrite = true
	defer func() { ir.PlantClosedHostWrite = false }()
	for _, c := range cases {
		if got := ask(c.body); got == c.want {
			t.Errorf("%s: PlantClosedHostWrite still prints %q, so the test cannot fail", c.what, got)
		}
	}
}
