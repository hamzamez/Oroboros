package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const (
	textsOwn = `use io
use time
fn more(S, x ∈ S) (r ∈ S) { x ++ "a" }
set Not = set { s ∈ String : s != "aa" }
export fn main() () { io.print_line(more(Not, "a")) }
`

	oneAlone = `use io
use time
fn lone(S, m ∈ Int, x ∈ S) (r ∈ Int) where ∀ u ∈ S : ∀ v ∈ S : u == v ensure r < m { m }
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 5 }
    io.print_int(lone(n..n, 4, n))
}
`

	twoSets = `use io
use time
fn mix(S, T, x ∈ S, y ∈ T) (r ∈ T) { x }
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 5 }
    io.print_int(mix(0..n, 0..n - 1, n, 0))
}
`

	rowsHeap = `use next/heap
use io
use time
set P = record { x ∈ Int, y ∈ Int }
set Up = set { p ∈ P : p.x <= p.y }
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 5 }
    var q := record { items : array { record { x : 0, y : 0 } : _ ∈ 0..n }, size : 0 }
    heap.push(Up, q, record { x : 1, y : n }, fn(a, b) { a.y - b.y })
    heap.push(Up, q, record { x : 1, y : 2 }, fn(a, b) { a.y - b.y })
    p = heap.pop(Up, q, fn(a, b) { a.y - b.y })
    assert p.x <= p.y
    io.print_int(p.y)
}
`

	turned = `use io
use time
fn turned(is ∈ fn(x ∈ Int) (Bool) pure, t ∈ Array(set { x ∈ Int : is(x) }) inout) (r ∈ set { x ∈ Int : is(x) }) where len(t) > 0 {
    loop i = 0 { i + 1 < len(t) -> { x = t[i]; t[i] := t[i + 1]; t[i + 1] := x; again(i + 1) }; else -> () }
    t[0]
}
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 5 }
    var t := array { n - k : k ∈ 0..3 }
    r = turned(fn(x) { x <= n }, t)
    io.print_int(r)
}
`

	setTo = `use io
use time
fn turned(is ∈ fn(x ∈ Int) (Bool) pure, t ∈ Array(set { x ∈ Int : is(x) }) inout, y ∈ Int) (r ∈ set { x ∈ Int : is(x) }) where len(t) > 0 {
    loop i = 0 { i + 1 < len(t) -> { t[i] := y; again(i + 1) }; else -> () }
    t[0]
}
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 5 }
    var t := array { n - k : k ∈ 0..3 }
    r = turned(fn(x) { x <= n }, t, 9)
    io.print_int(r)
}
`

	lentKnown = `use sort
use io
use time
fn swap(t ∈ Array(Int) inout) () where len(t) > 1 ensure ∀ y ∈ Int : sort.count(Int, t', 0, y) == sort.count(Int, t, 0, y) { x = t[0]; t[0] := t[1]; t[1] := x }
fn both(q ∈ record { items ∈ Array(Int) } inout) () where len(q.items) > 1 { swap(q.items) }
export fn main() () {
    t = array { 7, 3, 9, 4 }
    var q := record { items : array { if k < len(t) { t[k] } else { 0 } : k ∈ 0..5 } }
    both(q)
    io.print_int(q.items[0])
}
`

	oddGiven = `use io
use time
fn f(c ∈ fn(x ∈ set { x ∈ Int : x % 2 == 0 }) (Int) pure, y ∈ Int) (r ∈ Int) { c(y) }
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 5 }
    io.print_int(f(fn(x) { if x % 2 == 0 { 1 } else { 0 } }, n))
}
`

	pastGiven = `use io
use time
fn f(S, c ∈ fn(x ∈ S) (Int) pure, y ∈ Int) (r ∈ Int) { c(y) }
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 5 }
    t = array { 1, 2, 3, 4 }
    io.print_int(f(0..n - 2, fn(x) { t[x] }, n))
}
`

	evenGiven = `use io
use time
fn f(c ∈ fn(x ∈ set { x ∈ Int : x % 2 == 0 }) (Int) pure, y ∈ Int) (r ∈ Int) ensure r == c(2 * y) { c(2 * y) }
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 5 }
    io.print_int(f(fn(x) { if x % 2 == 0 { 1 } else { 0 } }, n))
}
`

	inGiven = `use io
use time
fn f(S, c ∈ fn(x ∈ S) (Int) pure, y ∈ S) (r ∈ Int) ensure r == c(y) { c(y) }
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 5 }
    t = array { 1, 2, 3, 4 }
    io.print_int(f(0..n - 2, fn(x) { t[x] }, n - 3))
}
`

	belowGiven = `use io
use time
fn f(m ∈ Int, c ∈ fn(x ∈ set { x ∈ Int : x <= m }) (Int) pure, y ∈ Int) (r ∈ Int) where y <= m { c(y) }
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 5 }
    t = array { 1, 2, 3, 4 }
    io.print_int(f(n - 2, fn(x) { if 0 <= x { t[x] } else { 0 } }, n - 3))
}
`

	pairGiven = `use io
use time
set Q = set { p ∈ record { a ∈ Int, b ∈ Int } : p.a <= p.b }
fn f(c ∈ fn(x ∈ Q) (Int) pure, y ∈ Int) (r ∈ Int) { c(record { a : y, b : 3 }) }
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 5 }
    t = array { 1, 2, 3, 4 }
    io.print_int(f(fn(x) { if 0 <= x.a && x.b <= 3 { t[x.a] } else { 0 } }, n))
}
`

	afterGiven = `use io
use time
fn f(c ∈ fn(x ∈ 0..3, y ∈ set { y ∈ Int : y <= x }) (Int) pure, y ∈ Int) (r ∈ Int) { c(3, y) }
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 5 }
    t = array { 1, 2, 3, 4 }
    io.print_int(f(fn(x, y) { if y >= 0 { t[y] } else { 0 } }, n))
}
`

	placesHeap = `use io
use next/heap
use time
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 5 }
    rank = array { (k * 3) % 7 : k ∈ 0..n }
    q = heap.new(0..n, 0, n + 1, fn(x, y) { rank[x] - rank[y] })
    loop i = 0 invariant 0 <= i && i <= n + 1 && q.ok() && q.size() == i { i <= n -> { q.push(i); again(i + 1) }; else -> () }
    loop i = 0 invariant 0 <= i && i <= n + 1 && q.ok() && q.size() == n + 1 - i { i <= n -> { io.print_int(rank[q.pop()]); again(i + 1) }; else -> () }
}
`

	lawOfNone = `use io
use time
set Never(S) = set { c ∈ fn(u ∈ S) (Int) pure : ∀ u ∈ S : c(u) < c(u) }
set Nobody = set { x ∈ Nat : x < 0 }
fn no(S, t ∈ Array(S), m ∈ Int, c ∈ Never(S)) (r ∈ Int) ensure len(t) <= 5 ⇒ r < m { if len(t) > 5 { c(t[0]) } else { m } }
export fn main() () {
    n = if time.unix() < 0 { 1 } else { 0 }
    io.print_int(no(Nobody, alloc(array { 0 : _ ∈ 0..n - 1 }), 7, fn(x) { x }))
}
`
)

