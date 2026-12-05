package main

import (
	"strings"
	"testing"

	"oroboros/core"
)

// A RECORD IS A RESULT BESIDE OTHERS, AND BESIDE A PLACE (ADR 0128 item 7, the book's
// findings 154–158). A definition's results are a product, a record one of its factors
// or the whole, a claim may name a leaf of it, and the definition may be lent a buffer
// or a cell, or both: the isomorphism Π S_l → R ≅ S₁ → … → R at the parameters, the
// product of the leaves at the results, inside the scope of what it borrows, where its
// value is its own results. Every combination was refused, each in the compiler's
// words. Each runs on every target, and each fault refuses the ones it is of.
func TestARecordIsAResultBesideOthers(t *testing.T) {
	const p = "use io\nset P = record { l ∈ 0..10, h ∈ 0..10 }\n"
	const buf = "    var b := array { 0 : _ ∈ 0..15 }\n"
	const cell = "    var s := 5\n"
	progs := map[string]struct{ src, want string }{
		"a record beside a number": {p + `fn f(n ∈ 0..10) (p ∈ P, a ∈ 0..10) ensure a <= n { (record { l : 0, h : n }, n) }
export fn main() {
    (p, x) = f(7)
    io.print_int(p.h * 10 + x)
}
`, "77"},
		"a claim on its leaves": {p + `fn f(n ∈ 1..10) (p ∈ P) ensure p.l <= p.h && p.h <= n { record { l : 1, h : n } }
export fn main() {
    p = f(7)
    io.print_int(p.l * 10 + p.h)
}
`, "17"},
		"records nested and beside each other": {`use io
set O = record { x ∈ 0..10 }
set P = record { l ∈ 0..10, o ∈ O }
fn f(n ∈ 0..10) (p ∈ P, q ∈ O) ensure p.o.x <= n && q.x == 0 { (record { l : 1, o : record { x : n } }, record { x : 0 }) }
export fn main() {
    (p, q) = f(7)
    io.print_int(p.l * 100 + p.o.x * 10 + q.x)
}
`, "170"},
		"a record and a lent buffer": {p + `fn f(b ∈ Array(0..255) linear, n ∈ 0..10) (P) where n < len(b) {
    b[n] := 1
    record { l : 0, h : n }
}
export fn main() {
` + buf + `    p = f(b, 7)
    io.print_int(p.h * 10 + b[7])
}
`, "71"},
		"several results, one a record, and a lent buffer": {p + `fn f(b ∈ Array(0..255) linear, n ∈ 0..10) (a ∈ 0..10, p ∈ P) where n < len(b) ensure a <= p.h && p.l <= p.h {
    b[n] := 1
    (n, record { l : 0, h : n })
}
export fn main() {
` + buf + `    (x, p) = f(b, 7)
    io.print_int(x * 1000 + p.h * 100 + p.l * 10 + b[7])
}
`, "7701"},
		"a record parameter, a lent buffer and a number": {p + `fn f(p ∈ P, b ∈ Array(0..255) linear) (Int) where 1 <= len(b) {
    b[0] := p.h
    p.l
}
export fn main() {
` + buf + `    p = record { l : 1, h : 8 }
    x = f(p, b)
    io.print_int(b[0] * 10 + x)
}
`, "81"},
		"a cell and a declared number": {`use io
fn f(s ∈ 0..1000 inout, n ∈ 0..10) (0..10) {
    s := n
    n
}
export fn main() {
` + cell + `    y = f(s, 7)
    io.print_int(y * 100 + s)
}
`, "707"},
		"a cell and several results": {`use io
fn f(s ∈ 0..1000 inout, n ∈ 0..10) {
    s := n
    (0, n)
}
export fn main() {
` + cell + `    (x, y) = f(s, 7)
    io.print_int(x * 1000 + y * 100 + s)
}
`, "707"},
		"a cell and a record": {p + `fn f(s ∈ 0..1000 inout, n ∈ 0..10) (P) {
    s := n
    record { l : 0, h : n }
}
export fn main() {
` + cell + `    p = f(s, 7)
    io.print_int(p.h * 100 + s)
}
`, "707"},
		"a cell and a record parameter": {p + `fn f(p ∈ P, s ∈ 0..1000 inout) { s := p.h }
export fn main() {
` + cell + `    p = record { l : 1, h : 8 }
    f(p, s)
    io.print_int(s)
}
`, "8"},
		"a cell and a buffer": {`use io
fn f(s ∈ 0..1000 inout, b ∈ Array(0..255) linear, n ∈ 0..10) where 1 <= len(b) {
    s := n
    b[0] := n
}
export fn main() {
` + cell + buf + `    f(s, b, 7)
    io.print_int(s * 10 + b[0])
}
`, "77"},
		"all of them": {p + `fn f(p ∈ P, s ∈ 0..1000 inout, b ∈ Array(0..255) linear) (q ∈ P, n ∈ 0..20) where 1 <= len(b) ensure n <= 20 {
    s := p.h
    b[0] := p.l
    (record { l : p.h, h : p.l }, p.l + p.h)
}
export fn main() {
` + cell + buf + `    (q, n) = f(record { l : 1, h : 8 }, s, b)
    (q2, n2) = f(if n > 5 { q } else { record { l : 0, h : 0 } }, s, b)
    io.print_int(q2.l * 10000 + n2 * 1000 + q.l * 100 + b[0] * 10 + s)
}
`, "19881"},
	}
	for name, c := range progs {
		for _, target := range []string{"go", "js", "java", "windows"} {
			if got, err := runOn(t, c.src, target); err != nil || got != c.want {
				t.Errorf("%s: %s: %q, %v; want %s", target, name, got, err, c.want)
			}
		}
	}
	for name, c := range map[string]struct{ in, was, now string }{
		"a claim on its leaves":                            {"", "p.l <= p.h", "p.h <= p.l"},
		"several results, one a record, and a lent buffer": {"", "a <= p.h", "p.h < a"},
		"records nested and beside each other":             {"", "q.x == 0", "q.x == 1"},
	} {
		src := strings.Replace(progs[name].src, c.was, c.now, 1)
		if _, err := runOnMayFail(t, src, "go"); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`") {
			t.Errorf("%s: a false claim on a leaf: want it refused, got %v", name, err)
		}
	}
	defer oldPath()() // the old reducer's faults: their rules and these witnesses go at step 5(e1)
	for _, c := range []struct {
		plant *bool
		what  string
		prog  string
	}{
		{&core.PlantLentBesideRecord, "the isomorphism outside the borrow", "a record and a lent buffer"},
		{&core.PlantCellParamUnlowered, "a cell's operations unread", "a cell and a declared number"},
		{&core.PlantPatternsValueACall, "what a pattern takes apart read as a call", "a cell and several results"},
		{&core.PlantViewKeepsPlace, "a view of the cell", "a cell and a record"},
		{&core.PlantLeafRedexKept, "the leaf a redex", "a cell and a record parameter"},
		{&core.PlantVariantHidesLent, "the buffer's scope inside the variant", "a cell and a buffer"},
		{&core.PlantLeafSetNoPremise, "a leaf's set no premise", "all of them"},
	} {
		// a claim's condition is reduced where it is made, and again at the end (trpdocument-2026-12-01, putorder-2026-12-01)
		*c.plant, core.PlantHoistedUnread, core.PlantClaimsFieldStuck = true, true, true
		_, err := runOnMayFail(t, progs[c.prog].src, "go")
		*c.plant, core.PlantHoistedUnread, core.PlantClaimsFieldStuck = false, false, false
		if err == nil {
			t.Errorf("%s: want %q refused, the fault seen", c.what, c.prog)
		}
	}
}
