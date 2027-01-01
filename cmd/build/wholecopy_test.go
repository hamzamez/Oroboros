package build

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// the letters of a text each one further, made into a text; the first two of them alone; and a buffer closed into a text, stored into again, and closed again
const wholeCopies = `use io
use time
fn after(s ∈ String) (String) {
    b = utf8_encode(s)
    f = alloc(array { if b[i] < 122 { b[i] + 1 } else { 97 } : i ∈ 0..len(b) - 1 })
    if utf8_valid(f) { utf8_decode(f) } else { "none" }
}
fn two(s ∈ String) (String) {
    b = utf8_encode(s)
    f = alloc(array { if b[i] < 122 { b[i] + 1 } else { 97 } : i ∈ 0..len(b) - 1 })
    if len(f) < 2 { "short" } else { g = alloc(f[0:2]); if utf8_valid(g) { utf8_decode(g) } else { "none" } }
}
fn twice(k ∈ 0..9) (String) {
    var t := array { 97 + k : _ ∈ 0..2 }
    a = ascii(t, 0, 3)
    t[1] := 122
    a ++ ascii(t, 0, 3)
}
fn rounds(k ∈ 0..9) (String) {
    var t := array { 98 : _ ∈ 0..1 }
    loop i = 0, r = "" { i < 3 -> { t[0] := 97 + k + i; again(i + 1, r ++ ascii(t, 0, 2)) }; else -> r }
}
export fn main() () {
    late = time.unix() < 0
    s = if late { "x" } else { "hello" }
    k = if late { 5 } else { 0 }
    io.print(after(s)); io.print(two(s)); io.print(twice(k)); io.print(rounds(k))
}
`

// A WHOLE COPY OF A TABLE THAT CHANGES NO MORE IS THAT TABLE (ir/wholecopy.go): a text made of a table took a region for the table and another for the copy. A part is none, and a buffer that is stored into after is copied.
func TestAWholeCopyIsTheTable(t *testing.T) {
	const want = "ifmmpifaaaazaabbbcb"
	answersOn(t, wholeCopies, want, "windows")
	regions := func() int {
		ll, err := emittedLL(t, wholeCopies)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(ll, "@term.lang.allocate_raw(i64") + strings.Count(ll, "@term.lang.allocate(i64")
	}
	fewer := regions()
	if !planted.Due(t) {
		return
	}
	withFault(t, &ir.PlantCopyOfAnyLength, wholeCopies, want, "windows")
	t.Setenv("ORO_PLANTS", "ir.PlantWholeCopiesMade")
	if n := regions(); n <= fewer {
		t.Errorf("each copy made: %d places take a region, and %d without", n, fewer)
	}
}

// A TABLE FILLED AND CLOSED IS NOT COPIED, on a target that has texts of its own too (copyfree-2027-01-01): one is made here, and it is the one answered.
func TestAFilledTableIsClosedAndNotCopied(t *testing.T) {
	const src = `export fn squares(n ∈ 1..1000) (t ∈ Array(Int)) {
    var b := array { 0 : _ ∈ 0..n - 1 }
    loop i = 0 invariant 0 <= i { i >= n -> (); else -> { b[i] := i * i; again(i + 1) } }
    alloc(b)
}
`
	made := map[string]string{"go": "make([]", "browser": "new Array("}
	for target, by := range made {
		out := emittedFor(t, src, target, "")
		if n := strings.Count(out, by); n > 1 {
			t.Errorf("%s: %d tables are made, and one is answered:\n%s", target, n, out)
		}
		if planted.Due(t) {
			if all := emittedFor(t, src, target, "ir.PlantWholeCopiesMade"); len(all) <= len(out) {
				t.Errorf("%s: with each copy made the code is no longer:\n%s", target, all)
			}
		}
	}
}

