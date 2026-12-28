package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE OWNS WHAT WAS MOVED INTO IT (containment-research §7; ir/release.go's filled): u is t's words in another order, or two words of its own, and the two arms are one
// class. Read by its stores alone the class owned its words, and u's death freed t's, which t then read: on windows blanks were printed and the count was another, since
// 2026-12-07. The fault is that reading, and W11 refuses the release it places.
func TestATableOwnsWhatWasMovedIn(t *testing.T) {
	const src = `use io
fn g(src ∈ Array(0..127), alt ∈ Array(0..127), n ∈ 1..9) (Int) where len(src) >= 64 && len(alt) >= 64 {
    var t := array { "" : _ ∈ 0..3 }
    loop i = 0 { i > 3 -> (); else -> { t[i] := ascii(src, i * 5 + n, 5 + i); again(i + 1) } }
    t[2] := ascii(alt, n, 6) // of another text, so the words are copies and not segments of one
    r = {
        u = if n > 4 { alloc(array { t[3 - i] : i ∈ 0..3 }) } else {
            var v := array { "" : _ ∈ 0..3 }
            v[0] := ascii(src, n, 7)
            v[1] := ascii(src, n + 1, 7)
            v
        }
        if u[0] == u[1] { 1 } else { 2 }
    }
    fresh = ascii(src, 30, 6)
    io.print_line(t[0])
    io.print_line(t[3])
    if t[1] == fresh { r } else { r + 10 }
}
export fn main() () { s = alloc(array { 65 + k % 20 : k ∈ 0..63 }); z = alloc(array { 97 + k % 23 : k ∈ 0..63 }); x = loop j = 0, a = 0 { j >= 20 -> a; else -> again(j + 1, (a * 3 + g(s, z, j % 9 + 1)) % 1000007) }; io.print_int(x) }
`
	want, err := runOn(t, src, "go")
	if err != nil || !strings.Contains(want, "ABCDEFGH") {
		t.Fatalf("go: %q, %v", want, err)
	}
	for _, target := range []string{"windows", "windows32"} {
		if got, err := runOn(t, src, target); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", target, got, err, want)
		}
	}
	// a word listed twice is neither place's, and a call's answer may be a word of what it was given
	const twice = `use io
fn pick(t ∈ Array(String), n ∈ 1..9) (String) where len(t) == 3 { if n > 4 { t[0] } else { t[1] } }
fn g(src ∈ Array(0..127), n ∈ 1..9) () where len(src) >= 64 {
    a = ascii(src, n, 5)
    r = {
        var u := array { a, a, "" }
        u[2] := ascii(src, n, 7)
        pick(u, n)
    }
    b = ascii(src, 30, 5)
    io.print_line(a)
    io.print_line(r)
    io.print_line(b)
}
export fn main() () { s = alloc(array { 65 + k % 20 : k ∈ 0..63 }); g(s, 3); g(s, 7) }
`
	want, err = runOn(t, twice, "go")
	if got, e := runOn(t, twice, "windows"); err != nil || e != nil || got != want {
		t.Errorf("a word at two places: %q, %v; want %q, %v", got, e, want, err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantFillUnread = true
	_, err = runOn(t, src, "windows")
	ir.PlantFillUnread = false
	if err == nil || !strings.Contains(err.Error(), "W11") {
		t.Errorf("with a rule's elements unread: want W11's refusal, got %v", err)
	}
}

// A TABLE OF WORDS IS ONE CLASS WITH WHAT IT IS JOINED WITH (Theorem D′; ir/segtab.go): a table of one text's words is held as their positions, and where a choice joins it with a
// literal's table both are Strings. Grown along the flow alone the class left the literal out, and the join held two representations: a correct program refused by the verifier. The fault's witness is cmd/gen's
// TestAJoinedTableOfWordsIsOneClass.
func TestATableOfWordsIsOneClass(t *testing.T) {
	t.Parallel()
	const src = `use io
fn f(src ∈ Array(0..127), q ∈ 0..9) (Int) where len(src) == 200 {
    var b := array { "" : _ ∈ 0..3 }
    r = if q > 5 { { u = if q > 7 { { var z := array { "" : _ ∈ 0..3 }; z[2] := ascii(src, 31 + q, 0); z } } else { alloc(array { b[3], ascii(src, 23 + q, 7), b[3], "" }) }
        if u[3] == u[1] { 1 } else { 2 } } } else { b[q % 3] := ascii(src, q, 3); 0 }
    if b[1] == "BCD" { r } else { r + 5 }
}
export fn main() () { s = alloc(array { 65 + k % 26 : k ∈ 0..199 }); loop q = 0 { q > 9 -> (); else -> { io.print_int(f(s, q)); again(q + 1) } } }
`
	want, err := runOn(t, src, "go")
	if got, e := runOn(t, src, "windows"); err != nil || e != nil || got != want || want != "5 0 5 5 5 5 7 7 6 6" {
		t.Errorf("%q, %v; go %q, %v", got, e, want, err)
	}
}
