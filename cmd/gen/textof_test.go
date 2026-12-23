package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// A TEXT OF A PART OF A TABLE IS MADE OF THE PART, with no copy of it first (byhour-2026-12-20): Go's string is a value, so a call answering one keeps no part of what it read. A claim of the text is of what was there when it was made.
// emit.PlantATextIsAView makes the part a table of its own first, and eval.PlantMadeOfAPartUnread forgets which part a text was made of.
func TestATextOfAPartIsOfThePart(t *testing.T) {
	planted.Beside(t)
	// the part is Go's slice, and what a claim says of the text
	const part = `use go
export fn f(b ∈ Array(0..255), n ∈ 1..100) (go.bytestring) where n <= len(b) { s = go.string_of_bytes(b[0:n]); assert len(go.bytes_of_string(s)) == n; s }
`
	const then = `use go
export fn f(n ∈ 1..100) (go.bytestring) { var b := array { 97 : _ ∈ 0..9 }; s = go.string_of_bytes(b); b[0] := 98; assert go.bytes_of_string(s)[0] == 97; s }
`
	now := strings.Replace(then, "== 97", "== 98", 1)
	if out, err := onGo(t, part); err != nil || !strings.Contains(out, "string(v0[0:v1])") {
		t.Errorf("a part's text: %v\n%s", err, out)
	}
	if _, err := onGo(t, then); err != nil {
		t.Errorf("a text is of what its buffer held then: %v", err)
	}
	if _, err := onGo(t, now); err == nil || !strings.Contains(err.Error(), "is false") {
		t.Errorf("a text is not of what its buffer holds now: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantATextIsAView = true
	if out, err := onGo(t, part); err != nil || strings.Contains(out, "[0:v1]") {
		t.Errorf("with a text taken for a view, the part is copied first: %v\n%s", err, out)
	}
	emit.PlantATextIsAView = false
	eval.PlantMadeOfAPartUnread = true
	if _, err := onGo(t, part); err == nil || !strings.Contains(err.Error(), "does not follow") {
		t.Errorf("with the part forgotten, its text's length is not known: %v", err)
	}
	eval.PlantMadeOfAPartUnread = false
}

// A MAP IS MADE FOR A FEW, whatever it may hold (ADR 0215): a capacity is a claim on its len, and a constant's room is paid for by nothing. A capacity the run computes costs what it was computed of.
func TestAMapIsMadeForAFew(t *testing.T) {
	planted.Beside(t)
	const src = `export fn f(k ∈ 0..1000000, n ∈ 1..1000) (Int) {
    var m := map(2^20)
    var s := map(16)
    var r := map(n)
    m[k] := 1
    s[k] := 2
    r[k] := 3
    len(m) + len(s) + len(r)
}
`
	made := func() string {
		out, err := onGo(t, src)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	out := made()
	for _, want := range []string{"make(map[int]int, 256)", "make(map[int]int, 16)", "make(map[int]int, v1)"} {
		if !strings.Contains(out, want) {
			t.Errorf("want %s in\n%s", want, out)
		}
	}
	if !planted.Due(t) {
		return
	}
	golang.PlantMapHintIsItsClaim = true
	defer func() { golang.PlantMapHintIsItsClaim = false }()
	if out := made(); !strings.Contains(out, "make(map[int]int, 1048576)") {
		t.Errorf("made for its claim:\n%s", out)
	}
}
