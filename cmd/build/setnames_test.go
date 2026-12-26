package build

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A SET'S NAMES ARE ITS OWN. A set written with parameters is a function of the logic, so it is what every λ is: its parameters bind, its own binders are named apart from what it is given, and what else it says is
// what the names are where it is written (wrong-answers.md, the sets that took another's name). The three faults are the three ways to lose it.
func TestASetsNamesAreItsOwn(t *testing.T) {
	src := map[string]string{
		"a": `use io
set Q = 0..100
set Box(Q) = 'full(Q) ∪ 'empty
fn w(b ∈ Box(0..5)) (Int) { case b { 'full(n) -> n; 'empty -> 0 } }
export fn main() () { ignore(io.print_int(w('full(50)))) }
`,
		"b": `use io
set Q = 'a ∪ 'b
set Box(Q) = 'full(Q) ∪ 'empty
fn w(b ∈ Box(0..5)) (Int) { case b { 'full(n) -> n; 'empty -> 0 } }
export fn main() () { ignore(io.print_int(w('full(3)))) }
`,
		"c": `use io
set Q = 0..100
set Up(Q) = 0..Q
fn w(b ∈ Up(5)) (Int) { b }
export fn main() () { ignore(io.print_int(w(50))) }
`,
		"d": `use io
n = 100
set Up(n) = 0..n
fn w(b ∈ Up(5)) (Int) { b }
export fn main() () { ignore(io.print_int(w(50))) }
`,
		"e2": `use io
set Up(n) = set { x ∈ Int : 0 <= x && x < n }
fn w(x ∈ 0..9, y ∈ Up(x)) (Int) { y }
export fn main() () { ignore(io.print_int(w(5, 3))) }
`,
		"e3": `use io
set From(n) = set { x ∈ Int : x >= n && x < 100 }
fn w(x ∈ 0..9, y ∈ From(x)) (Int) { y }
export fn main() () { ignore(io.print_int(w(5, 3))) }
`,
		"e4": `use io
set Rows(n) = set { t ∈ Array(0..9) : len(t) == 3 && (∀ i ∈ 0..2 : t[i] <= n) }
fn w(i ∈ 0..9, t ∈ Rows(i)) (Int) { t[0] }
export fn main() () { ignore(io.print_int(w(2, array { 1, 2, 2 }))) }
`,
		"f": `use io
set Q = 0..5
set Up(n) = Pair(Q, n)
set Pair(a, b) = record { l ∈ a, r ∈ 0..b }
use m
module m { set Q = 0..100
pub fn w(b ∈ Up(5)) (Int) { b.l } }
export fn main() () { ignore(io.print_int(m.w(record { l : 50, r : 1 }))) }
`,
		"g": `use io
top = 5
set Up(n) = Array(0..top)
module m { top = 100
pub fn w(b ∈ Up(5)) (Int) where len(b) == 1 { b[0] } }
use m
export fn main() () { ignore(io.print_int(m.w(array { 50 }))) }
`,
		"i": `use io
top = 5
set Few = set { x ∈ Int : 0 <= x && x <= top }
module m { top = 100
pub fn w(b ∈ Few) (Int) { b } }
use m
export fn main() () { ignore(io.print_int(m.w(50))) }
`,
		"j": `use io
fn ok(x ∈ Int) (Bool) { x <= 5 }
set Few(n) = set { x ∈ Int : 0 <= x && x <= n && ok(x) }
module m { fn ok(x ∈ Int) (Bool) { x <= 100 }
pub fn w(b ∈ Few(100)) (Int) { b } }
use m
export fn main() () { ignore(io.print_int(m.w(50))) }
`,
		"k": `use io
set Q = 'a ∪ 'b
set Up(n) = Array(Q)
module m { set Q = 'c ∪ 'd
pub fn w(b ∈ Up(3)) (Int) where len(b) == 1 { 4 } }
use m
export fn main() () { ignore(io.print_int(m.w(array { 'a }))) }
`,
	}
	const passed = "50"
	for _, c := range []struct{ of, want string }{
		{"a", "!is declared in 0..5, and a call passes 50"},
		{"b", "3"},
		{"c", "!is declared in 0..5"},
		{"d", "!is declared in 0..5"},
		{"e2", "3"},
		{"e3", "!w requires y >= x, which is false, with x = 5, y = 3"},
		{"e4", "1"},
		{"f", "!is declared in 0..5"},
		{"g", "!entry 1 is 50"},
		{"i", "!requires b <= 5"},
		{"j", "!the set Few is defined with the enclosing module's ok"},
		{"k", "!the set Up is defined with the enclosing module's Q"},
	} {
		answersOn(t, src[c.of], c.want, "go")
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		plant *bool
		of    string
		gives string
	}{
		{&core.PlantSetsParameterCaptured, "a", passed},
		{&core.PlantSetsBinderCaptures, "e3", "3"},
		{&core.PlantSetReadWhereUsed, "g", passed},
		{&core.PlantSetReadWhereUsed, "i", passed},
		{&core.PlantSetReadWhereUsed, "j", passed},
	} {
		*c.plant = true
		answersOn(t, src[c.of], c.gives, "go")
		*c.plant = false
	}
}
