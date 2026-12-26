package build

import (
	"fmt"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A BUFFER LENT TO A HOST'S STATEMENT IS GIVEN BACK: the statement returns nothing, so what it answers is the buffer it was lent (ADR 0070), which was read as a table the host may have made, and every buffer so lent stayed until the program ended (views-2026-12-26). Seen by running: a thousand of them, and
// the process's heap holds no more after than before; and one that is answered, stored into and read after the call is still the caller's.
func TestABufferLentToAStatementIsGivenBack(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use os
use int
use windows/heapapi
use windows/shlwapi
fn live() (Int) { (s, ok) = heapapi.HeapSummary(heapapi.GetProcessHeap(), 0); if ok == 0 { 0 } else { s.cbAllocated } }
fn stripped(n ∈ 100..2000, k ∈ 0..9) (Array(0..255)) {
    var d := array { if i == 0 { 67 } else { if i == 1 { 58 } else { if i == 2 { 92 } else { if i < 9 { 97 + k } else { 0 } } } } : i ∈ 0..n }
    shlwapi.PathStripPathA(d)
    d[1] := d[0] / 2
    d
}
fn rounds(n ∈ 100..1000, m ∈ 0..1000) (0..999) {
    loop i = 0, s = 0 { i >= m -> s
        else -> {
            t = stripped(n + i % 7, i % 10)
            again(i + 1, (s * 3 + t[0] + 2 * t[1]) % 1000)
        }
    }
}
export fn main() {
    n = len(os.Args()) % 3 + 900
    w = rounds(n, 10)
    a = live()
    s = rounds(n, 1000)
    b = live()
    ignore(io.print_line(int.decimal(w) ++ " " ++ int.decimal(s) ++ (if b - a > 50000 { ", lost" } else { ", kept none" })))
}
`
	sum := func(m int) (s int) {
		for i := range m {
			c := 97 + i%10
			s = (s*3 + c + 2*(c/2)) % 1000
		}
		return
	}
	want := func(end string) string { return fmt.Sprint(sum(10), " ", sum(1000)) + end }
	for _, target := range bothWindows {
		if got, err := runOnMayFail(t, src, target); err != nil || got != want(", kept none") {
			t.Errorf("%s: %q, %v, want %q", target, got, err, want(", kept none"))
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantLentBufferLost = true
	got, err := runOnMayFail(t, src, "windows")
	ir.PlantLentBufferLost = false
	if err != nil || got != want(", lost") {
		t.Errorf("with the answer taken for the host's: %q, %v, want %q", got, err, want(", lost"))
	}
}
