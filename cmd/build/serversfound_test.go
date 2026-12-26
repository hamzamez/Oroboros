package build

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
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

// A WATCHER THAT ENDS IS FORGOTTEN by the one it watches. Every process that asks a server watches it while it waits, and each was kept until the server's end. Those that live are told of its end still, the hand having
// gone round them many times.
func TestAWatcherThatEndsIsForgotten(t *testing.T) {
	const src = `use go/runtime
use go/runtime/MemStats
use io
set Ask = 'ask(Address(Said), 0..9) ∪ 'stop
set Said = 'said(Int) ∪ 'over ∪ 'died
fn server() () receive Ask { loop n = 0 { receive { 'ask(who, k) -> { send(who, 'said(k)); again(if n < 1000000 { n + 1 } else { n }) }; 'stop -> () } } }
fn client(s ∈ Address(Ask), boss ∈ Address(Said)) () receive Said {
    watch(s, 'died)
    send(s, 'ask(self, 7))
    receive { 'said(n) -> send(boss, 'said(n)); 'over -> (); 'died -> () }
}
export fn main() () receive Said {
    s = start(server())
    total = loop i = 0, t = 0 { i >= 300000 -> t; else -> {
        ignore(start(client(s, self)))
        receive { 'said(n) -> again(i + 1, (t + n) % 1000); 'over -> t; 'died -> t }
    } }
    ignore(io.print_int(total))
    m = runtime.newMemStats()
    runtime.GC()
    runtime.ReadMemStats(m)
    ignore(io.print_line(if MemStats.HeapAlloc(m) < 4000000 { "small" } else { "large" }))
    send(s, 'ask(self, 5))
    receive { 'said(n) -> ignore(io.print_int(n)); 'over -> (); 'died -> () }
}
`
	const told = `use io
set Ask = 'ask(Address(Said), 0..9) ∪ 'stop
set Said = 'said(Int) ∪ 'gone(Int)
fn server() () receive Ask { loop { receive { 'ask(who, k) -> { send(who, 'said(k)); again() }; 'stop -> () } } }
fn client(s ∈ Address(Ask), boss ∈ Address(Said), i ∈ 0..999, stays ∈ Bool) () receive Said {
    watch(s, 'gone(i))
    send(s, 'ask(self, 1))
    receive { 'said(_) -> (); 'gone(_) -> () }
    send(boss, 'said(1))
    if stays { receive { 'gone(n) -> send(boss, 'gone(n)); 'said(_) -> () } } else { () }
}
export fn main() () receive Said {
    s = start(server())
    loop i = 0 { i >= 1000 -> (); else -> { ignore(start(client(s, self, i, i % 100 == 7))); receive { 'said(_) -> (); 'gone(_) -> () }; again(i + 1) } }
    send(s, 'stop)
    ignore(io.print_int(loop n = 0, t = 0 { n >= 10 -> t; else -> receive { 'gone(k) -> again(n + 1, t + k); 'said(_) -> again(n, t) } }))
}
`
	answersOn(t, src, "0 small 5", "go")
	answersOn(t, told, "4570", "go", "windows", "browser")
	if !planted.Due(t) {
		return
	}
	withFault(t, &ir.PlantDeadWatchersKept, src, "0 small 5", "go")
}

// A MESSAGE FOR LATER COMES WHERE OTHERS DO: two that never stop asking and answering, and an alarm is heard among them, the clock being read once in so many messages.
func TestAMessageForLaterComesWhereOthersDo(t *testing.T) {
	const src = `use io
set Ask = 'ask(Address(Said), 0..9) ∪ 'stop
set Said = 'said(0..9) ∪ 'over
fn server() () receive Ask { loop { receive { 'ask(who, k) -> { send(who, 'said(k)); again() }; 'stop -> () } } }
fn alarm(boss ∈ Address(Said)) () receive Bool { send(self, true, 20); receive { _ -> send(boss, 'over) } }
export fn main() () receive Said {
    s = start(server())
    ignore(start(alarm(self)))
    send(s, 'ask(self, 1))
    n = loop n = 0 { n >= 20000000 -> n; else -> receive { 'said(_) -> { send(s, 'ask(self, 1)); again(n + 1) }; 'over -> n } }
    ignore(io.print_line(if n < 20000000 { "came" } else { "never came" }))
}
`
	answersOn(t, src, "came", "go", "windows", "browser")
	if !planted.Due(t) {
		return
	}
	withFault(t, &ir.PlantClockUnread, src, "came", "go")
}
