package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A RECORD OF FUNCTIONS IS AN OBJECT OF THE INTERFACE A HOST'S FUNCTION TAKES (ADR 0284): the host calls its methods, while the call runs or after it, in one function or in several, and
// what they write is the program's.
func TestAnObjectOfTheProgramsOwn(t *testing.T) {
	planted.Beside(t)
	for _, c := range []struct{ what, src, want string }{
		{"a Writer for a call, over a cell", objectCount, "2"},
		{"a Writer for a call, over a buffer and a cell", `use io
use go/fmt
use result
use num
export fn main() {
    var b := array { 0 : _ ∈ 0..7 }
    var at := 0
    ignore(fmt.Fprintf(record { Write : fn(p) {
        n = if len(p) < 8 { len(p) } else { 8 }
        loop i = 0 { i < n -> { b[i] := p[i]; again(i + 1) }; else -> () }
        at := n
        (len(p), result.'ok(()))
    } }, "%d-%d", 12, 345))
    ignore(io.print_int(at))
    ignore(io.print_int(b[2]))
    ignore(io.print_int(b[5]))
}
`, "6 45 53"},
		{"a Writer the host keeps: it is asked at the flush", `use io
use go/bufio
use go/bufio/Writer as buffered
use result
use num
export fn main() {
    var n := 0
    w = bufio.NewWriter(record { Write : fn(p) { n := (n + len(p)) % 1000; (len(p), result.'ok(())) } })
    ignore(buffered.WriteString(w, "seven b"))
    a = n
    ignore(buffered.Flush(w))
    ignore(io.print_int(a))
    ignore(io.print_int(n))
}
`, "0 7"},
		{"a Reader, which writes what it is lent", `use go/io
use go/io/Reader
use go/os
use go/strings
use result

fn turned(b ∈ 0..255) (0..255) {
    case { b >= 97 && b <= 122 -> (b - 97 + 13) % 26 + 97; b >= 65 && b <= 90 -> (b - 65 + 13) % 26 + 65; else -> b }
}

export fn main() {
    source = strings.NewReader("Lbh penpxrq gur pbqr!\n")
    ignore(io.Copy(os.Stdout(), record { Read : fn(p) {
        (n, r) = Reader.Read(source, p)
        loop i = 0 { i < n -> { p[i] := turned(p[i]); again(i + 1) }; else -> () }
        (n, r)
    } }))
}
`, "You cracked the code!"},
		{"sort's three, over one table", `use io
use go/sort
export fn main() {
    var age := array { 31, 42, 17, 26 }
    ignore(sort.Sort(record {
        Len : fn() { len(age) },
        Less : fn(i, j) { age[i] < age[j] },
        Swap : fn(i, j) { t = age[i]; age[i] := age[j]; age[j] := t }
    }))
    ignore(io.print_int(age[0])); ignore(io.print_int(age[3]))
}
`, "17 42"},
		{"over two, kept in step, and asked again after", `use io
use go/sort
// two tables kept in step: the names' places follow the ages'
export fn main() {
    var age := array { 31, 42, 17, 26 }
    var who := array { 0, 1, 2, 3 }
    ignore(sort.Stable(record {
        Len : fn() { len(age) },
        Less : fn(i, j) { age[i] < age[j] },
        Swap : fn(i, j) { t = age[i]; age[i] := age[j]; age[j] := t; w = who[i]; who[i] := who[j]; who[j] := w }
    }))
    if sort.IsSorted(record { Len : fn() { len(age) }, Less : fn(i, j) { age[i] < age[j] }, Swap : fn(i, j) { } }) { ignore(io.print_int(100)) } else { () }
    loop i = 0 { i < 4 -> { ignore(io.print_int(who[i])); again(i + 1) }; else -> () }
}
`, "100 2 3 0 1"},
		{"heap's five, over a table and a cell", `use go
use io
use go/container/heap

// the numbers of a table in their order, by Go's own heap
export fn main() {
    var h := array { 0 : _ ∈ 0..15 }
    var n := 0
    given = array { 5, 2, 8, 1, 9, 3 }
    small = record {
        Len : fn() { n },
        Less : fn(i, j) { h[i] < h[j] },
        Swap : fn(i, j) { t = h[i]; h[i] := h[j]; h[j] := t },
        Push : fn(x) { case go.as(go.Value, Int)(x) { 'some(v) if n < 16 && 0 <= v && v <= 9 -> { h[n] := v; n := n + 1 }; else -> () } },
        Pop : fn() { n := n - 1; go.value(h[n]) }
    }
    loop i = 0 { i < len(given) -> { heap.Push(small, go.value(given[i])); again(i + 1) }; else -> () }
    loop k = 0 {
        k < 6 && n >= 1 -> { case go.as(go.Value, Int)(heap.Pop(small)) { 'some(v) -> ignore(io.print_int(v)); 'none -> () }; again(k + 1) }
        else -> ()
    }
}
`, "1 2 3 5 8 9"},
		{"a definition takes one", `use io
use go/fmt
use go/io as gio
use go/os
use result
fn report(w ∈ gio.Writer, n ∈ 0..9) () { ignore(fmt.Fprintf(w, "%d|", n)) }
export fn main() {
    var bytes := 0
    report(os.Stdout(), 3)
    report(record { Write : fn(p) { bytes := len(p); (len(p), result.'ok(())) } }, 4)
    ignore(io.print_int(bytes))
}
`, "3|2"},
	} {
		if got, err := runOn(t, c.src, "go"); err != nil || strings.Join(strings.Fields(got), " ") != c.want {
			t.Errorf("%s: %q %v, want %s", c.what, got, err, c.want)
		}
	}
}

