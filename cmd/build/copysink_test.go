package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// wordMapSrc counts the words of a text in a map keyed by strings, on windows: each word's reads (its hash, its
// equality) are the text's, and its copy is made only where the map claims a slot (ir/copysink.go).
const wordMapSrc = "use io\n" +
	"\n" +
	"fn count(src ∈ Array(0..127)) (0..2^40) where len(src) <= 2^22 {\n" +
	"    n = len(src)\n" +
	"    var m := map(1024)\n" +
	"    loop i = 0 {\n" +
	"        i < 0 || i >= n || len(m) >= 1024 -> ()\n" +
	"        src[i] == 32 -> again(i + 1)\n" +
	"        else -> {\n" +
	"            e = loop j = i + 1 { j >= n || src[j] == 32 -> j; else -> again(j + 1) }\n" +
	"            w = ascii(src, i, e - i)\n" +
	"            m[w] := (case m[w] { 'some(k) -> k; 'none -> 0 }) + 1\n" +
	"            again(e)\n" +
	"        }\n" +
	"    }\n" +
	"    ((case m[\"the\"] { 'some(k) -> k; 'none -> 0 }) mod 1000000) * 1000 + len(m) mod 1000\n" +
	"}\n" +
	"\n" +
	"export fn main() {\n" +
	"    src = alloc(array { (if k % 8 == 3 || k % 8 == 7 { 32 } else { if k % 8 == 0 { 116 } else { if k % 8 == 1 { 104 } else { if k % 8 == 2 { 101 } else { 97 + k % 8 } } } }) : k ∈ 0..2^12-1 })\n" +
	"    io.print_int(count(src))\n" +
	"    0\n" +
	"}\n"

// A WORD IS READ THROUGH ITS TEXT, AND COPIED ONLY WHERE IT IS KEPT (g4win-2026-12-07's cause 2): windows answers as Go
// does. THE PLANTED FAULTS change the answer: a read rewritten once for each byte table it was found under (lo added
// again, the first build's bug), and a word's length read as its start.
func TestAWordIsReadThroughItsText(t *testing.T) {
	want, err := runOn(t, wordMapSrc, "go")
	if err != nil {
		t.Fatal(err)
	}
	got, err := runOn(t, wordMapSrc, "windows")
	if err != nil {
		t.Fatal(err)
	}
	if got != want || !strings.Contains(want, "512002") {
		t.Fatalf("windows printed %q, Go %q; want both 512002", got, want)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name  string
		plant *bool
	}{
		{"a read rewritten twice", &ir.PlantWordReadsRewrittenTwice},
		{"a length read as its start", &ir.PlantWordLengthTheirs},
	} {
		*c.plant = true
		got, err := runOn(t, wordMapSrc, "windows")
		*c.plant = false
		if err == nil && got == want {
			t.Errorf("%s: windows still printed %q", c.name, got)
		}
	}
}
