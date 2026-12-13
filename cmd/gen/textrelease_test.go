package main

import (
	"strings"
	"testing"

	"oroboros/ir"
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
