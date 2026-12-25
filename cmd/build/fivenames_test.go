package build

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A PROGRAM DEFINES `concat`, `insert`, `build`, `table` AND `let` (ADR 0296), and `++`, `m[k] := v`, `var b := array {…}`, `array { e : k ∈ … }` and a block mean what they did beside its definitions.
// Written under the plain name, `++` in concat's own body is concat again, a recursion.
func TestAProgramDefinesTheFiveNames(t *testing.T) {
	const src = `use io
use int
fn concat(a ∈ String, b ∈ String) (String) { a ++ "-" ++ b }
fn insert(t ∈ Array(0..99), x ∈ 0..99) (0..9999) where len(t) > 0 { t[0] + x }
fn build(n ∈ 0..9) (0..99) { var b := array { 0 : _ ∈ 0..9 }; b[n] := 7; b[n] + n }
fn table(n ∈ 0..9) (0..99) { t = array { k * n : k ∈ 0..9 }; t[3] }
fn let(x ∈ 0..9) (0..100) { y = x + 1; y * y }
fn all(n ∈ 1..2) (String) {
    var m := map(8)
    m[n] := 5
    v = case m[n] { 'some(x) -> x; 'none -> 0 }
    concat(int.decimal(n), "x") ++ " " ++ int.decimal(insert(array { n, 2 }, 40) + build(n) + table(n) + let(n) + v) ++ " "
}
export fn main() () { ignore(io.print_line(all(1) ++ all(2))) }
`
	for _, target := range []string{"go", "browser", "windows"} {
		if got, err := runOnMayFail(t, src, target); err != nil || got != "1-x 61 2-x 71" {
			t.Errorf("%s: %q, %v", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantOperatorBare = true
	defer func() { core.PlantOperatorBare = false }()
	if got, err := runOnMayFail(t, src, "go"); err == nil && got == "1-x 61 2-x 71" {
		t.Error("PlantOperatorBare: `++` under the plain name is still the operator")
	}
}
