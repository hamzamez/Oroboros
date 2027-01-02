package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A BODY THAT IS LENT A PLACE IS COMPILED ONCE (ADR 0336): given what the place holds, it answers what is left in it, and then its own.

// lentRecords lends two parts of one record at once, and a record of a text and an Option.
const lentRecords = `use io
use os
set P = record { x ∈ 0..1000, y ∈ 0..1000 }
set S = record { p ∈ P, q ∈ P, name ∈ String, last ∈ Option(0..1000) }
fn mix(u ∈ P inout, v ∈ P inout, k ∈ 0..9) () {
    loop i = 0 { i >= k -> (); else -> { u.x := (u.x * 31 + v.y + i) % 1000; v.y := (v.y * 17 + u.x) % 1000; again(i + 1) } }
    if u.x > v.y { v.x := u.x - v.y } else { u.y := v.y - u.x }
}
fn note(s ∈ S inout, k ∈ 0..9) (Bool) {
    mix(s.p, s.q, k)
    if s.p.x % 2 == 0 { s.last := 'some(s.p.x); s.name := "even" } else { s.last := 'none; s.name := "odd" }
    if s.q.x > 500 { s.q.x := 0 }
    case s.last { 'some(n) -> n > 300; 'none -> false }
}
fn show(s ∈ S) () {
    io.print_line(s.name)
    io.print_int(s.p.x); io.print_int(s.p.y); io.print_int(s.q.x); io.print_int(s.q.y)
    case s.last { 'some(n) -> io.print_int(n); 'none -> io.print_int(0 - 1) }
}
export fn main() () {
    var s := record { p : record { x : len(os.Args()) % 1000, y : 7 }, q : record { x : 1, y : 2 }, name : "new", last : 'none }
    loop i = 0 { i >= 6 -> (); else -> { if note(s, i + 2) { show(s) }; again(i + 1) } }
    a = note(s, 3)
    show(s)
    mix(s.q, s.p, 4)
    show(s)
    if a { io.print_int(1) }
}
`

// lentDigit lends one number, whose set its caller reads a table by.
const lentDigit = `use io
use os
fn bump(n ∈ 0..9 inout, k ∈ 0..1000) () { loop i = 0 { i >= k -> (); else -> { if i % 3 == 1 { n := (n * 7 + i) % 10 }; if i % 5 == 2 { n := (n + k) % 10 }; if i % 7 == 3 { n := (n * n) % 10 }; again(i + 1) } } }
export fn main() () {
    var n := 3
    k = len(os.Args()) % 100 + 10
    bump(n, k); io.print_int(n); bump(n, k + 1); io.print_int(n); bump(n, k + 2); io.print_int(n)
    t = array { i * i : i ∈ 0..9 }
    io.print_int(t[n])
}
`

// lentSaid claims of what it leaves.
const lentSaid = `use io
use os
fn bump(n ∈ 0..9 inout, k ∈ 0..1000) (r ∈ 0..9) ensure r == n' && n' >= 1 { loop i = 0 { i >= k -> (); else -> { if i % 3 == 1 { n := (n * 7 + i) % 10 }; if i % 5 == 2 { n := (n + k) % 10 }; if i % 7 == 3 { n := (n * n) % 10 }; again(i + 1) } }; if n == 0 { n := 1 }; n }
export fn main() () {
    var n := 3
    k = len(os.Args()) % 100 + 10
    io.print_int(bump(n, k)); io.print_int(bump(n, k + 1)); io.print_int(100 / n); io.print_int(bump(n, k + 2))
}
`

func TestABodyLentAPlaceIsCompiledOnce(t *testing.T) {
	closing(t)
	for _, c := range []struct{ src, want string }{
		{lentRecords, "odd 889 212 0 162 -1 odd 97 647 744 162 -1"},
		{lentDigit, "1 1 4 16"},
		{lentSaid, "1 1 100 4"},
		{strings.Replace(lentDigit, "(n * n) % 10", "(n * n) % 11", 1), "!what it leaves in the cell it is lent is in 0..9; it leaves [0, 10]"},
		{strings.Replace(lentSaid, "n' >= 1", "n' >= 2", 1), "!n' >= 2"},
	} {
		answersOn(t, c.src, c.want, "go", "windows")
	}
	calls := func() int {
		was := eval.Bodies.Calls.Get()
		answersOn(t, lentDigit, "1 1 4 16", "go")
		return int(eval.Bodies.Calls.Get() - was)
	}
	if n := calls(); n < 3 {
		t.Errorf("%d calls of a body, and three lend it a place", n)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantLentCallOpened = true
	defer func() { eval.PlantLentCallOpened = false }()
	if n := calls(); n != 0 {
		t.Errorf("PlantLentCallOpened: %d calls of a body, and each was to be written out", n)
	}
}
