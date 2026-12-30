package build

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A CONTAINER IS ONE THING (onerecord-2026-12-29): a queue, a heap and a tree are lent as one record whose set says what holds of it, where a table and the counts beside it were lent apart and one could be
// another's. Asked here: what each function promises, part by part, each part broken once and refused where it is written; that a function of a program's own takes one and proves something of it; and that a
// record that is none is refused where it is lent.

// oneBroken compiles src, which the module as it is takes, with each fault in it, which is to be refused by the function it says.
func oneBroken(t *testing.T, module, src string, faults [][3]string) {
	t.Helper()
	b, err := os.ReadFile("../../lib/next/" + module + ".oro")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range faults {
		if n := strings.Count(string(b), f[0]); n != 1 {
			t.Fatalf("%s.oro has %q %d times, and the fault changes it once", module, f[0], n)
		}
		refusedWith(t, f[1]+" for "+f[0], src, map[string]string{module: strings.Replace(string(b), f[0], f[1], 1)}, f[2])
	}
}

// ringLent proves the law of a queue of whoever lends one: what goes in first comes out first, and one taken and put again is behind the others.
const ringLent = `use io
use time
use next/ring
fn first(q ∈ ring.Ring(Int) inout, a ∈ Int, b ∈ Int) (x ∈ Int) where q.size == 0 && len(q.items) > 1 ensure x == a && q'.size == 1 && ring.at(q', 0) == b { ring.put(q, a); ring.put(q, b); ring.take(q) }
fn turned(q ∈ ring.Ring(String) inout) () where q.size > 1
    ensure q'.size == q.size && (∀ k ∈ 0..q.size - 2 : ring.at(q', k) == ring.at(q, k + 1)) && ring.at(q', q.size - 1) == ring.at(q, 0) { x = ring.take(q); ring.put(q, x) }
export fn main() () {
    var q := record { items : array { 0 : _ ∈ 0..2 }, head : 2, size : 0 }
    io.print_int(first(q, 5, (if time.unix() < 0 { 9 } else { 7 })))
    io.print_int(ring.take(q))
    var w := record { items : array { "" : _ ∈ 0..2 }, head : 0, size : 0 }
    ring.put(w, "a"); ring.put(w, "b"); ring.put(w, "c")
    turned(w); turned(w)
    io.print_line(ring.at(w, 0) ++ ring.at(w, 1) ++ ring.at(w, 2))
}
`

func TestARingIsOneThing(t *testing.T) {
	planted.Beside(t)
	answersOn(t, ringLent, "5 7 cab", "go", "windows", "browser")
	answersOn(t, strings.Replace(ringLent, "ring.at(q', q.size - 1) == ring.at(q, 0)", "ring.at(q', q.size - 1) == ring.at(q, 1)", 1), "!turned, line", "go")
	answersOn(t, strings.Replace(ringLent, "head : 0,", "head : 3,", 1), "!q.head < len(q.items)", "go")
	if !planted.Due(t) {
		return
	}
	const mine = "the body does not establish its `ensure`"
	oneBroken(t, "ring", ringLent, [][3]string{
		{"    q.items[slot(q.head, q.size, len(q.items))] := x\n", "    q.items[q.head] := x\n", mine},                             // in the first's place
		{"    q.size := q.size + 1\n", "    q.size := q.size + 0\n", mine},                                                         // not counted
		{"    q.size := q.size - 1\n", "    q.size := q.size - 0\n", mine},                                                         // still there
		{"else { 0 } // `slot", "else { q.head } // `slot", mine},                                                                  // the end not gone round
		{"{ q.head + 1 } else { 0 }", "{ q.head } else { 0 }", mine},                                                               // the same one again
		{"    x = q.items[q.head]\n", "    x = q.items[q.head]\n    q.items[slot(q.head, q.size - 1, len(q.items))] := x\n", mine}, // the last is lost
	})
}

// heapLent takes a heap of any order from whoever has one, and proves that what it takes out of it comes in that order.
const heapLent = `use io
use time
use order
use next/heap
fn two(S, q ∈ heap.Heap(S, c) inout, c ∈ order.Preorder(S)) (a ∈ S, b ∈ S) where 1 < q.size ensure q'.size == q.size - 2 && c(a, b) <= 0 { a = heap.pop(S, q, c); b = heap.pop(S, q, c); (a, b) }
export fn main() () {
    k = if time.unix() < 0 { 9 } else { 7 }
    var h := array { (i + 3) * k % 10 : i ∈ 0..5 }
    var q := record { items : h, size : 5 }
    heap.arrange(0..9, q, fn(x, y) { y - x })
    heap.push(0..9, q, 6, fn(x, y) { y - x })
    (a, b) = two(0..9, q, fn(x, y) { y - x })
    io.print_int(a * 10 + b)
}
`

