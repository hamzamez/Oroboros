package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A HEADER'S SET IS ASKED OF AN OBJECT the host made, as of a number or a text: a parameter's, an answer's, a payload's, a component's, and what a table holds, by the relation a host's own parameter is asked (W5). `f(t ∈ Array(0..255))` was given a Blob, and
// `len(t)` was undefined in the page; Go refused the code. An object of a set below the one said is of it.
func TestAHeadersSetIsAskedOfAnObject(t *testing.T) {
	planted.Beside(t)
	const head = "use go\nuse go/io\nuse go/bytes\nuse go/strings\n"
	const reader = `strings.NewReader("abc")`
	show := func(set, given string) string {
		return head + "fn show(t ∈ " + set + ") (Int) { 3 }\nexport fn f(a ∈ Array(strings.Reader)) (Int) { show(" + given + ") }\n"
	}
	false_ := []logicCase{
		{"a table", show("Array(0..255)", reader), "is the host's `go/strings`.Reader, but Array(0..255) is required here"},
		{"another object", show("bytes.Reader", reader), "but `go/bytes`.Reader is required here"},
		{"one that may be absent", show("Option(bytes.Reader)", reader), "but Option(`go/bytes`.Reader) is required here"},
		{"a map", show("Map(String, Int)", reader), "but Map(String, Int) is required here"},
		{"an answer nothing reads", head + "fn g(n) (bytes.Reader) { " + reader + " }\nexport fn f() (Int) { x = g(3); 3 }\n", "g's answer"},
		{"a table's entry", show("Array(bytes.Reader)", "array { "+reader+" }"), "in the entry at index 0 of a table"},
		{"a table of them", show("Array(bytes.Reader)", "a"), "a is Array(`go/strings`.Reader), but Array(`go/bytes`.Reader) is required here"},
		{"a host's table of its texts", show("Array(String)", `strings.Fields("a b")`), "is Array(go.bytestring), but Array(String) is required here"},
	}
	logicAsk(t, append([]logicCase{
		{"its own set", show("strings.Reader", reader), ""},
		{"a set above it", show("io.Reader", reader), ""},
		{"the set of every value", show("go.Value", reader), ""},
		{"a table of a set above", show("Array(io.Reader)", "a"), ""},
		{"a parameter whose set is not said", head + "fn show(t) (Int) { 3 }\nexport fn f() (Int) { show(" + reader + ") }\n", ""},
		{"a table of any value", show("Array(go.Value)", "array { "+reader+" }"), ""},
	}, false_...))
	if !planted.Due(t) {
		return
	}
	ir.PlantHeaderTakesAnyObject = true
	defer func() { ir.PlantHeaderTakesAnyObject = false }()
	taken := 0
	for _, c := range false_ {
		if logicGen(t, c.src) == nil {
			taken++
		}
	}
	if taken < 6 {
		t.Errorf("planted: %d of %d taken, want most of them", taken, len(false_))
	}
}
