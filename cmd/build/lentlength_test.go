package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// a place in a table that is lent, answered: it is at most the table's length, which the second call and what is made after it rest on
const placeInLent = `use io
use os

// puts x at the first free place of t, and answers where: len(t) at most, where there is none
fn place(t ∈ Array(0..1000) inout, x ∈ 1..1000) (r ∈ Nat) {
    at = loop i = 0 { i >= len(t) -> i; t[i] == 0 -> i; else -> again(i + 1) }
    if at < len(t) { t[at] := x } else { () }
    at
}

export fn main() {
    k = len(os.Args()) % 50 + 1
    var t := array { 0 : i ∈ 0..k + 2 }
    a = place(t, k)
    b = place(t, k + 1)
    if a < len(t) { io.print_int(t[a]) } else { () }
    io.print_int(t[if b < len(t) { b } else { 0 }])
    io.print_int(len(alloc(array { i : i ∈ 0..len(t) - a })))
    io.print_line("")
}
`

// two tables of two lengths, each handed back as long as it was lent
const twoHandedBack = `use io
use os

// swaps a place of each, and answers how many it could
fn cross(a ∈ Array(0..1000) inout, b ∈ Array(0..1000) inout, i ∈ 0..100) (r ∈ 0..1) {
    loop j = 0 { j >= 3 || j >= len(a) -> (); else -> { a[j] := (a[j] * 3 + j) % 1001; again(j + 1) } }
    if i < len(a) && i < len(b) { x = a[i]; a[i] := b[i]; b[i] := x; 1 } else { 0 }
}

export fn main() {
    k = len(os.Args()) % 50 + 1
    var a := array { i : i ∈ 0..k + 2 }
    var b := array { 10 * i : i ∈ 0..k + 6 }
    n = cross(a, b, k) + cross(a, b, k + 1)
    assert len(a) == k + 3 && len(b) == CLAIM
    io.print_int(n + a[k + 2] + b[k + 6])
    io.print_line("")
}
`

// what a number is at most where the table is longer than another: asked at the function's beginning, where it has handed nothing back yet
const onlyRead = `use io
use os

fn f(t ∈ Array(0..1000) inout, n ∈ 1..60) (r ∈ Int) {
    loop i = 0, s = 0 { i >= len(t) || i >= 100 -> s; else -> again(i + 1, s + t[i]) }
}

export fn main() {
    k = len(os.Args()) % 50 + 1
    var t := array { i % 50 : i ∈ 0..k + 2 }
    a = f(t, k)
    io.print_int(a * 1000000)
    io.print_line("")
}
`

func TestAnAnswerIsRelatedToALentTable(t *testing.T) {
	closing(t)
	if n := openedOf(t, placeInLent, "go", "2 3 6"); n != 0 {
		t.Errorf("%d bodies are opened for what the place is at most", n)
	}
	if n := openedOf(t, onlyRead, "go", "10000000"); n != 0 {
		t.Errorf("%d bodies are opened of one that is lent a table and reads it", n)
	}
	if !planted.Due(t) {
		return
	}
	for what, fault := range map[string]*bool{"PlantLentUnrelated": &ir.PlantLentUnrelated, "PlantHandedBackByItsWord": &ir.PlantHandedBackByItsWord} {
		*fault = true
		n := openedOf(t, placeInLent, "go", "2 3 6")
		*fault = false
		if n == 0 {
			t.Errorf("%s: no body is opened with it on", what)
		}
	}
}

func TestTablesHandedBackAreAsLong(t *testing.T) {
	closing(t)
	if n := openedOf(t, strings.Replace(twoHandedBack, "CLAIM", "k + 7", 1), "go", "86"); n != 0 {
		t.Errorf("%d bodies are opened for how long the tables are that are handed back", n)
	}
	// the other's length is none of its own
	if _, err := runOnMayFail(t, strings.Replace(twoHandedBack, "CLAIM", "k + 3", 1), "go"); !says(err, "k + 3") {
		t.Errorf("the second is said to be as long as the first: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantHandedBackByItsWord = true
	n := openedOf(t, strings.Replace(twoHandedBack, "CLAIM", "k + 7", 1), "go", "86")
	ir.PlantHandedBackByItsWord = false
	if n == 0 {
		t.Error("no body is opened with the two told apart by their word")
	}
}
