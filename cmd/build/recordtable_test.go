package build

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

const recordTables = `use io
use int
use time
set List = record { t ∈ Array(Int), n ∈ Nat }
set Two = record { a ∈ List, b ∈ record { u ∈ Array(Int), v ∈ Array(Int) } }
fn four(k ∈ Int) (l ∈ List) ensure len(l.t) == 4 { record { t : array { k * i : i ∈ 0..3 }, n : 0 } }
fn put(b ∈ Array(Int) inout, i ∈ Nat, x ∈ Int) () where i < len(b) { b[i] := x }
fn push(l ∈ List inout, x ∈ Int) () where l.n < len(l.t) { l.t[l.n] := x; l.n := l.n + 1 }
fn add(l ∈ List inout, x ∈ Int) () {
    if l.n >= len(l.t) { l.t := array { if j < len(l.t) { l.t[j] } else { 0 } : j ∈ 0..2 * len(l.t) } } else { () }
    if l.n < len(l.t) { push(l, x) } else { () }
}
fn show(t ∈ Array(Int)) (String) { loop i = 0, s = "" { i >= len(t) -> s; else -> again(i + 1, s ++ int.decimal(t[i]) ++ " ") } }
`

// A TABLE IN A RECORD IS WRITTEN WHERE IT LIES, l.t[i] := v: in a cell of one's own, in one lent, two records deep, beside another component in one assignment, by a function it is lent to, and where it grows.
func TestATableInARecordIsWritten(t *testing.T) {
	t.Parallel()
	answersOn(t, recordTables+`export fn main() () {
    k = if time.unix() < 0 { 4 } else { 3 }
    var l := four(k)
    push(l, 50)
    push(l, 51)
    io.print_line(show(l.t))
    l.t[l.n], l.n := l.n, 9
    put(l.t, 3, k)
    io.print_line(show(l.t) ++ int.decimal(l.n))
    var w := record { a : four(1), b : record { u : array { k : _ ∈ 0..2 }, v : array { 7, k } } }
    loop i = 0 { i >= 3 -> (); else -> { w.b.u[i] := i * k; w.a.t[i + 1] := w.b.u[i] + w.a.t[i]; again(i + 1) } }
    w.b.v[1] := 5
    io.print_line(show(w.b.u) ++ show(w.b.v) ++ show(w.a.t))
    var g := record { t : array { 0 : _ ∈ 0..0 }, n : 0 }
    loop i = 0 { i >= 5 -> (); else -> { add(g, i * i); again(i + 1) } }
    io.print_line(show(g.t))
}
`, "50 51 6 9 50 51 2 3 9 0 3 6 7 5 0 0 3 9 0 1 4 9 16 0 0", "go", "windows", "browser")
	answersOn(t, recordTables+"export fn main() () { var l := four(3); l.t[0], l.t := 1, array { 0 }; io.print_line(show(l.t)) }\n", "!is written twice in one assignment", "go")
	answersOn(t, recordTables+"export fn main() () { var b := array { four(k) : k ∈ 0..2 }; b[1].t[0] := 1; io.print_line(show(b[1].t)) }\n", "!a table within a table's element is written whole", "go")
}

// A `var` OF A `var` IS ITS OWN (spec/local.md §1): what is written in the one is not in the other, tables and records of them.
func TestAVarOfAVarIsItsOwn(t *testing.T) {
	planted.Beside(t)
	const src = recordTables + `export fn main() () {
    k = if time.unix() < 0 { 4 } else { 3 }
    var b := array { k * i : i ∈ 0..3 }
    b[0] := 1
    var u := b
    b[0] := 2
    u[1] := 5
    var l := four(k)
    var m := l
    l.t[1] := 8
    m.t[2] := 9
    if k > 2 {
        var o := b
        o[3] := 0
        io.print_line(show(o))
    } else {
        ()
    }
    io.print_line(show(b) ++ show(u) ++ show(l.t) ++ show(m.t))
}
`
	const want = "2 3 6 0 2 3 6 9 1 5 6 9 0 8 6 9 0 3 9 9"
	answersOn(t, src, want, "go", "windows", "browser")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantVarShares, src, want, "go")
}

// THE PLACES OF ONE ASSIGNMENT ARE DISTINCT, a table and an entry of it among them.
func TestATableAndItsEntryAreOnePlace(t *testing.T) {
	planted.Beside(t)
	if !planted.Due(t) {
		return
	}
	core.PlantPlaceWrittenTwice = true
	defer func() { core.PlantPlaceWrittenTwice = false }()
	if refusedFor(t, recordTables+"export fn main() () { var l := four(3); l.t[0], l.t := 1, array { 0 }; io.print_line(show(l.t)) }\n", "go", "is written twice") {
		t.Error("PlantPlaceWrittenTwice: refused still")
	}
}

// A WINDOW'S STATE IS STATIC STORAGE, and an element of a table in it is written there: what a message read before is as it was. (The window is made and never shown.)
func TestAWindowsTableIsWrittenByElement(t *testing.T) {
	planted.Beside(t)
	const src = `use win/print
use windows/winuser
use windows/windef
use windows/minwindef
set S = record { name ∈ Array(0..255), n ∈ 0..3 }
fn step(s ∈ S inout, h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) {
    case {
        m == 32768 -> {
            was = s.name
            i = s.n
            s.name[i] := 70 + i
            s.n := if i < 3 { i + 1 } else { 0 }
            ignore(print.print_int(was[i]))
            ignore(print.print_int(s.name[0] + s.name[1]))
            0
        }
        else -> winuser.DefWindowProcA(h, m, w, l)
    }
}
export fn main() {
    var s := record { name : array { 1, 2, 3, 4 }, n : 0 }
    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { step(s, h, m, w, l) }, cbClsExtra : 0, cbWndExtra : 0,
        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "OroElement" }
    ignore(winuser.RegisterClassA(wc))
    case winuser.CreateWindowExA(0, "OroElement", "", 0, 0, 0, 0, 0, 'none, 'none, 'none, 'none) {
        'some(h) -> {
            ignore(winuser.SendMessageA(h, 32768, 0, 0))
            ignore(winuser.SendMessageA(h, 32768, 0, 0))
        }
        'none -> ignore(print.print_str("no window"))
    }
}
`
	const want = "1 72 2 141"
	answersOn(t, src, want, "windows")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantTrialOfBuffers, src, want, "windows")
	withFault(t, &eval.PlantFillForgetsLength, src, want, "windows")
}
