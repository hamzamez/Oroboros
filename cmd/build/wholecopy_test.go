package build

import (
	"strings"
	"testing"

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
