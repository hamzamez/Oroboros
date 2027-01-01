package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A STORE IS INTO WHAT ITS PLACE HOLDS THEN (spec/eval.md §3): its index and its value come first, and the place is read after them. Read before, what the value wrote there was written over with what had been, or the
// program was refused for reading a buffer as it was (storeplace-2027-01-01).
func TestAStoreIsIntoWhatItsPlaceHoldsThen(t *testing.T) {
	planted.Beside(t)
	const whole = `use io
set S = record { t ∈ Array(0..100), n ∈ 0..100 }
fn bump(s ∈ S inout) (0..100) { s.t := array { 5, 6, 7 }; 3 }
export fn main() {
    var s := record { t : array { 1, 2, 3 }, n : 0 }
    s.t[0] := bump(s)
    io.print_int(s.t[0] * 10 + s.t[1])
    var t := array { 1, 2, 3 }
    t[0] := { t := array { 5, 6, 7 }; 3 }
    io.print_int(t[0] * 10 + t[1])
}
`
	const buffers = `use io
fn bump(t ∈ Array(0..100) inout) (0..100) where len(t) == 3 { t[1] := 7; 3 }
export fn main() {
    var b := array { 1, 2, 3 }
    b[0] := bump(b)
    io.print_int(b[0] * 10 + b[1])
    b[{ b[2] := 9; 1 }] := 4
    io.print_int(b[1] * 10 + b[2])
}
`
	const maps = `use io
export fn main() {
    var m := map(10)
    m[1] := 10
    m[2] := { remove(m, 1); 20 }
    remove(m, { m[3] := 5; 2 })
    loop k = 1 { k > 3 -> (); else -> { case m[k] { 'some(x) -> io.print_int(x); 'none -> io.print_int(0) }; again(k + 1) } }
}
`
	targets := []string{"go", "browser", "windows"}
	answersOn(t, whole, "36 36", targets...)
	answersOn(t, buffers, "37 49", targets...)
	answersOn(t, maps, "0 0 5", targets...)
	answersOn(t, messageStores, "9 70", "windows")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantStoreReadsFirst, whole, "36 36", "go")
	withFault(t, &eval.PlantStoreReadsFirst, buffers, "37 49", "go")
	withFault(t, &eval.PlantStoreReadsFirst, maps, "0 0 5", "go")
	withFault(t, &eval.PlantStoreReadsFirst, messageStores, "9 70", "windows")
}

// A message, run by the call that answers the value stored, writes another entry of the same table. (The window is made and never shown.)
const messageStores = `use win/print
use windows/winuser
use windows/windef
use windows/minwindef
set S = record { name ∈ Array(0..255), n ∈ 0..3 }
fn step(s ∈ S inout, h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) {
    case {
        m == 32768 -> { s.name[1] := 70; 5 }
        else -> winuser.DefWindowProcA(h, m, w, l)
    }
}
export fn main() {
    var s := record { name : array { 1, 2, 3, 4 }, n : 0 }
    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { step(s, h, m, w, l) }, cbClsExtra : 0, cbWndExtra : 0,
        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "OroStoreOrder" }
    ignore(winuser.RegisterClassA(wc))
    case winuser.CreateWindowExA(0, "OroStoreOrder", "", 0, 0, 0, 0, 0, 'none, 'none, 'none, 'none) {
        'some(h) -> {
            s.name[0] := (if winuser.SendMessageA(h, 32768, 0, 0) == 5 { 9 } else { 8 })
            ignore(print.print_int(s.name[0]))
            ignore(print.print_int(s.name[1]))
        }
        'none -> ignore(print.print_str("no window"))
    }
}
`
