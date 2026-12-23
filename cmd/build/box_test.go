package build

import (
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE ENTERS A BOX BY ITS HOST TYPE (ADR 0190 item 4). Go's `any` is Σ_T T, and a value
// enters it at a T the program states. Which of Go's integer slices a table of integers is
// held in is the compiler's, and json.Marshal's answer depends on it, so one enters by the
// declaration that names its type; a table of one representation (strings, doubles), a word,
// a string, a Boolean, a double and a host's value enter as they are, and an integer at
// another of Go's types by its conversion.
func TestATableEntersABoxByItsHostType(t *testing.T) {
	planted.Beside(t)
	const src = `use go
use go/bytes
use go/bytes/Buffer as buf
use go/encoding/binary as bin
use go/encoding/hex
use go/encoding/json
use go/strings
use io
use result
fn text(r) { case r { result.'ok(b) -> go.text(go.string_of_bytes(b)); result.'err(e) -> "error" } }
fn ok(r) { case r { result.'ok(u) -> 1; result.'err(e) -> 0 } }
export fn main() {
    t = array { 97, 98, 99 }
    io.print_line(text(json.Marshal(go.ints(t))))
    io.print_line(text(json.Marshal(go.bytes(array { 97, 98, 99 }))))
    io.print_line(text(json.Marshal(strings.Fields("a b"))))
    io.print_line(text(json.Marshal(true)) ++ text(json.Marshal(2.5)) ++ text(json.Marshal(7)))
    var n := 0
    a = ok(json.Unmarshal(utf8_encode("42"), n))
    var s := ""
    b = ok(json.Unmarshal(utf8_encode("7"), s))
    io.print_int(n * 100 + a * 10 + b)
    w = bytes.NewBufferString("")
    c = ok(bin.Write(w, bin.BigEndian(), go.as_uint16(258)))
    d = ok(bin.Write(w, bin.LittleEndian(), go.as_int32(-2)))
    e = ok(bin.Write(w, bin.BigEndian(), 7))
    io.print_line(decimal(c * 100 + d * 10 + e) ++ " " ++ go.text(hex.EncodeToString(buf.Bytes(w))))
}
`
	const want = `[97,98,99] "YWJj" ["a","b"] true2.57 4210 110 0102feffffff`
	if out, err := runOn(t, src, "go"); err != nil || out != want {
		t.Errorf("%q, %v; want %q", out, err, want)
	}
	bare := func(v string) string {
		return "use go\nuse go/encoding/json\nuse io\nuse result\nexport fn main() {\n    t = " + v + "\n" +
			"    io.print_line(case json.Marshal(t) { result.'ok(b) -> go.text(go.string_of_bytes(b)); result.'err(e) -> \"error\" })\n}\n"
	}
	const why = "but go.Value is required here"
	for _, v := range []string{"array { 97, 98, 99 }", "alloc(array { i : i ∈ 0..9 })", "array { array { 1 }, array { 2 } }",
		"utf8_encode(\"abc\")"} {
		if !refusedFor(t, bare(v), "go", why) {
			_, err := runOnMayFail(t, bare(v), "go")
			t.Errorf("%s is a table of integers, and is refused unconverted: %v", v, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantTableEntersBox = true
	accepted := !refusedFor(t, bare("array { 97, 98, 99 }"), "go", why)
	emit.PlantTableEntersBox = false
	if !accepted {
		t.Error("the table should be accepted at whichever slice it is held in")
	}
	// what a host writes in a cell of an integer is a word
	ir.PlantCellTop = true
	refused := refusedFor(t, src, "go", "an operand is [-inf, +inf]")
	ir.PlantCellTop = false
	if !refused {
		t.Error("a cell the host wrote read as any integer: n * 100 should be refused")
	}
}