// fenwickLent gives a tree to a function of its own, which proves what it says of the things alone.
const fenwickLent = `use io
use time
use next/algebra
use next/fenwick
fn twice(S, m ∈ algebra.Commutative(S), q ∈ fenwick.Tree(S, m) inout, i ∈ Nat, x ∈ S) () where i < len(q.things)
    ensure q'.things[i] == m.op(m.op(q.things[i], x), x) && (∀ k ∈ 0..len(q.things) - 1 : k != i ⇒ q'.things[k] == q.things[k]) { fenwick.add(S, q, i, x, m); fenwick.add(S, q, i, x, m) }
export fn main() () {
    way = algebra.modulo(2^32).plus
    var a := array { 0 : _ ∈ 0..9 }
    var t := array { 0 : _ ∈ 0..9 }
    assert fenwick.empty(0..2^32 - 1, a, 10, way)
    assert fenwick.empty(0..2^32 - 1, t, 10, way)
    var q := record { things : a, nodes : t }
    twice(0..2^32 - 1, way, q, 3, if time.unix() < 0 { 9 } else { 7 })
    twice(0..2^32 - 1, way, q, 5, 4)
    io.print_line(decimal(fenwick.upto(0..2^32 - 1, q, 5, way)) ++ " " ++ decimal(fenwick.stretch(0..2^32 - 1, q, 4, 10, way)) ++ " " ++ decimal(q.things[3]))
}
`

func TestATreeOfSumsIsOneThing(t *testing.T) {
	planted.Beside(t)
	answersOn(t, fenwickLent, "14 8 14", "go", "windows", "browser")
	answersOn(t, strings.Replace(fenwickLent, "ensure q'.things[i] == m.op(m.op(q.things[i], x), x)", "ensure q'.things[i] == m.op(q.things[i], x)", 1), "!twice(0..2^32-1), line", "go")
	answersOn(t, strings.Replace(fenwickLent, "    var t := array { 0 :", "    var t := array { 1 :", 1), "!empty(0..2^32-1) requires", "go") // nodes that say another thing
	if !planted.Due(t) {
		return
	}
	const mine = "the body does not establish its `ensure`"
	oneBroken(t, "fenwick", fenwickLent, [][3]string{
		{"    a[i] := m.op(a[i], x)\n", "", "put_once(0..2^32-1) requires"},                                                     // in the nodes and not in the things
		{"{ walked(S, q.nodes, k, m) }", "{ walked(S, q.nodes, k / 2, m) }", mine},                                   // of fewer
		{"{ without(S, walked(S, q.nodes, i, m), walked", "{ without(S, walked(S, q.nodes, i / 2, m), walked", mine}, // too little taken out
		{"{ put_in(S, q.nodes, q.things, i, x, m) }", "{ put_in(S, q.nodes, q.things, i / 2, x, m) }", mine},         // with another thing
	})
}

// keyedLent gives a queue whose keys change to a function of its own, which proves by what `set_key` and `pop` promise that what it takes is no farther than what it put.
const keyedLent = `use io
use time
use next/keyed
fn nearest(q ∈ keyed.Keyed(up) inout, x ∈ Nat, k ∈ Int, up ∈ keyed.Tree) (y ∈ Nat) where x < len(q.key)
    ensure y < len(q.key) && q'.key[y] <= k && !keyed.holds(q', y) { keyed.set_key(q, x, k, up); keyed.pop(q, up) }
export fn main() () {
    k = if time.unix() < 0 { 9 } else { 7 }
    var a := array { 100 : _ ∈ 0..4 }
    var h := array { v : v ∈ 0..4 }
    var p := array { v : v ∈ 0..4 }
    var key := array { 100 : _ ∈ 0..4 }
    assert keyed.closed(a, h, p, key, 0, 5, keyed.parent)
    var q := record { items : h, ranks : a, place : p, key : key, size : 0 }
    keyed.set_key(q, 3, k, keyed.parent)
    io.print_int(nearest(q, 1, 8, keyed.parent))
    io.print_int(if keyed.offer(q, 1, 6, keyed.parent) { keyed.pop(q, keyed.parent) } else { 9 })
}
`

func TestAKeyedHeapIsOneThing(t *testing.T) {
	planted.Beside(t)
	answersOn(t, keyedLent, "3 1", "go", "windows", "browser")
	if !planted.Due(t) {
		return
	}
	const mine = "the body does not establish its `ensure`"
	oneBroken(t, "keyed", keyedLent, [][3]string{
		{"{ if k < q.key[x] {", "{ if k <= q.key[x] {", mine}, // the same key taken for a less
		{"{ set_in(q.ranks, q.items, q.place, q.key, q.size, x, k, up) }", "{ set_in(q.ranks, q.items, q.place, q.key, q.size, x, k + 1, up) }", mine}, // another key
	})
}

func TestAHeapIsOneThing(t *testing.T) {
	planted.Beside(t)
	answersOn(t, heapLent, "98", "go", "windows", "browser") // of 1 8 5 2 9 and 6
	answersOn(t, strings.Replace(heapLent, "c(a, b) <= 0", "c(b, a) <= 0", 1), "!two(0..9), line", "go")
	answersOn(t, strings.Replace(heapLent, "    heap.arrange(0..9, q, fn(x, y) { y - x })\n", "", 1), "!push(0..9) requires", "go") // a table that nobody arranged
	if !planted.Due(t) {
		return
	}
	const mine = "the body does not establish its `ensure`"
	oneBroken(t, "heap", heapLent, [][3]string{
		{"    q.items[q.size] := x\n", "    q.items[q.size] := q.items[0]\n", mine},              // another thing
		{"    x = q.items[0]\n", "    x = q.items[q.size - 1]\n", "pop"},                         // not the least
		{"    if q.size > 0 { sink(", "    if q.size > 1000 { sink(", mine},                      // the last left at the head
		{"    arranged(S, q.items, q.size, c,", "    arranged(S, q.items, q.size / 2, c,", mine}, // half of it
	})
}
