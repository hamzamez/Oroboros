package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A TEXT MADE IS RELEASED (stringbirths-2026-12-13): what makes one on windows, `++`, a numeral, a scalar's, ι's copy, is a table made and handed on as its String, and is the
// function's that makes it. Their terms were substituted after the release pass, so the buffer a numeral was written in, and the text, were no one's: 300,000 lines printed held
// 95 MB. Each program's every making has a release, and each fault has fewer.
func TestATextMadeIsReleased(t *testing.T) {
	frees := func(src string) (makes, frees int) {
		ll, err := genWin(t, src)
		if err != nil {
			t.Fatalf("%v\n%s", err, src)
		}
		return strings.Count(ll, "call ptr @HeapAlloc("), strings.Count(ll, "call i32 @HeapFree(")
	}
	for _, c := range []struct {
		what, src string
		want      int // releases: one at least for each text and buffer made on a way
	}{
		{"a numeral, its buffer and its text", "export fn f(i ∈ 0..1000) (Int) { len(utf8_encode(decimal(i))) }\n", 2},
		{"a numeral and what it is joined to", "export fn f(i ∈ 0..1000) (Int) { len(utf8_encode(decimal(i) ++ \"x\")) }\n", 3},
		{"a scalar's text", "export fn f(i ∈ 0..1000) (Int) { len(utf8_encode(string_of(i))) }\n", 1},
		{"an unsigned word's numeral", "export fn f(i ∈ 0..2^64-1) (Int) { len(utf8_encode(decimal(i))) }\n", 2},
	} {
		makes, owned := frees(c.src)
		if owned < c.want {
			t.Errorf("%s: %d release sites of %d makings, want %d at least", c.what, owned, makes, c.want)
		}
		for _, p := range []struct {
			what  string
			plant *bool
		}{{"the terms after the release pass", &ir.PlantTextsAfterRelease}} {
			*p.plant = true
			_, n := frees(c.src)
			*p.plant = false
			if n >= owned {
				t.Errorf("%s, with %s: want fewer than %d release sites, got %d", c.what, p.what, owned, n)
			}
		}
	}
	// a numeral is two arms', the least word's and the rest
	const numeral = "export fn f(i ∈ -2^63..2^63-1) (Int) { len(utf8_encode(decimal(i))) }\n"
	_, owned := frees(numeral)
	ir.PlantCoercionLate = true
	_, late := frees(numeral)
	ir.PlantCoercionLate = false
	if late >= owned {
		t.Errorf("a text's name for its table read after the choice that yields it: want fewer than %d release sites, got %d", owned, late)
	}
}

// A TEXT BUILT IN A LOOP IS RELEASED, ROUND BY ROUND (textloop-2026-12-13). What a loop begins from is a constant, static data and nobody's, and what its round makes is the function's, so their
// join had no owner and no round's text was ever freed: 160 bytes for a number of two digits. A constant goes into a join of texts made here as a copy, c ++ "" = c, and the join has one owner;
// so does a choice between a constant and a text made. THE PLANTED FAULT joins the constant as it is. A join with a text of someone else's has its constants as they are: a copy buys nothing.
func TestATextBuiltInALoopIsReleased(t *testing.T) {
	frees := func(src string) int {
		ll, err := genWin(t, "use io\n"+src)
		if err != nil {
			t.Fatalf("%v\n%s", err, src)
		}
		return strings.Count(ll, "call i32 @HeapFree(")
	}
	const read = "; len(utf8_encode(t)) }\n"
	for what, src := range map[string]string{
		"built from the empty text": "export fn f(n ∈ 0..1000) (Int) { t = loop i = 0, s = \"\" { i >= n -> s; else -> again(i + 1, string_of(48 + i % 10) ++ s) }" + read,
		"begun again on the way":    "export fn f(n ∈ 0..1000) (Int) { t = loop i = 0, s = \"a\" { i >= n -> s; i == 7 -> again(i + 1, \"b\"); else -> again(i + 1, s ++ decimal(i)) }" + read,
		"a constant or a numeral":   "export fn f(n ∈ 0..1000) (Int) { t = if n == 3 { \"x\" } else { decimal(n) }" + read,
		"a choice of a choice":      "export fn f(n ∈ 0..1000) (Int) { t = if n == 3 { \"x\" } else { if n > 9 { decimal(n) } else { \"y\" ++ decimal(n) } }" + read,
		"a loop's text in a loop's": "export fn f(n ∈ 0..99) (Int) { t = loop i = 0, s = \"a\" { i >= n -> s; else -> again(i + 1, loop j = 0, u = s { j >= n -> u; else -> again(j + 1, u ++ \".\") }) }" + read,
	} {
		owned := frees(src)
		ir.PlantTextsUncopied, ir.PlantLiteralNobodys, ir.PlantNoShare = true, true, true // a literal in a join is owned as it is, and a share does what the copy did
		left := frees(src)
		ir.PlantTextsUncopied, ir.PlantLiteralNobodys, ir.PlantNoShare = false, false, false
		if left >= owned {
			t.Errorf("%s: %d release sites, and %d with texts neither copied nor shared; want fewer", what, owned, left)
		}
		// and the text handed to the inner loop on one path, the result on the other, moves once on each
		if strings.HasPrefix(what, "a loop's text") {
			ir.PlantJoinsForBuffersAlone = true
			left = frees(src)
			ir.PlantJoinsForBuffersAlone = false
			if left >= owned {
				t.Errorf("%s: %d release sites, and %d with several moves allowed beside a buffer alone; want fewer", what, owned, left)
			}
		}
	}
	copies := func(src string) int {
		ll, err := genWin(t, "use io\n"+src)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(ll, "lang.cat")
	}
	if n := copies("export fn f(c ∈ Bool, d ∈ String) (Int) { t = if c { \"x\" } else { d }" + read); n != 0 {
		t.Errorf("a parameter's text beside a constant: %d copies made, want none", n)
	}
}
