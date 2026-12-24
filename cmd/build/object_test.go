package build

import (
	"strings"
	"testing"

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
