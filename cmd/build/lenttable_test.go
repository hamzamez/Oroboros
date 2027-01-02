package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A BODY THAT IS LENT A TABLE IS COMPILED ONCE (ADR 0336): it is given the buffer and answers the same one, first of what it answers, and the two functions read one storage at one width.

// lentState is what a printer of bytes carries: two tables and three values, lent by helpers to helpers.
const lentState = `use io
use os
set St = record { out ∈ Array(0..127), at ∈ 0..200, stack ∈ Array(0..1000), top ∈ 0..20, bad ∈ Bool }
fn emit(s ∈ St inout, b ∈ 0..127) () where len(s.out) == 200 && len(s.stack) == 20 ensure len(s'.out) == 200 && len(s'.stack) == 20 { if s.at < 200 { s.out[s.at] := b; s.at := s.at + 1 } else { s.bad := true } }
fn num(s ∈ St inout, n ∈ 0..1000) () where len(s.out) == 200 && len(s.stack) == 20 ensure len(s'.out) == 200 && len(s'.stack) == 20 { if n > 99 { emit(s, 48 + n / 100 % 10) }; if n > 9 { emit(s, 48 + n / 10 % 10) }; emit(s, 48 + n % 10); emit(s, 32) }
fn push(s ∈ St inout, x ∈ 0..1000) () where len(s.out) == 200 && len(s.stack) == 20 ensure len(s'.out) == 200 && len(s'.stack) == 20 { if s.top < 20 { s.stack[s.top] := x; s.top := s.top + 1 } else { s.bad := true } }
fn pop(s ∈ St inout) (0..1000) where len(s.out) == 200 && len(s.stack) == 20 ensure len(s'.out) == 200 && len(s'.stack) == 20 { if s.top > 0 { s.top := s.top - 1; s.stack[s.top] } else { s.bad := true; 0 } }
export fn main() () {
    var s := record { out : array { 0 : _ ∈ 0..199 }, at : 0, stack : array { 0 : _ ∈ 0..19 }, top : 0, bad : false }
    n = len(os.Args()) % 10
    push(s, n + 700); push(s, n * 31); push(s, 999)
    num(s, pop(s)); num(s, pop(s)); emit(s, 43); num(s, pop(s)); ignore(pop(s))
    loop i = 0 invariant len(s.out) == 200 && len(s.stack) == 20 { i >= 5 -> (); else -> { push(s, i * i * 7); again(i + 1) } }
    loop i = 0 invariant len(s.out) == 200 && len(s.stack) == 20 { i >= 5 -> (); else -> { num(s, pop(s)); again(i + 1) } }
    io.print_line(ascii(s.out, 0, s.at))
    if s.bad { io.print_int(1) } else { io.print_int(0) }
}
`

// lentWide lends tables whose callers' own stores are narrower than the body's, and keeps a copy of one across a call.
const lentWide = `use io
use os
fn bump(b ∈ Array(Int) inout, k ∈ 0..9) () where len(b) == 8 ensure len(b') == 8 { loop i = 0 { i >= 8 -> (); else -> { b[i] := (b[i] % 1000) * 3 + k + i; again(i + 1) } } }
fn twice(b ∈ Array(Int) inout, k ∈ 0..8) (Int) where len(b) == 8 ensure len(b') == 8 { bump(b, k); bump(b, k + 1); b[3] }
fn sum(b ∈ Array(Int)) (Int) { loop i = 0, s = 0 { i >= len(b) -> s % 100000; else -> again(i + 1, (s + b[i] % 100000) % 100000) } }
export fn main() () {
    n = len(os.Args()) % 5
    var b := array { 0 : _ ∈ 0..7 }
    var c := array { 9 : _ ∈ 0..7 }
    bump(b, n); io.print_int(sum(b))
    b[2] := 2^40; io.print_int(twice(b, n)); io.print_int(sum(b))
    io.print_int(twice(c, 3))
    old = alloc(c)
    c2 = alloc(array { b[i] + c[i] : i ∈ 0..7 })
    b[0] := 7
    bump(c, 1); io.print_int(sum(c)); io.print_int(sum(old)); io.print_int(sum(c2)); io.print_int(twice(b, 1))
}
`

