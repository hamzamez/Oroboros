package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/js"
	"github.com/hamzamez/oroboros/planted"
)

// A MAP IS READ AT ANY KEY (the book's finding 111, ADR 0234 item 8; ir/readkey.go): every key of a map is a word's, so at an integer no word holds the read is 'none, whatever its
// low digits are: 2^64 + 1 and 1 are one word.
func TestAMapIsReadAtAnyKey(t *testing.T) {
	const src = `use io
fn name(m ∈ Map(Int, String), k ∈ Int) (String) { case m[k] { 'some(s) -> s; 'none -> "-" } }
fn both(m ∈ Map(Int, 0..9), k ∈ Int) (Int) { case m[k] { 'some(a) -> case m[k * k] { 'some(b) -> 10 * a + b; 'none -> a }; 'none -> -1 } }
export fn main() () {
    m = map { 1 : "one", -1 : "minus", 4 : "four" }
    n = map { 1 : 7, 2 : 8, 4 : 9 }
    at = array { 0, 1, -1, 64 }
    loop i = 0 {
        i > 3 -> ()
        else -> {
            e = at[i]
            big = if e < 0 { 0 - 2^200 } else { 2^e }
            io.print_line(name(m, big + 1) ++ name(m, 1 - big) ++ name(m, big * 4) ++ name(m, big))
            io.print_int(both(n, big))
            again(i + 1)
        }
    }
}
`
	// 2^0: 2, 0, 4, 1 and 1·1; 2^1: 3, -1, 8, 2 and 2·2; -2^200; 2^64
	const want = "--fourone 77 -minus-- 89 ---- -1 ---- -1"
	for _, target := range []string{"go", "browser", "java", "windows"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: %q, %v; want %s", target, got, err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantReadKeyUntested = true
	_, err := runOn(t, src, "go")
	ir.PlantReadKeyUntested = false
	if err == nil {
		t.Error("planted: a read at an untested key of any size should be refused")
	}
}

// A MAP LITERAL'S KEY IS ITS VALUE (ir/js): a key known only when the program runs was the property of its name, `{v0: 20}`, and a negative one no JavaScript.
func TestAMapLiteralsKeyIsItsValue(t *testing.T) {
	const src = `use io
fn f(n ∈ 0..9, k ∈ -9..99) (Int) { m = map { n + 1 : 10, n : 20, -1 : 30, 50 : 40 }; case m[k] { 'some(v) -> v; 'none -> 0 } }
export fn main() () {
    t = array { 3, 4, -1, 50, 5 }
    loop i = 0 { i > 4 -> (); else -> { io.print_int(f(if t[0] == 3 { 3 } else { 4 }, t[i])); again(i + 1) } }
    loop n = 2 { n > 3 -> (); else -> { io.print_int(f(n, 3)); again(n + 1) } }
}
`
	const want = "20 10 30 40 0 10 20"
	for _, target := range []string{"browser", "go", "java"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: %q, %v; want %s", target, got, err, want)
		}
	}
	js.PlantMapKeyNamed = true
	got, err := runOn(t, strings.Replace(src, "n + 1 : 10, n : 20, -1 : 30", "n : 20", 1), "browser")
	js.PlantMapKeyNamed = false
	if err != nil || strings.HasSuffix(strings.Join(strings.Fields(got), " "), "20") {
		t.Errorf("planted: a key by its name should be read nowhere: %q, %v", got, err)
	}
}
