package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const twoHeld = `provides windows held {
    pub set Two = record { a ∈ -2^31..2^31-1, b ∈ -2^31..2^31-1 }
    repr Two c(a, b)
    // two numbers of a table of bytes, which the host reads and does not keep
    pub fn two_at(b ∈ Array(0..255), at ∈ 0..2^63-1, n ∈ 0..2^64-1) (two ∈ Two) where n == 8 && at <= len(b) && at + 8 <= len(b) ensure b' == b && b' ↦ _ {
        host stmt call RtlMoveMemory(&two, &b[at], n) stdcall lib "kernel32"
    }
}
`

const (
	lentAtEachEntry = `use win/print
use held
fn numbers() (Array(Int)) {
    var b := array { 1 : _ ∈ 0..999 }
    array { held.two_at(b, 8 * i, 8).a : i ∈ 0..4 }
}
export fn main() {
    t = numbers()
    loop i = 0 { i >= len(t) -> (); else -> { print.print_int(t[i]); again(i + 1) } }
}
`
	lentInTwoTables = `use win/print
use held
fn numbers() (Array(Int)) {
    var b := array { 1 : _ ∈ 0..999 }
    x = alloc(array { held.two_at(b, 8 * i, 8).a : i ∈ 0..4 })
    array { x[i] + held.two_at(b, 8 * i, 8).b : i ∈ 0..4 }
}
export fn main() {
    t = numbers()
    loop i = 0 { i >= len(t) -> (); else -> { print.print_int(t[i]); again(i + 1) } }
}
`
	lentAtEachRound = `use win/print
use held
fn numbers() (Array(Int)) {
    var b := array { 1 : _ ∈ 0..999 }
    s = loop i = 0, s = 0 { i < 5 -> again(i + 1, (s + held.two_at(b, 8 * i, 8).a) % 1000); else -> s }
    array { s : _ ∈ 0..1 }
}
export fn main() {
    t = numbers()
    loop i = 0 { i >= len(t) -> (); else -> { print.print_int(t[i]); again(i + 1) } }
}
`
)

// A TABLE LENT TO A HOST AT EACH ENTRY OF ANOTHER DIES ONCE, AFTER THE LAST. What makes a table's entries runs once an entry, and it was read as run once: the call that was lent the buffer was taken for its last use, and the
// storage was given back at every entry (wrong-answers.md, 2026-12-29; the raylib session's wall 40, whose program ended in a broken heap). Lent at each round of a loop, it was given back by nobody.
func TestATableLentAtEachEntryDiesOnce(t *testing.T) {
	planted.Beside(t)
	// how often numbers gives storage back, and whether in the midst of what runs again; -1 where the compiler's own check refuses it
	dies := func(src string) (n int, within bool) {
		text, err := surfaceGen(t, "windows", map[string]string{"p.oro": src, "held/windows.oro": twoHeld})
		if err != nil {
			if !strings.Contains(err.Error(), "releas") {
				t.Fatal(err)
			}
			return -1, false
		}
		_, body, ok := strings.Cut(text, "numbers")
		for ok && !strings.HasPrefix(strings.TrimLeft(body[strings.IndexByte(body, ')')+1:], " "), "#") { // its definition, and no call of it
			_, body, ok = strings.Cut(body, "numbers")
		}
		if !ok {
			t.Fatalf("no function numbers in\n%s", text)
		}
		body, _, _ = strings.Cut(body, "\n}")
		last := strings.LastIndex(body, "RtlMoveMemory")
		if last < 0 {
			t.Fatalf("numbers calls no host:\n%s", body)
		}
		for _, l := range strings.Split(body, "\n") {
			if strings.Contains(l, "@term.lang.release(") {
				n++
			}
		}
		tail := body[last:]
		at := strings.Index(tail, "@term.lang.release(")
		return n, at >= 0 && !strings.Contains(tail[:at], "done") && !strings.Contains(tail[:at], ".exit")
	}
	for _, c := range []struct {
		src  string
		want int
	}{{lentAtEachEntry, 1}, {lentInTwoTables, 2}, {lentAtEachRound, 1}} { // x too, in the second
		if n, within := dies(c.src); n != c.want || within {
			t.Errorf("given back %d times (want %d), at each entry: %v, of\n%s", n, c.want, within, c.src)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []*bool{&ir.PlantEntryMadeOnce, &ir.PlantPassedOnUnused, &ir.PlantLentAgainLost} {
		*p = true
		right := true
		for _, c := range []struct {
			src  string
			want int
		}{{lentAtEachEntry, 1}, {lentAtEachRound, 1}} {
			n, within := dies(c.src)
			right = right && n == c.want && !within
		}
		if *p = false; right {
			t.Error("a planted fault of the storage's end changes nothing")
		}
	}
}