// lentRead reads files into what the library's `readall` lends `readinto`.
const lentRead = `use io
use os
use result
fn odd(f ∈ String) (Int) where nulfree(f) { case os.ReadFile(f) { result.'ok(b) -> len(b) % 2; result.'err(e) -> 3 } }
export fn main() () { io.print_int(odd("no such a") + odd("no such b")) }
`

// lentMade lends a table made while running, whose storage ends after the body's answer is read.
const lentMade = `use io
use os
fn sum(t ∈ Array(0..1000), k ∈ 0..9) (0..1000) { loop i = 0, s = 0 { i >= len(t) -> s; else -> again(i + 1, (s * 3 + t[i] * k) % 1000) } }
fn fill(b ∈ Array(0..1000) inout, k ∈ 0..9) () { loop i = 0 { i >= len(b) -> (); else -> { b[i] := (b[i] * 7 + k + i) % 1000; again(i + 1) } } }
export fn main() () {
    n = len(os.Args()) % 10
    var b := array { 0 : _ ∈ 0..19 }
    fill(b, n); io.print_int(sum(b, 3)); fill(b, n + 1 - 1); io.print_int(sum(b, 4)); fill(b, 5); io.print_int(sum(b, n))
    var c := array { 200 : _ ∈ 0..n + 4 }
    fill(c, 3); io.print_int(sum(c, 1))
}
`

func TestABodyLentATableIsCompiledOnce(t *testing.T) {
	closing(t)
	// ask says how many bodies were opened, or ways of compiling src given up, and how many calls are of a body
	ask := func(src, want string, targets ...string) (fell, calls int) {
		t.Helper()
		f, n := eval.Bodies.Fell.Get()+eval.Bodies.Opened.Get(), eval.Bodies.Calls.Get()
		answersOn(t, src, want, targets...)
		return int(eval.Bodies.Fell.Get() + eval.Bodies.Opened.Get() - f), int(eval.Bodies.Calls.Get() - n)
	}
	state, wide, made := "999 31 +701 112 63 28 7 0 1", "36 53 1433 106 2628 864 2297 494", "870 280 330 871"
	for _, c := range []struct {
		src, want string
		opens     int // those read at two widths
		least     int
	}{{lentState, state, 0, 9}, {lentWide, wide, 1, 6}, {lentMade, made, 0, 4}} {
		for _, target := range []string{"go", "windows"} {
			if fell, calls := ask(c.src, c.want, target); fell > c.opens || calls < c.least {
				t.Errorf("%s: %d bodies opened, and %d calls are of a body, of %d\n%s", target, fell, calls, c.least, c.src)
			}
		}
	}
	// and what is read into it is no part of the file's handle, which is given up before the bytes are read
	if fell, _ := ask(lentRead, "6", "windows"); fell != 0 {
		t.Errorf("%d bodies opened of a file read into what its caller lends", fell)
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range []struct {
		name              string
		on                *bool
		src, want, target string
		writes            bool // that it opens none, and writes the calls out
	}{
		{"PlantLentLeftApart", &eval.PlantLentLeftApart, lentWide, wide, "go", false},
		{"PlantLentToABodyBorrowed", &ir.PlantLentToABodyBorrowed, lentMade, made, "windows", false},
		{"PlantLentToABodyUnfixed", &ir.PlantLentToABodyUnfixed, lentWide, wide, "go", false},
		{"PlantLentIsAPart", &ir.PlantLentIsAPart, lentRead, "6", "windows", false},
		{"PlantWrittenTableIsAPart", &ir.PlantWrittenTableIsAPart, lentRead, "6", "windows", false},
		{"PlantLentTableOpened", &eval.PlantLentTableOpened, lentState, state, "go", true},
		{"PlantMadeOfZeroOpened", &eval.PlantMadeOfZeroOpened, lentState, state, "go", true},
	} {
		*f.on = true
		fell, calls := ask(f.src, f.want, f.target)
		*f.on = false
		if f.writes && calls >= 9 || !f.writes && fell <= 1 {
			t.Errorf("%s: %d bodies opened and %d calls of a body", f.name, fell, calls)
		}
	}
}
