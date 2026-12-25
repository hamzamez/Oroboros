package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A VERIFIER'S FAILURE IS THE COMPILER'S (assessment-2026-12-21b, item 1): a value the host made at one of its types, given where
// another is wanted, is refused where it is staged and in the program's words, as a literal is; a []byte bytes.ToUpper made, given to
// go.text, and a read of os.Args' table given to utf8_encode (the book's finding 337), had each reached the IR's verifier, W5. With a
// host's value exempt whatever its type, and with a read of a host's table taken for no value the host made, each reaches it again.
func TestAVerifiersFailureIsTheCompilers(t *testing.T) {
	planted.Beside(t)
	cases := []struct{ what, src, says string }{
		{"a host's []byte given for a bytestring", "use go\nuse go/bytes\nuse go/fmt\n\nexport fn main() { ignore(fmt.Println(go.text(bytes.ToUpper(array { 104, 105 })))) }\n",
			"in argument 1 of go.text: `go/bytes`.ToUpper(`…`) is the host's Array(0..255), but go.bytestring is required here"},
		{"a read of the host's arguments given for a String", "use io\nuse go/os\n\nexport fn main() { args = os.Args(); if len(args) > 0 { io.print_int(len(utf8_encode(args[0]))) } else { io.print_int(0) } }\n",
			"in argument 1 of utf8_encode: `go/os`.Args()[0] is the host's go.bytestring, but String is required here: go.text(…)"},
		// found by random programs of host calls (reach-2026-12-21): what is wanted is the language's set, a []byte
		{"a host's Reader given for a []byte", "use go\nuse go/fmt\nuse go/bytes\n\nexport fn main() { ignore(fmt.Println(bytes.NewReader(bytes.NewReader(array { })))) }\n",
			"in argument 1 of `go/bytes`.NewReader: `go/bytes`.NewReader(`…`) is the host's `go/bytes`.Reader, but Array(0..255) is required here"},
	}
	for _, c := range cases {
		if got := genErr(t, c.src, "go"); !strings.Contains(got, c.says) || strings.Contains(got, "does not verify") {
			t.Errorf("%s: %q; want it to say %q", c.what, firstLine(got), c.says)
		}
	}
	if !planted.Due(t) {
		return
	}
	for i, plant := range []*bool{&eval.PlantHostGivenExempt, &eval.PlantHostReadUnmade, &eval.PlantHostMadeAtHostsAlone} {
		*plant, eval.PlantKindLeftUnasked = true, true // the typing, asked every claim of a kind the staging does not know (ADR 0294), says it too
		got := genErr(t, cases[i].src, "go")
		*plant, eval.PlantKindLeftUnasked = false, false
		if !strings.Contains(got, "does not verify") {
			t.Errorf("%s, its rule planted: %q; want the verifier's W5 again", cases[i].what, firstLine(got))
		}
	}
}
