package emit_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// SYNTHESIS: the hull of the elements, on each host that has types. A table of
// constants is static data (ADR 0209), its elements at their width (item 3):
// the global's class is its literal's, the hull of its integers. Without that
// source the global kept its declared word, `[]int` and `long[]` where the
// literal had been `[]byte` (emitstaged-2026-12-06). PLANTED:
// ir.PlantGlobalClassWord withholds the source.
func TestALiteralTableTakesTheHullOfItsElements(t *testing.T) {
	cases := []struct {
		elems          string
		wantGo, wantJV string
	}{
		// 33..105 is a byte on Go, and fits the JVM's SIGNED byte
		{"104, 105, 33", "___byte", "final byte[] "},
		// one element past a byte, so the whole table stays wide
		{"104, 300, 33", "___uint16", "final short[] "},
		// negative, which no unsigned representation holds
		{"1, -2, 3", "___int8", "final byte[] "},
	}
	src := func(es string) string {
		// read inside the function, so its representation is its own class's: a RETURNED table would take the export's
		// declared boundary type, which is the word (Theorem D′), whatever it holds
		return "export fn t(i ∈ 0..2) (Int) { t = array { " + es + " }; t[i] }\n"
	}
	for _, c := range cases {
		code, err := compiledCode(t, "go", src(c.elems))
		if err != nil {
			t.Fatalf("%s: %v", c.elems, err)
		}
		if !strings.Contains(code, c.wantGo) {
			t.Errorf("%s on Go: want %q, got:\n%s", c.elems, c.wantGo, code)
		}
		jcode, err := compiledCode(t, "java", src(c.elems))
		if err != nil {
			t.Fatalf("%s (java): %v", c.elems, err)
		}
		if !strings.Contains(jcode, c.wantJV) {
			t.Errorf("%s on the JVM: want %q, got:\n%s", c.elems, c.wantJV, jcode)
		}
	}
	ir.PlantGlobalClassWord = true
	defer func() { ir.PlantGlobalClassWord = false }()
	if code, err := compiledCode(t, "go", src(cases[0].elems)); err != nil || strings.Contains(code, cases[0].wantGo) {
		t.Errorf("with the global's source withheld it should keep the word, so the test can see the rule: %v\n%s", err, code)
	}
}

// CHECKING: the declaration decides. `Array(0..255)` is `[]byte` on Go and a
// `byte[]` read unsigned on the JVM, whose `byte` is signed (ADR 0083), so 200
// is held; until ADR 0083 it was `short[]`. The literal reaches the declared
// parameter straight into the call and bound by a name the body hands over.
func TestADeclaredElementDecidesAtABoundary(t *testing.T) {
	for what, src := range map[string]string{
		"argument":  "export fn t() (Bool) { utf8_valid(array { 200, 105, 33 }) }\n",
		"let-bound": "export fn t() (Bool) { d = array { 200, 105, 33 }; utf8_valid(d) }\n",
	} {
		code, err := compiledCode(t, "go", src)
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if !strings.Contains(code, "___byte") {
			t.Errorf("%s on Go: the declaration must decide, got:\n%s", what, code)
		}
		jcode, err := compiledCode(t, "java", src)
		if err != nil {
			t.Fatalf("%s (java): %v", what, err)
		}
		if !strings.Contains(jcode, "final byte[] ") {
			t.Errorf("%s on the JVM: want a byte[], got:\n%s", what, jcode)
		}
	}
}

// AND A LITERAL THAT DOES NOT FIT IS OURS TO REFUSE, at the call, as any
// argument outside its parameter's set is (ADR 0170). Against HEAD before
// literal-elements.md both of these compiled, and the HOST refused them.
func TestALiteralOutsideTheDeclaredElementIsRefused(t *testing.T) {
	for what, src := range map[string]string{
		"argument":  "export fn t() (Bool) { utf8_valid(array { 104, 300, 33 }) }\n",
		"let-bound": "export fn t() (Bool) { d = array { 104, 300, 33 }; utf8_valid(d) }\n",
	} {
		for _, tg := range []string{"go", "java"} {
			_, err := compiledCode(t, tg, src)
			if err == nil || !strings.Contains(err.Error(), "argument 1 of utf8_valid is in Array(0..255), and is given a value outside it") {
				t.Errorf("%s on %s: a literal outside the declared element must be refused at the call, got %v", what, tg, err)
			}
		}
	}
}
