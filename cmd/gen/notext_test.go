package gen

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A NOTATION IS READ WHERE NO TEXT IS: its run is the compiler's, and the text and its bytes are gone when the value is there, so a target without texts, as a graphics card's, is given the value (eval/notation.go, machine; raylib's
// wall 35). What stays a text on such a target is refused (ir/notext.go), as is an operation of texts that is left to the program.
func TestANotationIsReadWhereNoTextIs(t *testing.T) {
	planted.Beside(t)
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	const (
		letters = "pub notation letters(w ∈ String) (Int) { len(utf8_encode(w)) }\nexport fn f(x ∈ 0..9) (0..99) { x + letters {III} }\n"
		sum     = "pub notation sum(w ∈ String) (Int) { t = utf8_encode(w); var b := array { 0 : _ ∈ 0..len(t) - 1 }; loop i = 0 invariant 0 <= i { i < len(t) -> { b[i] := t[i]; again(i + 1) }; else -> () }; " +
			"loop i = 0, s = 0 invariant 0 <= i { i < len(b) && s < 1000 -> again(i + 1, s + b[i]); else -> s } }\nexport fn f(x ∈ 0..9) (Int) { x + sum {abc} }\n"
		given  = "fn g(s ∈ String, x ∈ 0..9) (0..99) { x + 1 }\nexport fn f(x ∈ 0..9) (0..99) { g(\"abc\", x) }\n"
		stays  = "export fn f(s ∈ String) (String) { s }\n"
		either = "export fn f(x ∈ Bool) (String) { if x { \"a\" } else { \"b\" } }\n"
		none   = "is a text, and target single has none"
	)
	for _, c := range []struct{ what, src, call, want string }{
		{"a text's length", letters, "F(4)", "7"},
		{"a table the run writes", sum, "F(4)", "298"},
		{"a text given and not read", given, "F(4)", "5"},
		{"a text of the caller's", stays, "", "refused: its parameter s " + none},
		{"a text of the program's", either, "", "refused: its result " + none},
		{"a text's bytes, in the program", "export fn f(x ∈ 0..9) (Int) { if x < 3 { len(utf8_encode(\"abc\")) } else { x } }\n", "", "refused: utf8_encode is not bound"},
		{"a host's operation, in a notation", "use single\npub notation h(w ∈ String) (Int) { ignore(single.half(0.0)); 3 }\nexport fn f(x ∈ 0..9) (Int) { x + h {a} }\n", "", "refused: single.half is the host's, which only the program's run calls"},
	} {
		got := onSingle(t, c.src, c.call)
		why, refused := strings.CutPrefix(c.want, "refused: ")
		if refused && (!strings.HasPrefix(got, "refused: ") || !strings.Contains(got, why)) || !refused && got != c.want {
			t.Errorf("%s: %s\nwant %s", c.what, got, c.want)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		plant          *bool
		what, src, say string
	}{
		{&emit.PlantTextsAreTheTargets, "String no set of the target's", letters, "which is no set"},
		{&eval.PlantRunOnTheTarget, "the run the target's own", letters, "utf8_encode is not bound"},
		{&ir.PlantTextsAnywhere, "a text let through", stays, ""},
	} {
		*c.plant = true
		got := onSingle(t, c.src, "F(\"a\")")
		*c.plant = false
		if c.say == "" && strings.HasPrefix(got, "refused: ") || c.say != "" && !strings.Contains(got, c.say) {
			t.Errorf("with %s: %s", c.what, got)
		}
	}
}
