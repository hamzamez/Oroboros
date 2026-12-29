package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TestTablesThatAreOneAreOfOneWord: what is put in a table is held as the entries of every table it is one with, by a choice, a loop or a table that holds them both. The types were given to the class and the entries converted for each table
// alone, so `if c { array { 7 } } else { array { b + k : … } }`, whose second may hold a number past the signed word, was Go that Go refuses (wordclass-2026-12-29). The faults: a table asked alone, which the verifier sees, and with the verifier's
// rule gone too, the Go text that was printed.
func TestTablesThatAreOneAreOfOneWord(t *testing.T) {
	planted.Beside(t)
	cases := []struct{ what, src, want string }{
		{"a table stored in a table", `use io
use os
export fn main() () {
    b = len(os.Args())
    e = alloc(array { 0 : _ ∈ 0..1 })
    var t := array { e : _ ∈ 0..3 }
    t[b % 2 + 2] := alloc(array { b + k : k ∈ 0..1 })
    io.print_int(len(t[b % 3]))
}
`, "2"},
		{"a choice of two", `use io
use os
export fn main() () {
    b = len(os.Args())
    e = alloc(array { 7 : _ ∈ 0..1 })
    f = alloc(array { b + k : k ∈ 0..1 })
    t = if b % 2 == 0 { e } else { f }
    io.print_int(t[b % 2] % 1000 + e[1])
}
`, "9"},
		{"a loop that takes one and then the other", `use io
use os
export fn main() () {
    b = len(os.Args())
    e = alloc(array { 7 : _ ∈ 0..1 })
    t = loop i = 0, t = e { i >= b % 3 -> t; else -> again(i + 1, alloc(array { b + k : k ∈ 0..1 })) }
    if len(t) > 1 { io.print_int(t[1] % 1000 + e[0]) } else { () }
}
`, "9"},
		{"one made of its entries written out, and in two choices", `use io
use os
export fn main() () {
    b = len(os.Args())
    e = array { b % 5, 6 }
    f = alloc(array { b + k : k ∈ 0..1 })
    t = if b % 2 == 0 { e } else { f }
    g = array { b, b % 7 }
    u = if b % 3 == 0 { e } else { g }
    io.print_int(t[b % 2] % 1000 + e[1] * 100 + e[0] * 10 + u[1] * 1000)
}
`, "1612"},
		{"one of a buffer, given to a definition", `use io
use os
fn pick(c ∈ Bool, x ∈ Array(Int), y ∈ Array(Int)) (Array(Int)) { if c { x } else { y } }
export fn main() () {
    b = len(os.Args())
    var m := array { b % 3 : _ ∈ 0..4 }
    m[2] := m[1] + 1
    e = alloc(m)
    s = pick(b % 2 == 0, e, alloc(array { b * 2 + k : k ∈ 0..4 }))
    io.print_int(s[3] % 1000 + e[2])
    io.print_int(e[2] - 5)
    io.print_int(loop i = 0, a = 0 { i >= len(e) || a > 1000 -> a; else -> again(i + 1, a + e[i]) })
}
`, "7 -3 6"},
	}
	for _, c := range cases {
		t.Run(c.what, func(t *testing.T) { answersOn(t, c.src, c.want, "go", "windows") })
	}
	if !planted.Due(t) {
		return
	}
	defer func() { ir.PlantElemWordOfOneTable, ir.PlantEntryWordUnchecked = false, false }()
	ir.PlantElemWordOfOneTable = true
	if _, err := buildOnly(t, cases[1].src, "go"); err == nil || !strings.Contains(err.Error(), "W5: ") {
		t.Errorf("a table asked alone: the verifier says %v", err)
	}
	ir.PlantEntryWordUnchecked = true
	if _, err := buildOnly(t, cases[1].src, "go"); err == nil || !strings.Contains(err.Error(), "go build") {
		t.Errorf("and with nothing asked of what is put in it, the build says %v", err)
	}
}
