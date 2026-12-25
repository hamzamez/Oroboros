package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE OF RECORDS HOLDS EACH FIELD IN ITS OWN SET (the raylib session's wall 16; ir/columns.go). Each program is accepted, and with `was` made `is` refused for the reason.
var tableColumns = []struct{ what, src, was, is, why string }{
	{"a list nobody touches", `fn f(l ∈ Array(L) inout, n ∈ 0..3) where len(l) == 4 { () }`, "{ () }", "{ l[n].x := 10 }", "what it leaves in the buffer it is lent"},
	{"a record put in", `fn f(l ∈ Array(L) inout, n ∈ 0..3) where len(l) == 4 { l[n] := record { x : n, y : 100 * n } }`, "x : n, y : 100 * n", "y : n, x : 100 * n", "what it leaves in the buffer it is lent"},
	{"a loop that writes one field", `fn f(l ∈ Array(L) inout, n ∈ 0..3) where len(l) == 4 { loop i = 0 { i < 4 -> { l[i].y := 7 * i; again(i + 1) }; else -> () } }`, "l[i].y", "l[i].x", "what it leaves in the buffer it is lent"},
	{"a loop that writes a field of itself", `fn f(l ∈ Array(L) inout, n ∈ 0..3) where len(l) == 4 { loop i = 0 { i < 4 -> { l[i].x := 9 - l[i].x; again(i + 1) }; else -> () } }`, "9 - l[i].x", "9 - l[i].y", "what it leaves in the buffer it is lent"},
	{"a part of it", `fn f(l ∈ Array(L) inout, n ∈ 0..3) where len(l) == 4 { g(l[1:3]) }
fn g(l ∈ Array(L) inout) where len(l) == 2 { l[1].x := 3 }`, "l[1].x := 3", "l[1].x := 30", "what it leaves in the buffer it is lent"},
	{"one that is read", `fn f(l ∈ Array(L), n ∈ 0..3) (0..9) where len(l) == 4 { l[n].x }`, "l[n].x", "l[n].y", "does not establish 0 <= result && result <= 9"},
	{"pairs", `fn f(l ∈ Array((0..9, 0..999)), n ∈ 0..3) (0..9) where len(l) == 4 { l[n][0] }`, "l[n][0]", "l[n][1]", "does not establish 0 <= result && result <= 9"},
	{"an unbounded field beside", `fn f(l ∈ Array(record { x ∈ 0..9, y ∈ Int }), n ∈ 0..3) (0..9) where len(l) == 4 { l[n].x }`, "l[n].x", "l[n].y", "does not establish 0 <= result && result <= 9"},
}

func columnsSrc(src string) string {
	call := "ignore(f(t, 2))"
	if strings.Contains(src, "inout") {
		call = "f(t, 2)"
	}
	el := "record { x : k mod 10, y : k * 100 }"
	if strings.Contains(src, "Array((") {
		el = "(k mod 10, k * 100)"
	}
	return "use io\nset L = record { x ∈ 0..9, y ∈ 0..999 }\n" + src + "\nexport fn main() {\n  var t := array { " + el + " : k ∈ 0..3 }\n  " + call + "\n  io.print_int(1)\n}\n"
}

func TestATablesColumnsAreEachInItsSet(t *testing.T) {
	planted.Beside(t)
	for _, c := range tableColumns {
		src := columnsSrc(c.src)
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err != nil {
			t.Errorf("%s: %v", c.what, err)
		}
		bad := strings.Replace(src, c.was, c.is, 1)
		if bad == src {
			t.Fatalf("%s: nothing changed", c.what)
		}
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": bad}); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s, changed: want it refused with %q, got %v", c.what, c.why, err)
		}
	}
	// and what a caller lends owes each field its own set
	for _, l := range []string{"Array(L)", "Array(L) inout"} {
		src := strings.Replace(columnsSrc("fn f(l ∈ "+l+", n ∈ 0..3) (0..9) where len(l) == 4 { l[n].x }"), "k mod 10", "k + 9", 1)
		src = strings.Replace(src, "  f(t, 2)", "  ignore(f(t, 2))", 1)
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err == nil || !strings.Contains(err.Error(), "f's parameter l is in") {
			t.Errorf("a list with an x of 12 given to %s: %v", l, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		plant *bool
		of    int
		false bool // the fault believes the changed program; else it refuses the true one
	}{{&ir.PlantRowsJoined, 0, false}, {&ir.PlantRowsJoined, 5, false}} {
		src := columnsSrc(tableColumns[c.of].src)
		*c.plant = true
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		*c.plant = false
		if err == nil {
			t.Errorf("%s: the fault is not seen", tableColumns[c.of].what)
		}
	}
}
