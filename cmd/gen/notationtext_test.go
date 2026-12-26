package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A NOTATION SAYS WHAT ITS GRAMMAR EXPECTED, in the grammar's own words, while compiling: they are put together from tables of texts and from a text's bytes, neither of which a run while compiling held, so a notation read by
// `lib/grammar` could say that its text is wrong and not why, and two of the library's were read by hand for it (chars-2026-12-26).
func TestANotationSaysWhatItsGrammarExpected(t *testing.T) {
	planted.Beside(t)
	asked := func(text string) string {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": "use grammar\nuse result\nuse io\ntext = grammar.peg {\n    skip <- [ ]*\n    rule sum <- number (\"+\" number)*\n    token number \"a number\" <- [0-9]+\n}\n" +
			"pub notation sum(w ∈ String) {\n    src = utf8_encode(w)\n    (ok, ne, _) = grammar.parse(text, src)\n    if ok == 1 { result.'ok(ne) } else { result.'err(grammar.fault(text, src)) }\n}\n" +
			"export fn main() { n = sum { " + text + " }; ignore(io.print_int(n)) }\n"})
		if err != nil {
			return err.Error()
		}
		return ""
	}
	for _, c := range [][2]string{{"1 + 23", ""}, {"1 + é", "`é`: expected a number"}, {"1 2", "`2`: expected `+` or the end of the text"}, {"1 +", "the line's end: expected a number"}} {
		if got := asked(c[0]); got != c[1] && (c[1] == "" || !strings.Contains(got, c[1])) {
			t.Errorf("%q: want %q, got %s", c[0], c[1], got)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTextsUnheld = true
	defer func() { ir.PlantTextsUnheld = false }()
	if got := asked("1 2"); strings.Contains(got, "expected `+`") {
		t.Errorf("with no text held in a table the words are there all the same, so this test cannot see the rule: %s", got)
	}
}

// A TEXT AND ITS BYTES, each found from the other while compiling, and a table of texts a notation's run writes and reads: an entry nothing was put in is the empty text.
func TestANotationReadsBytesAsText(t *testing.T) {
	t.Parallel()
	of := func(body, use string) (string, error) {
		return surfaceGen(t, "go", map[string]string{"p.oro": "use io\npub notation k(w ∈ String) {\n    b = utf8_encode(w)\n" + body + "\n}\nexport fn main() { r = k {aéb}; ignore(io.print_line(" + use + ")) }\n"})
	}
	for _, c := range [][3]string{
		{"    x = array { b[i] : i ∈ 0..len(b) - 2 }\n    if utf8_valid(x) { utf8_decode(x) } else { \"none\" }", "r", `"a\u00E9"`},
		{"    x = array { b[i] : i ∈ 0..1 }\n    if utf8_valid(x) { utf8_decode(x) } else { \"none\" }", "r", `"none"`},
		{"    var t := array { \"\" : _ ∈ 0..3 }\n    loop i = 0 { i >= len(b) -> (); else -> { t[b[i] % 4] := t[b[i] % 4] ++ string_of(if b[i] < 128 { b[i] } else { 63 }); again(i + 1) } }\n    t[0] ++ \"|\" ++ t[1] ++ \"|\" ++ t[2] ++ \"|\" ++ t[3]", "r", `"|a?|b|?"`},
	} {
		if got, err := of(c[0], c[1]); err != nil || !strings.Contains(got, c[2]) {
			t.Errorf("%s: want %s, got %v in\n%s", c[0], c[2], err, got)
		}
	}
}
