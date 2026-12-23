package build

import (
	"errors"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// A CLAIM ON A RECORD IS A CLAIM ON EACH COMPONENT (book-2026-11-20, found
// writing the book's chapter 11): e ∈ Π_l S_l iff e.l ∈ S_l. So
// `p ∈ Point = record { … }` keeps the record's labels for `p.x`, a component
// outside its set is refused naming it, and a value missing a label or giving
// an extra one is refused as X2 or X3. And `==` on two records is their
// components' (ADR 0186), on a record and one value refused as two sorts. The
// faults: the claim left unsplit (`p.x` refused again), its
// ranged components left as typing claims (300 accepted for 0..255), and a
// product let through `==` to the lowering.
func TestAClaimOnARecordKeepsItsLabels(t *testing.T) {
	const point = "use io\nset Point = record { x ∈ Int, y ∈ Int }\n"
	cases := []struct{ name, src, want string }{
		{"projection", point + "export fn main() {\n    p ∈ Point = record { x : 2, y : 3 }\n    io.print_int(p.x)\n}\n", "2"},
		{"component", "use io\nset Pen = record { ink ∈ 0..255, x ∈ Int }\nexport fn main() {\n    p ∈ Pen = record { ink : 300, x : 1 }\n    io.print_int(p.x)\n}\n",
			"the claim ink ∈ 0..255 is false"},
		{"missing", point + "export fn main() {\n    p ∈ Point = record { x : 2 }\n    io.print_int(p.x)\n}\n", "gives no y (data.md §4.2, X2)"},
		{"extra", point + "export fn main() {\n    p ∈ Point = record { x : 2, y : 3, z : 4 }\n    io.print_int(p.x)\n}\n", "gives z, which is not among its labels"},
		{"equality", "use io\nexport fn main() {\n    a = record { x : 1, y : 2 }\n    b = record { x : 1, y : 2 }\n    io.print_line(if a == b { \"same\" } else { \"different\" })\n}\n",
			"same"},
		{"sorts", "use io\nexport fn main() {\n    a = record { x : 1, y : 2 }\n    io.print_line(if a == 3 { \"same\" } else { \"different\" })\n}\n",
			"is a tuple or a record, several values, and the other side is one value|`==` between a record and an integer literal: Δ_S is a relation on one sort S"}, // the old's words, or the evaluator's
		{"payload", "use io\nset Rect = record { width ∈ Int, height ∈ Int }\nset Shape = 'rect(Rect) ∪ 'point\nexport fn main() { io.print_int(case 'rect(record { width : 2, height : 3 }) { 'rect(r) -> r.width * r.height; 'point -> 0 }) }\n", "6"}, // refused until 2026-12-23 (payloadparts)
	}
	result := func(src string) string {
		t.Helper()
		got, err := runOnMayFail(t, src, "go")
		if err != nil {
			return err.Error()
		}
		return got
	}
	for _, c := range cases {
		if got := result(c.src); !says(errors.New(got), c.want) {
			t.Errorf("%s: want %q, got %q", c.name, c.want, got)
		}
	}
	// A SET MAY NOT MENTION ITSELF (type-algebra.md §3.1), refused where it is
	// defined; the fault reads it, and it is refused as one named before it is defined, which it is too (circle-2026-12-23)
	self := "use io\nset Node = record { value ∈ Int, next ∈ Node }\nexport fn main() { io.print_int(1) }\n"
	if got := result(self); !strings.Contains(got, "line 2: set Node mentions Node itself") {
		t.Errorf("a record set mentioning itself: want it refused at its definition, got %q", got)
	}
	core.PlantSelfSetAccepted = true
	got := result(self)
	core.PlantSelfSetAccepted = false
	if !strings.Contains(got, "set Node is named before it is defined") {
		t.Errorf("with a set mentioning itself read, the rule behind should refuse it: got %q", got)
	}
	// (the old checker's fault, emit.PlantProductEqualityUnsaid, a product let through `==`, retired with it, reducerdel §4b)
}

// A CLAIM THROUGH AN IMPORT NAMES ITS SET (book-2026-11-20, chapter 18):
// `box ∈ windef.RECT = record { … }` handed to PtInRect. The body's claim
// spelled the set by its alias, `windef.RECT`, which no reader resolved, so the
// record became a tuple under a claim no rule read, and the lowering refused
// it. The fault leaves the alias unresolved.
func TestAClaimThroughAnImportNamesItsSet(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs a windows program")
	}
	const src = "use win/print\nuse windows/winuser\nuse windows/windef\n" +
		"export fn main() {\n    box ∈ windef.RECT = record { left : 0, top : 0, right : 10, bottom : 5 }\n" +
		"    print.print_int(winuser.PtInRect(box, record { x : 3, y : 4 }))\n" +
		"    print.print_int(winuser.PtInRect(box, record { x : 10, y : 4 }))\n}\n"
	if got, err := runOnMayFail(t, src, "windows"); err != nil || got != "1 0" {
		t.Errorf("a claimed RECT at PtInRect: want 1 0, got %q, %v", got, err)
	}
}
