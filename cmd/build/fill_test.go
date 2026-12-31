package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A ZERO FILL READ IS KEPT, EVEN IN A REUSED REGION (fill-2026-11-09). Each
// iteration makes a table of 10 with one element set, whose other nine are its
// zero fill, and sums it; the carried table dies at the iteration's end, so its
// region is the next table's token. The sum is 1 an iteration, 1000 in all,
// only if the reused region is zeroed. THE PLANTED FAULT takes every build as
// born full, so the reused region keeps the last table's element, and the sum
// is wrong.
func TestAZeroFillIsKeptWhereItIsRead(t *testing.T) {
	loopsAsCode(t) // its loops over constants are the witness's subject, so code (ADR 0250)
	const src = "use win/print\n" +
		"export fn main() {\n" +
		"    print.print_int(loop k = 0, t = { var a := array { 0 : _ ∈ 0..9 }; a }, s = 0 {\n" +
		"        k >= 1000 -> s\n" +
		"        else -> {\n" +
		"            u = { var b := array { 0 : _ ∈ 0..9 }; b[k % 10] := 1 + len(t) % 2; b }\n" +
		"            again(k + 1, u, (s + u[0] + u[1] + u[2] + u[3] + u[4] + u[5] + u[6] + u[7] + u[8] + u[9]) % 1000000)\n" +
		"        }\n" +
		"    })\n}\n"
	out, err := buildAndRun(t, src, "windows", "")
	if err != nil || strings.TrimSpace(out) != "1000" {
		t.Errorf("a fill read in a reused region: %q, %v; want 1000", out, err)
	}
	ir.PlantFillDead = true
	defer func() { ir.PlantFillDead = false }()
	out, err = buildAndRun(t, src, "windows", "")
	if err != nil {
		t.Fatalf("with every build taken as born full: %v", err)
	}
	if strings.TrimSpace(out) == "1000" {
		t.Errorf("with every build taken as born full, the reused region kept its old element and still summed to 1000: the witness cannot fail")
	}
}

// AN ENTRY MADE BY AN IF THAT READS A LATER ENTRY READS ITS ZERO (ir/fill.go's within): on windows the table was taken for one written whole before any of it is read, and its memory left as it was, so 30 rounds beside a table that
// is freed summed the freed one's entries.
func TestAnEntryMadeByAnIfReadsZeros(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use time
fn filled(n ∈ 0..5000, c ∈ Int) (Int) {
    var a := array { 0 : _ ∈ 0..n - 1 }
    loop k = 0 { k >= n -> (); else -> { a[k] := if k + 7 < n && c > 0 { a[k + 7] } else { 5 }; again(k + 1) } }
    loop i = 0, s = 0 invariant 0 <= i { i >= n || s > 2^40 || s < 0 - 2^40 -> s; else -> again(i + 1, s + a[i]) }
}
fn dirt(n ∈ 0..5000) (Int) { t = array { 1 + k % 5 : k ∈ 0..n - 1 }; loop i = 0, s = 0 invariant 0 <= i { i >= n || s > 2^40 -> s; else -> again(i + 1, s + t[i]) } }
export fn main() () {
    c = if time.unix() < 0 { 0 } else { 1 }
    loop r = 0, s = 0 invariant 0 <= r { r >= 30 -> io.print_int(s); else -> { d = dirt(4000 + c); again(r + 1, (s + d + filled(4000 + c, c)) mod 1000000007) } }
}
`
	answersOn(t, src, "361080", "go", "windows") // 30 · (4000 · 3 + 1 + 7 · 5)
	if !planted.Due(t) {
		return
	}
	ir.PlantFillWithinUnseen = true
	defer func() { ir.PlantFillWithinUnseen = false }()
	notWithout(t, src, "361080", "windows")
}

// A TABLE WRITTEN THREE PLACES A TURN IS MADE WITHOUT ZEROS, and one of which a turn writes two of its three is made with them (strides-2026-12-31): the memory of both held something else before.
func TestATableWrittenByStridesReadsNoOldMemory(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use time
fn two(n ∈ 0..2000) (Int) {
    var a := array { 0 : _ ∈ 0..3 * n - 1 }
    loop k = 0 { k >= n -> (); else -> { a[3 * k] := 5; a[3 * k + 1] := k % 7; again(k + 1) } }
    loop i = 0, s = 0 invariant 0 <= i { i >= 3 * n || s > 2^40 -> s; else -> again(i + 1, s + a[i]) }
}
fn three(n ∈ 0..2000) (Int) {
    var a := array { 0 : _ ∈ 0..3 * n - 1 }
    loop k = 0 { k >= n -> (); else -> { a[3 * k + 2] := k % 4; a[3 * k] := 5; a[k * 3 + 1] := k % 7; again(k + 1) } }
    loop i = 0, s = 0 invariant 0 <= i { i >= 3 * n || s > 2^40 -> s; else -> again(i + 1, s + a[i]) }
}
fn dirt(n ∈ 0..6000) (Int) { t = array { 1 + k % 5 : k ∈ 0..n - 1 }; loop i = 0, s = 0 invariant 0 <= i { i >= n || s > 2^40 -> s; else -> again(i + 1, s + t[i]) } }
export fn main() () {
    n = 1000 + (if time.unix() < 0 { 0 } else { 1 })
    loop r = 0, s = 0 invariant 0 <= r { r >= 30 -> io.print_int(s); else -> { d = dirt(3 * n); u = two(n); e = dirt(3 * n); again(r + 1, (s + d + u + (e - e) + three(n)) mod 1000000007) } }
}
`
	answersOn(t, src, "795660", "go", "windows")
	if !planted.Due(t) {
		return
	}
	ir.PlantStrideOneShort = true
	defer func() { ir.PlantStrideOneShort = false }()
	notWithout(t, src, "795660", "windows")
}
