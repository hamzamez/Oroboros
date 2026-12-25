package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A STATEMENT READS IS AT A STATE (spec/states.md): each old rule's fault is planted, so that the states speak alone, and each fault of theirs silences them, or has them refuse what is right.
func TestAWindowIsAtAState(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	defer func(was bool) { ir.StatesOn = was }(ir.StatesOn)
	ir.StatesOn = true
	const use = "use go\nuse go/bufio\nuse go/bufio/Reader\nuse go/bytes\nuse go/bytes/Buffer\nuse go/encoding/json\nuse go/encoding/pem\nuse go/encoding/pem/Block\nuse go/fmt\nuse go/log\nuse go/os as gos\nuse go/os/File\nuse go/slices\nuse go/strings\nuse io\n" +
		"fn into(b ∈ pem.Block) () { var box := b; ignore(json.Unmarshal(go.bytes_of_string(\"{\\\"Bytes\\\":[7,8]}\"), box)) }\n" +
		"export fn main() {\n"
	compile := func(body string) error {
		t.Helper()
		_, err := genTree(t, map[string]string{"p.oro": use + body + "}\n"})
		return err
	}
	for _, c := range []struct {
		what, body string
		old, ours  *bool
		right      bool // the program is, and the fault refuses it
	}{
		{"a view read after its object is written", "    b = bytes.NewBufferString(\"first\")\n    ignore(log.SetOutput(b))\n    v = Buffer.Bytes(b)\n    ignore(log.Output(1, \"hello\"))\n    fmt.Println(go.string_of_bytes(v))\n",
			nil, &ir.PlantLentIsOwned, false},
		{"a view given to a call that may write it", "    r = bufio.NewReader(strings.NewReader(\"abc\"))\n    (m, e) = Reader.Peek(r, 2)\n    ignore(e)\n    ignore(File.Write(gos.Stdout(), m))\n",
			nil, &ir.PlantReadWhileChanged, false},
		{"a table read after what keeps it is written", "    t = go.bytes_of_string(\"abc\")\n    b = Block.ref(t, \"K\")\n    into(b)\n    ignore(fmt.Println(go.string_of_bytes(t)))\n",
			nil, &ir.PlantHeldUnnamed, false},
		{"a call left out at the end, whose function prints", "    ignore(slices.EqualFunc(array { 3, 1 }, array { 3, 1 }, fn(x, y) { ignore(fmt.Println(x)); true }))\n",
			&ir.PlantLatentEffectUnread, &ir.PlantEndReadsNothing, false},
		{"a view read each round, its object written on the way out", "    b = bytes.NewBufferString(\"first\")\n    v = Buffer.Bytes(b)\n    loop i = 0 { i < 3 && i < len(v) -> { io.print_int(v[i]); again(i + 1) }; else -> { ignore(Buffer.WriteString(b, \"x\")); () } }\n",
			nil, &ir.PlantWayOutIsARound, true},
	} {
		if c.old != nil {
			*c.old = true
		}
		err := compile(c.body)
		if (err == nil) != c.right || err != nil && !strings.Contains(err.Error(), "states") && !strings.Contains(err.Error(), "is a window") && !strings.Contains(err.Error(), "keeps the table") {
			t.Errorf("%s: %v", c.what, err)
		}
		*c.ours = true
		if err = compile(c.body); (err == nil) == c.right {
			t.Errorf("%s, with the states' fault: %v", c.what, err)
		}
		*c.ours = false
		if c.old != nil {
			*c.old = false
		}
	}
}
