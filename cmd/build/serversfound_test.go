package build

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// What the library's servers found of the compiler (gauntlet/results/servers-2026-12-26.md §5).

func withFault(t *testing.T, plant *bool, src, want, target string) {
	t.Helper()
	*plant = true
	defer func() { *plant = false }()
	notWithout(t, src, want, target)
}

// A PROCESS KEEPS A MAP OF PRODUCTS. Each process's map is a place of one table, whose Go type was spelled where a map to a product has no spelling: `new([]map[int]/*prod(…)?*/)`.
func TestAProcessKeepsAMapOfProducts(t *testing.T) {
	const src = `use io
set M = 'a(String) ∪ 'b(0..9)
set In = 'go(M) ∪ 'stop
fn keeper() () receive In {
    var q := map(4)
    loop { receive { 'go(m) -> { if len(q) < 4 { q[1] := m }; ignore(io.print_int(case q[1] { 'some(x) -> case x { 'a(s) -> len(utf8_encode(s)); 'b(n) -> n }; 'none -> 0 - 1 })); again() }
           'stop -> () } }
}
set End = 'gone ∪ 'tick
export fn main() () receive End { k = start(keeper()); watch(k, 'gone); send(k, 'go('a("xyz"))); send(k, 'go('b(4))); send(k, 'stop); receive { 'gone -> (); 'tick -> () } }
`
	answersOn(t, src, "3 4", "go", "windows", "browser")
	if !planted.Due(t) {
		return
	}
	withFault(t, &emit.PlantProductUnspelled, src, "3 4", "go")
}

// WHAT A STORE SAYS IS OF THE BUFFER STORED INTO. An address put in the outer of two tables was taken by the scope of the inner, and `array { 0 : … }` was a table of addresses.
func TestAnAddressInTheOuterOfTwoTables(t *testing.T) {
	const src = `use io
set W = 'b(0..9) ∪ 'e
fn w() () receive W { receive { 'b(n) -> ignore(io.print_int(n)); 'e -> () } }
set End = 'gone ∪ 'tick
export fn main() () receive End {
    var at := array { 'none : _ ∈ 0..3 }
    var n := array { 0 : _ ∈ 0..3 }
    c = start(w()); watch(c, 'gone)
    loop i = 0 { i == 2 -> (); else -> { if i == 0 { at[1] := 'some(c); n[1] := 4 } else { case at[i] { 'some(a) -> send(a, 'b(n[1])); 'none -> () } }; again(i + 1) } }
    receive { 'gone -> (); 'tick -> () }
}
`
	answersOn(t, src, "4", "go", "windows")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantInnermostTakesTheShape, src, "4", "go")
}

// A SET OF MESSAGES IS WHAT ITS ARGUMENTS SAY: `0..N - 1` of a constant N is a range wherever a set may stand, and as an argument's payload it was no set.
func TestASetOfMessagesIsWhatItsArgumentsSay(t *testing.T) {
	const src = `use io
N = 10
set B = 'x(0..N - 1) ∪ 'y
set A(T) = 'got(T) ∪ 'end
fn w() () receive A(B) { receive { 'got(b) -> ignore(io.print_int(case b { 'x(n) -> n; 'y -> 77 })); 'end -> () } }
set End = 'gone ∪ 'tick
export fn main() () receive End { c = start(w()); watch(c, 'gone); send(c, 'got('x(4))) ; receive { 'gone -> (); 'tick -> () } }
`
	answersOn(t, src, "4", "go", "windows")
	if !planted.Due(t) {
		return
	}
	withFault(t, &core.PlantEndsArithmeticLeft, src, "4", "go")
}
