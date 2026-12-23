package build

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A TABLE OF TABLES IS READ AT ITS ROWS' WIDTH (ir/final.go, ADR 0189 item 1; nested-2026-12-12): the rows stored and the rows read are one class.
// Each chosen by itself, windows read rows of bytes eight bytes a cell, and Go and the JVM did not build the program.
func TestATableOfTablesIsReadAtItsRowsWidth(t *testing.T) {
	planted.Beside(t)
	const head = "use io\nexport fn main() {\n"
	const each = "    loop i = 0 {\n        i >= len(t) -> ()\n        else -> { u = t[i]; loop j = 0 { j >= len(u) -> (); else -> { io.print_int(u[j]); again(j + 1) } }; again(i + 1) }\n    }\n}\n"
	const rule = head + "    b = utf8_encode(\"abcdefghi\")\n    t = alloc(array { array { b[3 * r + c] : c ∈ 0..2 } : r ∈ 0..2 })\n" + each
	const test = head + "    b = utf8_encode(\"abcdefghi\")\n    t = alloc(array { array { b[3 * r + c] : c ∈ 0..2 } : r ∈ 0..2 })\n" +
		"    u = t[len(b) % 3]\n    io.print_int(if len(u) > 1 { if u[1] == 98 { 1 } else { 0 } } else { 9 })\n}\n"
	const wide = head + "    n = len(utf8_encode(\"abcde\"))\n    t = alloc(array { array { (k + n) * (100 * r + 1) : k ∈ 0..1 } : r ∈ 0..2 })\n" + each
	const deep = head + "    n = len(utf8_encode(\"ab\"))\n    s = alloc(array { array { array { n + a + 2 * b + 4 * c : a ∈ 0..1 } : b ∈ 0..1 } : c ∈ 0..1 })\n" +
		"    loop h = 0 {\n        h >= len(s) -> ()\n        else -> { t = s[h]; loop i = 0 { i >= len(t) -> (); else -> { u = t[i]; loop j = 0 { j >= len(u) -> (); else -> { io.print_int(u[j]); again(j + 1) } }; again(i + 1) } }; again(h + 1) }\n    }\n}\n"
	for _, target := range []string{"go", "browser", "java", "windows"} {
		for _, c := range []struct{ what, src, want string }{
			{"rows of bytes", rule, "97 98 99 100 101 102 103 104 105"},
			{"a byte compared", test, "1"},
			{"rows of one width, the widest's", wide, "5 6 505 606 1005 1206"},
			{"three deep", deep, "2 3 4 5 6 7 8 9"},
		} {
			if out, err := runOn(t, c.src, target); err != nil || out != c.want {
				t.Errorf("%s, %s: want %q, got %q, %v", target, c.what, c.want, out, err)
			}
		}
	}
	if planted.Due(t) {
		ir.PlantRowsApart = true
		defer func() { ir.PlantRowsApart = false }()
		if _, err := runOn(t, test, "windows"); err == nil || !strings.Contains(err.Error(), "is held in the table of tables") {
			t.Errorf("with each row's width its own, want the verifier's W5, got %v", err)
		}
		ir.PlantRowWidthUnchecked = true
		defer func() { ir.PlantRowWidthUnchecked = false }()
		if out, err := runOn(t, test, "windows"); err != nil || out != "0" {
			t.Errorf("and unchecked, the wrong answer that shipped, 0: got %q, %v", out, err)
		}
	}
}
