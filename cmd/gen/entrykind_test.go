package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE'S ENTRY IS OF ITS TABLE'S KIND, WHEREVER IT IS TAKEN (entrykind-2026-12-24): one read out of a table reached the verifier, whose refusal is of the compiler's, and a text's length was its host's.
func TestAnEntryIsOfItsTablesKind(t *testing.T) {
	planted.Beside(t)
	at := func(sets, result, body string) string {
		return "export fn f(" + sets + ") (" + result + ") { " + body + " }\n"
	}
	texts, less := "t ∈ Array(String)", at("n ∈ 1..9, s ∈ String", "Bool", "var t := array { s : _ ∈ 0..n }; t[0] := \"a\"; t[n - 1] < t[0]")
	long := at(texts, "Int", "if len(t) > 0 { len(t[0]) } else { 2 }")
	for _, c := range []struct{ src, want string }{
		{less, "in argument 1 of `<`: an entry of a table is String, but a number is required here: the order of texts is `order.compare_strings(s, t) < 0`"},
		{at(texts, "Int", "if len(t) > 0 { t[0] + 1 } else { 0 }"), "in argument 1 of `+`: an entry of a table is String, but a number is required here"},
		{at("t ∈ Array(Bool)", "Int", "if len(t) > 0 { -t[0] } else { 0 }"), "is Bool, but a number is required here"},
		{at("t ∈ Array(0..9)", "String", "if len(t) > 0 { t[0] ++ \"a\" } else { \"\" }"), "is Int, but String is required here"},
		{at("n ∈ 1..9, s ∈ String", "Int", "var t := array { s : _ ∈ 0..n }; t[0] := \"a\"; if t[0] { 1 } else { 2 }"), "in a condition: an entry of a table is String, but Bool is required here"},
		{at("t ∈ Array(0..9)", "Bool", "if len(t) > 0 { t[0] } else { true }"), "its header declares result Bool, and the body yields "},
		{long, "len(…) is a table's, and an entry of a table is a String"},
		{at(texts, "Int", "if len(t) > 0 { t[0][1] } else { 2 }"), "an index is a table's, and an entry of a table is a String"},
		{at(texts, "Int", "if len(t) > 0 { len(utf8_encode(t[0])) } else { 2 }"), ""},
		{at("n ∈ 1..9", "String", "t = array { \"a\" : _ ∈ 0..n }; t[n - 1]"), ""},
	} {
		for _, target := range []string{"go", "browser", "windows"} {
			_, err := surfaceGen(t, target, map[string]string{"p.oro": c.src})
			if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Errorf("%s: %s  want %q, got %v", target, c.src, c.want, err)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantKindsLeftToTheVerifier = true
	_, err := surfaceGen(t, "go", map[string]string{"p.oro": less})
	_, wrong := surfaceGen(t, "go", map[string]string{"p.oro": long})
	ir.PlantKindsLeftToTheVerifier = false
	if err == nil || !strings.Contains(err.Error(), "IR_P does not verify") || wrong != nil {
		t.Errorf("planted, left to the verifier: want its W5 and a text's length accepted, got %v and %v", err, wrong)
	}
	eval.PlantConstantTextIndexed = true
	_, err = surfaceGen(t, "go", map[string]string{"p.oro": at("n ∈ 1..9", "String", "t = array { \"a\" : _ ∈ 0..n }; t[n - 1]")})
	eval.PlantConstantTextIndexed = false
	if err == nil {
		t.Error("planted, the constant of a rule asked at an index: an entry of a table of one text is read all the same")
	}
}
