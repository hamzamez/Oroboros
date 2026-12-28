package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A MODE IS KEPT (spec/local.md §5): `inout` and `linear` are read at a call, so a
// place is lent to one call once, a definition with a mode is called by its name,
// and a λ's parameter is no place. Each program wrote to a copy nobody read and
// compiled. Planted: each rule off, and the program builds and prints what it did
// before, which is not what its source says.
func TestAModeIsKept(t *testing.T) {
	const inc = `use io
fn inc(x ∈ 0..1000 inout) { if x < 900 { x := x + 1 } }
`
	const two = `use io
fn both(x ∈ 0..1000 inout, y ∈ 0..1000 inout) { if x < 900 { x := x + 1 }; if y < 900 { y := y + 10 } }
`
	for _, c := range []struct {
		name, src, why string
		lost           string // what it printed
	}{
		{"one cell twice, a definition", two + `export fn main() { var n := 0; both(n, n); io.print_int(n) }`,
			"R2: one cell is lent to one call twice", "10"},
		{"one cell twice, a host", `use go
use go/fmt
use io
export fn main() { var a := 0; (n, e) = fmt.Sscan("1 2", a, a); ignore(e); io.print_int(a) }`,
			"R2: the cell a is lent to one call twice", "1"}, // Go's own, by hand, is 2
		{"a definition handed on", inc + `fn app(k) { var n := 0; k(n); n }
export fn main() { io.print_int(app(inc)) }`, "called by its name", "0"},
		{"a definition bound", inc + `export fn main() { var n := 0; k = inc; k(n); io.print_int(n) }`,
			"called by its name", "0"},
		{"a λ's parameter at a cell", inc + `fn app(k) { var n := 0; k(n); n }
export fn main() { io.print_int(app(fn(x) { inc(x) })) }`, "takes a cell in scope", "0"},
		{"a λ's parameter at a buffer", `use io
fn fill(b ∈ Array(0..1000) inout) { if len(b) > 0 { b[0] := 7 } }
fn app(k) { var b := array { 0 : _ ∈ 0..3 }; k(b); b[0] }
export fn main() { io.print_int(app(fn(x) { fill(x) })) }`, "takes a buffer in scope", "0"},
		{"a λ over the cell lent", `use io
fn inc(x ∈ 0..1000 inout, f) { if x < 900 { x := x + 1 }; y = f(); y }
export fn main() { var n := 0; y = inc(n, fn() { n }); io.print_int(y) }`,
			"is used by the λ", "0"},
		{"a λ writing another cell", `use io
fn inc(x ∈ 0..1000 inout, f) { f(); if x < 900 { x := x + 1 } }
export fn main() { var n := 0; var m := 0; inc(n, fn() { m := 5 }); io.print_int(n + m) }`,
			"writes m, and inc lends a place", "6"}, // right since effects-2026-12-01: the refusal is wider than it need be
		{"a λ writing a cell beside a buffer", `use io
fn fill(b ∈ Array(0..1000) inout, f) { f(); if len(b) > 0 { b[0] := 7 } }
export fn main() { var b := array { 0 : _ ∈ 0..3 }; var m := 0; fill(b, fn() { m := 5 }); io.print_int(m) }`,
			"writes m, and fill lends a place", ""}, // refused, and not by its rule, since latent-2026-12-01
	} {
		// a place is a static value (ADR 0205), read and written in program order, so a λ over the cell lent reads what inc
		// wrote, and a λ writing another cell writes it; these the old compiler refused are right (gains). A place lent twice
		// is P2's, and a mode given a value is refused at the header for what it takes.
		if ans, ok := map[string]string{"a λ over the cell lent": "1", "a λ writing another cell": "6", "a λ writing a cell beside a buffer": "5"}[c.name]; ok {
			if out, err := runOn(t, c.src, "go"); err != nil || out != ans {
				t.Errorf("%s: %q, %v; want %s", c.name, out, err, ans)
			}
			continue
		}
		if _, err := buildOnly(t, c.src, "go"); !says(err, c.why+"|is lent to one call of") {
			t.Errorf("%s: %v; want it refused with %q", c.name, err, c.why)
		}
	}
	// WHAT STAYS: two cells, a value beside a cell, one cell lent twice in turn, a
	// λ that reads another cell.
	for src, want := range map[string]string{
		`use io
fn inc(x ∈ 0..1000 inout, f) { y = f(); if x + y < 900 { x := x + y } }
export fn main() { var n := 0; var m := 5; m := 6; inc(n, fn() { m }); io.print_int(n) }`: "6",
		two + `export fn main() { var n := 0; var m := 0; both(n, m); io.print_int(n + m) }`:                                                    "11",
		inc + `export fn main() { var n := 0; inc(n); inc(n); io.print_int(n) }`:                                                                "2",
		"use io\nfn f(x ∈ 0..1000 inout, y ∈ 0..1000) { if y < 900 { x := y + 1 } }\nexport fn main() { var n := 5; f(n, n); io.print_int(n) }": "6",
	} {
		for _, target := range []string{"go", "js", "java"} {
			if out, err := runOn(t, src, target); err != nil || out != want {
				t.Errorf("%s on %s: %q, %v; want %q", src, target, out, err, want)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantModeTakesValue = true
	_, err := buildOnly(t, inc+"fn app(k) { var n := 0; k(n); n }\nexport fn main() { io.print_int(app(fn(x) { inc(x) })) }", "go")
	eval.PlantModeTakesValue = false
	if err == nil || strings.Contains(err.Error(), "takes a cell in scope") {
		t.Errorf("eval.PlantModeTakesValue: want it refused without the mode's sentence, got %v", err)
	}
	// P2: one place lent to one call twice, refused above, compiles under its fault; the evaluator then answers it by
	// reference, 11, since a place is a static value (ADR 0205)
	eval.PlantPlaceLentTwice = true
	out, err := runOnMayFail(t, two+`export fn main() { var n := 0; both(n, n); io.print_int(n) }`, "go")
	eval.PlantPlaceLentTwice = false
	if err != nil {
		t.Errorf("eval.PlantPlaceLentTwice: want both(n, n) built, got %q, %v", out, err)
	}
}