// a buffer closed into a table and stored into again: by a loop that was lent it, by one that stores before, by none; and closed in an arm, stored into behind it
const wholeCopiesLent = `use io
use time
fn taken(b ∈ Array(0..255) inout) (r ∈ Array(0..255)) {
    loop i = 0 { i >= len(b) -> array { b[k] : k ∈ 0..len(b) - 1 }; else -> { b[i] := (b[i] + i) mod 256; again(i + 1) } }
}
fn once(b ∈ Array(0..255) inout, n ∈ 0..9) (r ∈ Array(0..255)) {
    b[0] := n
    alloc(array { b[k] : k ∈ 0..len(b) - 1 })
}
fn sum(t ∈ Array(0..255)) (r ∈ Nat) { loop i = 0, s = 0 { i >= len(t) -> s; else -> again(i + 1, s * 3 mod 65536 + t[i]) } }
export fn main() {
    n = if time.unix() < 0 { 5 } else { 1 }
    var b := array { 65 : _ ∈ 0..n + 40 }
    first = taken(b)
    second = taken(b)
    third = once(b, n)
    fourth = if n < 4 { alloc(array { b[k] : k ∈ 0..len(b) - 1 }) } else { array { 1, 2 } }
    b[1] := 7
    io.print_line(decimal(sum(first)) ++ " " ++ decimal(sum(second)) ++ " " ++ decimal(sum(third)) ++ " " ++ decimal(sum(fourth)) ++ " " ++ decimal(b[1]) ++ decimal(fourth[1]))
}
`

// A BUFFER THAT GOES ON IS COPIED (namedFrom): made the table, it was the table's own storage that was stored into, and the program was refused.
func TestABufferThatGoesOnIsCopied(t *testing.T) {
	const want = "33737 19966 13630 13630 767"
	apart := func() {
		defer func(was int) { eval.CloseFrom = was }(eval.CloseFrom)
		eval.CloseFrom = 1
		answersOn(t, wholeCopiesLent, want, "windows")
	}
	answersOn(t, wholeCopiesLent, want, "go", "windows")
	apart()
	if !planted.Due(t) {
		return
	}
	withFault(t, &ir.PlantBufferGoesOn, wholeCopiesLent, want, "windows")
	withFault(t, &ir.PlantBufferGoesOn, wholeCopiesLent, want, "go")
}

const numerals = `use io
use time
export fn main() {
    z = if time.unix() < 0 { 1 } else { 0 }
    loop d = 0, p = 1 {
        d > 17 -> ()
        else -> {
            io.print_line(decimal(p - 1 + z) ++ " " ++ decimal(p + z) ++ " " ++ decimal(z - p) ++ " " ++ decimal(1 - p + z) ++ " " ++ decimal(9 * p + z))
            again(d + 1, if d < 17 { p * 10 } else { p })
        }
    }
    io.print_line(decimal(2^63 - 1 - z) ++ " " ++ decimal(z - 2^63) ++ " " ++ decimal(z - 2^63 + 1) ++ " " ++ decimal(10^18 + z) ++ " " ++ decimal(10^18 - 1 + z))
}
`

const numeralsAbove = `use io
use time
export fn main() {
    z = if time.unix() < 0 { 1 } else { 0 }
    io.print_line(decimal(2^64 - 1 - z) ++ " " ++ decimal(10^19 + z) ++ " " ++ decimal(10^19 - 1 + z) ++ " " ++ decimal(2^63 + z))
    loop i = 0, s = 2^63 + z invariant 0 <= s && s < 2^64 { i >= 19 -> io.print_line(decimal(s)); else -> { io.print_line(decimal(s)); again(i + 1, s / 10) } }
}
`

// A NUMERAL IS A TABLE OF ITS LENGTH, MADE ONCE (targets/llvm/lang.oro's render): the digits are counted and then written, so each length is asked at its two ends, of both signs, and the
// word's own, against Go's.
func TestANumeralIsMadeAtItsLength(t *testing.T) {
	var want, above []string
	say := func(ns ...int64) {
		for _, n := range ns {
			want = append(want, strconv.FormatInt(n, 10))
		}
	}
	for d, p := 0, int64(1); d <= 17; d++ {
		say(p-1, p, -p, 1-p, 9*p)
		if d < 17 {
			p *= 10
		}
	}
	say(math.MaxInt64, math.MinInt64, math.MinInt64+1, 1e18, 1e18-1)
	for _, n := range []uint64{math.MaxUint64, 1e19, 1e19 - 1, 1 << 63} {
		above = append(above, strconv.FormatUint(n, 10))
	}
	for i, s := 0, uint64(1)<<63; i <= 19; i++ {
		above = append(above, strconv.FormatUint(s, 10))
		s /= 10
	}
	answersOn(t, numerals, strings.Join(want, " "), "windows", "windows32")
	answersOn(t, numeralsAbove, strings.Join(above, " "), "windows", "windows32")
	if !planted.Due(t) {
		return
	}
	if got := ranWith(t, changedTargets(t, "../llvm/lang", "m < tens[d - 1] -> d", "m <= tens[d - 1] -> d"), numerals); strings.Join(strings.Fields(got), " ") == strings.Join(want, " ") {
		t.Error("ten written at the length of nine went unnoticed")
	}
}