// A SECOND DEFINITION IS PROVEN BY THE FIRST, at texts (ADR 0319, eval/family.go): what is written for any S only hands on what it is given of S, so what is proven where S is every text is so where S is {x ∈ B : φ}. Asked
// here is that the heap, whose order is one among the places of a table alone, is proven so, of numbers and of rows; and that the reasoning is held to its premises: a body that makes an element is no proof for another set,
// nor is a header that says how many there are, a law that no function obeys, or two sets of one sort.
func TestASecondDefinitionIsProvenByTheFirst(t *testing.T) {
	planted.Beside(t)
	answersOn(t, placesHeap, "0 1 2 3 5 6", "go", "windows")
	answersOn(t, rowsHeap, "2", "go", "browser")
	for _, c := range [][2]string{{textsOwn, "!more, line"}, {oneAlone, "!lone, line"}, {twoSets, "!mix, line"}, {lawOfNone, "!no, line"}} {
		answersOn(t, c[0], c[1], "go")
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantConditionProvenApart, rowsHeap, "2", "go")
	withFault(t, &eval.PlantFiniteLawUnread, rowsHeap, "2", "go")
	withFault(t, &eval.PlantDomainOwedAgain, rowsHeap, "2", "go")
	withFault(t, &eval.PlantTextsOwnUnasked, textsOwn, "!more, line", "go")
	withFault(t, &eval.PlantFiniteSetFree, oneAlone, "!lone, line", "go")
	withFault(t, &eval.PlantFreeProofOfRanges, twoSets, "!mix, line", "go")
	withFault(t, &eval.PlantLawOfNoneTaken, lawOfNone, "!no, line", "go")
}

// A GIVEN FUNCTION IS APPLIED IN ITS DOMAIN, and that is of the body's proof: what its header says of the arguments, by a range or by a condition, is owed there, of every function there is, and so of none again at a copy of a
// body that is proven whole. The condition was owed at each copy alone, and left out of the proof.
func TestAGivenFunctionIsAppliedInItsDomain(t *testing.T) {
	planted.Beside(t)
	for _, c := range [][2]string{{oddGiven, "!f's c is applied where its header says"}, {pastGiven, "!f's c is applied where its header says"}, {pairGiven, "!f's c is applied where its header says"},
		{afterGiven, "!f's c is applied where its header says"}, {evenGiven, "1"}, {inGiven, "3"}, {belowGiven, "3"}} {
		answersOn(t, c[0], c[1], "go")
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantConditionOfAGivenUnproven, oddGiven, "!f's c is applied where its header says", "go")
	withFault(t, &eval.PlantConditionOfAGivenUnproven, pastGiven, "!f's c is applied where its header says", "go")
}

// WHAT A TABLE HOLDS IS IN ITS SET STILL WHERE A LOOP HAS MOVED IT ABOUT: φ of every element is tried as the loop's invariant, as a bound of every element is.
func TestATableTurnedIsInItsSet(t *testing.T) {
	planted.Beside(t)
	answersOn(t, turned, "4", "go", "browser")
	answersOn(t, setTo, "!turned, line", "go") // another number put in
	if !planted.Due(t) {
		return
	}
	withFault(t, &ir.PlantConditionUntried, turned, "4", "go")
}

// A `var` THAT IS LENT IS THE CALLER'S, whatever is known of what it holds: a definition that speaks of a function of the logic was given the value of a table made of what is known, and could not write it.
func TestALentTableKnownIsLent(t *testing.T) {
	planted.Beside(t)
	const of = "use next/heap\nuse io\nexport fn main() () {\n    h = heap.of(array { 7, 3, 9, 4 }, 0, 6, fn(x, y) { y - x })\n    h.push(8)\n    io.print_int(h.pop())\n    io.print_int(h.pop())\n}\n"
	answersOn(t, of, "9 8", "go", "windows")
	answersOn(t, lentKnown, "3", "go")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantLentTableRead, of, "9 8", "go")
}
