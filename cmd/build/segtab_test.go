package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// segWordsSrc cuts a text's words into a table, then counts the distinct words through a map keyed by them, and how
// many are "the": a table of words of one text, which windows holds as their segments (ir/segtab.go).
const segWordsSrc = `use io

fn count(src ∈ Array(0..127)) (0..2^40) where len(src) <= 2^20 {
    n = len(src)
    var ws := array { "" : _ ∈ 0..n }
    nw = loop i = 0, k = 0 {
        i < 0 || i >= n || k < 0 || k >= n -> k
        src[i] == 32 -> again(i + 1, k)
        else -> {
            e = loop j = i + 1 { j >= n || src[j] == 32 -> j; else -> again(j + 1) }
            ws[k] := ascii(src, i, e - i)
            again(e, k + 1)
        }
    }
    var m := map(4096)
    loop j = 0 {
        j >= nw || j >= len(ws) || len(m) >= 4096 -> ()
        else -> { m[ws[j]] := (case m[ws[j]] { 'some(c) -> c; 'none -> 0 }) + 1; again(j + 1) }
    }
    nthe = case m["the"] { 'some(c) -> c; 'none -> 0 }
    (nthe mod 1000000) * 10000 + len(m) mod 10000
}

export fn main() {
    src = alloc(array { (if k % 8 == 3 || k % 8 == 7 { 32 } else { if k % 8 == 0 { 116 } else { if k % 8 == 1 { 104 } else { if k % 8 == 2 { 101 } else { 97 + k % 8 } } } }) : k ∈ 0..4095 })
    io.print_int(count(src))
}
`

// twoTextsSrc stores words of two texts into one table: no pair says which text it is of, so the table keeps its words.
const twoTextsSrc = `use io
use os

export fn main() {
    n = len(os.Args())
    a = alloc(array { 97 + (k + n) % 3 : k ∈ 0..5 })
    b = alloc(array { 120 + (k + n) % 3 : k ∈ 0..5 })
    var ws := array { "" : _ ∈ 0..1 }
    ws[0] := ascii(a, 0, 3)
    ws[1] := ascii(b, 0, 3)
    io.print_int(if ws[1] == ascii(b, 0, 3) { 1 } else { 0 })
    io.print_int(if ws[0] == ascii(a, 0, 3) { 1 } else { 0 })
}
`

// overSrc writes a word, then "" over it, and "" into a cell still empty: the first a store, the second the zero table's
// identity (ir/segtab.go's zero law).
const overSrc = `use io
use os

export fn main() {
    n = len(os.Args())
    a = alloc(array { 97 + (k + n) % 3 : k ∈ 0..8 })
    var ws := array { "" : _ ∈ 0..3 }
    ws[0] := ascii(a, 0, 3)
    ws[1] := ascii(a, 3, 3)
    ws[2] := ""
    ws[1] := ""
    io.print_int((if ws[0] == "" { 0 } else { 100 }) + (if ws[1] == "" { 0 } else { 10 }) + (if ws[2] == "" { 0 } else { 1 }))
}
`

// A TABLE OF WORDS OF ONE TEXT IS THE TABLE OF THEIR SEGMENTS (ir/segtab.go): windows answers as Go does, the words read
// through the text and copied only where the map keeps one. THE PLANTED FAULT rewrites a table whose words are of two
// texts, every pair read in the first: the second text's word is read in the wrong one, and the answer changes; and every
// store of "" deleted (the zero law where the table is not zero): a word written over with "" keeps.
func TestATableOfWordsIsTheTableOfTheirSegments(t *testing.T) {
	for _, src := range []string{segWordsSrc, twoTextsSrc, overSrc} {
		want, err := runOn(t, src, "go")
		if err != nil {
			t.Fatal(err)
		}
		got, err := runOn(t, src, "windows")
		if err != nil || got != want {
			t.Fatalf("windows printed %q, %v; Go %q", got, err, want)
		}
	}
	if want, _ := runOn(t, segWordsSrc, "go"); !strings.HasPrefix(want, "512") {
		t.Errorf("the words' count: Go printed %q, want 512 \"the\" and 2 distinct words", want)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantSegmentAnyText = true
	got, err := runOn(t, twoTextsSrc, "windows")
	ir.PlantSegmentAnyText = false
	if err == nil && got == "1 1" {
		t.Errorf("with words of two texts read in one: windows still printed %q", got)
	}
	// every store of "" deleted, as if the table were zero wherever one is stored: the word written over keeps
	ir.PlantZeroAnyEmpty = true
	got, err = runOn(t, overSrc, "windows")
	ir.PlantZeroAnyEmpty = false
	if err == nil && got == "100" {
		t.Errorf(`with every "" store deleted: windows still printed %q`, got)
	}
}
