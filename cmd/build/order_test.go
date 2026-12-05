package main

import (
	"path/filepath"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
	"oroboros/planted"
)

// utf8Program encodes a string, reads two of its bytes, and checks the
// isomorphism's laws: decode after encode is the identity, and encode is a
// homomorphism of ++. The loop encodes a concatenation a thousand times: on
// windows the encoding is the string's own table, so a release that freed it
// would show here.
const utf8Program = `use io

fn yes(b ∈ Bool) (String) { if b { "T" } else { "F" } }

export fn main() {
    s = "caf\u{E9} \u{1F600}"
    b = utf8_encode(s)
    io.print_int(len(b))
    io.print_int(b[3])
    io.print_int(b[4])
    io.print_line(yes(utf8_decode(b) == s))
    io.print_line(yes(utf8_encode("ab" ++ "c") == utf8_encode("abc")))
    total = loop i = 0, acc = 0 {
        i >= 1000 -> acc
        else -> again(i + 1, acc + len(utf8_encode(s ++ "x")))
    }
    io.print_int(total)
    io.print_line(s)
}
`

// UTF-8 IS AN ISOMORPHISM Σ* ≅ V (ADR 0187): utf8_encode is e, utf8_decode its
// inverse on V, on every target. "café 😀" is c a f, é in two bytes (195 169),
// a space and 😀 in four: ten; e(s ++ "x") is eleven, a thousand times. THE
// PLANTED FAULTS: e of a literal left to run, so an index into it owes a length
// nothing states; and a table of bytes refused where a table of integers is
// wanted, as before.
func TestUTF8IsAnIsomorphism(t *testing.T) {
	const want = "10 195 169 T T 11000 café 😀"
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, utf8Program, target); err != nil || out != want {
			t.Errorf("%s: printed %q, %v; want %s", target, out, err, want)
		}
	}
	// Δ's sides one class (ir/ztable.go, ir/final.go): apart, e("abc") in read-only data was an []int beside e("ab" ++ "c")'s
	// []byte, and slices.Equal of the two did not build, on the evaluator
	func() {
		defer newPath()()
		ir.PlantDiagonalSidesApart = true
		defer func() { ir.PlantDiagonalSidesApart = false }()
		if _, err := runOn(t, utf8Program, "go"); err == nil {
			t.Error("PlantDiagonalSidesApart: the program built, so this test cannot see two widths compared")
		}
	}()
	restore := oldPath() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantEncodeUnfolded = true
	_, err := runOn(t, utf8Program, "go")
	core.PlantEncodeUnfolded = false
	restore()
	if err == nil {
		t.Error("e of a literal unfolded: b[3] should owe a length nothing states")
	}
	// strings an entry point is given: their encodings are byte tables, which
	// no literal folds away
	const given = "use io\nuse order\n\nexport fn cmp(s ∈ String, t ∈ String) (-1..1) { order.compare(utf8_encode(s), utf8_encode(t)) }\n\n" +
		"export fn main() { io.print_int(cmp(\"a\", \"b\")) }\n"
	if out, err := runOn(t, given, "go"); err != nil || out != "-1" {
		t.Errorf("given strings: printed %q, %v; want -1", out, err)
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantTableInvariant = true
	_, err = runOn(t, given, "go")
	emit.PlantTableInvariant = false
	if err == nil {
		t.Error("tables invariant: a string's bytes should be refused at compare's Array(Int)")
	}
}

// orderProgram compares strings, ｡ (U+FF61) against 😀 (U+1F600) among them,
// where UTF-16's order is not Σ*'s, and tables.
const orderProgram = `use io
use order

fn word(k ∈ 0..5) {
    case { k == 0 -> "\u{FF61}"; k == 1 -> "\u{1F600}"; k == 2 -> "apple"; k == 3 -> "apricot"; k == 4 -> "caf\u{E9}"; else -> "cafe" }
}

export fn main() {
    io.print_int(order.compare_strings(word(0), word(1)))
    io.print_int(order.compare_strings(word(1), word(0)))
    io.print_int(order.compare_strings(word(2), word(3)))
    io.print_int(order.compare_strings(word(4), word(5)))
    io.print_int(order.compare_strings(word(5), word(5) ++ ""))
    io.print_int(order.compare_strings("pea", "pear"))
    io.print_int(order.compare(array { 1, 2, 3 }, array { 1, 3 }))
    io.print_int(order.compare(array { k * k : k ∈ 0..3 }, array { 0, 1, 4, 9 }))
    io.print_int(order.compare(utf8_encode(word(4)), utf8_encode(word(5))))
    b = utf8_encode(word(2))
    io.print_int(order.compare(array { b[len(b) - 1 - k] : k ∈ 0..len(b) - 1 }, b))
}
`

// THE ORDER ON STRINGS IS THE TABLES' PULLED BACK ALONG UTF-8 (ADR 0187), and
// every target's cell computes it: ｡ before 😀 (65377 < 128512) where
// JavaScript's `<` and the JVM's compareTo say otherwise; "apple" before
// "apricot" at 'p' < 'r'; "café" after "cafe", é being 233; equal strings 0;
// a prefix first; tables by their first difference, and a rule compared as it
// is read; café's bytes after cafe's (195 > 101), and "elppa", a rule over
// "apple"'s bytes, after "apple" ('e' > 'a').
func TestTheOrderIsLexicographic(t *testing.T) {
	const want = "-1 1 -1 1 0 -1 -1 0 1 1"
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, orderProgram, target); err != nil || out != want {
			t.Errorf("%s: printed %q, %v; want %s", target, out, err, want)
		}
	}
}

// A KEPT FUNCTION READS ITS TABLES AT ITS PARAMETERS' WIDTHS (ADR 0187, on
// windows, where order/lex's compare is kept): a string's bytes at its
// Array(Int) are no call it can take, and P4 inlines the call; and a class
// holding two widths is two representations, refused, though every table is a
// `ptr`. A call given a rule is inlined too, the rule fused. THE PLANTED
// FAULTS: the width unchecked at the call, refused by the class; both
// unchecked, the bytes read eight at a time and a wrong answer; a rule kept, no
// table to pass.
func TestAKeptFunctionReadsItsTablesAtItsWidths(t *testing.T) {
	const want = "-1 1 -1 1 0 -1 -1 0 1 1"
	if !planted.Due(t) {
		return
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	ir.PlantWidthAtKeptCall = true
	_, err := runOn(t, orderProgram, "windows")
	if err == nil {
		t.Error("the width unchecked at the call: the class's two widths should be refused")
	}
	ir.PlantWidthConflictUnseen = true
	out, err := runOn(t, orderProgram, "windows")
	ir.PlantWidthAtKeptCall, ir.PlantWidthConflictUnseen = false, false
	if err == nil && out == want {
		t.Error("both unchecked: a byte table read as words should print otherwise")
	}
	// freq's comparator, order.compare of two words' rules, on windows
	core.PlantKeptRule = true
	err = run("../../targets", "../../examples/io/freq.oro", "windows", filepath.Join(t.TempDir(), "freq.exe"), "../../lib", false, false, "")
	core.PlantKeptRule = false
	// the definition is not kept then, and the program is inlined whole, which compiles since the IR decides
	// what it could not (putorder-2026-12-01)
	if err == nil && len(ir.LastKept()) > 0 {
		t.Errorf("a rule kept at the call: nothing of freq should be kept, a rule having no table to pass; kept %v", ir.LastKept())
	}
}
