package main

import (
	"strings"
	"testing"

	"oroboros/core"
)

// A CELL LENT IS OF ANY SET (the book's finding 188). A definition's `s ∈ S inout` is run on a value, and
// the value it leaves is claimed in S. The claim was a range's mark whatever S was, so a String's, a Bool's
// or a table's was decided by nothing and every call of such a definition was refused. It is what a call
// owes of an argument (ADR 0154, 0170): its sort, and a table's elements.
func TestALentCellOfAnySet(t *testing.T) {
	const str = `use io
fn p(s ∈ String inout) () { s := s ++ "x" }
export fn main() { var s := "a"; p(s); p(s); io.print_line(s) }
`
	const tab = `use io
fn p(t ∈ Array(0..9) inout, n ∈ 0..9) () { t := array { 7, n } }
export fn main() { var t := alloc(array { k : k ∈ 0..1 }); p(t, 3); io.print_int(t[0] * 10 + t[1]) }
`
	const flag = `use io
fn p(b ∈ Bool inout) () { b := !b }
export fn main() { var b := true; p(b); io.print_line(if b { "yes" } else { "no" }) }
`
	for _, c := range []struct{ src, want string }{{str, "axx"}, {tab, "73"}, {flag, "no"}} {
		for _, target := range []string{"go", "windows"} {
			if got, err := runOn(t, c.src, target); err != nil || got != c.want {
				t.Errorf("%s: %q, %v; want %q\n%s", target, got, err, c.want, c.src)
			}
		}
		defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
		core.PlantCellClaimIsARange = true
		_, err := buildAndRunNoExec(t, c.src, "go")
		core.PlantCellClaimIsARange = false
		if err == nil || !strings.Contains(err.Error(), "is not proven") {
			t.Errorf("with the claim a range's, want it refused as not proven, got %v: the case cannot fail", err)
		}
	}
	for _, c := range []struct{ src, want string }{
		{strings.Replace(tab, "{ 7, n }", "{ 12, n }", 1), "an element of"},
		{strings.Replace(str, `s ++ "x"`, "3", 1), "3 is Int, but String is required"},
	} {
		if _, err := buildAndRunNoExec(t, c.src, "go"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("a value outside the cell's set: want it refused with %q, got %v", c.want, err)
		}
	}
}