const objectCount = `use io
use go/fmt
use result
fn newlines(p ∈ Array(0..255)) (0..) { loop i = 0, k = 0 { i < len(p) -> again(i + 1, if p[i] == 10 { k + 1 } else { k }); else -> k } }
export fn main() {
    var lines := 0
    ignore(fmt.Fprintf(record { Write : fn(p) { lines := newlines(p); (len(p), result.'ok(())) } }, "%d\n%d\n", 1, 2))
    io.print_int(lines)
}
`

// WHAT A LATER CALL WRITES IS WRITTEN: a function given to a host runs from what is known where it is given and then from what it left, so what it writes is a least fixed point, and not what
// its first call does. It was the first call's: `m := 5`, in the arm no first call takes, was lost, on every target whose hosts call a function (wrong-answers.md, objects-2026-12-24).
func TestWhatALaterCallWrites(t *testing.T) {
	for _, target := range []string{"go", "js"} {
		if got, err := runOn(t, laterCalls[target], target); err != nil || strings.Join(strings.Fields(got), " ") != "1 5" {
			t.Errorf("%s: %q %v, want 1 5", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantFirstCallOnly = true
	defer func() { eval.PlantFirstCallOnly = false }()
	if got, err := runOn(t, laterCalls["go"], "go"); err == nil && strings.Join(strings.Fields(got), " ") == "1 5" {
		t.Error("the fault of the first call's writes alone changes nothing")
	}
}

var laterCalls = map[string]string{
	"go": `use io
use go/container/ring
use go/container/ring/Ring
export fn main() {
    var n := 0
    var m := 0
    r = ring.New(3)
    ignore(Ring.Do(r, fn(x) { if n == 0 { n := 1 } else { m := 5 } }))
    ignore(io.print_int(n)); io.print_int(m)
}
`,
	"js": `use io
use js/Array
export fn main() {
    t = array { 7, 8, 9 }
    var n := 0
    var m := 0
    ignore(Array.forEach(t, fn(x) { if n == 0 { n := 1 } else { m := 5 } }))
    ignore(io.print_int(n)); ignore(io.print_int(m))
}
`,
}
