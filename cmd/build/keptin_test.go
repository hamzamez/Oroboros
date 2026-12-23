package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE AN OBJECT KEEPS IS WRITTEN THROUGH IT (ir/keptin.go; keptin-2026-12-23): a call given a cell writes what the cell's object reaches, a table put in it before among that. The program
// that printed `\a\bc` for "abc" is refused, and each that another table saves runs.
func TestATableAnObjectKeepsIsWrittenThroughIt(t *testing.T) {
	const head = "use go\nuse go/fmt\nuse go/bytes\nuse go/encoding/json\nuse go/encoding/pem\nuse go/encoding/pem/Block\n" +
		"fn text(t ∈ Array(0..255)) () { ignore(fmt.Println(go.string_of_bytes(t))) }\n" +
		"fn into(b ∈ pem.Block) () { var box := b; ignore(json.Unmarshal(go.bytes_of_string(\"{\\\"Bytes\\\":[7,8]}\"), box)) }\n"
	main := func(body string) string { return head + "export fn main() (Int) { " + body + "; 0 }\n" }
	const made, past, theirs = "t = go.bytes_of_string(\"abc\"); ", "it is read after that", "it is not this call's alone to give"
	cases := []struct{ name, src, want string }{
		{"read after", main(made + "b = Block.ref(t, \"K\"); into(b); text(t)"), past},
		{"read before", main(made + "text(t); b = Block.ref(t, \"K\"); into(b)"), ""},
		{"a copy given", main(made + "b = Block.ref(bytes.Clone(t), \"K\"); into(b); text(t)"), ""},
		{"another's", main(made + "u = go.bytes_of_string(\"xyz\"); b = Block.ref(t, \"K\"); c = Block.ref(u, \"K\"); into(c); text(t); ignore(fmt.Println(Block.Type(b)))"), ""},
		{"written before it is kept", main(made + "c = Block.ref(go.bytes_of_string(\"xyz\"), \"K\"); into(c); b = Block.ref(t, \"K\"); text(t); ignore(fmt.Println(Block.Type(b)))"), ""},
		{"a constant", main("b = Block.ref(array { 97, 98, 99 }, \"K\"); into(b)"), theirs},
		{"a parameter", head + "export fn f(t ∈ Array(0..255)) (Int) { into(Block.ref(t, \"K\")); 0 }\n", theirs},
		{"read in the round after", main(made + "loop i = 0 { i < 2 -> { into(Block.ref(t, \"K\")); again(i + 1) }; else -> 0 }"), past},
		{"new each round", main("loop i = 0 { i < 2 -> { t = go.bytes_of_string(\"abc\"); text(t); into(Block.ref(t, \"K\")); again(i + 1) }; else -> 0 }"), ""},
	}
	for _, c := range cases {
		if !strings.Contains(c.src, "fn main") { // an entry point, which no main reaches
			if _, err := genOut(t, c.src, ""); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s: want %q, got %v", c.name, c.want, err)
			}
			continue
		}
		if out, err := runOn(t, c.src, "go"); c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: want %q, got %v, %q", c.name, c.want, err, out)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantKeptTableUnwritten = true
	if out, err := runOn(t, cases[0].src, "go"); err != nil || out == "abc" {
		t.Errorf("unread, the table is as it was: %v, %q", err, out)
	}
	ir.PlantKeptTableUnwritten = false
	ir.PlantKeptTableOwn = true
	if _, err := runOn(t, cases[5].src, "go"); err != nil {
		t.Errorf("the function's to give, a constant is refused: %v", err)
	}
	ir.PlantKeptTableOwn = false
}
