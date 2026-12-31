package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// sharedTexts are programs on Go whose texts may be their tables' memory, each with what it prints and the fault that makes it print something else.
var sharedTexts = []struct {
	name, src, want string
	plant           *bool
}{
	{"a buffer that is written into after its text is made", `use io
use time
export fn main() () {
    n = 5 + (if time.unix() < 0 { 1 } else { 0 })
    var b := array { 65 : _ ∈ 0..n - 1 }
    s = ascii(b, 0, len(b))
    b[1] := 66
    io.print_line(s ++ " " ++ ascii(b, 0, len(b)))
}
`, "AAAAA ABAAA", &ir.PlantTextOfOpenBuffer},
	{"a part of a table", `use io
use time
export fn main() () {
    n = 5 + (if time.unix() < 0 { 1 } else { 0 })
    t = alloc(array { 65 + k % 20 : k ∈ 0..n - 1 })
    io.print_line(ascii(t, 0, n - 2) ++ " " ++ ascii(t, 0, len(t)))
}
`, "ABC ABCDE", &ir.PlantTextOfAPart},
	{"the bytes that a host writes over", `use io
use go/bytes
use go/bytes/Buffer
export fn main() () {
    b = bytes.NewBufferString("first")
    t = Buffer.Bytes(b)
    s = if utf8_valid(t) { utf8_decode(t) } else { "?" }
    ignore(Buffer.Reset(b))
    ignore(Buffer.WriteString(b, "again"))
    io.print_line(s)
}
`, "first", &ir.PlantTextOfAnothers},
}

// A TEXT MADE OF A TABLE THAT CHANGES NO MORE IS THAT TABLE'S MEMORY ON GO (sharetext-2026-12-31), and of one that may change it is a copy.
func TestATextSharesTheTableItIsMadeOf(t *testing.T) {
	run := func(src string) (string, error) {
		return besideAs(t, "p.oro", map[string]string{"p.oro": src})
	}
	for _, c := range sharedTexts {
		if got, err := run(c.src); err != nil || got != c.want {
			t.Errorf("%s: %q, %v; it is to print %q", c.name, got, err, c.want)
		}
	}
	// a table written out, a rule's, a buffer closed behind two loops, a table that a host gives, and the text of each
	const whole = `use result
use go/os as gos
export fn digits(n ∈ 0..99) (String) { ascii(array { 48 + n / 10, 48 + n % 10 }, 0, 2) }
export fn rule(n ∈ 0..50) (String) { ascii(alloc(array { 65 + k % 20 : k ∈ 0..n - 1 }), 0, n) }
export fn file(p ∈ String) (String) where nulfree(p) { case gos.ReadFile(p) { result.'ok(b) -> if utf8_valid(b) { utf8_decode(b) } else { "?" }; result.'err(_) -> "none" } }
export fn closed(n ∈ 1..50, m ∈ 1..5) (String) {
    var b := array { 65 : _ ∈ 0..n * m - 1 }
    loop i = 0 invariant 0 <= i { i >= n -> (); else -> { loop j = 0 invariant 0 <= j { j >= m -> (); else -> { b[i * m + j] := 66; again(j + 1) } }; again(i + 1) } }
    ascii(b, 0, len(b))
}
`
	const by = "unsafe.String(unsafe.SliceData("
	if out := emittedFor(t, whole, "go", ""); strings.Count(out, by) != 4 || strings.Contains(out, "string(v") {
		t.Errorf("four texts are their tables' memory, and of these %d are:\n%.2500s", strings.Count(out, by), out)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range sharedTexts {
		*c.plant = true
		got, err := run(c.src)
		*c.plant = false
		if err == nil && got == c.want {
			t.Errorf("%s: with the rule off it prints %q all the same", c.name, got)
		}
	}
	if out := emittedFor(t, whole, "go", "ir.PlantTextsCopied"); strings.Contains(out, by) {
		t.Error("PlantTextsCopied: a text is a table's memory")
	}
}
