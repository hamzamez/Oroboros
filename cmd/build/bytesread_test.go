package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A WORD OF A TABLE THAT A FUNCTION READS BY ITS BYTES IS GIVEN BACK WITH THE TABLE (docs/ownership-research.md, its fifth step): what the function is lent it gives back, so the word has no end but the table's. It was taken for one
// that leaves as a table of bytes, whose end asks no count, and so was given no share, and the table's words were kept for good.
const bytesRead = `use io
use int
use os
use windows/heapapi
fn live() (Int) { (s, ok) = heapapi.HeapSummary(heapapi.GetProcessHeap(), 0); if ok == 0 { 0 } else { s.cbAllocated } }
fn digest(t ∈ Array(0..255)) (0..65535) {
    u = loop i = 0, h = 7 { i >= len(t) -> h; t[i] == 32 -> again(i + 1, (h * 7 + 1) mod 65536); else -> again(i + 1, (h * 31 + t[i]) mod 65536) }
    v = loop i = 0, h = u { i >= len(t) -> h; t[i] == 101 -> again(i + 1, (h * 5 + 3) mod 65536); t[i] > 110 -> again(i + 1, (h * 3 + 11) mod 65536); else -> again(i + 1, (h * 37 + t[i]) mod 65536) }
    loop i = 0, h = v { i >= len(t) -> h; t[i] == 97 -> again(i + 1, (h * 9 + u) mod 65536); else -> again(i + 1, (h * 41 + t[i] * u) mod 65536) }
}
fn word(i ∈ 0..100000) (String) { "a word of some length " ++ int.decimal(i) }
fn rounds(n ∈ 0..100000) (0..65535) {
    loop i = 0, r = 0 { i >= n -> r; else -> {
        x = word(i)
        t = array { x, word(i + 1) }
        a = digest(utf8_encode(x)) + digest(utf8_encode(word(i + 2)))
        b = digest(utf8_encode(t[i mod 2]))
        again(i + 1, (r * 3 + a + b + digest(utf8_encode(t[(i + 1) mod 2])) + len(t)) mod 65536) } }
}
export fn main() () {
    n = len(os.Args()) % 3 + 900
    w = rounds(10 + n % 2)
    a = live()
    s = rounds(n)
    b = live()
    ignore(io.print_line(int.decimal(w) ++ " " ++ int.decimal(s) ++ " " ++ (if b - a > 10000 { "lost " ++ int.decimal(b - a) } else { "kept none" })))
}
`

func TestAWordReadByItsBytes(t *testing.T) {
	planted.Beside(t)
	want, err := runOnMayFail(t, strings.Replace(strings.Replace(bytesRead, "use windows/heapapi\n", "", 1), "(s, ok) = heapapi.HeapSummary(heapapi.GetProcessHeap(), 0); if ok == 0 { 0 } else { s.cbAllocated }", "0", 1), "go")
	if err != nil || !strings.HasSuffix(want, " kept none") {
		t.Fatalf("go: %q, %v", want, err)
	}
	for _, target := range []string{"windows", "windows32"} {
		if got, err := runOnMayFail(t, bytesRead, target); err != nil || got != want {
			t.Errorf("%s: %q, %v, want %q", target, got, err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantLentBytesLeave = true
	got, err := runOnMayFail(t, bytesRead, "windows")
	ir.PlantLentBytesLeave = false
	if err != nil || !strings.Contains(got, " lost ") {
		t.Errorf("with the lent bytes taken to leave: %q, %v, want some lost", got, err)
	}
}
