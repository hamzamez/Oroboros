package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A LOOP DOES NOT WRITE OF A BUFFER IS AS IT WAS (ir/footprint.go, ADR 0261 item 3): the places its stores are proven at, by terms made before it, and every other place's element is what the loop was given. Each false claim is of a place at a range's
// end, or of a loop whose places nothing says.
func TestALoopLeavesWhatItDoesNotWrite(t *testing.T) {
	planted.Beside(t)
	const fill = "fn fill(b ∈ Array(0..1000) inout, v ∈ 0..1000) { loop i = 0 { i >= len(b) -> (); else -> { b[i] := v; again(i + 1) } } }\n"
	const said = "fn fill(b ∈ Array(0..1000) inout, v ∈ 0..1000) ensure ∀ k ∈ 0..len(b) - 1 : b'[k] == v { loop i = 0 { i >= len(b) -> (); else -> { b[i] := v; again(i + 1) } } }\n"
	const part = "fn fill(b ∈ Array(0..1000) inout, lo ∈ Nat, hi ∈ Nat, v ∈ 0..1000) where lo <= hi && hi <= len(b)\n" +
		"        ensure (∀ k ∈ lo..hi - 1 : b'[k] == v) && (∀ k ∈ 0..lo - 1 : b'[k] == b[k]) { loop i = lo { i >= hi -> (); else -> { b[i] := v; again(i + 1) } } }\n"
	const packet = "fn body(b ∈ Array(0..255) inout, v ∈ 0..255) { loop i = 0 { i >= len(b) -> (); else -> { b[i] := v; again(i + 1) } } }\n" +
		"fn packet(b ∈ Array(0..255) inout, n ∈ 0..255, v ∈ 0..255) where len(b) == n + 1 ensure b'[0] == n { b[0] := n; body(b[LO:n + 1], v) }\n"
	main := func(body string) string {
		return "export fn main() { var b := array { 0 : k ∈ 0..7 }; " + body + " }\n"
	}
	upTo := func(from, to string) string {
		return "loop i = " + from + " { i >= " + to + " -> (); else -> { b[i] := 7; again(i + 1) } }; "
	}
	cases := []struct{ name, src, want string }{ // "" is false, and refused
		{"a loop past the place", main("b[1] := 5; " + upTo("4", "8") + "assert b[1] == 5; io.print_int(b[1])"), "5"},
		{"the place before the first", main("b[3] := 5; " + upTo("4", "8") + "assert b[3] == 5; io.print_int(b[3])"), "5"},
		{"the place after the last", main("b[7] := 5; " + upTo("4", "7") + "assert b[7] == 5; io.print_int(b[7])"), "5"},
		{"the first place", main("b[4] := 5; " + upTo("4", "8") + "assert b[4] == 5; io.print_int(b[4])"), ""},
		{"the last place", main("b[6] := 5; " + upTo("4", "7") + "assert b[6] == 5; io.print_int(b[6])"), ""},
		{"a loop in a loop", main("b[1] := 5; loop j = 0 { j >= 3 -> (); else -> { " + upTo("j + 2", "6") + "again(j + 1) } }; assert b[1] == 5; io.print_int(b[1])"), "5"},
		{"a loop in a loop, its first place", main("b[2] := 5; loop j = 0 { j >= 3 -> (); else -> { " + upTo("j + 2", "6") + "again(j + 1) } }; assert b[2] == 5; io.print_int(b[2])"), ""},
		{"a part lent", fill + main("b[1] := 5; fill(b[4:8], 7); assert b[1] == 5; io.print_int(b[1])"), "5"},
		{"a part lent, a place of it", fill + main("b[4] := 5; fill(b[4:8], 7); assert b[4] == 5; io.print_int(b[4])"), ""},
		{"two parts, each what it was filled with", said + main("fill(b[0:4], 5); fill(b[4:8], 7); assert b[1] == 5; assert b[6] == 7; io.print_int(b[1])"), "5"},
		{"a claim of every place before", part + main("b[1] := 5; fill(b, 4, 8, 7); assert b[1] == 5; io.print_int(b[1])"), "5"},
		{"a claim of one place too many", strings.Replace(part, "0..lo - 1", "0..lo", 1) + main("b[1] := 5; fill(b, 4, 8, 7); io.print_int(b[1])"), ""},
		{"a packet's first byte", strings.Replace(packet, "LO", "1", 1) + main("packet(b, 7, 9); io.print_int(b[0])"), "7"},
		{"a packet's first byte written over", strings.Replace(packet, "LO", "0", 1) + main("packet(b, 7, 9); io.print_int(b[0])"), ""},
	}
	ask := func(src, target string) (string, error) { return runOn(t, "use io\n"+src, target) }
	for _, c := range cases {
		for _, target := range []string{"go", "windows"} {
			if c.want == "" && target != "go" { // decided before a target's words are met
				continue
			}
			got, err := ask(c.src, target)
			switch {
			case c.want != "" && (err != nil || got != c.want):
				t.Errorf("%s, %s: %q, %v; want %s", c.name, target, got, err, c.want)
			case c.want == "" && err == nil:
				t.Errorf("%s, %s: false, and accepted: %q", c.name, target, got)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []struct {
		fault string
		on    *bool
		wrong bool // it accepts what is false; else it refuses what is true
	}{{"PlantNoFrame", &ir.PlantNoFrame, false}, {"PlantFootprintUnproven", &ir.PlantFootprintUnproven, true}} {
		*p.on = true
		seen := false
		for _, c := range cases {
			_, err := ask(c.src, "go")
			seen = seen || p.wrong && c.want == "" && err == nil || !p.wrong && c.want != "" && err != nil
		}
		*p.on = false
		if !seen {
			t.Errorf("%s: unseen", p.fault)
		}
	}
}
